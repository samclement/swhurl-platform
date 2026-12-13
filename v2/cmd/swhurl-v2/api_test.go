package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/operations"
)

// The classification names exactly the commands the dispatcher runs, api apart, once each, with a known effect
// and surfaces that include the CLI.
func TestAPIClassifiesEveryCommand(t *testing.T) {
	classified := map[string]bool{}
	for _, operation := range apiOperations {
		if classified[operation.ID] {
			t.Errorf("%s is classified twice", operation.ID)
		}
		classified[operation.ID] = true
		if _, dispatched := commands()[operation.ID]; !dispatched || operation.ID == "api" {
			t.Errorf("%s is classified but is not an operation the dispatcher runs", operation.ID)
		}
		if !slices.Contains(effects, operation.Effect) {
			t.Errorf("%s: unknown effect %q", operation.ID, operation.Effect)
		}
		if !slices.Equal(operation.Surfaces, cliOnly) && !slices.Equal(operation.Surfaces, cliAndConsole) {
			t.Errorf("%s: surfaces %v", operation.ID, operation.Surfaces)
		}
	}
	for command := range commands() {
		if command != "api" && !classified[command] {
			t.Errorf("%s is dispatched but not classified", command)
		}
	}
}

// The JSON publishes the full capability grammar alongside the unchanged command classification and text.
func TestAPICommand(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if status := run([]string{"api", "--json"}, &out, &diagnostic, nil, nil); status != 0 || diagnostic.Len() != 0 {
		t.Fatalf("status %d: %s", status, diagnostic.String())
	}
	var document struct {
		Kind         string                   `json:"kind"`
		Version      int                      `json:"version"`
		Operations   []apiOperation           `json:"operations"`
		Declarations []operations.Declaration `json:"declarations"`
	}
	if err := json.Unmarshal(out.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, operation := range document.Operations {
		ids = append(ids, operation.ID)
	}
	want := slices.DeleteFunc(slices.Collect(maps.Keys(commands())), func(id string) bool { return id == "api" })
	slices.Sort(ids)
	slices.Sort(want)
	if document.Kind != "v2-api" || document.Version != 1 || len(ids) != 52 || !slices.Equal(ids, want) {
		t.Fatalf("document %s %d %v", document.Kind, document.Version, ids)
	}

	if !reflect.DeepEqual(document.Operations, apiOperations) {
		t.Fatalf("classification changed: %+v", document.Operations)
	}
	wantDeclarations := map[string]operations.Declaration{}
	for _, change := range console.Changes() {
		wantDeclarations[change.ID] = change.Declaration
	}
	if len(document.Declarations) != 16 || len(document.Declarations) != len(wantDeclarations) {
		t.Fatalf("published %d declarations, want %d", len(document.Declarations), len(wantDeclarations))
	}
	for _, declared := range document.Declarations {
		if err := declared.Check(); err != nil {
			t.Error(err)
		}
		want, ok := wantDeclarations[declared.ID]
		if !ok || !reflect.DeepEqual(declared, want) {
			t.Errorf("published %+v, want %+v (known: %v)", declared, want, ok)
		}
		delete(wantDeclarations, declared.ID)
	}
	if len(wantDeclarations) != 0 {
		t.Errorf("unpublished declarations: %v", slices.Sorted(maps.Keys(wantDeclarations)))
	}

	out.Reset()
	if status := run([]string{"api"}, &out, &diagnostic, nil, nil); status != 0 {
		t.Fatalf("text status %d", status)
	}
	const wantText = `release id               read       cli
instance id              read       cli
app deploy               record     cli
promote                  record     cli,console
records compile          derivation cli
status                   read       cli,console
records render           derivation cli
records policy           derivation cli
records chart            derivation cli
records proxy            derivation cli
mint                     record     cli
create                   record     cli
declaration              read       cli
names                    read       cli
image-declaration        read       cli
app scale                record     cli,console
app memory               record     cli,console
app expose               record     cli,console
app connect              record     cli,console
app disconnect           record     cli,console
app subscribe            record     cli,console
app unsubscribe          record     cli,console
app allow                record     cli,console
app disallow             record     cli,console
app egress               record     cli
app move                 record     cli,console
remove                   record     cli,console
restore                  cluster    cli
team                     record     cli,console
workstreams              read       cli
check-repo               read       cli
check-secrets            read       cli
platform-certs           record     cli
destroy-data             cluster    cli
team-scenario            read       cli
lifecycle-test           cluster    cli
app-template prepare     derivation cli
app-template render      derivation cli
app-template-test        cluster    cli
verify                   read       cli,console
notify-serve             read       cli
notifications-check      read       cli
notifications-heartbeat  read       cli
clickstack-dashboards    cluster    cli
clickstack-bootstrap     cluster    cli
app flag set             runtime    cli,console
app flag clear           runtime    cli,console
console                  cluster    cli
app-repo                 cluster    cli,console
app-hooks                cluster    cli
unit                     cluster    cli,console
flux-wait                read       cli
`
	if out.String() != wantText {
		t.Fatalf("text %q", out.String())
	}
}

// A flag api does not take, or an argument, is a usage error.
func TestAPIMisuse(t *testing.T) {
	for _, args := range [][]string{{"api", "--jso"}, {"api", "extra"}, {"api", "--json", "--json"},
		{"api", "--write"}, {"api", "--write="}, {"api", "--write", "one", "--write", "two"},
		{"api", "--json", "--write", "reference.md"}, {"api", "--write", "reference.md", "extra"}} {
		var out, diagnostic bytes.Buffer
		if status := run(args, &out, &diagnostic, nil, nil); status != 2 || out.Len() != 0 ||
			!strings.Contains(diagnostic.String(), "usage:") {
			t.Errorf("%v: status %d", args, status)
		}
	}
}

// Writing the reference replaces only the named file and is repeatable without reading records or calling a service.
func TestAPIWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "api.md")
	keep := filepath.Join(dir, "keep.md")
	if err := os.WriteFile(keep, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var first []byte
	for attempt := range 3 {
		if attempt == 1 {
			if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		var out, diagnostic bytes.Buffer
		status := run([]string{"api", "--write", path}, &out, &diagnostic, readInput, files.New())
		if status != 0 || out.Len() != 0 || diagnostic.Len() != 0 {
			t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), diagnostic.String())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(data, []byte("<!-- BEGIN GENERATED API -->\n\n# Top-level API\n")) || !bytes.HasSuffix(data, []byte("<!-- END GENERATED API -->\n")) {
			t.Fatalf("not a Markdown reference: %q", data)
		}
		for _, operation := range apiOperations {
			if !bytes.Contains(data, []byte("| "+operation.ID+" | "+operation.Effect+" |")) {
				t.Errorf("missing classification %s", operation.ID)
			}
		}
		for _, declaration := range console.Declarations() {
			if !bytes.Contains(data, []byte("### "+declaration.ID+"\n")) ||
				!bytes.Contains(data, []byte(apiCell(declaration.Result))) {
				t.Errorf("missing declaration %s", declaration.ID)
			}
		}
		if first != nil && !bytes.Equal(first, data) {
			t.Fatal("regeneration changed the reference")
		}
		first = data
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "old" {
		t.Fatalf("unrelated file changed: %q, %v", data, err)
	}
}

func TestAPIWriteFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "api.md")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		path   string
		status int
		code   string
	}{{path, 1, "io:"}, {path + string(os.PathSeparator), 2, "refused_destination:"}} {
		var out, diagnostic bytes.Buffer
		if status := run([]string{"api", "--write", test.path}, &out, &diagnostic, readInput, files.New()); status != test.status || out.Len() != 0 || !strings.Contains(diagnostic.String(), test.code) {
			t.Fatalf("%s: status %d, stdout %q, stderr %q", test.path, status, out.String(), diagnostic.String())
		}
	}
	if entries, err := os.ReadDir(path); err != nil || len(entries) != 0 {
		t.Fatalf("failed write changed the destination: %v, %v", entries, err)
	}
}

// Every published field reaches the reference, including empty scope/grammar values and table metacharacters.
func TestAPIMarkdown(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if status := run([]string{"api", "--json"}, &out, &diagnostic, nil, nil); status != 0 {
		t.Fatalf("status %d", status)
	}
	var document apiDocument
	if err := json.Unmarshal(out.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	text := string(document.markdown())
	for _, declaration := range document.Declarations {
		_, section, found := strings.Cut(text, "### "+declaration.ID+"\n")
		if !found {
			t.Errorf("missing %s", declaration.ID)
			continue
		}
		section, _, _ = strings.Cut(section, "\n### ")
		for _, value := range slices.Concat(declaration.Takes, declaration.Needs, declaration.Any,
			declaration.Envs, []string{declaration.TargetEnv, declaration.Result}, declaration.Preconditions,
			declaration.Refusals, declaration.Effects, declaration.Surfaces) {
			if value != "" && !strings.Contains(section, apiCell(value)) {
				t.Errorf("%s: missing %q", declaration.ID, value)
			}
		}
		if !strings.Contains(section, "| BothEnvs | "+strconv.FormatBool(declaration.BothEnvs)+" |") {
			t.Errorf("%s: missing BothEnvs", declaration.ID)
		}
	}
	// Use a different document to prove the renderer does not reach back into the CLI's catalogue.
	document = apiDocument{Kind: "test-api", Version: 9,
		Operations:   []apiOperation{{"sample | read", "read", []string{"cli"}}},
		Declarations: []operations.Declaration{{ID: "sample", Result: "a <result> & a | pipe\r\nnext line"}},
	}
	text = string(document.markdown())
	for _, want := range []string{
		"test-api document (version 9)", "| sample &#124; read | read | cli |",
		"### sample\n", "| Takes | — |", "| Needs | — |", "| Any | — |", "| Envs | — |",
		"| TargetEnv | — |", "| BothEnvs | false |", "| Preconditions | — |", "| Refusals | — |",
		"| Result | a &lt;result&gt; &amp; a &#124; pipe<br>next line |", "| Effects | — |", "| Surfaces | — |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in rendered document", want)
		}
	}
	if strings.Contains(text, "### promote\n") || strings.Contains(text, "| app deploy |") {
		t.Fatal("renderer read outside its document")
	}
}

func TestAPIWritePreservesOutsideRegion(t *testing.T) {
	const begin, end = "<!-- BEGIN GENERATED API -->", "<!-- END GENERATED API -->"
	const prefix = "\xef\xbb\xbf# Handwritten intro\r\n\tprefix: α  \n"
	const suffix = "\r\n\tTAIL: manual  \r\nend-without-newline"
	generated := (apiDocument{apiKind, 1, apiOperations, console.Declarations()}).markdown()
	region := string(bytes.TrimSuffix(generated, []byte("\n")))
	for _, test := range []struct {
		name, body string
	}{
		{"shorter-file", "\nold\n"},
		{"same-length-file", strings.Repeat("x", len(region)-len(prefix)-len(begin)-len(end)-len(suffix))},
		{"longer-file", strings.Repeat("x", len(region)+500)},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "api.md")
			if err := os.WriteFile(path, []byte(prefix+begin+test.body+end+suffix), 0o644); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				var out, diagnostic bytes.Buffer
				if status := run([]string{"api", "--write", path}, &out, &diagnostic, readInput, files.New()); status != 0 || out.Len() != 0 || diagnostic.Len() != 0 {
					t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), diagnostic.String())
				}
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != prefix+region+suffix {
					t.Fatal("regeneration did not preserve the exact prefix, suffix and generated region")
				}
			}
		})
	}
}

func TestAPIWriteRefusesMalformedRegion(t *testing.T) {
	const begin, end = "<!-- BEGIN GENERATED API -->", "<!-- END GENERATED API -->"
	for _, existing := range []string{
		"prefix" + begin + "missing end",
		"missing begin" + end + "suffix",
		end + "reversed" + begin,
		begin + begin + end,
		begin + end + end,
	} {
		t.Run(existing, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "api.md")
			if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
				t.Fatal(err)
			}
			var out, diagnostic bytes.Buffer
			if status := run([]string{"api", "--write", path}, &out, &diagnostic, readInput, files.New()); status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "invalid: api:") {
				t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), diagnostic.String())
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != existing {
				t.Fatalf("refusal changed the destination: %v", err)
			}
		})
	}
}
