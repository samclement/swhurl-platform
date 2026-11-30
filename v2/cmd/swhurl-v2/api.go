package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// apiKind names the api --json document.
const apiKind = "v2-api"

// apiOperation is one command classified: its current spelling, the effect class of what it changes, and the surfaces
// that run it ("cli", and "console" where a console route runs the same command).
type apiOperation struct {
	ID       string   `json:"id"`
	Effect   string   `json:"effect"`
	Surfaces []string `json:"surfaces"`
}

// effects are the six classes of docs/api-surface-review.md §5.1.
var effects = []string{"review", "record", "runtime", "cluster", "derivation", "read"}

var (
	cliOnly       = []string{"cli"}
	cliAndConsole = []string{"cli", "console"}
)

// apiOperations classifies every command the dispatcher runs except api itself, which only describes them. A command
// that does several things takes its least-reviewed class: app-repo creates a repository before it opens a pull
// request, and the console also acts on the cluster.
var apiOperations = []apiOperation{
	{"release id", "read", cliOnly},
	{"instance id", "read", cliOnly},
	{"select-release", "derivation", cliOnly},
	{"deploy", "record", cliOnly},
	{"promote", "record", cliOnly},
	{"records compile", "derivation", cliOnly},
	{"status", "read", cliAndConsole},
	{"records render", "derivation", cliOnly},
	{"records policy", "derivation", cliOnly},
	{"records chart", "derivation", cliOnly},
	{"records proxy", "derivation", cliOnly},
	{"mint", "record", cliOnly},
	{"create", "record", cliOnly},
	{"declaration", "read", cliOnly},
	{"names", "read", cliOnly},
	{"image-declaration", "read", cliOnly},
	{"app scale", "record", cliOnly},
	{"app memory", "record", cliOnly},
	{"app expose", "record", cliOnly},
	{"app connect", "record", cliOnly},
	{"app disconnect", "record", cliOnly},
	{"app subscribe", "record", cliOnly},
	{"app unsubscribe", "record", cliOnly},
	{"app allow", "record", cliOnly},
	{"app disallow", "record", cliOnly},
	{"app egress", "record", cliOnly},
	{"app move", "record", cliOnly},
	{"remove", "record", cliOnly},
	{"restore", "cluster", cliOnly},
	{"team", "record", cliOnly},
	{"workstreams", "read", cliOnly},
	{"check-repo", "read", cliOnly},
	{"check-secrets", "read", cliOnly},
	{"platform-certs", "record", cliOnly},
	{"destroy-data", "cluster", cliOnly},
	{"team-scenario", "read", cliOnly},
	{"lifecycle-test", "cluster", cliOnly},
	{"app-template-test", "cluster", cliOnly},
	{"verify", "read", cliAndConsole},
	{"notify-serve", "read", cliOnly},
	{"notifications-check", "read", cliOnly},
	{"notifications-heartbeat", "read", cliOnly},
	{"clickstack-dashboards", "cluster", cliOnly},
	{"clickstack-bootstrap", "cluster", cliOnly},
	{"app flag set", "runtime", cliAndConsole},
	{"app flag clear", "runtime", cliAndConsole},
	{"console", "cluster", cliOnly},
	{"change", "review", cliAndConsole},
	{"app-repo", "cluster", cliAndConsole},
	{"app-hooks", "cluster", cliOnly},
	{"unit", "cluster", cliAndConsole},
	{"flux-wait", "read", cliOnly},
}

// api prints the classification, one "ID EFFECT SURFACES" line per operation, or with --json the v2-api document.
func (c cli) api(r request) int {
	if r.json {
		data, err := json.MarshalIndent(struct {
			Kind       string         `json:"kind"`
			Version    int            `json:"version"`
			Operations []apiOperation `json:"operations"`
		}{apiKind, 1, apiOperations}, "", "  ")
		if err != nil {
			return fail(c.diagnostic, err)
		}
		return emit(c.out, c.diagnostic, data)
	}
	var text strings.Builder
	for _, operation := range apiOperations {
		fmt.Fprintf(&text, "%-24s %-10s %s\n", operation.ID, operation.Effect, strings.Join(operation.Surfaces, ","))
	}
	return emit(c.out, c.diagnostic, []byte(text.String()))
}
