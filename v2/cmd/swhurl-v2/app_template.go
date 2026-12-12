package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

func (r *request) registerAppTemplateFlags(flags *flag.FlagSet) {
	flags.Var(&once{value: &r.templateDir}, "template", "the local Go template directory")
	flags.Var(&once{value: &r.contractPath}, "contract", "the platform stack catalogue")
	flags.Var(&once{value: &r.stack}, "stack", "the template's stack")
	flags.Var(&once{value: &r.appType}, "type", "the app type")
	flags.Var(&once{value: &r.app}, "app", "the new app's name")
	flags.Var(&once{value: &r.description}, "description", "one line saying what the app does")
	flags.Var(&once{value: &r.out}, "out", "a destination directory that does not yet exist")
}

func (r *request) appTemplateNamed() []string {
	return []string{r.templateDir, r.contractPath, r.stack, r.appType, r.app, r.out}
}

func (c cli) renderAppTemplate(r request) int {
	document, status := c.read(r.contractPath, "stack catalogue")
	if status != 0 {
		return status
	}
	answers, err := localTemplateAnswers(document, r.appType, r.stack)
	if err != nil {
		return c.failure(err)
	}
	source, err := readAppTemplate(r.templateDir)
	if err != nil {
		return c.templateIO(err)
	}
	rendered, err := appsrules.RenderTemplate(source, r.app, r.description, answers)
	if err != nil {
		return c.failure(err)
	}
	if err := os.Mkdir(r.out, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return c.failure(fmt.Errorf("refused: app-template: destination already exists"))
		}
		return c.templateIO(err)
	}
	if err := writeAppTemplate(r.out, rendered); err != nil {
		return c.templateIO(err)
	}
	return 0
}

func localTemplateAnswers(document []byte, appType, stack string) (map[string]string, error) {
	contract, err := orchestration.ReadStackContract(document)
	if err != nil {
		return nil, err
	}
	kind, knownType := contract.Type(appType)
	_, knownStack := contract.Stack(stack)
	if !knownType || !knownStack || !slices.Contains(kind.Stacks, stack) {
		return nil, fmt.Errorf("invalid: app-template: type %q is not offered for stack %q", appType, stack)
	}
	answers := make(map[string]string, len(kind.Answers))
	for _, answer := range kind.Answers {
		answers[answer.Name] = answer.Value
	}
	return answers, nil
}

func readAppTemplate(dir string) ([]appsrules.TemplateFile, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	tree := root.FS()
	var source []appsrules.TemplateFile
	err = fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("source entry %q is not a regular file", path)
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		source = append(source, appsrules.TemplateFile{Path: path, Data: data, Executable: info.Mode()&0o111 != 0})
		return nil
	})
	return source, err
}

func writeAppTemplate(dir string, rendered []appsrules.TemplateFile) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, file := range rendered {
		path := filepath.FromSlash(file.Path)
		if err := root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if file.Executable {
			mode = 0o755
		}
		output, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return err
		}
		_, writeErr := output.Write(file.Data)
		if err := errors.Join(writeErr, output.Close()); err != nil {
			return err
		}
	}
	return nil
}

func (c cli) templateIO(err error) int {
	fmt.Fprintf(c.diagnostic, "io: app-template: %v\n", err)
	return 1
}
