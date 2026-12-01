package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/operations"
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
	{"app deploy", "record", cliOnly},
	{"promote", "record", cliAndConsole},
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
	{"app scale", "record", cliAndConsole},
	{"app memory", "record", cliAndConsole},
	{"app expose", "record", cliAndConsole},
	{"app connect", "record", cliAndConsole},
	{"app disconnect", "record", cliAndConsole},
	{"app subscribe", "record", cliAndConsole},
	{"app unsubscribe", "record", cliAndConsole},
	{"app allow", "record", cliAndConsole},
	{"app disallow", "record", cliAndConsole},
	{"app egress", "record", cliOnly},
	{"app move", "record", cliAndConsole},
	{"remove", "record", cliAndConsole},
	{"restore", "cluster", cliOnly},
	{"team", "record", cliAndConsole},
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
	{"app-repo", "cluster", cliAndConsole},
	{"app-hooks", "cluster", cliOnly},
	{"unit", "cluster", cliAndConsole},
	{"flux-wait", "read", cliOnly},
}

// api prints the command classification; --json also publishes the capability declarations in the v2-api document.
func (c cli) api(r request) int {
	if r.json {
		data, err := json.MarshalIndent(struct {
			Kind         string                   `json:"kind"`
			Version      int                      `json:"version"`
			Operations   []apiOperation           `json:"operations"`
			Declarations []operations.Declaration `json:"declarations"`
		}{apiKind, 1, apiOperations, console.Declarations()}, "", "  ")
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
