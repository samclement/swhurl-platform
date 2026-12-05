package console

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// Each typed step runs its own operation and quotes the line a checkout runs it with.
func TestStepsQuoteTheirLines(t *testing.T) {
	for _, test := range []struct {
		step      Step
		operation Operation
		line      string
	}{
		{CreateStep{App: "web", Team: "demo", Image: "ghcr.io/o/web:1-abc"}, Create,
			"swhurl-v2 create --records v2-records --app web --team demo --image ghcr.io/o/web:1-abc" +
				" --profile v2/testdata/profile.json --out ."},
		{CreateStep{App: "web", Team: "demo", Image: "ghcr.io/o/web:1-abc", Exposure: "public-web"}, Create,
			"swhurl-v2 create --records v2-records --app web --team demo --image ghcr.io/o/web:1-abc" +
				" --profile v2/testdata/profile.json --out . --exposure public-web"},
		{TeamStep{kernel.TeamChange{Action: kernel.AddTeam, Team: "payments", Description: "Orders"}}, Team,
			"swhurl-v2 team --records v2-records --team payments --action add --description=Orders" +
				" --profile v2/testdata/profile.json --out ."},
		{TeamStep{kernel.TeamChange{Action: kernel.RenameTeam, Team: "payments", Rename: "billing"}}, Team,
			"swhurl-v2 team --records v2-records --team payments --action rename --rename=billing" +
				" --profile v2/testdata/profile.json --out ."},
		{TeamStep{kernel.TeamChange{Action: kernel.GiveChannel, Team: "payments", Transport: "ntfy"}}, Team,
			"swhurl-v2 team --records v2-records --team payments --action channel --transport=ntfy" +
				" --profile v2/testdata/profile.json --out ."},
		{TeamStep{kernel.TeamChange{Action: kernel.RemoveTeam, Team: "payments"}}, Team,
			"swhurl-v2 team --records v2-records --team payments --action remove --profile v2/testdata/profile.json" +
				" --out ."},
		{SettingStep{App: "web", Env: "staging", Setting: apps.Replicas(3), Value: "3"}, Configure,
			"swhurl-v2 app scale --records v2-records --app web --env=staging --replicas 3" +
				" --profile v2/testdata/profile.json --out . --calls v2-records/calls.json" +
				" --egress platform/egress/allocation.json"},
		{SettingStep{App: "web", Env: "staging", Setting: apps.Memory(256), Value: "256"}, Configure,
			"swhurl-v2 app memory --records v2-records --app web --env=staging --limit 256" +
				" --profile v2/testdata/profile.json --out . --calls v2-records/calls.json" +
				" --egress platform/egress/allocation.json"},
		{SettingStep{App: "web", Env: "prod", Setting: apps.Exposure("authenticated-web"), Value: "authenticated-web"},
			Configure, "swhurl-v2 app expose --records v2-records --app web --env=prod --exposure authenticated-web" +
				" --profile v2/testdata/profile.json --out . --calls v2-records/calls.json" +
				" --egress platform/egress/allocation.json"},
		{SettingStep{App: "web", Setting: apps.Setting{Name: "team", Team: "payments"}, Value: "payments"}, Configure,
			"swhurl-v2 app move --records v2-records --app web --team payments --profile v2/testdata/profile.json" +
				" --out . --calls v2-records/calls.json --egress platform/egress/allocation.json"},
		{CallsStep{App: "web", Env: "staging", Add: []string{"orders"}, Drop: []string{"billing"}}, Connect,
			"swhurl-v2 app disconnect --records v2-records --app web --env=staging --call billing --profile " +
				"v2/testdata/profile.json --out . --calls v2-records/calls.json --egress platform/egress/allocation.json" +
				" && swhurl-v2 app connect --records v2-records --app web --env=staging --call orders --profile " +
				"v2/testdata/profile.json --out . --calls v2-records/calls.json --egress platform/egress/allocation.json"},
		{SubscriptionsStep{App: "web", Env: "staging", Add: []string{"orders.shipped"}}, Subscribe,
			"swhurl-v2 app subscribe --records v2-records --app web --env=staging --event orders.shipped --profile " +
				"v2/testdata/profile.json --out . --calls v2-records/calls.json --egress platform/egress/allocation.json"},
		{AllowsStep{App: "web", Env: "staging", Drop: []string{"team:ops"}}, Allow,
			"swhurl-v2 app disallow --records v2-records --app web --env=staging --name team:ops --profile " +
				"v2/testdata/profile.json --out . --calls v2-records/calls.json --egress platform/egress/allocation.json"},
		{RemoveStep{App: "web", Env: "staging"}, Remove,
			"swhurl-v2 remove --records v2-records --app web --env=staging --profile v2/testdata/profile.json" +
				" --calls v2-records/calls.json --out ."},
		{PromoteStep{App: "web", Env: "prod", Expected: "abc"}, Promote,
			"swhurl-v2 promote --records v2-records --app web --env=prod --profile v2/testdata/profile.json" +
				" --expect=abc --out . --calls v2-records/calls.json --egress platform/egress/allocation.json"},
		{RenderStep{}, Render,
			"swhurl-v2 records render --records v2-records --profile v2/testdata/profile.json --out . --revision @base"},
	} {
		if got := test.step.Operation(); got != test.operation {
			t.Errorf("%+v runs %s, want %s", test.step, got, test.operation)
		}
		if got := test.step.Quote(); got != test.line {
			t.Errorf("%+v quotes\n %s\nwant\n %s", test.step, got, test.line)
		}
	}
}

// A working copy keeps its records and documents where the quoted lines name them.
func TestWorkingCopy(t *testing.T) {
	want := files.Checkout{Root: "/w", Records: filepath.FromSlash("/w/v2-records"),
		Profile: filepath.FromSlash("/w/v2/testdata/profile.json"), Calls: filepath.FromSlash("/w/v2-records/calls.json"),
		Egress: filepath.FromSlash("/w/platform/egress/allocation.json")}
	if got := WorkingCopy("/w"); got != want {
		t.Errorf("the working copy is %+v", got)
	}
}

// Each kind's request becomes typed steps: a new app's team and exposure belong to CreateStep and its other settings
// to SettingStep; a team's rename runs only for another name, and a channel states its transport but never an address.
func TestStepsOfARequest(t *testing.T) {
	for _, test := range []struct {
		kind    string
		request Request
		want    []Step
	}{
		{"new", Request{App: "web", Env: "staging", Image: "i:1", Settings: []SettingChange{
			{Setting: apps.Replicas(2), Value: "2"}, {Setting: apps.Setting{Name: "team", Team: "demo"}, Value: "demo"},
			{Setting: apps.Exposure("public-web"), Value: "public-web"}}},
			[]Step{CreateStep{App: "web", Team: "demo", Image: "i:1", Exposure: "public-web"},
				SettingStep{App: "web", Env: "staging", Setting: apps.Replicas(2), Value: "2"}, RenderStep{}}},
		{"team", Request{App: "web", Env: "prod", Settings: []SettingChange{
			{Setting: apps.Setting{Name: "team", Team: "payments"}, Value: "payments"}}},
			[]Step{SettingStep{App: "web", Setting: apps.Setting{Name: "team", Team: "payments"}, Value: "payments"},
				RenderStep{}}},
		{"scale", Request{App: "web", Env: "prod", Settings: []SettingChange{
			{Setting: apps.Replicas(0), Value: "0"}}},
			[]Step{SettingStep{App: "web", Env: "prod", Setting: apps.Replicas(0), Value: "0"}, RenderStep{}}},
		{"remove", Request{App: "web", Env: "prod"}, []Step{RemoveStep{App: "web", Env: "prod"}, RenderStep{}}},
		{"team-add", Request{Team: "payments", Description: "Orders"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.AddTeam, Team: "payments", Description: "Orders"}}}},
		{"team-edit", Request{Team: "payments", Description: "Orders", Rename: "payments"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.DescribeTeam, Team: "payments", Description: "Orders"}}}},
		{"team-edit", Request{Team: "payments", Description: "Orders", Rename: "billing"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.DescribeTeam, Team: "payments", Description: "Orders"}},
				TeamStep{kernel.TeamChange{Action: kernel.RenameTeam, Team: "payments", Rename: "billing"}}}},
		{"team-edit", Request{Team: "payments", Rename: "billing", RegistryAction: kernel.RenameTeam},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.RenameTeam, Team: "payments", Rename: "billing"}}}},
		{"team-remove", Request{Team: "payments", Description: "ignored"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.RemoveTeam, Team: "payments"}}}},
		{"team-channel-set", Request{Team: "payments"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.GiveChannel, Team: "payments", Transport: "ntfy"}}}},
		{"team-channel-remove", Request{Team: "payments", Transport: "ntfy"},
			[]Step{TeamStep{kernel.TeamChange{Action: kernel.DropChannel, Team: "payments"}}}},
	} {
		change, _ := ChangeNamed(test.kind)
		steps, err := change.Steps(test.request, WorkingCopy(t.TempDir()))
		if err != nil || len(steps) != len(test.want) {
			t.Errorf("%s %+v runs %+v, %v; want %+v", test.kind, test.request, steps, err, test.want)
			continue
		}
		for index := range steps {
			if !sameStep(steps[index], test.want[index]) {
				t.Errorf("%s %+v step %d is %+v, want %+v", test.kind, test.request, index, steps[index], test.want[index])
			}
		}
		for _, step := range steps {
			if strings.Contains(step.Quote(), "address") {
				t.Errorf("%s quotes %q", test.kind, step.Quote())
			}
		}
	}
}

// A change with nothing its kind can run is refused before a file is written, and a change to an instance the
// working copy does not hold names the instance.
func TestStepsRefuse(t *testing.T) {
	tree := WorkingCopy(t.TempDir())
	for _, test := range []struct {
		kind    string
		request Request
		want    string
	}{
		{"new", Request{App: "web", Env: "staging", Image: "i:1", Settings: []SettingChange{
			{Setting: apps.Replicas(2), Value: "2"}}},
			"refused: change: nothing_requested: a new app needs a team"},
		{"scale", Request{App: "web", Env: "staging"}, "refused: change: nothing_requested: give at least one setting"},
		{"connect", Request{App: "web", Env: "staging", Calls: []string{"orders"}},
			"io: instance: cannot read the record of web/staging"},
		{"allow", Request{App: "web", Env: "prod", Allows: []string{"orders"}},
			"io: instance: cannot read the record of web/prod"},
	} {
		change, _ := ChangeNamed(test.kind)
		if _, err := change.Steps(test.request, tree); err == nil || err.Error() != test.want {
			t.Errorf("%s gave %v, want %s", test.kind, err, test.want)
		}
	}
}

// A promotion that names the image it was reviewed at runs only while the working copy's staging still selects that
// image: staging moving between the review and the job refuses before a file is written, and a promotion that names
// no image promotes what staging selects, as the command's own use always has.
func TestPromoteStepsRefuseAStagingThatMoved(t *testing.T) {
	dir := t.TempDir()
	place := func(record, fixture string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "testdata", fixture))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "v2-records", "demo-orders", record)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	place("prod/instance.json", "prod.json")
	place("staging/release.json", "r41.json")
	tree := WorkingCopy(dir)
	current, err := instanceRecord(tree, "demo-orders", "prod")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := current.Revision()
	if err != nil {
		t.Fatal(err)
	}
	change, _ := ChangeNamed("promote")
	reviewed := "ghcr.io/samclement/demo-orders@sha256:" + strings.Repeat("a", 64)
	for _, request := range []Request{{App: "demo-orders", Env: "staging", Image: reviewed},
		{App: "demo-orders", Env: "staging"}} {
		want := []Step{PromoteStep{App: "demo-orders", Env: "prod", Expected: string(expected)}, RenderStep{}}
		if steps, err := change.Steps(request, tree); err != nil || !reflect.DeepEqual(steps, want) {
			t.Fatalf("%+v runs %v, %v", request, steps, err)
		}
	}
	place("staging/release.json", "r42.json")
	_, err = change.Steps(Request{App: "demo-orders", Env: "staging", Image: reviewed}, tree)
	want := "refused: image: stale_review: staging selects ghcr.io/samclement/demo-orders@sha256:" +
		strings.Repeat("b", 64) + ", not the reviewed " + reviewed +
		": refresh the staging app page and review the image before promotion"
	if err == nil || err.Error() != want {
		t.Fatalf("a staging that moved gave %v", err)
	}
	if _, err := change.Steps(Request{App: "demo-orders", Env: "staging"}, tree); err != nil {
		t.Fatalf("a promotion without a reviewed image gave %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "v2-records", "demo-orders", "staging", "release.json")); err != nil {
		t.Fatal(err)
	}
	if _, err = change.Steps(Request{App: "demo-orders", Env: "staging", Image: reviewed}, tree); err == nil {
		t.Fatal("a reviewed promotion without staging's release was not refused")
	}
}

// A connect, a disconnect or an allow is planned from the working copy's record as CallsStep, SubscriptionsStep or
// AllowsStep: one step per changed list, calls before subscriptions, then RenderStep. An unchanged list is omitted,
// a net no-op refuses whole before any step runs, and planning never rewrites the record it read.
func TestDeclarationStepsAreTheRecordsDelta(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "v2-records", "demo-orders", "staging", "instance.json")
	record, err := os.ReadFile(filepath.Join("..", "testdata", "staging.json"))
	if err != nil {
		t.Fatal(err)
	}
	record = []byte(strings.Replace(string(record), `"events": {}`, `"calls": ["demo-shop"], "allows": ["web"],
  "events": {"key": "UA7ZLBBXHVDXOTNNDGOPVWCXCH4OBVFBR7TQFRDUKWJ3NAZVV64DXEV4", "subscriptions": ["demo-shop.order"]}`, 1))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, record, 0o644); err != nil {
		t.Fatal(err)
	}
	tree := WorkingCopy(dir)
	if _, err := instanceRecord(tree, "demo-orders", "staging"); err != nil {
		t.Fatalf("the fixture record does not decode: %v", err)
	}
	calls := func(add []string, drop ...string) Step {
		return CallsStep{App: "demo-orders", Env: "staging", Add: add, Drop: drop}
	}
	subscriptions := func(add []string, drop ...string) Step {
		return SubscriptionsStep{App: "demo-orders", Env: "staging", Add: add, Drop: drop}
	}
	allows := func(add []string, drop ...string) Step {
		return AllowsStep{App: "demo-orders", Env: "staging", Add: add, Drop: drop}
	}
	for _, test := range []struct {
		kind    string
		request Request
		want    []Step
		refused string
	}{
		{kind: "connect", request: Request{Calls: []string{"billing"}, Subscriptions: []string{"billing.charged"}},
			want: []Step{calls([]string{"billing"}), subscriptions([]string{"billing.charged"}), RenderStep{}}},
		{kind: "connect", request: Request{Subscriptions: []string{"billing.charged"}},
			want: []Step{subscriptions([]string{"billing.charged"}), RenderStep{}}},
		{kind: "connect", request: Request{Calls: []string{"billing"}, Subscriptions: []string{"demo-shop.order"}},
			want: []Step{calls([]string{"billing"}), RenderStep{}}},
		{kind: "disconnect", request: Request{DropCalls: []string{"demo-shop"}, DropSubscriptions: []string{"demo-shop.order"}},
			want: []Step{calls(nil, "demo-shop"), subscriptions(nil, "demo-shop.order"), RenderStep{}}},
		{kind: "disconnect", request: Request{DropCalls: []string{"absent"}},
			refused: "refused: change: nothing_changed: calls already states exactly that"},
		{kind: "allow", request: Request{Allows: []string{"billing"}, Disallows: []string{"web"}},
			want: []Step{allows([]string{"billing"}, "web"), RenderStep{}}},
		{kind: "allow", request: Request{Allows: []string{"billing"}, Disallows: []string{"absent"}},
			want: []Step{allows([]string{"billing"}), RenderStep{}}},
		{kind: "allow", request: Request{Allows: []string{"web"}},
			refused: "refused: change: nothing_changed: allows already states exactly that"},
	} {
		test.request.App, test.request.Env = "demo-orders", "staging"
		change, _ := ChangeNamed(test.kind)
		steps, err := change.Steps(test.request, tree)
		if test.refused != "" {
			if err == nil || err.Error() != test.refused || steps != nil {
				t.Errorf("%s %+v runs %+v, %v; want %s", test.kind, test.request, steps, err, test.refused)
			}
		} else if err != nil || len(steps) != len(test.want) {
			t.Errorf("%s %+v runs %+v, %v; want %+v", test.kind, test.request, steps, err, test.want)
		} else {
			for index, step := range steps {
				if !sameStep(step, test.want[index]) {
					t.Errorf("%s %+v step %d is %+v, want %+v", test.kind, test.request, index, step, test.want[index])
				}
			}
		}
		if now, err := os.ReadFile(path); err != nil || string(now) != string(record) {
			t.Fatalf("planning %s rewrote the record: %v", test.kind, err)
		}
	}
}

// sameStep compares a typed step's facts and its line, since a typed setting's function is not comparable.
func sameStep(got, want Step) bool {
	if got.Operation() != want.Operation() || got.Quote() != want.Quote() {
		return false
	}
	declared, wantsSetting := want.(SettingStep)
	if !wantsSetting {
		return reflect.DeepEqual(got, want)
	}
	actual, isSetting := got.(SettingStep)
	return isSetting && actual.App == declared.App && actual.Env == declared.Env &&
		actual.Setting.Name == declared.Setting.Name && actual.Value == declared.Value
}

func TestPromoteStepsFirstProduction(t *testing.T) {
	dir := t.TempDir()
	tree := WorkingCopy(dir)
	change, _ := ChangeNamed("promote")
	release := filepath.Join(tree.Records, "demo-orders/staging/release.json")
	data, err := os.ReadFile("../testdata/r41.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(release), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(release, data, 0o644); err != nil {
		t.Fatal(err)
	}
	request := Request{App: "demo-orders", Env: "staging", Image: "ghcr.io/samclement/demo-orders@sha256:" + strings.Repeat("a", 64)}
	steps, err := change.Steps(request, tree)
	want := []Step{PromoteStep{App: "demo-orders", Env: "prod"}, RenderStep{}}
	if err != nil || !reflect.DeepEqual(steps, want) {
		t.Fatalf("first promotion: %v, %v", steps, err)
	}
	if strings.Contains(steps[0].Quote(), "--expect") {
		t.Fatalf("first promotion quotes an expectation: %s", steps[0].Quote())
	}
	request.Image = strings.ReplaceAll(request.Image, "aaaa", "bbbb")
	if _, err := change.Steps(request, tree); err == nil || !strings.Contains(err.Error(), "stale_review") {
		t.Fatalf("stale first promotion: %v", err)
	}
	request.Image = ""
	prod := filepath.Join(tree.Records, "demo-orders/prod/instance.json")
	if err := os.MkdirAll(filepath.Dir(prod), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, malformed := range []string{"", "not json"} {
		if err := os.WriteFile(prod, []byte(malformed), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := change.Steps(request, tree); err == nil {
			t.Fatal("malformed production became a creation")
		}
	}
	if err := os.Remove(prod); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(prod, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := change.Steps(request, tree); err == nil {
		t.Fatal("unreadable production became a creation")
	}
}

// A reviewed absence, revision or later disappearance is checked against the planning checkout, not just the POST.
func TestPromoteStepsKeepReviewedProduction(t *testing.T) {
	dir := t.TempDir()
	tree := WorkingCopy(dir)
	path := filepath.Join(tree.Records, "demo-orders/prod/instance.json")
	body, err := os.ReadFile("../testdata/prod.json")
	if err != nil {
		t.Fatal(err)
	}
	current, err := productionRevision(body)
	if err != nil {
		t.Fatal(err)
	}
	other := "another-revision"
	absent := ""
	for _, test := range []struct {
		name     string
		present  bool
		reviewed *string
		refused  bool
	}{
		{"still absent", false, &absent, false},
		{"created since review", true, &absent, true},
		{"unchanged", true, &current, false},
		{"changed", true, &other, true},
		{"removed since review", false, &current, true},
		{"CLI has no target review", true, nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if test.present {
				if err := os.WriteFile(path, body, 0o644); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			steps, err := promoteSteps(Request{App: "demo-orders", TargetRevision: test.reviewed, VolumeSize: "2048"}, tree)
			if test.refused {
				if err == nil || !strings.Contains(err.Error(), "stale_review") || len(steps) != 0 {
					t.Fatalf("steps=%v err=%v", steps, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			step := steps[0].(PromoteStep)
			if step.VolumeSize != "2048" || !strings.Contains(step.Quote(), "--volume-size=2048") {
				t.Fatalf("size lost: %+v", step)
			}
			if test.present && step.Expected != current {
				t.Fatalf("target lost: %+v", step)
			}
		})
	}
}

// Console job planning checks the same source pins as submission, including same-image metadata and byte-only changes.
func TestPromoteStepsKeepReviewedReleaseAndOffers(t *testing.T) {
	for _, move := range []string{"unchanged", "API path", "description", "staging changed", "staging whitespace", "staging added", "staging removed", "staging renamed", "prod changed", "prod added", "prod removed", "missing release", "invalid release", "offers folder", "missing release pin", "missing offers pin"} {
		t.Run(move, func(t *testing.T) {
			dir := t.TempDir()
			tree := WorkingCopy(dir)
			write := func(path string, body []byte) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, body, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			body, err := os.ReadFile("../testdata/r41.json")
			if err != nil {
				t.Fatal(err)
			}
			release, err := kernel.DecodeRelease(body)
			if err != nil {
				t.Fatal(err)
			}
			id, err := release.ID()
			if err != nil {
				t.Fatal(err)
			}
			releasePath := kernel.ReleaseRecordPath(tree.Records, "demo-orders", "staging")
			write(releasePath, body)
			offer := []byte(`{"title":"API"}`)
			staging := []kernel.File{{Path: "openapi.json", Document: offer}}
			production := []kernel.File{{Path: "openapi.json", Document: offer}}
			for _, env := range []string{"staging", "prod"} {
				write(filepath.Join(tree.Records, "demo-orders", env, "offers", "openapi.json"), offer)
			}
			request := Request{App: "demo-orders", StagingRelease: string(id), OffersRevision: promotionOffersRevision(staging, production)}
			switch move {
			case "API path", "description":
				if move == "API path" {
					release.APIPath = "/api/spec.json"
					release.Documents = []string{"api"}
				} else {
					release.Description = "different release, same image"
				}
				release.ReleaseID = ""
				body, err = kernel.EncodeRelease(release)
				if err != nil {
					t.Fatal(err)
				}
				write(releasePath, body)
			case "missing release":
				if err := os.Remove(releasePath); err != nil {
					t.Fatal(err)
				}
			case "invalid release":
				write(releasePath, []byte(`{}`))
			case "missing release pin":
				request.StagingRelease = ""
			case "missing offers pin":
				request.OffersRevision = ""
			case "unchanged":
			default:
				env, action, _ := strings.Cut(move, " ")
				folder := filepath.Join(tree.Records, "demo-orders", env, "offers")
				path := filepath.Join(folder, "openapi.json")
				switch action {
				case "changed":
					write(path, []byte(`{"title":"changed"}`))
				case "whitespace":
					write(path, append(offer, '\n'))
				case "added":
					write(filepath.Join(folder, "flags.json"), []byte(`{}`))
				case "removed":
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				case "renamed":
					if err := os.Rename(path, filepath.Join(folder, "renamed.json")); err != nil {
						t.Fatal(err)
					}
				case "folder":
					if err := os.MkdirAll(filepath.Join(tree.Records, "demo-orders", "staging", "offers", "nested"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
			}
			steps, err := promoteSteps(request, tree)
			if move == "unchanged" {
				if err != nil || len(steps) != 2 {
					t.Fatalf("steps=%v error=%v", steps, err)
				}
			} else if err == nil || len(steps) != 0 {
				t.Fatalf("stale or unreadable review planned steps: %v, %v", steps, err)
			} else if !strings.Contains(move, "release") && move != "offers folder" && !strings.Contains(err.Error(), "stale_review") {
				t.Fatalf("expected stale_review, got %v", err)
			}
		})
	}
}
