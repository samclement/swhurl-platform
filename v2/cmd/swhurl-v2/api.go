package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/operations"
)

// apiKind names the api --json document.
const apiKind = "v2-api"

const (
	apiBegin = "<!-- BEGIN GENERATED API -->"
	apiEnd   = "<!-- END GENERATED API -->"
)

// apiOperation is one command classified: its current spelling, the effect class of what it changes, and the surfaces
// that run it ("cli", and "console" where a console route runs the same command).
type apiOperation struct {
	ID       string   `json:"id"`
	Effect   string   `json:"effect"`
	Surfaces []string `json:"surfaces"`
}

// effects are the six classes of docs/api.md#effect-classes.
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
	{"app-template prepare", "derivation", cliOnly},
	{"app-template render", "derivation", cliOnly},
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

// apiDocument is the source for both JSON publication and the generated Markdown reference.
type apiDocument struct {
	Kind         string                   `json:"kind"`
	Version      int                      `json:"version"`
	Operations   []apiOperation           `json:"operations"`
	Declarations []operations.Declaration `json:"declarations"`
}

// api prints the classification or JSON document, or writes its Markdown reference to the named file.
func (c cli) api(r request) int {
	document := apiDocument{apiKind, 1, apiOperations, console.Declarations()}
	if r.out != "" {
		return c.writeAPI(r.out, document.markdown())
	}
	if r.json {
		data, err := json.MarshalIndent(document, "", "  ")
		if err != nil {
			return fail(c.diagnostic, err)
		}
		return emit(c.out, c.diagnostic, data)
	}
	var text strings.Builder
	for _, operation := range document.Operations {
		fmt.Fprintf(&text, "%-24s %-10s %s\n", operation.ID, operation.Effect, strings.Join(operation.Surfaces, ","))
	}
	return emit(c.out, c.diagnostic, []byte(text.String()))
}

// writeAPI preserves handwritten content outside one ordered marker pair; an unmarked destination is replaced whole.
func (c cli) writeAPI(path string, generated []byte) int {
	dir, name := filepath.Split(path)
	target, err := files.Target(dir, name)
	if err != nil {
		return c.failure(err)
	}
	existing, err := c.readFile(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(c.diagnostic, "io: api: cannot read destination")
		return 1
	}
	content, err := apiReference(existing, generated)
	if err != nil {
		fmt.Fprintln(c.diagnostic, err)
		return 2
	}
	_, err = c.writer.Write(dir, []kernel.File{{Path: name, Document: content}})
	if err != nil {
		return c.failure(err)
	}
	return 0
}

func apiReference(existing, generated []byte) ([]byte, error) {
	begins, ends := bytes.Count(existing, []byte(apiBegin)), bytes.Count(existing, []byte(apiEnd))
	if begins == 0 && ends == 0 {
		return generated, nil
	}
	begin, end := bytes.Index(existing, []byte(apiBegin)), bytes.Index(existing, []byte(apiEnd))
	if begins != 1 || ends != 1 || end < begin {
		return nil, errors.New("invalid: api: expected one ordered pair of generated-region markers")
	}
	content := make([]byte, 0, len(existing)+len(generated))
	content = append(content, existing[:begin]...)
	content = append(content, bytes.TrimSuffix(generated, []byte("\n"))...)
	content = append(content, existing[end+len(apiEnd):]...)
	return content, nil
}

// markdown renders only the published document, in its declaration order, without consulting another catalogue.
func (d apiDocument) markdown() []byte {
	var text strings.Builder
	fmt.Fprintf(&text, apiBegin+`

# Top-level API

<!-- Generated by swhurl-v2 api --write; do not edit by hand. -->

Regenerate from the repository root:

`+"```sh"+`
(cd v2 && go run ./cmd/swhurl-v2 api --write ../docs/api.md)
`+"```"+`

This reference renders the same %s document (version %d) as `+"`swhurl-v2 api --json`"+`.
The command classification and capability declarations describe different scopes: a command's effect is its
least-reviewed class; a declaration lists the effects offered by that capability-owned request.
Declaration IDs are the request IDs used by the console, not necessarily CLI command spellings.
For runnable recipes, see [apps](apps.md) and the CLI's `+"`--help`"+`.

## Command classification

Every dispatched command except `+"`api`"+` is listed once.

| Command | Effect | Surfaces |
| --- | --- | --- |
`, d.Kind, d.Version)
	for _, operation := range d.Operations {
		fmt.Fprintf(&text, "| %s | %s | %s |\n", apiCell(operation.ID), apiCell(operation.Effect), apiCell(operation.Surfaces...))
	}
	text.WriteString(`
## Capability declarations

Takes lists accepted flags (without the leading ` + "`--`" + `); Needs lists required flags; Any requires at least
one flag from its group. Envs lists accepted named environments; TargetEnv overrides which instance changes;
BothEnvs means both of an app's environments are rewritten. An em dash means no value or no entries, not unknown.
Preconditions, refusals and results retain the owning capability's wording.
`)
	for _, declaration := range d.Declarations {
		fmt.Fprintf(&text, "\n### %s\n\n| Field | Value |\n| --- | --- |\n", apiCell(declaration.ID))
		for _, row := range []struct {
			name   string
			values []string
		}{
			{"Takes", declaration.Takes}, {"Needs", declaration.Needs}, {"Any", declaration.Any},
			{"Envs", declaration.Envs}, {"TargetEnv", []string{declaration.TargetEnv}},
			{"BothEnvs", []string{fmt.Sprint(declaration.BothEnvs)}},
			{"Preconditions", declaration.Preconditions}, {"Refusals", declaration.Refusals},
			{"Result", []string{declaration.Result}}, {"Effects", declaration.Effects}, {"Surfaces", declaration.Surfaces},
		} {
			fmt.Fprintf(&text, "| %s | %s |\n", row.name, apiCell(row.values...))
		}
	}
	text.WriteString("\n" + apiEnd + "\n")
	return []byte(text.String())
}

func apiCell(values ...string) string {
	if len(values) == 0 || len(values) == 1 && values[0] == "" {
		return "—"
	}
	escaped := make([]string, len(values))
	for i, value := range values {
		escaped[i] = strings.NewReplacer("|", "&#124;", "\r\n", "<br>", "\r", "<br>", "\n", "<br>").Replace(html.EscapeString(value))
	}
	return strings.Join(escaped, "<br>")
}
