package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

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
	if document.Kind != "v2-api" || document.Version != 1 || len(ids) != 50 || !slices.Equal(ids, want) {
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
	for _, args := range [][]string{{"api", "--jso"}, {"api", "extra"}, {"api", "--json", "--json"}} {
		var out, diagnostic bytes.Buffer
		if status := run(args, &out, &diagnostic, nil, nil); status != 2 || out.Len() != 0 ||
			!strings.Contains(diagnostic.String(), "usage:") {
			t.Errorf("%v: status %d", args, status)
		}
	}
}
