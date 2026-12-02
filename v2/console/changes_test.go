package console

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/samclement/swhurl-platform/v2/apps"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/pages"
)

func helmRelease(digest string) []byte {
	return []byte(`{"spec":{"values":{"controllers":{"main":{"containers":{"main":{"image":{"digest":"` + digest + `"}}}}}}}}`)
}

// A tree's renders are its records and committed HelmReleases: an instance without a HelmRelease, or with one for
// another image, is pending; an app without records is absent.
func TestConsoleRenders(t *testing.T) {
	tree := map[string][]byte{
		"v2-records/web/app.json":                      []byte(`{"kind":"app"}`),
		"v2-records/web/prod/instance.json":            []byte(`{"replicas":1,"release":"r"}`),
		"v2-records/web/prod/release.json":             []byte(`{"artifact":{"digest":"sha256:a"}}`),
		"v2-apps/instances/web/prod/helmrelease.json":  helmRelease("sha256:a"),
		"v2-records/web/staging/instance.json":         []byte(`{"replicas":2}`),
		"v2-records/web/staging/release.json":          []byte(`{"artifact":{"digest":"sha256:b"}}`),
		"v2-apps/instances/gone/prod/helmrelease.json": helmRelease("sha256:c"),
		"v2-records/web/staging/offers/openapi.json":   []byte(`{}`),
		"v2-records/orphan/prod/instance.json":         []byte(`{}`),
	}
	renders, err := ConsoleRenders(tree)
	if err != nil {
		t.Fatal(err)
	}
	if len(renders) != 2 {
		t.Fatalf("renders = %v", renders)
	}
	if prod := renders["web/prod"]; prod.Pending() || prod.Digest != "sha256:a" || !prod.Release {
		t.Fatalf("prod = %+v", prod)
	}
	if staging := renders["web/staging"]; !staging.Pending() || staging.Release {
		t.Fatalf("staging without a HelmRelease is pending: %+v", staging)
	}
	if renders["web/prod"].Settings == renders["web/staging"].Settings {
		t.Fatal("different instance records are different settings")
	}
	rescaled := map[string][]byte{}
	for path, body := range tree {
		rescaled[path] = body
	}
	rescaled["v2-records/web/prod/instance.json"] = []byte(`{"replicas":1,"release":"s"}`)
	again, _ := ConsoleRenders(rescaled)
	if again["web/prod"].Settings != renders["web/prod"].Settings || again["web/prod"].Records == renders["web/prod"].Records {
		t.Fatal("a new release is new records with the same settings")
	}
	tree["v2-records/web/prod/release.json"] = []byte(`not json`)
	if _, err := ConsoleRenders(tree); err == nil || !strings.Contains(err.Error(), "web/prod") {
		t.Fatalf("a malformed record is an error naming it: %v", err)
	}
}

var changesNow = time.Date(2026, 11, 9, 9, 43, 0, 0, time.UTC)

func mergedJob() pages.Job {
	finished := changesNow
	return pages.Job{ID: 7, Action: "promote", Unit: "web/prod", Started: changesNow, Finished: &finished, State: "succeeded", Outcomes: true,
		Link: "https://github.com/o/r/pull/41"}
}

// Without a token the open pull requests are not listed, nothing is read by number, and a merged change's progress
// is unknown rather than assumed.
func TestConsoleChangesWithoutAToken(t *testing.T) {
	reads := ChangeReads{OpenPulls: func(context.Context) ([]pages.OpenPull, string) {
		return nil, "No GitHub token is configured, so open pull requests are not listed."
	}, Now: changesNow}
	rows, problem := ConsoleChanges(context.Background(), []pages.Job{mergedJob()}, reads, true)
	if !strings.HasPrefix(problem, "No GitHub token") || len(rows) != 1 || rows[0].Track.Status != "unknown" {
		t.Fatalf("rows = %+v, problem = %q", rows, problem)
	}
}

// A read that fails proves nothing: the cluster unread leaves a merged change unknown, and the merge commit's tree
// unread does too; a change seen live is recorded once.
func TestConsoleChangesFollowAMergeToTheCluster(t *testing.T) {
	render := map[string]pages.Render{"web/prod": {Records: "r", Settings: "s", Digest: "sha256:a", Release: true, Runs: "sha256:a"}}
	healthy := map[string]*pages.AppRow{"web/prod": {State: pages.State{Key: pages.StateHealthy}, Report: &pages.Report{}}}
	var reached []int
	reads := func(rowsErr, treeErr error) ChangeReads {
		return ChangeReads{
			OpenPulls: func(context.Context) ([]pages.OpenPull, string) { return nil, "" },
			Pull: func(context.Context, int) (pages.Pull, error) {
				return pages.Pull{State: "merged", When: "2026-11-09T09:00:00Z", Commit: "c"}, nil
			},
			Target: func(context.Context, string, string) (pages.Render, error) { return render["web/prod"], treeErr },
			Main:   func(context.Context) (map[string]pages.Render, error) { return render, nil },
			Rows:   func(context.Context) (map[string]*pages.AppRow, error) { return healthy, rowsErr },
			Reach:  func(_ context.Context, job pages.Job) { reached = append(reached, job.ID) },
			Now:    changesNow,
		}
	}
	rows, _ := ConsoleChanges(context.Background(), []pages.Job{mergedJob()}, reads(nil, nil), false)
	if rows[0].Track.Label() != "Live in prod" || len(reached) != 1 {
		t.Fatalf("track = %+v, reached = %v", rows[0].Track, reached)
	}
	if note := rows[0].Track.Stages[2].Note; note != "merged 43 min ago" {
		t.Fatalf("merge note = %q", note)
	}
	if link := rows[0].Track.Stages[2].Link; link != "https://github.com/o/r/pull/41" {
		t.Fatalf("a merged pull request links where the job said: %q", link)
	}
	for name, failing := range map[string]ChangeReads{"cluster": reads(errors.New("down"), nil), "tree": reads(nil, errors.New("gone"))} {
		job := mergedJob()
		rows, _ := ConsoleChanges(context.Background(), []pages.Job{job}, failing, false)
		if rows[0].Track.Status != "unknown" {
			t.Errorf("%s unread: %+v", name, rows[0].Track)
		}
	}
	if len(reached) != 1 {
		t.Fatalf("only what was seen is recorded: %v", reached)
	}
}

// Historical records do not ask for merge files, main or the cluster; even missing readers suffice.
func TestHistoricalChangesNeedNoRenderReads(t *testing.T) {
	job := mergedJob()
	job.Outcomes = false
	for _, reached := range []string{"", "2026-11-09T09:00:00Z"} {
		job.Reached = reached
		got := landings(context.Background(), []pages.Job{job}, map[int]pages.Pull{job.ID: {State: "merged"}}, ChangeReads{})
		want := "historical"
		if reached != "" {
			want = "unchecked"
		}
		if got[job.ID].State != want {
			t.Fatalf("progress = %+v", got[job.ID])
		}
	}
}

// A stored target, including proven absence, is never read again. A failed first read is retried.
func TestActivityCapturesTargetsAndRetriesFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	target := pages.Render{Records: "r", Settings: "s", Digest: "sha256:a", Release: true, Runs: "sha256:a"}
	job := mergedJob()
	pulls := map[int]pages.Pull{job.ID: {State: "merged", Commit: "merge"}}
	reads, captures, reaches := 0, 0, 0
	fail := true
	checkContext := func(got context.Context) {
		if got != ctx {
			t.Error("page context not forwarded")
		}
	}
	one := ChangeReads{
		Target: func(got context.Context, commit, unit string) (pages.Render, error) {
			checkContext(got)
			reads++
			if commit != "merge" || unit != job.Unit {
				t.Error("wrong target")
			}
			if fail {
				return pages.Render{}, errors.New("away")
			}
			return target, nil
		},
		Main: func(context.Context) (map[string]pages.Render, error) {
			return map[string]pages.Render{job.Unit: target}, nil
		},
		Rows: func(context.Context) (map[string]*pages.AppRow, error) {
			return map[string]*pages.AppRow{job.Unit: {State: pages.State{Key: pages.StateHealthy}, Report: &pages.Report{}}}, nil
		},
		Capture: func(got context.Context, captured pages.Job) {
			checkContext(got)
			captures++
			job.Target = captured.Target
		},
		Reach: func(got context.Context, _ pages.Job) {
			checkContext(got)
			reaches++
			job.Reached = "2026-11-09T09:00:00Z"
		},
	}
	if got := landings(ctx, []pages.Job{job}, pulls, one)[job.ID]; got.State != "unread" || captures != 0 || reaches != 0 {
		t.Fatalf("failed read = %+v", got)
	}
	fail = false
	for range 2 {
		if got := landings(ctx, []pages.Job{job}, pulls, one)[job.ID]; got.State != "live" {
			t.Fatalf("progress = %+v", got)
		}
	}
	if reads != 2 || captures != 1 || reaches != 1 {
		t.Fatalf("reads %d, captures %d, reaches %d", reads, captures, reaches)
	}
	job.Action, job.Target = "remove", &pages.Render{}
	one.Main = func(context.Context) (map[string]pages.Render, error) { return map[string]pages.Render{}, nil }
	one.Rows = func(context.Context) (map[string]*pages.AppRow, error) { return nil, nil }
	if got := landings(ctx, []pages.Job{job}, pulls, one)[job.ID]; got.State != "removed" || reads != 2 {
		t.Fatalf("absence = %+v, reads %d", got, reads)
	}
}

// A form's settings are typed values, and a field it left empty states nothing rather than zero.
func TestSettingChanges(t *testing.T) {
	zero, two := int32(0), int32(2)
	for _, test := range []struct {
		name  string
		flags pages.ConsoleFormFlags
		want  [][2]string
	}{
		{name: "scalars", flags: pages.ConsoleFormFlags{Replicas: &two, MemoryMiB: &zero},
			want: [][2]string{{"replicas", "2"}, {"memoryMiB", "0"}}},
		{name: "a stated zero", flags: pages.ConsoleFormFlags{Replicas: &zero},
			want: [][2]string{{"replicas", "0"}}},
		{name: "exposure and team", flags: pages.ConsoleFormFlags{Exposure: "private", Team: "ops"},
			want: [][2]string{{"exposure", "private"}, {"team", "ops"}}},
		{name: "an empty form"},
	} {
		t.Run(test.name, func(t *testing.T) {
			changes := settingChanges(test.flags)
			if len(changes) != len(test.want) {
				t.Fatalf("the form states %+v, want %v", changes, test.want)
			}
			for index, want := range test.want {
				applied := changes[index].Setting.Apply != nil || changes[index].Setting.AppLevel()
				if changes[index].Setting.Name != want[0] || changes[index].Value != want[1] || !applied {
					t.Errorf("setting %d is %+v, want %s=%s", index, changes[index], want[0], want[1])
				}
			}
		})
	}
}

// Literal IDs/branches protect the external spelling, not just agreement between two tables.
func TestChangeKindsBranchContract(t *testing.T) {
	cases := []struct{ id, env, target string }{
		{"new", "staging", "my-app/staging"},
		{"team-add", "", "team:my-app"}, {"team-edit", "", "team:my-app"},
		{"team-remove", "", "team:my-app"}, {"team-channel-set", "", "team:my-app"},
		{"team-channel-remove", "", "team:my-app"},
		{"scale", "staging", "my-app/staging"}, {"expose", "prod", "my-app/prod"},
		{"connect", "staging", "my-app/staging"}, {"disconnect", "prod", "my-app/prod"},
		{"allow", "staging", "my-app/staging"}, {"egress", "prod", "my-app/prod"},
		{"team", "staging", "my-app/staging"}, {"remove", "prod", "my-app/prod"},
		{"deploy", "staging", "my-app/staging"}, {"promote", "staging", "my-app/prod"},
	}
	if len(Changes()) != len(cases) {
		t.Fatalf("kinds = %d, want %d", len(Changes()), len(cases))
	}
	for _, one := range cases {
		t.Run(one.id, func(t *testing.T) {
			change, ok := ChangeNamed(one.id)
			if !ok {
				t.Fatal("missing kind")
			}
			want := "console/" + one.id + "-my-app"
			if one.env != "" {
				want += "-" + one.env
			}
			want += "-0123456"
			branch, err := change.Branch("my-app", one.env, "0123456")
			if err != nil || branch != want {
				t.Fatalf("branch = %q, %v; want %q", branch, err, want)
			}
			parsed, name, env, ok := ParseConsoleBranch(want)
			if !ok || parsed.ID != one.id || name != "my-app" || env != one.env {
				t.Fatalf("parsed = %q %q %q %v", parsed.ID, name, env, ok)
			}
			action, target := BranchTarget(want)
			if action != one.id || target != one.target {
				t.Fatalf("branch target = %q %q, want %q %q", action, target, one.id, one.target)
			}
			if _, ok := ChangeNamed("v2-" + one.id); ok {
				t.Fatal("versioned spelling resolved as an alias")
			}
		})
	}
	for _, branch := range []string{"console/schedule-my-app-staging-0123456", "console/deploy-my-app-prod-0123456", "console/promote-my-app-prod-0123456", "console/v2-scale-my-app-staging-0123456", "console/scale-my-app-staging-notasha", "renovate/scale-my-app-staging-0123456"} {
		if action, target := BranchTarget(branch); action != "" || target != "" {
			t.Errorf("foreign branch %q resolved as %q %q", branch, action, target)
		}
	}
}

// Scale and connect are composite browser forms: neither may lose its second operation.
func TestChangeKindsCompositeForms(t *testing.T) {
	dir := t.TempDir()
	record, err := os.ReadFile("../testdata/staging.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "v2-records/demo-orders/staging/instance.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, record, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		kind   string
		fields map[string][]string
		want   []Step
	}{
		{"scale", map[string][]string{"replicas": {"3"}, "memory": {"256"}}, []Step{
			SettingStep{App: "demo-orders", Env: "staging", Setting: apps.Replicas(3), Value: "3"},
			SettingStep{App: "demo-orders", Env: "staging", Setting: apps.Memory(256), Value: "256"}, RenderStep{}}},
		{"connect", map[string][]string{"calls": {"billing"}, "subscribe": {"billing.charged"}}, []Step{
			CallsStep{App: "demo-orders", Env: "staging", Add: []string{"billing"}},
			SubscriptionsStep{App: "demo-orders", Env: "staging", Add: []string{"billing.charged"}}, RenderStep{}}},
	} {
		t.Run(one.kind, func(t *testing.T) {
			flags, err := pages.ConsoleFormChange(one.kind, "demo-orders", one.fields, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			change, ok := ChangeNamed(one.kind)
			if !ok {
				t.Fatal("missing kind")
			}
			steps, err := change.Steps(Request{App: "demo-orders", Env: "staging", Settings: settingChanges(flags), Calls: flags.Calls, Subscriptions: flags.Subscriptions}, WorkingCopy(dir))
			if err != nil || len(steps) != len(one.want) {
				t.Fatalf("steps = %+v, %v; want %+v", steps, err, one.want)
			}
			for i, step := range steps {
				if !sameStep(step, one.want[i]) {
					t.Errorf("step %d = %+v, want %+v", i, step, one.want[i])
				}
			}
		})
	}
}

func TestPromotionFormWithoutProduction(t *testing.T) {
	change, _ := ChangeNamed("promote")
	row := &pages.AppRow{Instance: pages.Instance{App: "web", Env: "staging"}, Inventory: &pages.Inventory{},
		Report: &pages.Report{Promotion: pages.Promotion{Ready: true}}}
	if problem, refused := appFormRefusal("promote", change, "staging", row); refused {
		t.Fatalf("first promotion refused: %s", problem)
	}
	row.Report.Promotion = pages.Promotion{Reason: "staging_not_ready"}
	if problem, refused := appFormRefusal("promote", change, "staging", row); !refused || problem != "staging not ready" {
		t.Fatalf("unready staging: %q, %v", problem, refused)
	}
	tree := map[string][]byte{"v2-records/web/staging/instance.json": []byte(`{"schemaVersion":1,"application":"web","environment":"staging",
"release":"rel-sha256:760d0a77db10fe257ba80d01bc5e4d351e4c1d590eafad31569ad7aeebc28ce5",
"configuration":{"replicas":1,"memoryMiB":128},"grants":{"exposure":"private"},"bindings":{}}`)}
	review, problem := PromotionReview("web", []pages.AppRow{*row}, tree)
	if problem != "" || review.Problem != "staging not ready" {
		t.Fatalf("unready review: %+v, %q", review, problem)
	}
	if problem, refused := appFormRefusal("promote", change, "prod", row); !refused || problem != "promote from the staging instance" {
		t.Fatalf("wrong environment: %q, %v", problem, refused)
	}
}
