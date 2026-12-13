package rules

import (
	"reflect"
	"strings"
	"testing"
)

func TestRenderTemplateFileTree(t *testing.T) {
	source := []TemplateFile{
		{Path: templateManifest, Data: []byte(`[
			{"path":"web/index.html","answer":"frontend","equals":"vite"},
			{"path":"db/seed.tmpl","answer":"database","equals":"sqlite"}
		]`)},
		{Path: "web/index.html", Data: []byte("unrendered [[ .AppName ]] {{ literal }}")},
		{Path: "db/seed.tmpl", Data: []byte("[[ malformed because this body must not be parsed")},
		{Path: "app.json.tmpl", Data: []byte(`{"description":[[ json .Description ]],"kind":[[ json .Kind ]]}`)},
		{Path: "gradlew", Data: []byte("#!/bin/sh\n"), Executable: true},
		{Path: "quoted.kt.tmpl", Data: []byte(`val description = [[ replace (json .Description) "$" "\\$" ]] // {{ literal }}`)},
		{Path: "wrapper.jar", Data: []byte{0, 0xff, 1}},
	}
	// Test conditions independently; this is a file-tree fixture, not a catalogue entry.
	answers := map[string]string{"kind": "web", "database": "none", "api": "none", "frontend": "vite"}
	got, err := renderFixture(source, " fixture-app ", `A "quoted" price of $5`, answers)
	if err != nil {
		t.Fatal(err)
	}
	want := []TemplateFile{
		{Path: "app.json", Data: []byte(`{"description":"A \"quoted\" price of $5","kind":"web"}`)},
		{Path: "gradlew", Data: []byte("#!/bin/sh\n"), Executable: true},
		{Path: "quoted.kt", Data: []byte(`val description = "A \"quoted\" price of \$5" // {{ literal }}`)},
		{Path: "web/index.html", Data: []byte("unrendered [[ .AppName ]] {{ literal }}")},
		{Path: "wrapper.jar", Data: []byte{0, 0xff, 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v; want %#v", got, want)
	}
	got[4].Data[0] = 2
	if source[6].Data[0] != 0 {
		t.Fatal("result aliases source bytes")
	}
}

func TestRenderTemplateRefusesBadTemplate(t *testing.T) {
	answers := map[string]string{"kind": "worker", "database": "none", "api": "none"}
	for _, tt := range []struct {
		name string
		in   []TemplateFile
		want string
	}{
		{"absolute", []TemplateFile{{Path: "/root"}}, "unsafe"},
		{"parent", []TemplateFile{{Path: "../escape"}}, "unsafe"},
		{"curly path expression", []TemplateFile{{Path: `{{ .AppName }}/file`}}, "template expression in path"},
		{"bracket path expression", []TemplateFile{{Path: `[[ .AppName ]].tmpl`}}, "template expression in path"},
		{"git directory", []TemplateFile{{Path: ".GIT/config"}}, "unsafe"},
		{"duplicate", []TemplateFile{{Path: "README"}, {Path: "README.tmpl"}}, "collision"},
		{"parent is file", []TemplateFile{{Path: "folder"}, {Path: "folder/item"}}, "collision"},
		{"directory becomes file", []TemplateFile{{Path: "folder/item"}, {Path: "folder"}}, "collision"},
		{"syntax", []TemplateFile{{Path: "bad.tmpl", Data: []byte("[[ if ")}}, "template:"},
		{"unknown field", []TemplateFile{{Path: "bad.tmpl", Data: []byte("[[ .Typo ]]")}}, "can't evaluate field Typo"},
		{"all omitted", []TemplateFile{{Path: "index"}, {Path: templateManifest,
			Data: []byte(`[{"path":"index","answer":"kind","equals":"web"}]`)}}, "no files to render"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renderFixture(tt.in, "app", "", answers)
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("files %v, err %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestRenderTemplateRefusesBadManifest(t *testing.T) {
	const valid = `{"path":"page.tmpl","answer":"frontend","equals":"vite"}`
	answers := map[string]string{"kind": "worker", "database": "none", "api": "none"}
	for _, tt := range []struct{ name, document, want string }{
		{"null", `null`, "expected one JSON array"},
		{"extra document", `[] []`, "expected one JSON array"},
		{"duplicate path", `[` + valid + `,` + valid + `]`, "duplicate condition"},
		{"destination instead of source", `[{"path":"page","answer":"frontend","equals":"vite"}]`, "not a source file"},
		{"manifest itself", `[{"path":"template-manifest.json","answer":"frontend","equals":"vite"}]`, "not a source file"},
		{"unknown answer", `[{"path":"page.tmpl","answer":"stack","equals":"kotlin"}]`, "unsupported answer"},
		{"unknown value", `[{"path":"page.tmpl","answer":"frontend","equals":"kotlin"}]`, "unsupported answer"},
		{"missing equality", `[{"path":"page.tmpl","answer":"frontend"}]`, "unsupported answer"},
		{"unknown field", `[{"path":"page.tmpl","answer":"frontend","eq":"vite"}]`, "unknown field"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := []TemplateFile{{Path: "page.tmpl"}, {Path: templateManifest, Data: []byte(tt.document)}}
			got, err := renderFixture(source, "app", "", answers)
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("files %v, err %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestRenderTemplateInputValidation(t *testing.T) {
	for _, tt := range []struct{ app, description, key, value, want string }{
		{app: "Bad", want: "DNS label"},
		{app: "notify", want: "DNS label"},
		{app: strings.Repeat("a", 41), want: "DNS label"},
		{description: "line\nbreak", want: "one line"},
		{description: "more  spaces", want: "single spaces"},
		{description: strings.Repeat("é", 201), want: "200 characters"},
		{key: "kind", value: "job", want: "unsupported type answer"},
		{key: "frontend", value: "unknown", want: "unsupported type answer"},
		{key: "database", want: "must state"},
	} {
		app := tt.app
		if app == "" {
			app = "demo"
		}
		answers := map[string]string{"kind": "worker", "database": "none", "api": "none"}
		if tt.value != "" {
			answers[tt.key] = tt.value
		} else if tt.key != "" {
			delete(answers, tt.key)
		}
		_, err := renderFixture([]TemplateFile{{Path: "app.txt"}}, app, tt.description, answers)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%+v: got %v; want %q", tt, err, tt.want)
		}
	}
}

func renderFixture(source []TemplateFile, app, description string, answers map[string]string) ([]TemplateFile, error) {
	data, err := newTemplateData(app, description, answers)
	if err != nil {
		return nil, err
	}
	return (TemplateSelection{data: data}).Render(source)
}
