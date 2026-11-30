package pages_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/pages"
)

// catalogue is the form's stack catalogue: two stacks, three types, one of them a worker that has no exposure.
func catalogue() pages.StackCatalogue {
	return pages.StackCatalogue{
		Stacks: []pages.StackInfo{{Name: "typescript"}, {Name: "python"}},
		Types: []pages.AppType{
			{Key: "web-app", Title: "Web app", Stacks: []string{"typescript", "python"}, Exposure: "authenticated-web",
				Kind:    "web",
				Answers: []pages.NamedValue{{Name: "kind", Value: "web"}, {Name: "frontend", Value: "vite"}}},
			{Key: "api", Title: "API", Stacks: []string{"python"}, Exposure: "private", Kind: "web",
				Answers: []pages.NamedValue{{Name: "kind", Value: "web"}, {Name: "api", Value: "openapi"}}},
			{Key: "worker", Title: "Worker", Stacks: []string{"python"}, Kind: "worker",
				Answers: []pages.NamedValue{{Name: "kind", Value: "worker"}}},
		},
	}
}

// newRecord is a record the way a job keeps it: the versioned document the New app form writes, with the fields a
// case states replacing or (a nil value) removing it.
func newRecord(values map[string]any) map[string]any {
	record := map[string]any{"kind": "new-app", "schemaVersion": 1, "name": "shop-web", "stack": "typescript",
		"description": "", "type": "web-app", "answers": map[string]any{"kind": "web", "frontend": "vite"},
		"team": "shop", "exposure": "authenticated-web"}
	for name, value := range values {
		if value == nil {
			delete(record, name)
			continue
		}
		record[name] = value
	}
	return record
}

// kept is a record as a job stores it: encoded as JSON and read back, so a test reads exactly the document a pod's
// ConfigMap holds, never the in-memory map the form built.
func kept(t *testing.T, record map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	return stored
}

// TestNewAppChoose keeps the New app form's answers as typed choices, and the sentences that refuse a choice the
// repository could not be created with: the console decides these before anything is written to GitHub.
func TestNewAppChoose(t *testing.T) {
	teams := map[string]pages.TeamInfo{"shop": {}, "ops": {}}
	callable := map[string]bool{"demo-api": true}
	offered := map[string]bool{"demo-api.order": true}
	base := map[string]string{"name": "shop-web", "type": "web-app", "stack": "typescript", "team": "shop"}
	with := func(more map[string]string) map[string][]string {
		values := map[string]string{}
		for name, value := range base {
			values[name] = value
		}
		for name, value := range more {
			values[name] = value
		}
		return form(values)
	}
	type want struct {
		team, exposure string
		calls, subs    []string
		description    string
	}
	cases := []struct {
		name    string
		fields  map[string][]string
		want    want
		problem string
	}{
		{name: "a web app", fields: with(nil),
			want: want{team: "shop", exposure: "authenticated-web"}},
		{name: "a chosen exposure", fields: with(map[string]string{"exposure": "private"}),
			want: want{team: "shop", exposure: "private"}},
		{name: "a worker has none", fields: form(map[string]string{"name": "shop-job", "type": "worker",
			"stack": "python", "team": "shop", "exposure": "private"}), want: want{team: "shop"}},
		{name: "connections", fields: with(map[string]string{"calls": "demo-api", "subscribe": "demo-api.order"}),
			want: want{team: "shop", exposure: "authenticated-web", calls: []string{"demo-api"},
				subs: []string{"demo-api.order"}}},
		{name: "a cleaned description", fields: with(map[string]string{"description": "  A   shop "}),
			want: want{team: "shop", exposure: "authenticated-web", description: "A shop"}},
		{name: "no name", fields: with(map[string]string{"name": ""}),
			problem: "name must be a DNS label: lowercase letters, digits and hyphens, at most 40 characters"},
		{name: "the reserved name", fields: with(map[string]string{"name": "notify"}),
			problem: "notify is reserved for the platform notification service"},
		{name: "no such type", fields: with(map[string]string{"type": "ansible"}),
			problem: "type must be one of web-app, api, worker"},
		{name: "a stack the type is not built with", fields: with(map[string]string{"type": "api"}),
			problem: "a API is built with python, not typescript"},
		{name: "no team", fields: form(map[string]string{"name": "shop-web", "type": "web-app", "stack": "typescript"}),
			problem: "choose the team that owns the app: one of ops, shop (v2-records/teams.json)"},
		{name: "a host", fields: with(map[string]string{"host": "x.example.com"}),
			problem: "v2 derives the address from the app name and the exposure: it does not model a host"},
		{name: "public", fields: with(map[string]string{"exposure": "public"}),
			problem: "v2 does not model public exposure yet: choose signed-in, or private for an API, worker or job"},
		{name: "a call nothing offers", fields: with(map[string]string{"calls": "other"}),
			problem: "other: not a web app, or an event, that staging has now; reload the form"},
	}
	for _, one := range cases {
		t.Run(one.name, func(t *testing.T) {
			found, err := pages.NewAppChoose(one.fields, catalogue(), teams, callable, offered)
			if one.problem != "" {
				if err == nil || err.Error() != one.problem {
					t.Fatalf("refusal = %v, want %q", err, one.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if found.Team != one.want.team || found.Exposure != one.want.exposure ||
				!reflect.DeepEqual(found.Calls, one.want.calls) ||
				!reflect.DeepEqual(found.Subscriptions, one.want.subs) || found.Description != one.want.description {
				t.Fatalf("choices = %+v, want %+v", found, one.want)
			}
			kept, err := pages.NewAppFromRecord(kept(t, found.Record), catalogue())
			if err != nil {
				t.Fatalf("the record the form kept cannot be read back: %v", err)
			}
			if kept.Name != found.Name || kept.Type != found.Type || kept.Stack != found.Stack ||
				kept.Description != found.Description || kept.Team != found.Team || kept.Exposure != found.Exposure ||
				!reflect.DeepEqual(kept.Answers, found.Answers) || !reflect.DeepEqual(kept.Calls, found.Calls) ||
				!reflect.DeepEqual(kept.Subscriptions, found.Subscriptions) {
				t.Fatalf("record = %+v, want %+v", kept, found)
			}
		})
	}
}

// TestNewAppRecordIsVersionedAndTyped pins the document a job keeps: an explicit version and one typed field per
// choice, with no settings text and no extra list.
func TestNewAppRecordIsVersionedAndTyped(t *testing.T) {
	chosen, err := pages.NewAppChoose(form(map[string]string{"name": "shop-web", "type": "web-app",
		"stack": "typescript", "team": "shop", "calls": "demo-api", "subscribe": "demo-api.order"}),
		catalogue(), map[string]pages.TeamInfo{"shop": {}}, map[string]bool{"demo-api": true},
		map[string]bool{"demo-api.order": true})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(chosen.Record)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range document {
		names = append(names, name)
	}
	want := []string{"answers", "calls", "description", "exposure", "kind", "name", "schemaVersion", "stack",
		"subscriptions", "team", "type"}
	if len(names) != len(want) {
		t.Fatalf("record fields = %v, want %v", names, want)
	}
	for _, name := range want {
		if _, found := document[name]; !found {
			t.Fatalf("record has no %q: %v", name, document)
		}
	}
	if document["schemaVersion"] != float64(pages.NewAppRecordVersion) {
		t.Fatalf("schemaVersion = %v", document["schemaVersion"])
	}
}

// TestNewAppFromRecord keeps a kept record usable only while it is the versioned document v2 wrote, and clear about
// why one that is not cannot be finished.
func TestNewAppFromRecord(t *testing.T) {
	cases := []struct {
		name        string
		record      map[string]any
		want        *pages.NewAppChoices
		wantProblem string
	}{
		{name: "as kept", record: newRecord(nil),
			want: &pages.NewAppChoices{Name: "shop-web", Stack: "typescript", Type: "web-app", Team: "shop",
				Exposure: "authenticated-web",
				Answers:  []pages.NamedValue{{Name: "kind", Value: "web"}, {Name: "frontend", Value: "vite"}}}},
		{name: "a worker with no exposure", record: newRecord(map[string]any{"type": "worker", "stack": "python",
			"exposure": nil, "answers": map[string]any{"kind": "worker"}}),
			want: &pages.NewAppChoices{Name: "shop-web", Stack: "python", Type: "worker", Team: "shop",
				Answers: []pages.NamedValue{{Name: "kind", Value: "worker"}}}},
		{name: "connections", record: newRecord(map[string]any{"calls": []any{"demo-api"},
			"subscriptions": []any{"demo-api.order"}}),
			want: &pages.NewAppChoices{Name: "shop-web", Stack: "typescript", Type: "web-app", Team: "shop",
				Exposure: "authenticated-web", Calls: []string{"demo-api"}, Subscriptions: []string{"demo-api.order"},
				Answers: []pages.NamedValue{{Name: "kind", Value: "web"}, {Name: "frontend", Value: "vite"}}}},
		{name: "no record at all", record: nil,
			wantProblem: "the record of that job states no version, and only version 1 can be finished; create the " +
				"app again from New app"},
		{name: "a legacy record", record: newRecord(map[string]any{"schemaVersion": nil, "extra": []any{"team=shop"}}),
			wantProblem: "the record of that job states no version, and only version 1 can be finished; create the " +
				"app again from New app"},
		{name: "another version", record: newRecord(map[string]any{"schemaVersion": 2}),
			wantProblem: "the record of that job states version 2, and only version 1 can be finished; create the " +
				"app again from New app"},
		{name: "a field the version does not state", record: newRecord(map[string]any{"extra": []any{"team=shop"}}),
			wantProblem: `the record of that job states the field "extra", which version 1 does not; create the app ` +
				"again from New app"},
		{name: "a malformed value", record: newRecord(map[string]any{"answers": "kind=web"}),
			wantProblem: "the record of that job holds a value v2 cannot read; create the app again from New app"},
		{name: "answers that are not an object", record: newRecord(map[string]any{"answers": []any{"kind"}}),
			wantProblem: "the record of that job holds a value v2 cannot read; create the app again from New app"},
		{name: "a list that is a string", record: newRecord(map[string]any{"calls": "demo-api"}),
			wantProblem: "the record of that job holds a value v2 cannot read; create the app again from New app"},
		{name: "a version that is not a number", record: newRecord(map[string]any{"schemaVersion": "1"}),
			wantProblem: "the record of that job cannot be used to finish it; create the app again from New app"},
		{name: "no kind", record: newRecord(map[string]any{"kind": "other"}),
			wantProblem: "the record of that job cannot be used to finish it; create the app again from New app"},
		{name: "no name", record: newRecord(map[string]any{"name": "Shop Web"}),
			wantProblem: "the record of that job cannot be used to finish it; create the app again from New app"},
		{name: "no such stack", record: newRecord(map[string]any{"stack": "java"}),
			wantProblem: "the record of that job cannot be used to finish it; create the app again from New app"},
		{name: "a stack the type is not built with", record: newRecord(map[string]any{"type": "api"}),
			wantProblem: "the record of that job cannot be used to finish it; create the app again from New app"},
		{name: "answers that are not the type's", record: newRecord(map[string]any{"answers": map[string]any{"kind": "web"}}),
			wantProblem: "the record of that job's answers are not its type's; create the app again from New app"},
		{name: "no team", record: newRecord(map[string]any{"team": nil}),
			wantProblem: "the record of that job states no team, and every app belongs to one; create the app " +
				"again from New app"},
		{name: "public exposure", record: newRecord(map[string]any{"exposure": "public"}),
			wantProblem: `the record of that job states the exposure "public", which v2 does not model for a Web ` +
				"app; create the app again from New app"},
		{name: "a worker with an exposure", record: newRecord(map[string]any{"type": "worker", "stack": "python",
			"answers": map[string]any{"kind": "worker"}}),
			wantProblem: `the record of that job states the exposure "authenticated-web", which v2 does not model ` +
				"for a Worker; create the app again from New app"},
	}
	for _, one := range cases {
		t.Run(one.name, func(t *testing.T) {
			found, err := pages.NewAppFromRecord(kept(t, one.record), catalogue())
			if one.wantProblem != "" {
				if err == nil || err.Error() != one.wantProblem {
					t.Fatalf("refusal = %v, want %q", err, one.wantProblem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(found.Answers, one.want.Answers) || found.Name != one.want.Name ||
				found.Stack != one.want.Stack || found.Type != one.want.Type || found.Team != one.want.Team ||
				found.Exposure != one.want.Exposure || !reflect.DeepEqual(found.Calls, one.want.Calls) ||
				!reflect.DeepEqual(found.Subscriptions, one.want.Subscriptions) {
				t.Fatalf("choices = %+v, want %+v", found, one.want)
			}
			if strings.TrimSpace(found.Name) == "" {
				t.Fatalf("name = %q", found.Name)
			}
		})
	}
}
