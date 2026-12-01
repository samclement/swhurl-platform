package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/console"
	deliveryrules "github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/operations"
	"github.com/samclement/swhurl-platform/v2/orchestration"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// sourceFuncs is every function and method of the command's own source, by name, a method as Receiver.name.
func sourceFuncs(t *testing.T) map[string]*ast.FuncDecl {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]*ast.FuncDecl{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				found[funcName(fn)] = fn
			}
		}
	}
	return found
}

// funcName is a function's name, a method's prefixed by its receiver's type.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil {
		return fn.Name.Name
	}
	receiver := fn.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	return types.ExprString(receiver) + "." + fn.Name.Name
}

// boundStep is what a registration binds, as written; a function literal that returns one call is that call's function.
func boundStep(expr ast.Expr) string {
	literal, ok := expr.(*ast.FuncLit)
	if !ok {
		return types.ExprString(expr)
	}
	if body := literal.Body.List; len(body) == 1 {
		if ret, ok := body[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if call, ok := ret.Results[0].(*ast.CallExpr); ok {
				return types.ExprString(call.Fun)
			}
		}
	}
	return "func literal"
}

// unquoted is a string literal's value, false for any other expression.
func unquoted(expr ast.Expr) (string, bool) {
	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	return value, err == nil
}

// registeredCommands is the dispatcher's table, as commands() spells it: each command's name and its step.
func registeredCommands(fn *ast.FuncDecl) map[string]string {
	found := map[string]string{}
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if pair, ok := node.(*ast.KeyValueExpr); ok {
			if name, ok := unquoted(pair.Key); ok {
				found[name] = boundStep(pair.Value)
			}
		}
		return true
	})
	return found
}

// registeredRoutes is every pattern routes() gives the mux, and its handler.
func registeredRoutes(fn *ast.FuncDecl) map[string]string {
	found := map[string]string{}
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		if method, ok := call.Fun.(*ast.SelectorExpr); ok && types.ExprString(method.X) == "mux" &&
			(method.Sel.Name == "Handle" || method.Sel.Name == "HandleFunc") {
			if pattern, ok := unquoted(call.Args[0]); ok {
				found[pattern] = boundStep(call.Args[1])
			}
		}
		return true
	})
	return found
}

// allocationProblems is what keeps an allocation from being exactly the registrations: one missing, one stale, one
// bound to another step, one allocated twice, or an entry that is not one whole answer.
func allocationProblems(registered map[string]string, allocation []allocated) []string {
	var problems []string
	seen := map[string]bool{}
	for _, one := range allocation {
		step, known := registered[one.binding]
		switch {
		case seen[one.binding]:
			problems = append(problems, one.binding+": allocated twice")
		case !known:
			problems = append(problems, one.binding+": stale, nothing registers it")
		case step != one.step:
			problems = append(problems, fmt.Sprintf("%s: misbound to %s, registered to %s", one.binding, one.step, step))
		}
		seen[one.binding] = true
		problems = append(problems, shapeProblems(one)...)
	}
	for _, binding := range slices.Sorted(maps.Keys(registered)) {
		if !seen[binding] {
			problems = append(problems, binding+": missing, registered to "+registered[binding])
		}
	}
	return problems
}

// excludedGroups are every group an allocation may exclude a registration as.
var excludedGroups = []string{excludedCheck, excludedTestDriver, excludedServer, excludedBuildTime, excludedPage,
	excludedJobs, excludedMoved, excludedServing}

// shapeProblems is what keeps one entry from being one answer: an operation's spelling or its selectors, or an
// excluded group; and each selector a known kind, an operation or a refusal.
func shapeProblems(one allocated) []string {
	var problems []string
	switch {
	case one.excluded != "" && (!slices.Contains(excludedGroups, one.excluded) || len(one.selectors) > 0):
		problems = append(problems, one.binding+": excluded as "+one.excluded+" with selectors or an unknown group")
	case one.excluded == "" && (one.spelling == "") == (len(one.selectors) == 0):
		problems = append(problems, one.binding+": neither one spelling nor selectors")
	}
	for _, selected := range one.selectors {
		_, kindKnown := kindOperations[selected.kind]
		answers := 0
		for _, answer := range []string{selected.kind, selected.spelling, selected.refused} {
			if answer != "" {
				answers++
			}
		}
		if answers != 1 || (selected.kind != "" && !kindKnown) {
			problems = append(problems, fmt.Sprintf("%s: selector %q is not one known kind, spelling or refusal",
				one.binding, selected.value))
		}
	}
	return problems
}

// The allocation names exactly the commands the dispatcher runs, api apart, each bound to its own step.
func TestAllocationBindsEveryCommand(t *testing.T) {
	registered := registeredCommands(sourceFuncs(t)["commands"])
	if !slices.Equal(slices.Sorted(maps.Keys(registered)), slices.Sorted(maps.Keys(commands()))) {
		t.Fatalf("parsed %v, dispatched %v", slices.Sorted(maps.Keys(registered)), slices.Sorted(maps.Keys(commands())))
	}
	delete(registered, "api")
	if len(registered) != 50 {
		t.Errorf("%d commands besides api, want 50", len(registered))
	}
	for _, problem := range allocationProblems(registered, commandAllocation) {
		t.Error(problem)
	}
}

// The allocation names exactly the addresses the console registers, each bound to its own handler.
func TestAllocationBindsEveryRoute(t *testing.T) {
	registered := registeredRoutes(sourceFuncs(t)["consoleServer.routes"])
	if len(registered) != 26 {
		t.Errorf("%d registrations, want the 24 routes and two that serve the console", len(registered))
	}
	for _, problem := range allocationProblems(registered, routeAllocation) {
		t.Error(problem)
	}
}

// The check fails on a registration the allocation misses, one it names that nothing registers, and one it binds to
// another step, so the two tests above can fail.
func TestAllocationRejectsMissingStaleAndMisbound(t *testing.T) {
	registered := map[string]string{"deploy": "cli.deploy", "status": "cli.status"}
	whole := []allocated{{binding: "deploy", step: "cli.deploy", spelling: "app deploy"},
		{binding: "status", step: "cli.status", spelling: "app status"}}
	cases := []struct {
		name       string
		allocation []allocated
		want       string
	}{
		{"missing", whole[:1], "status: missing, registered to cli.status"},
		{"stale", append(slices.Clone(whole), allocated{binding: "gone", step: "cli.gone", spelling: "app gone"}),
			"gone: stale, nothing registers it"},
		{"misbound", []allocated{whole[0], {binding: "status", step: "cli.deploy", spelling: "app status"}},
			"status: misbound to cli.deploy, registered to cli.status"},
		{"twice", append(slices.Clone(whole), whole[0]), "deploy: allocated twice"},
		{"no answer", []allocated{whole[0], {binding: "status", step: "cli.status"}},
			"status: neither one spelling nor selectors"},
		{"unknown kind", []allocated{whole[0], {binding: "status", step: "cli.status",
			selectors: []dispatched{{value: "x", kind: "v2-x"}}}}, `status: selector "x" is not one known kind, spelling or refusal`},
	}
	if problems := allocationProblems(registered, whole); len(problems) > 0 {
		t.Fatalf("whole allocation refused: %v", problems)
	}
	for _, tc := range cases {
		if problems := allocationProblems(registered, tc.allocation); !slices.Equal(problems, []string{tc.want}) {
			t.Errorf("%s: %v, want %q", tc.name, problems, tc.want)
		}
	}
}

// The operation routes must not disappear, retain an old placeholder or point at another handler.
func TestAllocationOperationRoutesRejectBrokenTargets(t *testing.T) {
	registered := registeredRoutes(sourceFuncs(t)["consoleServer.routes"])
	for _, binding := range []string{"POST /teams/{operation}", "POST /team-channel/{operation}",
		"POST /apps/{app}/{env}/{operation}"} {
		for _, fault := range []string{"missing", "stale", "misbound"} {
			t.Run(binding+"/"+fault, func(t *testing.T) {
				allocation := slices.Clone(routeAllocation)
				index := slices.IndexFunc(allocation, func(one allocated) bool { return one.binding == binding })
				if index < 0 {
					t.Fatal("operation route missing from allocation")
				}
				switch fault {
				case "missing":
					allocation = slices.Delete(allocation, index, index+1)
				case "stale":
					allocation[index].binding = strings.ReplaceAll(binding, "{operation}", "{change}")
				case "misbound":
					allocation[index].step = "s.overview"
				}
				problems := allocationProblems(registered, allocation)
				if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, fault) }) {
					t.Fatalf("%s route accepted: %v", fault, problems)
				}
			})
		}
	}
}

// oneOfList is the string list a step's oneOf call admits, as written in its body.
func oneOfList(fn *ast.FuncDecl) []string {
	var found []string
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || types.ExprString(call.Fun) != "oneOf" || len(call.Args) != 2 {
			return true
		}
		if list, ok := call.Args[1].(*ast.CompositeLit); ok {
			for _, element := range list.Elts {
				value, _ := unquoted(element)
				found = append(found, value)
			}
		}
		return true
	})
	return found
}

// literalArguments is every string literal a step passes to one function.
func literalArguments(fn *ast.FuncDecl, callee string) []string {
	var found []string
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && types.ExprString(call.Fun) == callee {
			for _, argument := range call.Args {
				if value, ok := unquoted(argument); ok {
					found = append(found, value)
				}
			}
		}
		return true
	})
	return found
}

// kindPrefixes are the literals a step, or a method it calls on the console, prefixes a selector with to name a kind;
// the empty prefix is a step that reads the kind as given.
func kindPrefixes(funcs map[string]*ast.FuncDecl, fn *ast.FuncDecl) []string {
	found := []string{""}
	bodies := []*ast.FuncDecl{fn}
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if method, ok := call.Fun.(*ast.SelectorExpr); ok && types.ExprString(method.X) == "s" {
				if callee, known := funcs["consoleServer."+method.Sel.Name]; known {
					bodies = append(bodies, callee)
				}
			}
		}
		return true
	})
	for _, body := range bodies {
		ast.Inspect(body.Body, func(node ast.Node) bool {
			if sum, ok := node.(*ast.BinaryExpr); ok && sum.Op == token.ADD {
				if prefix, ok := unquoted(sum.X); ok {
					found = append(found, prefix)
				}
			}
			return true
		})
	}
	return found
}

// stepFunc is the function a registration's step names: a cli method, a console handler, or the command's own call.
func stepFunc(funcs map[string]*ast.FuncDecl, step string) *ast.FuncDecl {
	receiver, name, _ := strings.Cut(step, ".")
	switch receiver {
	case "s":
		return funcs["consoleServer."+name]
	case "c":
		return funcs["cli."+name]
	}
	return funcs[receiver+"."+name]
}

// Every selector list is exactly what its step dispatches on, and each kind it names is the one the step derives
// from the value: a console kind it opens, or refused because the console opens no such kind.
func TestAllocationSelectorsAreTheDispatchedOnes(t *testing.T) {
	funcs := sourceFuncs(t)
	teamActionNames := []string{}
	for action := range teamActions {
		teamActionNames = append(teamActionNames, string(action))
	}
	admitted := map[string][]string{
		"unit":                               slices.Collect(maps.Keys(unitActions)),
		"team":                               teamActionNames,
		"POST /units/{unit}/{action}":        slices.Collect(maps.Keys(unitActions)),
		"POST /teams/{operation}":            oneOfList(funcs["consoleServer.changeTeam"]),
		"POST /team-channel/{operation}":     oneOfList(funcs["consoleServer.changeChannel"]),
		"POST /apps/{app}/{env}/{operation}": appChanges,
		"POST /catalogue/{env}/use":          literalArguments(funcs["consoleServer.useOffer"], "s.startAppChange"),
	}
	checked := map[string]bool{}
	for _, one := range slices.Concat(commandAllocation, routeAllocation) {
		if len(one.selectors) == 0 {
			continue
		}
		checked[one.binding] = true
		values := []string{}
		for _, selected := range one.selectors {
			values = append(values, selected.value)
		}
		want, known := admitted[one.binding]
		if !known || !slices.Equal(slices.Sorted(slices.Values(values)), slices.Sorted(slices.Values(want))) {
			t.Errorf("%s selects %v, its step dispatches on %v", one.binding, values, want)
		}
		prefixes := kindPrefixes(funcs, stepFunc(funcs, one.step))
		for _, selected := range one.selectors {
			opened := slices.ContainsFunc(prefixes, func(prefix string) bool {
				_, found := console.ChangeNamed(prefix + selected.value)
				return found
			})
			derived := slices.ContainsFunc(prefixes, func(prefix string) bool {
				return prefix+selected.value == selected.kind
			})
			// Egress has CLI review steps, but still no console form.
			if (selected.kind != "" && !derived) || (selected.refused != "" && opened && selected.value != "egress") {
				t.Errorf("%s: %q allocated as %+v, its step's prefixes are %q", one.binding, selected.value, selected,
					prefixes)
			}
		}
	}
	for binding := range admitted {
		if !checked[binding] {
			t.Errorf("%s dispatches on selectors the allocation does not list", binding)
		}
	}
}

// ownerOf is the capability whose package declares a function: the path segment after v2/.
func ownerOf(declare func() operations.Declaration) string {
	name := runtime.FuncForPC(reflect.ValueOf(declare).Pointer()).Name()
	_, after, _ := strings.Cut(name, "/v2/")
	return strings.FieldsFunc(after, func(r rune) bool { return r == '/' || r == '.' })[0]
}

// Each kind is declared once, whole, by the capability the allocation names, and is a kind the console
// opens; the console's own test proves it takes its grammar from that declaration and nothing else.
func TestAllocationKindsAreDeclaredByTheirOwners(t *testing.T) {
	declarers := []func() operations.Declaration{appsrules.NewDeclaration, appsrules.ScaleDeclaration,
		appsrules.ExposeDeclaration, appsrules.TeamDeclaration, appsrules.RemoveDeclaration,
		connectivityrules.ConnectDeclaration, connectivityrules.DisconnectDeclaration,
		connectivityrules.AllowDeclaration, connectivityrules.EgressDeclaration, deliveryrules.PromoteDeclaration, deliveryrules.DeployDeclaration, orchestration.TeamAddDeclaration,
		orchestration.TeamEditDeclaration, orchestration.TeamRemoveDeclaration, orchestration.ChannelSetDeclaration,
		orchestration.ChannelRemoveDeclaration}
	declared := map[string]string{}
	for _, declare := range declarers {
		declaration := declare()
		if err := declaration.Check(); err != nil {
			t.Error(err)
		}
		if owner, twice := declared[declaration.ID]; twice {
			t.Errorf("%s is declared by %s and %s", declaration.ID, owner, ownerOf(declare))
		}
		declared[declaration.ID] = ownerOf(declare)
	}
	opened := []string{}
	for _, one := range console.Changes() {
		opened = append(opened, one.ID)
	}
	allocated := slices.Sorted(maps.Keys(kindOperations))
	if !slices.Equal(allocated, slices.Sorted(slices.Values(opened))) ||
		!slices.Equal(allocated, slices.Sorted(maps.Keys(declared))) {
		t.Errorf("allocated %v, opened %v, declared %v", allocated, opened, slices.Sorted(maps.Keys(declared)))
	}
	for kind, operation := range kindOperations {
		if operation.declare == nil {
			t.Errorf("%s has no capability declaration", kind)
			continue
		}
		declaration := operation.declare()
		resolved, found := console.OperationNamed(kind)
		if declared[kind] != ownerOf(operation.declare) || declaration.ID != kind ||
			!found || !reflect.DeepEqual(declaration, resolved) || operation.spelling == "" {
			t.Errorf("%s allocated to %+v, declared by %s", kind, declaration, declared[kind])
		}
	}
}

// A route's spelling or resolved selectors cover the commands that run the same operations, exactly where the
// classification offers the console surface. Composite forms can cover more than one command.
func TestAllocationRoutesRunTheirCommands(t *testing.T) {
	byCommand := map[string]allocated{}
	for _, one := range commandAllocation {
		byCommand[one.binding] = one
	}
	onConsole := map[string]bool{}
	for _, operation := range apiOperations {
		if slices.Contains(operation.Surfaces, "console") {
			onConsole[operation.ID] = true
		}
	}
	ran := map[string]bool{}
	for _, route := range routeAllocation {
		spellings := strings.Split(route.spelling, ", ")
		for _, selected := range route.selectors {
			if selected.refused != "" {
				continue
			}
			spelling := selected.spelling
			if selected.kind != "" {
				spelling = kindOperations[selected.kind].spelling
			}
			for _, one := range strings.Split(spelling, ", ") {
				spellings = append(spellings, one)
				if !slices.ContainsFunc(route.commands, func(name string) bool {
					return strings.HasPrefix(one, byCommand[name].spelling)
				}) {
					t.Errorf("%s: selector %+v has no command for %s", route.binding, selected, one)
				}
			}
		}
		for _, name := range route.commands {
			ran[name] = true
			command, found := byCommand[name]
			if !found || !onConsole[name] || !slices.ContainsFunc(spellings, func(spelling string) bool {
				return strings.HasPrefix(spelling, command.spelling)
			}) {
				t.Errorf("%s runs %s, which the classification or its spellings %v do not say", route.binding, name, spellings)
			}
		}
	}
	if !maps.Equal(ran, onConsole) {
		t.Errorf("routes run %v, the classification puts %v on the console", ran, onConsole)
	}
}

// settingOperations are the T4 operations each setting a console form writes becomes
// (docs/api-surface-review.md#6-the-proposed-api).
var settingOperations = map[string]string{"replicas": "app scale", "memoryMiB": "app memory", "exposure": "app expose"}

// What a settings form really submits, read by the console's own form reader and dispatched as its route does, is an
// operation its kind's allocation states: a memory-only scale is app memory, not app scale.
func TestAllocationKindsStateWhatTheirFormsWrite(t *testing.T) {
	kinds := map[string]string{}
	for _, route := range routeAllocation {
		if route.binding == "POST /apps/{app}/{env}/{operation}" {
			for _, selected := range route.selectors {
				kinds[selected.value] = selected.kind
			}
		}
	}
	// every app operation the allocation names, as its own spelling
	dispatchedApp := map[string]bool{}
	for _, one := range commandAllocation {
		if strings.HasPrefix(one.spelling, "app ") {
			dispatchedApp[one.spelling] = true
		}
	}
	cases := []struct {
		form   string
		fields map[string][]string
		want   []string
	}{
		{"scale", map[string][]string{"replicas": {"2"}}, []string{"app scale"}},
		{"scale", map[string][]string{"memory": {"256Mi"}}, []string{"app memory"}},
		{"scale", map[string][]string{"replicas": {"2"}, "memory": {"256"}}, []string{"app scale", "app memory"}},
		{"expose", map[string][]string{"exposure": {"public"}}, []string{"app expose"}},
	}
	for _, tc := range cases {
		flags, err := pages.ConsoleFormChange(tc.form, "hello", tc.fields, nil, nil)
		if err != nil {
			t.Fatalf("%s %v: %v", tc.form, tc.fields, err)
		}
		var written []string
		for _, setting := range flags.Settings {
			name, _, _ := strings.Cut(setting, "=")
			written = append(written, settingOperations[name])
		}
		kind := kinds[tc.form]
		stated := strings.Split(kindOperations[kind].spelling, ", ")
		if !slices.Equal(written, tc.want) {
			t.Errorf("%s %v writes %v, want %v", tc.form, tc.fields, flags.Settings, tc.want)
		}
		for _, operation := range written {
			if !slices.Contains(stated, operation) || !dispatchedApp[operation] {
				t.Errorf("%s %v is %s, which %s (%q) or the command allocation does not state", tc.form, tc.fields,
					operation, kind, kindOperations[kind].spelling)
			}
		}
	}
}
