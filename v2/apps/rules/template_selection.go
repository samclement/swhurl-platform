package rules

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var (
	templateRepository = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}/[A-Za-z0-9_.-]{1,100}$`)
	templateRevision   = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// TemplateSelection pairs a catalogue pin with the validated data used by both rendering and provenance.
type TemplateSelection struct {
	Stack, Repository, Revision string
	data                        templateData
}

// ValidTemplatePin accepts only an owner/repository and a full SHA-1, never a URL or mutable ref.
func ValidTemplatePin(repository, revision string) bool {
	return templateRepository.MatchString(repository) && !strings.HasSuffix(repository, "/.") &&
		!strings.HasSuffix(repository, "/..") && templateRevision.MatchString(revision)
}

// SelectTemplate validates the app and selects an offered stack. An empty stack selects the type's first.
func SelectTemplate(document []byte, kind, stack, app, description string) (TemplateSelection, error) {
	var catalogue struct {
		Stacks map[string]struct{ Repository, Revision string }
		Types  map[string]struct {
			Stacks  []string
			Answers map[string]string
		}
	}
	if err := json.Unmarshal(document, &catalogue); err != nil {
		return TemplateSelection{}, fmt.Errorf("invalid: app-template: the stack catalogue cannot be read: %w", err)
	}
	chosen, known := catalogue.Types[kind]
	if !known || len(chosen.Stacks) == 0 {
		return TemplateSelection{}, fmt.Errorf("invalid: app-template: type %q is not offered; type must be one of %s",
			kind, strings.Join(slices.Sorted(maps.Keys(catalogue.Types)), ", "))
	}
	stack = strings.TrimSpace(stack)
	if stack == "" {
		stack = chosen.Stacks[0]
	}
	pin := catalogue.Stacks[stack]
	if !slices.Contains(chosen.Stacks, stack) {
		return TemplateSelection{}, fmt.Errorf("invalid: app-template: type %q is not offered for stack %q; stack must be one of %s",
			kind, stack, strings.Join(chosen.Stacks, ", "))
	}
	if !ValidTemplatePin(pin.Repository, pin.Revision) {
		return TemplateSelection{}, fmt.Errorf("invalid: app-template: stack %q has no public repository with a full revision pin", stack)
	}
	data, err := newTemplateData(app, description, chosen.Answers)
	if err != nil {
		return TemplateSelection{}, err
	}
	return TemplateSelection{stack, pin.Repository, pin.Revision, data}, nil
}

func (s TemplateSelection) AppName() string { return s.data.AppName }

func (s TemplateSelection) AnswersLine() string {
	return fmt.Sprintf("kind=%s database=%s api=%s frontend=%s", s.data.Kind, s.data.Database, s.data.API, s.data.Frontend)
}

const templateProvenance = ".copier-answers.yml"

// ProvenanceFile is read as plain lines by the released seed workflows, not by a YAML decoder.
func (s TemplateSelection) ProvenanceFile(verifiedRevision string) (TemplateFile, error) {
	if verifiedRevision != s.Revision || !templateRevision.MatchString(verifiedRevision) {
		return TemplateFile{}, fmt.Errorf("invalid: app-template: source provenance requires the verified catalogue revision")
	}
	body := fmt.Sprintf("_commit: %s\nkind: %s\ndatabase: %s\napi: %s\nfrontend: %s\n",
		verifiedRevision, s.data.Kind, s.data.Database, s.data.API, s.data.Frontend)
	return TemplateFile{Path: templateProvenance, Data: []byte(body)}, nil
}
