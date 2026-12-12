package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

const renderTemplateContract = "../../contract/stacks.json"

func TestAppTemplateRenderCLI(t *testing.T) {
	for _, tt := range []struct{ stack, kind, want string }{
		{"typescript", "web-app", "web sqlite openapi vite"},
		{"typescript", "api", "web sqlite openapi none"},
		{"typescript", "worker", "worker none none none"},
		{"kotlin", "api", "web sqlite openapi none"},
		{"kotlin", "worker", "worker none none none"},
	} {
		t.Run(tt.stack+"/"+tt.kind, func(t *testing.T) {
			source, out := t.TempDir(), filepath.Join(t.TempDir(), "app")
			writeTemplateFixture(t, source, "README.md.tmpl", `[[ .AppName ]]: [[ .Description ]]
[[ .Kind ]] [[ .Database ]] [[ .API ]] [[ .Frontend ]]
`, 0o644)
			writeTemplateFixture(t, source, "gradlew", "#!/bin/sh\n", 0o755)
			writeTemplateFixture(t, source, ".gitignore", "build/\n", 0o644)
			writeTemplateFixture(t, source, "index.html.tmpl", "<title>[[ .AppName ]]</title>", 0o644)
			writeTemplateFixture(t, source, "template-manifest.json", `[
				{"path":"index.html.tmpl","answer":"frontend","equals":"vite"},
				{"path":".gitignore","answer":"frontend","equals":"none"}
			]`, 0o644)
			args := renderTemplateArgs(source, out, tt.stack, tt.kind)
			invokeTemplateCLI(t, args, 0, "")
			readme, err := os.ReadFile(filepath.Join(out, "README.md"))
			if err != nil || string(readme) != "demo: A swhurl app\n"+tt.want+"\n" {
				t.Fatalf("README: %q, %v", readme, err)
			}
			info, err := os.Stat(filepath.Join(out, "gradlew"))
			if err != nil || info.Mode()&0o100 == 0 {
				t.Fatalf("gradlew is not executable: %v, %v", info, err)
			}
			wantFiles := map[string]string{"index.html": "", ".gitignore": "build/\n", "template-manifest.json": ""}
			if tt.kind == "web-app" {
				wantFiles[".gitignore"] = ""
				wantFiles["index.html"] = "<title>demo</title>"
			}
			for path, want := range wantFiles {
				data, err := os.ReadFile(filepath.Join(out, path))
				if want == "" && !errors.Is(err, fs.ErrNotExist) || want != "" && (err != nil || string(data) != want) {
					t.Fatalf("%s: %q, %v; want %q (empty means absent)", path, data, err, want)
				}
			}
			invokeTemplateCLI(t, args, 2, "destination already exists")
			again, err := os.ReadFile(filepath.Join(out, "README.md"))
			if err != nil || !bytes.Equal(again, readme) {
				t.Fatalf("existing output was changed: %q, %v", again, err)
			}
		})
	}
}

func TestAppTemplateRenderRefusesBeforeWriting(t *testing.T) {
	for _, tt := range []struct {
		name, stack, kind, entry, contents, diagnostic string
		status                                         int
	}{
		{"incompatible", "kotlin", "web-app", "README", "app", "not offered", 2},
		{"unsupported legacy job", "typescript", "scheduled-job", "README", "app", "not offered", 2},
		{"broken body", "kotlin", "api", "bad.tmpl", "[[ .Unknown ]]", "can't evaluate field Unknown", 2},
		{"path expression", "kotlin", "api", "[[ .AppName ]]", "app", "template expression in path", 2},
		{"missing manifest source", "kotlin", "api", "template-manifest.json",
			`[{"path":"missing","answer":"frontend","equals":"vite"}]`, "is not a source file", 2},
		{"symlink", "kotlin", "api", "link", "", "not a regular file", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source, out := t.TempDir(), filepath.Join(t.TempDir(), "app")
			writeTemplateFixture(t, source, "first", "must not be written", 0o644)
			if tt.name == "symlink" {
				if err := os.Symlink(t.TempDir(), filepath.Join(source, tt.entry)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeTemplateFixture(t, source, tt.entry, tt.contents, 0o644)
			}
			invokeTemplateCLI(t, renderTemplateArgs(source, out, tt.stack, tt.kind), tt.status, tt.diagnostic)
			if _, err := os.Lstat(out); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("destination must be absent: %v", err)
			}
		})
	}
}

func TestWriteAppTemplateDoesNotOverwriteAlias(t *testing.T) {
	dir := t.TempDir()
	writeTemplateFixture(t, dir, "README", "original", 0o644)
	// A hard link gives the writer a real filesystem alias even on case-sensitive hosts.
	if err := os.Link(filepath.Join(dir, "README"), filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	writeErr := writeAppTemplate(dir, []appsrules.TemplateFile{{Path: "alias", Data: []byte("replacement")}})
	data, err := os.ReadFile(filepath.Join(dir, "README"))
	if !errors.Is(writeErr, fs.ErrExist) || err != nil || string(data) != "original" {
		t.Fatalf("write error %v; original file contents %q, read error %v", writeErr, data, err)
	}
}

func TestAppTemplateRenderHasOnlyLocalFlags(t *testing.T) {
	args := renderTemplateArgs("src", "out", "typescript", "api")
	invokeTemplateCLI(t, append(args, "--database", "sqlite"), 2, "usage:")
	invokeTemplateCLI(t, append(args, "--open-pr"), 2, "does not offer --open-pr")
	invokeTemplateCLI(t, args[:len(args)-2], 2, "usage:")
}

func renderTemplateArgs(source, out, stack, kind string) []string {
	return []string{"app-template", "render", "--template", source, "--contract", renderTemplateContract,
		"--stack", stack, "--type", kind, "--app", "demo", "--out", out}
}

func writeTemplateFixture(t *testing.T, dir, path, data string, mode fs.FileMode) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, path), []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func invokeTemplateCLI(t *testing.T, args []string, status int, diagnostic string) {
	t.Helper()
	var out, err bytes.Buffer
	if got := run(args, &out, &err, readInput, nil); got != status || out.Len() != 0 ||
		(diagnostic == "" && err.Len() != 0) || !strings.Contains(err.String(), diagnostic) {
		t.Fatalf("%v: status %d (want %d), stdout %q, stderr %q (want %q)", args, got, status, out.String(), err.String(), diagnostic)
	}
}
