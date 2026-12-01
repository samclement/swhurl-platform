package archtest

import (
	"maps"
	"strings"
	"testing"
)

func TestCheckDeclaredSteps(t *testing.T) {
	const caller = "cmd/tool.run"
	base := map[string]string{
		"apps/a.go":        "package apps\nfunc Edit() {}\n",
		"cmd/tool/main.go": "package main\nimport renamed \"example.com/v2/apps\"\nfunc run() { renamed.Edit() }\n",
	}
	binding := Step{[]string{"operation:scale"}, []string{caller}}
	known := map[string]bool{"operation:scale": true, "verb:status": true}
	for _, test := range []struct {
		name   string
		change map[string]string
		steps  map[string]Step
		want   []string
	}{
		{name: "declared step", steps: map[string]Step{"apps.Edit": binding}},
		{name: "classified verb", steps: map[string]Step{"apps.Edit": {[]string{"verb:status"}, []string{caller}}}},
		{name: "no binding", want: []string{
			"declared-steps apps/a.go:2: apps.Edit: exported capability entry point has no declaration or classified verb in Steps",
			"declared-steps cmd/tool/main.go:3: cmd/tool.run references apps.Edit: no declaration or classified verb",
		}},
		{name: "unknown verb", steps: map[string]Step{"apps.Edit": {[]string{"verb:renamed"}, []string{caller}}}, want: []string{
			"declared-steps cmd/tool/main.go:3: cmd/tool.run references apps.Edit: unknown declaration or classified verb verb:renamed",
			"declared-steps apps/a.go:2: apps.Edit: unknown declaration or classified verb verb:renamed",
		}},
		{name: "unknown declaration", steps: map[string]Step{"apps.Edit": {[]string{"operation:missing"}, []string{caller}}}, want: []string{
			"declared-steps cmd/tool/main.go:3: cmd/tool.run references apps.Edit: unknown declaration or classified verb operation:missing",
			"declared-steps apps/a.go:2: apps.Edit: unknown declaration or classified verb operation:missing",
		}},
		{name: "new exported entry point without caller", change: map[string]string{"apps/new.go": "package apps\nfunc Bypass() {}\n"}, steps: map[string]Step{"apps.Edit": binding}, want: []string{
			"declared-steps apps/new.go:2: apps.Bypass: exported capability entry point has no declaration or classified verb in Steps",
		}},
		{name: "unlisted caller in existing file", change: map[string]string{"cmd/tool/main.go": base["cmd/tool/main.go"] + "func bypass() { renamed.Edit() }\n"}, steps: map[string]Step{"apps.Edit": binding}, want: []string{
			"declared-steps cmd/tool/main.go:4: cmd/tool.bypass references apps.Edit: caller has no declared step binding",
		}},
		{name: "function value is not an escape", change: map[string]string{"cmd/tool/main.go": base["cmd/tool/main.go"] + "var bypass = renamed.Edit\n"}, steps: map[string]Step{"apps.Edit": binding}, want: []string{
			"declared-steps cmd/tool/main.go:4: cmd/tool.var(bypass) references apps.Edit: caller has no declared step binding",
		}},
		{name: "adapter caller", change: map[string]string{"adapters/example/a.go": "package example\nimport \"example.com/v2/apps\"\nfunc bypass() { apps.Edit() }\n"}, steps: map[string]Step{"apps.Edit": binding}, want: []string{
			"declared-steps adapters/example/a.go:3: adapters/example.bypass references apps.Edit: caller has no declared step binding",
		}},
		{name: "tests and capability workflows are not transport", change: map[string]string{
			"apps/inside.go":        "package apps\nfunc internal() { Edit() }\n",
			"cmd/tool/main_test.go": "package main\nimport \"example.com/v2/apps\"\nfunc test() { apps.Edit() }\n",
		}, steps: map[string]Step{"apps.Edit": binding}},
		{name: "shadowed import", change: map[string]string{"cmd/tool/main.go": base["cmd/tool/main.go"] + "func shadow(renamed struct { Edit func() }) { renamed.Edit() }\n"}, steps: map[string]Step{"apps.Edit": binding}},
		{name: "stale caller", steps: map[string]Step{"apps.Edit": {[]string{"operation:scale"}, []string{caller, "cmd/tool.deleted"}}}, want: []string{
			"declared-steps apps/a.go:2: apps.Edit: stale Steps caller cmd/tool.deleted",
		}},
		{name: "stale callee", steps: map[string]Step{"apps.Edit": binding, "apps.Deleted": {[]string{"operation:scale"}, nil}}, want: []string{
			"declared-steps archtest/steps_test.go: Steps names missing capability function apps.Deleted",
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := maps.Clone(base)
			maps.Copy(files, test.change)
			expect(t, checkDeclaredSteps(fixture(t, files), test.steps, known, nil), test.want...)
		})
	}
}

func TestStepResolutions(t *testing.T) {
	files := map[string]string{
		"cmd/swhurl-v2/api.go": `package main
var apiOperations = []apiOperation{{"status", "read", cliAndConsole}, {"restore", "cluster", cliOnly}}
`,
		"console/change.go": `package console
import (
 "example.com/v2/apps/rules"
 "example.com/v2/orchestration"
)
func Declarations() []operations.Declaration { _ = rules.UnpublishedDeclaration(); return []operations.Declaration{rules.ScaleDeclaration(), orchestration.TeamAddDeclaration()} }
type unused struct{}
func (unused) Declarations() []operations.Declaration {return []operations.Declaration{rules.UnpublishedDeclaration()}}
`,
		"apps/rules/a.go": `package rules
func ScaleDeclaration() operations.Declaration { _ = struct{ID string}{ID:"not-published"}; return operations.Declaration{ID:"scale"} }
func UnpublishedDeclaration() operations.Declaration { return operations.Declaration{ID:"not-published"} }
`,
		"orchestration/a.go": `package orchestration
func TeamAddDeclaration() operations.Declaration { return registryRequest("team-add", nil) }
func registryRequest(id string, unused any) operations.Declaration { return operations.Declaration{ID:id} }
`,
	}
	known, err := stepResolutions(fixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"verb:status", "verb:restore", "operation:scale", "operation:team-add"} {
		if !known[id] {
			t.Errorf("missing %s", id)
		}
	}
	if len(known) != 4 {
		t.Fatalf("unexpected resolutions: %v", known)
	}
	files["cmd/swhurl-v2/api.go"] = strings.ReplaceAll(files["cmd/swhurl-v2/api.go"], `"restore"`, `"recover"`)
	files["apps/rules/a.go"] = strings.ReplaceAll(files["apps/rules/a.go"], `"scale"`, `"size"`)
	changed, err := stepResolutions(fixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if changed["verb:restore"] || changed["operation:scale"] || !changed["verb:recover"] || !changed["operation:size"] {
		t.Fatalf("classification/declaration rename did not invalidate old bindings: %v", changed)
	}

	for _, body := range []string{
		`id = "renamed"; return operations.Declaration{ID:id}`,
		`if id == "team-add" { return operations.Declaration{ID:"renamed"} }; return operations.Declaration{ID:id}`,
	} {
		broken := maps.Clone(files)
		broken["orchestration/a.go"] = strings.ReplaceAll(files["orchestration/a.go"], `return operations.Declaration{ID:id}`, body)
		if _, err := stepResolutions(fixture(t, broken)); err == nil {
			t.Fatalf("unsupported declaration helper granted permission: %s", body)
		}
	}
	broken := maps.Clone(files)
	broken["apps/rules/a.go"] = strings.ReplaceAll(files["apps/rules/a.go"], `return operations.Declaration{ID:"size"}`, `if true { return operations.Declaration{ID:"other"} }; return operations.Declaration{ID:"size"}`)
	if _, err := stepResolutions(fixture(t, broken)); err == nil {
		t.Fatal("nested declaration return granted stale permission")
	}
}

func TestDeclaredStepMethods(t *testing.T) {
	const caller = "cmd/tool.run"
	files := map[string]string{
		"apps/a.go":        "package apps\ntype Worker struct{}\nfunc (Worker) Apply() {}\n",
		"cmd/tool/main.go": "package main\nimport \"example.com/v2/apps\"\nfunc run() { var worker apps.Worker; worker.Apply() }\n",
	}
	steps := map[string]Step{"apps.Worker.Apply": {[]string{"operation:scale"}, []string{caller}}}
	known := map[string]bool{"operation:scale": true}
	expect(t, checkDeclaredSteps(fixture(t, maps.Clone(files)), steps, known, nil))
	files["cmd/tool/main.go"] += "func bypass() { var w apps.Worker; w.Apply() }\n"
	expect(t, checkDeclaredSteps(fixture(t, maps.Clone(files)), steps, known, nil),
		"declared-steps cmd/tool/main.go:4: cmd/tool.bypass references apps.Worker.Apply: caller has no declared step binding")
	files["apps/a.go"] += "func (Worker) NewBypass() {}\n"
	found := lines(checkDeclaredSteps(fixture(t, maps.Clone(files)), steps, known, nil))
	if !strings.Contains(strings.Join(found, "\n"), "apps.Worker.NewBypass: exported capability entry point has no declaration") {
		t.Fatalf("new method escaped: %v", found)
	}
}

func TestDeclaredStepMethodReferences(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{"methodValue", "var worker apps.Worker; value := worker.Apply; value()"},
		{"methodExpression", "apply := apps.Worker.Apply; apply(apps.Worker{})"},
		{"fieldChain", "var o struct { worker apps.Worker }; o.worker.Apply()"},
	} {
		t.Run(test.name, func(t *testing.T) {
			caller := "cmd/tool." + test.name
			m := fixture(t, map[string]string{
				"apps/a.go":        "package apps\ntype Worker struct{}\nfunc (Worker) Apply() {}\n",
				"cmd/tool/main.go": "package main\nimport \"example.com/v2/apps\"\nfunc " + test.name + "() { " + test.body + " }\n",
			})
			known := map[string]bool{"operation:scale": true}
			steps := map[string]Step{"apps.Worker.Apply": {[]string{"operation:scale"}, []string{caller}}}
			expect(t, checkDeclaredSteps(m, steps, known, nil))
			steps["apps.Worker.Apply"] = Step{[]string{"operation:scale"}, nil}
			expect(t, checkDeclaredSteps(m, steps, known, nil),
				"declared-steps cmd/tool/main.go:3: "+caller+" references apps.Worker.Apply: caller has no declared step binding")
		})
	}
}

func TestDeclaredStepHiddenInterface(t *testing.T) {
	files := map[string]string{
		"apps/a.go":        "package apps\ntype hidden interface { Apply() }\nfunc New() hidden { return nil }\n",
		"cmd/tool/main.go": "package main\nimport \"example.com/v2/apps\"\nfunc run() { worker := apps.New(); worker.Apply() }\n",
	}
	known := map[string]bool{"operation:scale": true}
	steps := map[string]Step{
		"apps.New":          {[]string{"operation:scale"}, []string{"cmd/tool.run"}},
		"apps.hidden.Apply": {[]string{"operation:scale"}, []string{"cmd/tool.run"}},
	}
	expect(t, checkDeclaredSteps(fixture(t, files), steps, known, nil))
	delete(steps, "apps.hidden.Apply")
	expect(t, checkDeclaredSteps(fixture(t, files), steps, known, nil),
		"declared-steps apps/a.go:2: apps.hidden.Apply: exported capability entry point has no declaration or classified verb in Steps",
		"declared-steps cmd/tool/main.go:3: cmd/tool.run references apps.hidden.Apply: no declaration or classified verb")
}

func TestDeclaredStepRulesAndInitializers(t *testing.T) {
	files := map[string]string{
		"connectivity/rules/a.go": "package rules\nfunc Connect() {}\n",
		"cmd/tool/main.go":        "package main\nimport \"example.com/v2/connectivity/rules\"\nvar approved = rules.Connect\nvar bypass = rules.Connect\n",
	}
	steps := map[string]Step{"connectivity/rules.Connect": {[]string{"operation:connect"}, []string{"cmd/tool.var(approved)"}}}
	expect(t, checkDeclaredSteps(fixture(t, files), steps, map[string]bool{"operation:connect": true}, nil),
		"declared-steps cmd/tool/main.go:4: cmd/tool.var(bypass) references connectivity/rules.Connect: caller has no declared step binding")
	files["connectivity/rules/a.go"] += "func Bypass() {}\n"
	found := lines(checkDeclaredSteps(fixture(t, files), steps, map[string]bool{"operation:connect": true}, nil))
	if !strings.Contains(strings.Join(found, "\n"), "connectivity/rules.Bypass: exported capability entry point has no declaration") {
		t.Fatalf("new rules entry point escaped: %v", found)
	}
}

func TestDeclaredStepsFailClosed(t *testing.T) {
	for _, source := range []string{
		"package main\nimport \"missing.example/no-export\"\nfunc run(){ missing.Work() }\n",
		"package main\nfunc run(){ unresolved.field.Apply() }\n",
	} {
		found := lines(checkDeclaredSteps(fixture(t, map[string]string{"cmd/tool/main.go": source}), nil, nil, nil))
		if len(found) == 0 || !strings.Contains(found[0], "cmd/tool/main.go:") || !strings.Contains(found[0], "cannot resolve capability ownership") {
			t.Fatalf("unresolved receiver/import did not fail closed: %v", found)
		}
	}
}

func TestDeclaredStepsMissingExportData(t *testing.T) {
	m := fixture(t, map[string]string{
		"apps/a.go":        "package apps\ntype Worker struct{}\nfunc (Worker) Apply() {}\n",
		"cmd/tool/main.go": "package main\nimport \"example.com/v2/apps\"\nfunc run(){ var worker apps.Worker; worker.Apply() }\n",
	})
	_, found := stepTypes(m, map[string]string{})
	if len(found) == 0 || !strings.Contains(strings.Join(lines(found), "\n"), "no offline export metadata for example.com/v2/apps") {
		t.Fatalf("missing exports silently fell back to source: %v", found)
	}
}

func TestDeclaredStepGenericReceivers(t *testing.T) {
	files := map[string]string{
		"apps/a.go":        "package apps\ntype First[T any] struct{}\nfunc (First[T]) Apply() {}\ntype Second[T any] struct{}\nfunc (*Second[T]) Apply() {}\n",
		"cmd/tool/main.go": "package main\nimport \"example.com/v2/apps\"\ntype caller[T any] struct{}\nfunc (*caller[T]) run(){ var worker apps.First[int]; worker.Apply() }\n",
	}
	steps := map[string]Step{"apps.First.Apply": {[]string{"operation:scale"}, []string{"cmd/tool.caller.run"}}}
	expect(t, checkDeclaredSteps(fixture(t, files), steps, map[string]bool{"operation:scale": true}, nil),
		"declared-steps apps/a.go:5: apps.Second.Apply: exported capability entry point has no declaration or classified verb in Steps")
}
