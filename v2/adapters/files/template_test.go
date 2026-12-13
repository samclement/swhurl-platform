package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

func TestWriteTemplateDoesNotOverwriteAlias(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "README")
	if err := os.WriteFile(original, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A hard link gives the writer a real filesystem alias even on case-sensitive hosts.
	if err := os.Link(original, filepath.Join(dir, ".copier-answers.yml")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	writeErr := writeTemplateFile(root, appsrules.TemplateFile{Path: ".copier-answers.yml", Data: []byte("replacement")})
	data, err := os.ReadFile(original)
	if !errors.Is(writeErr, fs.ErrExist) || err != nil || string(data) != "original" {
		t.Fatalf("write error %v; original %q, read error %v", writeErr, data, err)
	}
}
