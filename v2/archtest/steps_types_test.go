package archtest

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// stepExports may compile dependencies to obtain Go's own type metadata; it never executes
// analyzed code. There is no parse-only fallback: missing metadata and type errors fail closed.
func stepExports(m *Module) (map[string]string, error) {
	command := exec.Command("go", "list", "-deps", "-export", "-json", "./cmd/...", "./adapters/...")
	command.Dir = m.Root
	command.Env = append(os.Environ(), "GOTOOLCHAIN=go1.26.0", "GOPROXY=off", "GOSUMDB=off", "CGO_ENABLED=0")
	output, err := command.Output()
	if err != nil {
		if failed, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("offline Go export metadata: %w: %s", err, strings.TrimSpace(string(failed.Stderr)))
		}
		return nil, fmt.Errorf("offline Go export metadata: %w", err)
	}
	exports := map[string]string{}
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	for {
		var pkg struct{ ImportPath, Export string }
		if err := decoder.Decode(&pkg); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if pkg.Export != "" {
			exports[pkg.ImportPath] = pkg.Export
		}
	}
	return exports, nil
}

func capabilityDir(dir string) bool {
	for _, owner := range append(slices.Clone(Orchestration), "connectivity") {
		if dir == owner || strings.HasPrefix(dir, owner+"/") {
			return true
		}
	}
	return false
}

func capabilityFunctions(m *Module) map[string]token.Pos {
	functions := map[string]token.Pos{}
	for _, dir := range m.Dirs() {
		if !capabilityDir(dir) {
			continue
		}
		for _, file := range m.Packages[dir].Source() {
			for _, decl := range file.AST.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.IsExported() {
					name := fn.Name.Name
					if fn.Recv != nil {
						name = stepReceiver(fn.Recv) + "." + name
					}
					functions[dir+"."+name] = fn.Pos()
				}
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					typ, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					face, ok := typ.Type.(*ast.InterfaceType)
					if !ok {
						continue
					}
					for _, method := range face.Methods.List {
						for _, name := range method.Names {
							if name.IsExported() {
								functions[dir+"."+typ.Name.Name+"."+name.Name] = name.Pos()
							}
						}
					}
				}
			}
		}
	}
	return functions
}

// stepTypes resolves references with Go's type checker, including fields, interface receivers,
// method values and method expressions. Any unresolved receiver/type is a violation, never a pass.
func stepTypes(m *Module, exports map[string]string) (map[string]map[string]token.Pos, []Violation) {
	references := map[string]map[string]token.Pos{}
	var found []Violation
	var compiled types.Importer
	if exports != nil {
		compiled = importer.ForCompiler(m.Fset, "gc", func(name string) (io.ReadCloser, error) {
			file := exports[name]
			if file == "" {
				return nil, fmt.Errorf("no offline export metadata for %s", name)
			}
			return os.Open(file)
		})
	}
	resolver := &stepImporter{module: m, compiled: compiled, packages: map[string]*types.Package{}}
	for _, dir := range m.Dirs() {
		if !strings.HasPrefix(dir, commandRoot) && !strings.HasPrefix(dir, adapterRoot) {
			continue
		}
		pkg := m.Packages[dir]
		files := []*ast.File{}
		for _, file := range pkg.Source() {
			files = append(files, file.AST)
		}
		if len(files) == 0 {
			continue
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
		config := types.Config{Importer: resolver, Error: func(err error) {
			if problem, ok := err.(types.Error); ok {
				found = append(found, Violation{"declared-steps", stepPosition(m, problem.Pos), "cannot resolve capability ownership: " + problem.Msg})
			} else {
				found = append(found, Violation{"declared-steps", dir, "cannot resolve capability ownership: " + err.Error()})
			}
		}}
		_, _ = config.Check(m.Path+"/"+dir, m.Fset, files, info) // Every error above is a violation.
		for _, file := range pkg.Source() {
			for _, decl := range file.AST.Decls {
				for caller, node := range stepNodes(dir, decl) {
					ast.Inspect(node, func(n ast.Node) bool {
						id, ok := n.(*ast.Ident)
						if !ok {
							return true
						}
						fn, ok := info.Uses[id].(*types.Func)
						if !ok || fn.Pkg() == nil || !capabilityDir(m.local(fn.Pkg().Path())) {
							return true
						}
						target := m.local(fn.Pkg().Path()) + "." + fn.Name()
						signature := fn.Type().(*types.Signature)
						if recv := signature.Recv(); recv != nil {
							typ := types.Unalias(recv.Type())
							if pointer, ok := typ.(*types.Pointer); ok {
								typ = types.Unalias(pointer.Elem())
							}
							named, ok := typ.(*types.Named)
							if !ok {
								found = append(found, Violation{"declared-steps", stepPosition(m, id.Pos()), "cannot resolve receiver for " + target})
								return true
							}
							target = m.local(fn.Pkg().Path()) + "." + named.Obj().Name() + "." + fn.Name()
						}
						if references[target] == nil {
							references[target] = map[string]token.Pos{}
						}
						references[target][caller] = id.Pos()
						return true
					})
				}
			}
		}
	}
	return references, found
}

// stepImporter uses compiled metadata for the real tree; fixture modules can resolve their
// own source without subprocesses or synthetic type information.
type stepImporter struct {
	module   *Module
	compiled types.Importer
	packages map[string]*types.Package
}

func (i *stepImporter) Import(name string) (*types.Package, error) {
	if pkg := i.packages[name]; pkg != nil {
		return pkg, nil
	}
	if i.compiled != nil {
		return i.compiled.Import(name)
	}
	dir := i.module.local(name)
	pkg := i.module.Packages[dir]
	if pkg == nil {
		return nil, fmt.Errorf("no source or export metadata for %s", name)
	}
	var files []*ast.File
	for _, file := range pkg.Source() {
		files = append(files, file.AST)
	}
	config := types.Config{Importer: i}
	result, err := config.Check(name, i.module.Fset, files, nil)
	if err == nil {
		i.packages[name] = result
	}
	return result, err
}

func stepPosition(m *Module, pos token.Pos) string {
	position := m.Fset.Position(pos)
	relative, err := filepath.Rel(m.Root, position.Filename)
	if err != nil {
		return position.String()
	}
	return fmt.Sprintf("%s:%d", filepath.ToSlash(relative), position.Line)
}

// Each initializer is its own caller: permission for kindOperations must not authorize a
// second package variable to capture a capability function and bypass the step boundary.
func stepNodes(dir string, decl ast.Decl) map[string]ast.Node {
	nodes := map[string]ast.Node{}
	if fn, ok := decl.(*ast.FuncDecl); ok {
		name := fn.Name.Name
		if fn.Recv != nil {
			name = stepReceiver(fn.Recv) + "." + name
		}
		nodes[dir+"."+name] = fn
		return nodes
	}
	gen, ok := decl.(*ast.GenDecl)
	if !ok {
		return nodes
	}
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		names := []string{}
		for _, name := range value.Names {
			names = append(names, name.Name)
		}
		nodes[dir+".var("+strings.Join(names, ",")+")"] = value
	}
	return nodes
}

// Generic receiver arguments do not change ownership: First[T].Apply and Second[T].Apply
// remain distinct exported entry points, just as their instantiated go/types methods do.
func stepReceiver(receiver *ast.FieldList) string {
	expression := receiver.List[0].Type
	for {
		switch typ := expression.(type) {
		case *ast.StarExpr:
			expression = typ.X
		case *ast.IndexExpr:
			expression = typ.X
		case *ast.IndexListExpr:
			expression = typ.X
		case *ast.Ident:
			return typ.Name
		default:
			return "" // Invalid Go receivers also produce a fail-closed type-check error.
		}
	}
}
