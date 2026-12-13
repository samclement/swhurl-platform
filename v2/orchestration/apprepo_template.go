package orchestration

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/git"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

// PrepareAppTemplate acquires the selected pin and stages the exact first-commit files at a new destination.
// Work is scratch space for acquisition; preparation has no GitHub write port.
func PrepareAppTemplate(ctx context.Context, selected appsrules.TemplateSelection, templates git.TemplateSource, work, out string, note func(string)) ([]github.NewFile, error) {
	if note != nil {
		note("Rendering " + selected.Repository + " (" + selected.Stack + ") for " + selected.AppName() + " with " + selected.AnswersLine())
	}
	commit, source, err := templates.FetchTemplate(ctx, work, selected.Repository, selected.Revision)
	if err != nil {
		return nil, fmt.Errorf("could not acquire %s at %s: %w", selected.Repository, selected.Revision, err)
	}
	if commit != selected.Revision {
		return nil, &Refusal{"app-template", "acquired template commit does not match its catalogue pin"}
	}
	rendered, err := selected.Render(source)
	if err != nil {
		return nil, err
	}
	provenance, err := selected.ProvenanceFile(commit)
	if err != nil {
		return nil, err
	}
	first, err := stageAppTemplate(out, append(rendered, provenance))
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if note != nil {
		for _, file := range first {
			note("A " + file.Path)
		}
	}
	return first, nil
}

func stageAppTemplate(out string, tree []appsrules.TemplateFile) ([]github.NewFile, error) {
	if err := appsrules.CheckTemplateSize(tree); err != nil {
		return nil, fmt.Errorf("invalid: app-template: rendered tree with provenance %w", err)
	}
	slices.SortFunc(tree, func(a, b appsrules.TemplateFile) int { return strings.Compare(a.Path, b.Path) })
	first := make([]github.NewFile, 0, len(tree))
	for _, file := range tree {
		first = append(first, github.NewFile{Path: file.Path, Executable: file.Executable, Body: file.Data})
	}
	if err := github.ValidateFirstCommitFiles(first); err != nil {
		return nil, err
	}
	if err := files.WriteTemplate(out, tree); err != nil {
		return nil, fmt.Errorf("could not stage template output: %w", err)
	}
	return first, nil
}
