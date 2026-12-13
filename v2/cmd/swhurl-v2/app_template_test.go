package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/git/gittest"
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
		{"provenance", "kotlin", "api", ".COPIER-ANSWERS.YML.tmpl", "app", "reserved for source provenance", 2},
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

func TestAppTemplatePrepareCLI(t *testing.T) {
	catalogue, err := os.ReadFile(renderTemplateContract)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := appsrules.SelectTemplate(catalogue, "api", "typescript", "demo", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, message string
		arrange       func(*gittest.TemplateFake, string)
	}{
		{name: "prepared"},
		{"acquisition failure", "could not acquire", func(f *gittest.TemplateFake, _ string) { f.Err = errors.New("unavailable") }},
		{"different commit", "does not match its catalogue pin", func(f *gittest.TemplateFake, _ string) { f.Commit = strings.Repeat("0", 40) }},
		{"source claims provenance", "reserved for source provenance", func(f *gittest.TemplateFake, _ string) {
			f.Source = append(f.Source, appsrules.TemplateFile{Path: ".copier-answers.yml.tmpl"})
		}},
		{"not a valid first commit", "invalid commit: unsafe file path", func(f *gittest.TemplateFake, _ string) {
			f.Source = append(f.Source, appsrules.TemplateFile{Path: "a..b"})
		}},
		{"destination exists", "destination already exists", func(_ *gittest.TemplateFake, dest string) {
			if err := os.Mkdir(dest, 0o700); err != nil {
				t.Fatal(err)
			}
			writeTemplateFixture(t, dest, ".copier-answers.yml", "keep me", 0o644)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "app")
			fake := &gittest.TemplateFake{Commit: selected.Revision, Source: []appsrules.TemplateFile{
				{Path: "start.tmpl", Data: []byte("[[ .AppName ]]"), Executable: true},
			}}
			if test.arrange != nil {
				test.arrange(fake, dest)
			}
			var out, diagnostic bytes.Buffer
			status := runWith(prepareTemplateArgs(dest, "typescript", "api"), &out, &diagnostic, cli{
				readFile: readInput, templateSource: fake,
				getenv: func(string) string { t.Fatal("prepare requested credentials"); return "" },
			})
			if len(fake.Pins) != 1 || fake.Pins[0] != selected.Repository+"@"+selected.Revision {
				t.Fatalf("fetched pins: %v", fake.Pins)
			}
			if test.message != "" {
				if status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), test.message) {
					t.Fatalf("status %d, stdout %q, stderr %q, want %q", status, &out, &diagnostic, test.message)
				}
				if test.name == "destination exists" {
					if got, err := os.ReadFile(filepath.Join(dest, ".copier-answers.yml")); err != nil || string(got) != "keep me" {
						t.Fatalf("overwrote existing provenance: %q, %v", got, err)
					}
				} else if _, err := os.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("destination must be absent: %v", err)
				}
				return
			}
			if status != 0 || out.Len() != 0 || diagnostic.Len() != 0 {
				t.Fatalf("status %d, stdout %q, stderr %q", status, &out, &diagnostic)
			}
			want := "_commit: " + selected.Revision + "\nkind: web\ndatabase: sqlite\napi: openapi\nfrontend: none\n"
			if got, err := os.ReadFile(filepath.Join(dest, ".copier-answers.yml")); err != nil || string(got) != want {
				t.Fatalf("provenance = %q, %v, want %q", got, err, want)
			}
			start := filepath.Join(dest, "start")
			if got, err := os.ReadFile(start); err != nil || string(got) != "demo" {
				t.Fatalf("rendered start = %q, %v", got, err)
			}
			if info, err := os.Stat(start); err != nil || info.Mode().Perm()&0o111 == 0 {
				t.Fatalf("start is not executable: %v, %v", info, err)
			}
		})
	}
}

func TestAppTemplatePrepareRefusesBeforeAcquisition(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "app")
	args := prepareTemplateArgs(dest, "kotlin", "web-app")
	for _, test := range []struct {
		args []string
		want string
	}{
		{args, `type "web-app" is not offered for stack "kotlin"`},
		{append(slices.Clone(args), "--template", "local"), "usage:"},
		{append(slices.Clone(args), "--database", "sqlite"), "usage:"},
		{append(slices.Clone(args), "--open-pr"), "does not offer --open-pr"},
		{args[:len(args)-2], "usage:"},
	} {
		var out, diagnostic bytes.Buffer
		fake := &gittest.TemplateFake{}
		status := runWith(test.args, &out, &diagnostic, cli{readFile: readInput, templateSource: fake})
		if status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), test.want) || len(fake.Pins) != 0 {
			t.Fatalf("%v: status %d, stdout %q, stderr %q, pins %v, want %q", test.args, status, &out, &diagnostic, fake.Pins, test.want)
		}
	}
	if _, err := os.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("destination must be absent: %v", err)
	}
}

func prepareTemplateArgs(out, stack, kind string) []string {
	return []string{"app-template", "prepare", "--contract", renderTemplateContract,
		"--stack", stack, "--type", kind, "--app", "demo", "--out", out}
}
