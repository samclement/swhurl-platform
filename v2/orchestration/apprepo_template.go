package orchestration

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

func prepareAppTemplate(ctx context.Context, inputs AppRepoInputs, selected appsrules.TemplateSelection) ([]github.NewFile, error) {
	inputs.Note("Rendering " + selected.Repository + " (" + selected.Stack + ") for " + inputs.Name + " with " + selected.AnswersLine())
	commit, source, err := inputs.Templates.FetchTemplate(ctx, inputs.Work, selected.Repository, selected.Revision)
	if err != nil {
		return nil, fmt.Errorf("could not acquire %s at %s: %w", selected.Repository, selected.Revision, err)
	}
	if commit != selected.Revision {
		return nil, &Refusal{"app-repo", "acquired template commit does not match its catalogue pin"}
	}
	rendered, err := selected.Render(source)
	if err != nil {
		return nil, err
	}
	provenance, err := selected.ProvenanceFile(commit)
	if err != nil {
		return nil, err
	}
	tree := append(rendered, provenance)
	if err := appsrules.CheckTemplateSize(tree); err != nil {
		return nil, fmt.Errorf("invalid: app-template: rendered tree with provenance %w", err)
	}
	if err := files.WriteTemplate(filepath.Join(inputs.Work, "rendered"), tree); err != nil {
		return nil, fmt.Errorf("could not stage template output: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(tree, func(a, b appsrules.TemplateFile) int { return strings.Compare(a.Path, b.Path) })
	first := make([]github.NewFile, 0, len(tree))
	for _, file := range tree {
		inputs.Note("A " + file.Path)
		first = append(first, github.NewFile{Path: file.Path, Executable: file.Executable, Body: file.Data})
	}
	return first, nil
}
