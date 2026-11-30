package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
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

// The binary's --json document is the v2-api document of every classified operation; the text has one line each.
func TestAPICommand(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if status := run([]string{"api", "--json"}, &out, &diagnostic, nil, nil); status != 0 || diagnostic.Len() != 0 {
		t.Fatalf("status %d: %s", status, diagnostic.String())
	}
	var document struct {
		Kind       string         `json:"kind"`
		Version    int            `json:"version"`
		Operations []apiOperation `json:"operations"`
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
	if document.Kind != "v2-api" || document.Version != 1 || len(ids) != 41 || !slices.Equal(ids, want) {
		t.Fatalf("document %s %d %v", document.Kind, document.Version, ids)
	}

	out.Reset()
	if status := run([]string{"api"}, &out, &diagnostic, nil, nil); status != 0 {
		t.Fatalf("text status %d", status)
	}
	if lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"); len(lines) != 41 ||
		lines[0] != "release id               read       cli" {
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
