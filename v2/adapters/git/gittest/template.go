package gittest

import (
	"context"
	"reflect"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/git"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

// TemplateFake records pins and returns its configured acquisition result.
type TemplateFake struct {
	Commit string
	Source []appsrules.TemplateFile
	Err    error
	Pins   []string
}

var _ git.TemplateSource = (*TemplateFake)(nil)

func (f *TemplateFake) FetchTemplate(_ context.Context, _, repository, revision string) (string, []appsrules.TemplateFile, error) {
	f.Pins = append(f.Pins, repository+"@"+revision)
	return f.Commit, f.Source, f.Err
}

// TemplateContract checks that the acquired SHA, literal paths, binary bytes and execute bit survive together.
func TemplateContract(t *testing.T, source git.TemplateSource, revision string) {
	t.Helper()
	commit, tree, err := source.FetchTemplate(context.Background(), t.TempDir(), "fixture/template", revision)
	want := []appsrules.TemplateFile{
		{Path: ".hidden", Data: []byte("literal $Format:%H$\n")},
		{Path: "run", Data: []byte{0, 1, 255}, Executable: true},
	}
	if err != nil || commit != revision || !reflect.DeepEqual(tree, want) {
		t.Fatalf("acquired %q, %+v, %v; want %q, %+v", commit, tree, err, revision, want)
	}
}
