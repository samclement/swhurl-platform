package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

func (r *request) registerAppTemplateFlags(flags *flag.FlagSet) {
	if r.command == "app-template render" {
		flags.Var(&once{value: &r.templateDir}, "template", "the local Go template directory")
	}
	flags.Var(&once{value: &r.contractPath}, "contract", "the platform stack catalogue")
	flags.Var(&once{value: &r.stack}, "stack", "the template's stack")
	flags.Var(&once{value: &r.appType}, "type", "the app type")
	flags.Var(&once{value: &r.app}, "app", "the new app's name")
	flags.Var(&once{value: &r.description}, "description", "one line saying what the app does")
	flags.Var(&once{value: &r.out}, "out", "a destination directory that does not yet exist")
}

func (r *request) appTemplateNamed() []string {
	if r.command == "app-template render" {
		return []string{r.templateDir, r.contractPath, r.stack, r.appType, r.app, r.out}
	}
	return []string{r.contractPath, r.stack, r.appType, r.app, r.out}
}

func (c cli) renderAppTemplate(r request) int {
	document, status := c.read(r.contractPath, "stack catalogue")
	if status != 0 {
		return status
	}
	selected, err := appsrules.SelectTemplate(document, r.appType, r.stack, r.app, r.description)
	if err != nil {
		return c.failure(err)
	}
	source, err := files.ReadTemplate(r.templateDir)
	if err != nil {
		return c.templateIO(err)
	}
	rendered, err := selected.Render(source)
	if err != nil {
		return c.failure(err)
	}
	if err := files.WriteTemplate(r.out, rendered); err != nil {
		if errors.Is(err, files.ErrTemplateDestinationExists) {
			return c.failure(fmt.Errorf("refused: app-template: destination already exists"))
		}
		return c.templateIO(err)
	}
	return 0
}

func (c cli) prepareAppTemplate(r request) int {
	document, status := c.read(r.contractPath, "stack catalogue")
	if status != 0 {
		return status
	}
	selected, err := appsrules.SelectTemplate(document, r.appType, r.stack, r.app, r.description)
	if err != nil {
		return c.failure(err)
	}
	work, err := os.MkdirTemp("", "app-template-")
	if err != nil {
		return c.templateIO(err)
	}
	defer os.RemoveAll(work)
	_, err = orchestration.PrepareAppTemplate(context.Background(), selected, c.appRepoTemplates(), work, r.out, nil)
	if errors.Is(err, files.ErrTemplateDestinationExists) {
		return c.failure(fmt.Errorf("refused: app-template: destination already exists"))
	}
	var pathError *os.PathError
	if errors.As(err, &pathError) {
		return c.templateIO(err)
	}
	if err != nil {
		return c.failure(err)
	}
	return 0
}

func (c cli) templateIO(err error) int {
	var unsafe *appsrules.UnsafeTemplatePath
	if errors.As(err, &unsafe) {
		return c.failure(fmt.Errorf("invalid: app-template: %w", err))
	}
	fmt.Fprintf(c.diagnostic, "io: app-template: %v\n", err)
	return 1
}
