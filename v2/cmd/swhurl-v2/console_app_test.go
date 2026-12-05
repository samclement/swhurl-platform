package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/samclement/swhurl-platform/v2/adapters/kube"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/orchestration"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// appFixture is testdata/app-fixture.json: the documents, rows and one job the Python console rendered the app,
// pending, promotion and New app pages from (tests/render_console_goldens.py), so both servers start from one fixture.
type appFixture struct {
	Now       string `json:"now"`
	Instances []struct {
		Application string          `json:"application"`
		Environment string          `json:"environment"`
		Report      json.RawMessage `json:"report"`
		Inventory   json.RawMessage `json:"inventory"`
	} `json:"instances"`
	Removing []struct {
		Application string `json:"application"`
		Environment string `json:"environment"`
		Reason      string `json:"reason"`
	} `json:"removing"`
	Files map[string]string `json:"files"`
	Pulls []struct {
		Number int    `json:"number"`
		Branch string `json:"branch"`
		Title  string `json:"title"`
		URL    string `json:"url"`
		Body   string `json:"body"`
		Opened string `json:"opened"`
	} `json:"pulls"`
	Jobs []struct {
		ID       int      `json:"id"`
		Action   string   `json:"action"`
		Unit     string   `json:"unit"`
		Identity string   `json:"identity"`
		Started  string   `json:"started"`
		State    string   `json:"state"`
		Finished string   `json:"finished"`
		Link     string   `json:"link"`
		Lines    []string `json:"lines"`
	} `json:"jobs"`
}

func readAppFixture(t *testing.T) appFixture {
	t.Helper()
	document, err := os.ReadFile("testdata/app-fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture appFixture
	if err := json.Unmarshal(document, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

// fixtureTree is the pinned tree the console's documents come from.
func (f appFixture) tree() map[string][]byte {
	tree := map[string][]byte{}
	for path, text := range f.Files {
		tree[path] = []byte(text)
	}
	return tree
}

// fixtureRows is the rows the pages show: one per instance reported, and one only the cluster still has, as
// the console's rows build them from the same status document.
func (f appFixture) fixtureRows(t *testing.T) []pages.AppRow {
	t.Helper()
	rows := []pages.AppRow{}
	teams := map[string]string{}
	for _, instance := range f.Instances {
		named, known := pages.Named(instance.Application, instance.Environment)
		if !known {
			t.Fatalf("fixture names %s/%s", instance.Application, instance.Environment)
		}
		var report pages.Report
		if err := json.Unmarshal(instance.Report, &report); err != nil {
			t.Fatal(err)
		}
		var inventory pages.Inventory
		if err := json.Unmarshal(instance.Inventory, &inventory); err != nil {
			t.Fatal(err)
		}
		suspended := report.Live.Unit.Suspended != nil && *report.Live.Unit.Suspended
		if inventory.Team != "" {
			teams[named.App] = inventory.Team
		}
		rows = append(rows, pages.AppRow{Instance: named, State: pages.StateOf(report.State.Name, report.State.Reason),
			Report: &report, Inventory: &inventory, Teams: teams, Suspended: suspended})
	}
	for _, gone := range f.Removing {
		if row, known := pages.RemovedRow(gone.Application, gone.Environment, gone.Reason); known {
			rows = append(rows, row)
		}
	}
	return rows
}

// fixtureJobs is the console's jobs, as the Activity fixture states them.
func (f appFixture) fixtureJobs(t *testing.T) []pages.Job {
	t.Helper()
	jobs := []pages.Job{}
	for _, job := range f.Jobs {
		started, err := time.Parse(time.RFC3339, job.Started)
		if err != nil {
			t.Fatal(err)
		}
		found := pages.Job{ID: job.ID, Action: job.Action, Unit: job.Unit, Identity: job.Identity, Started: started,
			State: job.State, Link: job.Link, Lines: job.Lines, Resume: map[string]any{"kind": "new-app"}}
		if job.Finished != "" {
			finished, err := time.Parse(time.RFC3339, job.Finished)
			if err != nil {
				t.Fatal(err)
			}
			found.Finished = &finished
		}
		jobs = append(jobs, found)
	}
	return jobs
}

// fixturePulls is the open console pull requests the pages read.
func (f appFixture) fixturePulls() []pages.OpenPull {
	pulls := []pages.OpenPull{}
	for _, pull := range f.Pulls {
		pulls = append(pulls, pages.OpenPull{Number: pull.Number, Branch: pull.Branch, Title: pull.Title,
			URL: pull.URL, Body: pull.Body, Opened: pull.Opened})
	}
	return pulls
}

// fixtureTime is the moment the Python console rendered these pages at.
func (f appFixture) moment(t *testing.T) time.Time {
	t.Helper()
	moment, err := time.Parse(time.RFC3339, f.Now)
	if err != nil {
		t.Fatal(err)
	}
	return moment
}

// fixtureShell is the page around these pages: the console repo, the reader's identity and the fixed clock.
func fixtureShell(path, title string) shell {
	return shell{Title: title, Path: path, Identity: "sam@swhurl.com", ReadAt: "09:43", RefreshURL: path,
		Assets: "93e3b193821e", HasGithub: true}
}

// shellWithJobs is the page with the header's running count, which reads every recent job, not only its own.
func shellWithJobs(t *testing.T, path, title string, jobs []pages.Job) shell {
	t.Helper()
	found := fixtureShell(path, title)
	found.Running = runningJobs(jobViewsOf(jobs))
	return found
}

// fixtureSite is the site the pages link to: the console's repository, whose owner app repositories live under too.
func fixtureSite(t *testing.T, tree map[string][]byte) pages.Site {
	t.Helper()
	site, err := console.Site(tree, "samclement/swhurl-platform")
	if err != nil {
		t.Fatal(err)
	}
	return site
}

// compareGolden fails with the first line that differs, so a mismatch names the page's own text.
func compareGolden(t *testing.T, rendered bytes.Buffer, name string) {
	t.Helper()
	want, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if rendered.String() == string(want) {
		return
	}
	os.WriteFile("/tmp/"+name, rendered.Bytes(), 0o644)
	got, expected := bytes.Split(rendered.Bytes(), []byte("\n")), bytes.Split(want, []byte("\n"))
	for i := 0; i < len(got) && i < len(expected); i++ {
		if !bytes.Equal(got[i], expected[i]) {
			t.Fatalf("%s differs at line %d:\n got: %s\nwant: %s", name, i+1, got[i], expected[i])
		}
	}
	t.Fatalf("%s differs in length: got %d lines, want %d", name, len(got), len(expected))
}

// appPageOf is one instance's page from the fixture, read the way the console reads it.
func appPageOf(t *testing.T, f appFixture, tree map[string][]byte, app, env string) pages.AppPage {
	t.Helper()
	instance, known := pages.Named(app, env)
	if !known {
		t.Fatalf("%s/%s is not an instance", app, env)
	}
	rows := f.fixtureRows(t)
	teams, _ := console.TeamRegistry(tree)
	variables, variablesKnown := console.DesiredVariables(tree, app, env)
	now := f.moment(t)
	card := orchestration.Flags(context.Background(), nil, env, app, nil, "", now)
	return pages.AppPageOf(pages.AppInput{Instance: instance, Rows: rows, Site: fixtureSite(t, tree),
		Stacks: map[string]string{app: "typescript"}, Jobs: f.fixtureJobs(t),
		Flags: console.FlagView(env, card), FlagsWritable: false, Teams: teams,
		Settings: console.Settings(tree, app, env), Variables: variables, VariablesKnown: variablesKnown,
		Connectable: pages.ConnectableTo(rows, console.Offers(tree, rows, env), env, app),
		Github:      true})
}

// The app page renders the same bytes as the Python console's: a deployed instance with a team, a host, a database,
// connections, an egress grant and an image, read from the records in testdata/app-fixture.json.
func TestAppPageIsByteIdentical(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	fixture := readAppFixture(t)
	tree := fixture.tree()
	for _, page := range []struct{ Name, App, Env string }{
		{"app.html", "demo-shop", "staging"},
		{"app-prod.html", "demo-shop", "prod"},
	} {
		t.Run(page.Name, func(t *testing.T) {
			data := appData{shell: fixtureShell("/apps/"+page.App+"/"+page.Env, page.App+"/"+page.Env),
				AppPage: appPageOf(t, fixture, tree, page.App, page.Env)}
			var rendered bytes.Buffer
			if err := server.templates["app.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
				t.Fatal(err)
			}
			compareGolden(t, rendered, page.Name)
		})
	}
}

// The pending page renders the same bytes as the Python console's in both states: removed from Git and still live,
// and in Git but not applied yet.
func TestPendingIsByteIdentical(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []struct {
		Name, App, Env  string
		Instance        pages.Instance
		Removing, InGit bool
	}{
		{"pending-removing.html", "demo-gone", "staging", pages.Instance{App: "demo-gone", Env: "staging"}, true, false},
		{"pending-absent.html", "demo-waiting", "prod", pages.Instance{App: "demo-waiting", Env: "prod"}, false, true},
	} {
		t.Run(page.Name, func(t *testing.T) {
			data := pendingData{shell: fixtureShell("/apps/"+page.App+"/"+page.Env, page.App+"/"+page.Env),
				Pending: pages.PendingOf(page.Instance, page.Removing, page.InGit, nil, nil, "")}
			var rendered bytes.Buffer
			if err := server.templates["pending.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
				t.Fatal(err)
			}
			compareGolden(t, rendered, page.Name)
		})
	}
}

// A new app that has a job and a pull request but no report yet shows both.
func TestPendingNewAppIsByteIdentical(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	fixture := readAppFixture(t)
	instance := pages.Instance{App: "shop", Env: "staging"}
	jobs := fixture.fixtureJobs(t)
	page := pages.PendingOf(instance, false, false, jobs, console.PullsFor(fixture.fixturePulls(), instance), "")
	data := pendingData{shell: shellWithJobs(t, "/apps/shop/staging", "shop/staging", jobs), Pending: page}
	var rendered bytes.Buffer
	if err := server.templates["pending.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
		t.Fatal(err)
	}
	compareGolden(t, rendered, "pending-new.html")
}

// The promotion review renders the delivery plan's actual before/after production documents.
func TestPromotionIsByteIdentical(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	tree := map[string][]byte{}
	for path, body := range parityTree(t) {
		tree[path] = []byte(body)
	}
	prod, err := kernel.DecodeInstance(tree["v2-records/demo-orders/prod/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	revision, err := prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := delivery.PlanPromotion(promotionInputs("demo-orders", tree, string(revision)), "")
	if err != nil {
		t.Fatal(err)
	}
	staging, err := kernel.DecodeInstance(tree["v2-records/demo-orders/staging/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	review := pages.PromotionReview{App: "demo-orders", Outcome: "update", StagingRelease: string(staging.Release), OffersRevision: "44136fa355b3678a",
		Image:          plan.Release.Artifact.Image + "@" + plan.Release.Artifact.Digest,
		Previous:       plan.Before.Artifact.Image + "@" + plan.Before.Artifact.Digest,
		TargetRevision: string(revision), APIPath: plan.Release.APIPath, PreviousAPIPath: plan.Before.APIPath,
		Changes: pages.PromotionChanges(tree, plan.Files, plan.Removed)}
	data := promotionData{shell: fixtureShell("/apps/demo-orders/staging/promotion", "Promote demo-orders"),
		PromotionPage: pages.PromotionPage{App: "demo-orders", Review: &review}}
	var rendered bytes.Buffer
	if err := server.templates["promotion.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
		t.Fatal(err)
	}
	compareGolden(t, rendered, "promotion.html")
}

// The New app form renders the same bytes as the Python console's, with the same teams, stacks and exposures.
func TestNewAppIsByteIdentical(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	fixture := readAppFixture(t)
	tree := fixture.tree()
	stacks, err := os.ReadFile("../../contract/stacks.json")
	if err != nil {
		t.Fatal(err)
	}
	tree["v2/contract/stacks.json"] = stacks
	catalogue, err := console.StackCatalogue(tree)
	if err != nil {
		t.Fatal(err)
	}
	rows := fixture.fixtureRows(t)
	teams, _ := console.TeamRegistry(tree)
	page := pages.NewAppPageOf(pages.NewAppInput{Catalogue: catalogue, Site: fixtureSite(t, tree), Teams: teams,
		Connectable: pages.ConnectableTo(rows, console.Offers(tree, rows, "staging"), "staging", ""),
		Github:      true, AppRepos: true})
	data := newAppData{shell: fixtureShell("/new", "New app"), NewAppPage: page}
	var rendered bytes.Buffer
	if err := server.templates["new_repo.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
		t.Fatal(err)
	}
	compareGolden(t, rendered, "new-repo.html")
}

func TestPromotionFirstProductionPage(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	staging := pages.AppRow{Instance: pages.Instance{App: "web", Env: "staging"},
		Inventory: &pages.Inventory{Artifact: pages.Artifact{Image: "ghcr.io/o/web", Digest: "sha256:a"}},
		Report:    &pages.Report{Promotion: pages.Promotion{Ready: true}}}
	record := []byte(`{"schemaVersion":1,"application":"web","environment":"staging",
"release":"rel-sha256:760d0a77db10fe257ba80d01bc5e4d351e4c1d590eafad31569ad7aeebc28ce5",
"configuration":{"replicas":1,"memoryMiB":128},"grants":{"exposure":"private"},"bindings":{}}`)
	instance, err := kernel.DecodeInstance(record)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		storage   kernel.Storage
		message   string
		needsSize bool
	}{
		{"no volume", kernel.Storage{}, "Production keeps no volume", false},
		{"stated size", kernel.Storage{SizeMiB: 512}, "Production volume size: 512 MiB", false},
		{"unsized migrated claim", kernel.Storage{ClaimName: "staging-data"}, "Production volume size (MiB)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			instance.Storage = tc.storage
			body, err := json.Marshal(instance)
			if err != nil {
				t.Fatal(err)
			}
			tree := map[string][]byte{"v2-records/web/staging/instance.json": body}
			review, problem := console.PromotionReview("web", []pages.AppRow{staging}, tree)
			if problem != "" {
				t.Fatal(problem)
			}
			data := promotionData{shell: fixtureShell("/apps/web/staging/promotion", "Promote web"), PromotionPage: pages.PromotionPage{App: "web", Review: &review}}
			var rendered bytes.Buffer
			if err := server.templates["promotion.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Create web/prod with the staging image you reviewed.", "Not created yet", `action="/apps/web/staging/promote"`, `name="staging-release" value="` + string(instance.Release) + `"`, `name="offers-revision" value="44136fa355b3678a"`, `name="target-revision" value=""`, tc.message} {
				if !strings.Contains(rendered.String(), want) {
					t.Errorf("first production page lacks %q", want)
				}
			}
			for _, field := range []string{`name="volume-size"`, `id="volume-size-help"`, html.EscapeString(review.VolumeSizeHelp)} {
				if strings.Contains(rendered.String(), field) != tc.needsSize {
					t.Errorf("presence of %q should be %t", field, tc.needsSize)
				}
			}
			if strings.Contains(rendered.String(), " disabled") {
				t.Fatal("first promotion button disabled")
			}
		})
	}
}

// The console's planner and executor together publish a first production without a target revision.
func TestPromotionFirstReviewEffects(t *testing.T) {
	tree := parityTree(t)
	for path := range tree {
		if strings.HasPrefix(path, "v2-records/demo-orders/prod/") || strings.HasPrefix(path, "v2-apps/instances/demo-orders/prod/") {
			delete(tree, path)
		}
	}
	source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
	publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
	encrypter := sopstest.New()
	var out, diagnostic bytes.Buffer
	c := cli{readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: publisher,
		encrypter: encrypter, seed: func() ([32]byte, error) { return [32]byte{3}, nil },
		getenv: func(name string) string {
			switch name {
			case consoleTokenEnv:
				return "fixture-token"
			case consoleRepositoryEnv:
				return "owner/repo"
			}
			return ""
		}}
	args := []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"}
	if status := runWith(args, &out, &diagnostic, c); status != 0 {
		t.Fatalf("first review exited %d: %s", status, &diagnostic)
	}
	if len(publisher.Pulls) != 1 || len(encrypter.Calls) != 1 {
		t.Fatalf("pulls=%d encryptions=%d", len(publisher.Pulls), len(encrypter.Calls))
	}
	if strings.Contains(publisher.Pulls[0].Body, "--expect") {
		t.Fatal("first production quotes a target revision")
	}
	carried := publishedContents(t, publisher)
	for _, path := range []string{"v2-records/demo-orders/prod/instance.json", "v2-records/demo-orders/prod/release.json", "v2-records/demo-orders/prod/events.sops.yaml", "v2-apps/instances/demo-orders/prod/helmrelease.json"} {
		if len(carried[path]) == 0 {
			t.Errorf("first promotion did not carry %s", path)
		}
	}
	prod, err := kernel.DecodeInstance(carried["v2-records/demo-orders/prod/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	if prod.Events.Key != kernel.NewUserKey([32]byte{3}).Public {
		t.Fatal("production lacks its independent broker identity")
	}
	if !bytes.Equal(carried["v2-records/demo-orders/prod/events.sops.yaml"], encrypter.Output) {
		t.Fatal("encrypted production seed missing")
	}
	for path := range carried {
		if strings.HasPrefix(path, "v2-records/demo-orders/staging/") {
			t.Errorf("first promotion changed staging: %s", path)
		}
	}
}

// Submit compares production with the page's pinned record before a job can start, including both absence races.
func TestPromotionSubmitKeepsReviewedProduction(t *testing.T) {
	body := fixture(t, "prod.json")
	current, err := kernel.DecodeInstance(body)
	if err != nil {
		t.Fatal(err)
	}
	revision, err := current.Revision()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, reviewed   string
		present, refused bool
	}{
		{"still absent", "", false, false},
		{"created since review", "", true, true},
		{"unchanged", string(revision), true, false},
		{"changed", "another-revision", true, true},
		{"removed since review", string(revision), false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			tree := changeTreeFiles(t)
			tree["v2-records/demo-orders/staging/instance.json"] = strings.Replace(string(body), `"prod"`, `"staging"`, 1)
			tree["v2-records/demo-orders/staging/release.json"] = string(fixture(t, "r41.json"))
			if test.present {
				tree["v2-records/demo-orders/prod/instance.json"] = string(body)
				tree["v2-records/demo-orders/prod/release.json"] = string(fixture(t, "r41.json"))
			}
			api := &bulkStatusAPI{}
			api.add("demo-orders-staging")
			endpoint := api.serve(t)
			cluster, err := kube.NewAPI(endpoint.URL, endpoint.Client(), "test-token")
			if err != nil {
				t.Fatal(err)
			}
			source := &githubtest.ConsoleFake{Commit: observedRevision, Archive: changeTarball(t, tree)}
			server := console.Server{Bundle: &console.Bundle{Source: console.SourceOf{Console: source, Repository: "owner/repo", Token: "token"}}, Reader: cluster, Collector: cluster, Now: time.Now}
			change, _ := console.ChangeNamed("promote")
			release, err := kernel.DecodeRelease(fixture(t, "r41.json"))
			if err != nil {
				t.Fatal(err)
			}
			id, err := release.ID()
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string][]string{"image": {"ghcr.io/samclement/demo-orders@" + compiledDigest}, "staging-release": {string(id)}, "offers-revision": {"44136fa355b3678a"}, "target-revision": {test.reviewed}, "volume-size": {"2048"}}
			proposal, problem, status := server.AppChange(context.Background(), pages.Instance{App: "demo-orders", Env: "staging"}, change, "promote", fields, "operator@example.test")
			if test.refused {
				if status != 409 || !strings.Contains(problem, "stale_review") || proposal != nil {
					t.Fatalf("status=%d problem=%s proposal=%+v", status, problem, proposal)
				}
			} else if status != 0 || proposal == nil || proposal.TargetRevision == nil || *proposal.TargetRevision != test.reviewed || proposal.VolumeSize != "2048" {
				t.Fatalf("status=%d problem=%s proposal=%+v", status, problem, proposal)
			}
		})
	}
}

func TestPromotionFirstVolumeReviewEffects(t *testing.T) {
	for _, surface := range []string{"cli", "console job"} {
		t.Run(surface, func(t *testing.T) {
			tree := changeTreeFiles(t)
			staging, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
			if err != nil {
				t.Fatal(err)
			}
			release, err := kernel.DecodeRelease(fixture(t, "r43.json"))
			if err != nil {
				t.Fatal(err)
			}
			staging.Release, staging.Storage, staging.Configuration.Replicas = release.ReleaseID, kernel.Storage{ClaimName: "staging-data"}, 1
			body, err := kernel.EncodeInstance(staging)
			if err != nil {
				t.Fatal(err)
			}
			tree["v2-records/demo-orders/staging/instance.json"] = string(body)
			tree["v2-records/demo-orders/staging/release.json"] = string(fixture(t, "r43.json"))
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			encrypter := sopstest.New()
			var out, diagnostic bytes.Buffer
			c := cli{out: &out, diagnostic: &diagnostic, readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: publisher,
				encrypter: encrypter, seed: func() ([32]byte, error) { return [32]byte{3}, nil },
				getenv: func(name string) string {
					if name == consoleTokenEnv {
						return "fixture-token"
					}
					if name == consoleRepositoryEnv {
						return "owner/repo"
					}
					return ""
				}}
			image := release.Artifact.Image + "@" + release.Artifact.Digest
			if surface == "cli" {
				args := []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", image, "--open-pr", "--requested-by", "operator@example.test", "--volume-size", "2048"}
				if status := runWith(args, &out, &diagnostic, c); status != 0 {
					t.Fatalf("exit %d: %s", status, &diagnostic)
				}
			} else {
				flags, err := pages.ConsoleFormChange("promote", "demo-orders", map[string][]string{"image": {image}, "target-revision": {""}, "volume-size": {"2048"}}, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				change, _ := console.ChangeNamed("promote")
				proposal := console.ChangeProposal{Operation: change, Identity: "operator@example.test", Request: console.Request{App: "demo-orders", Env: "staging", Image: image, VolumeSize: flags.VolumeSize, TargetRevision: flags.TargetRevision}}
				work := console.ChangeWork(proposal, func(_ context.Context, proposal console.ChangeProposal, _ func(string)) (string, error) {
					link, status := c.openChange(proposalSpec(proposal))
					if status != 0 {
						return "", fmt.Errorf("exit %d: %s", status, &diagnostic)
					}
					return link, nil
				})
				if _, err := work(context.Background(), func(string) {}); err != nil {
					t.Fatal(err)
				}
			}
			if len(publisher.Pulls) != 1 || len(encrypter.Calls) != 1 {
				t.Fatalf("pulls=%d encryptions=%d", len(publisher.Pulls), len(encrypter.Calls))
			}
			carried := publishedContents(t, publisher)
			production, err := kernel.DecodeInstance(carried["v2-records/demo-orders/prod/instance.json"])
			if err != nil {
				t.Fatal(err)
			}
			if production.Storage.SizeMiB != 2048 || production.Storage.ClaimName != "" {
				t.Fatalf("storage=%+v", production.Storage)
			}
			if !bytes.Contains(carried["v2-apps/instances/demo-orders/prod/helmrelease.json"], []byte("2048Mi")) {
				t.Fatal("new volume was not compiled")
			}
			if !strings.Contains(publisher.Pulls[0].Body, "--volume-size=2048") {
				t.Fatal("review transcript lost size")
			}
			for path := range carried {
				if strings.HasPrefix(path, "v2-records/demo-orders/staging/") {
					t.Fatalf("changed staging: %s", path)
				}
			}
		})
	}
}

// Review uses the delivery plan, not image equality, and renders the actual proposed documents.
func TestPromotionReviewProductionOutput(t *testing.T) {
	for _, scenario := range []string{"same", "API path", "offers", "removed offers", "invalid profile", "repository change", "first"} {
		t.Run(scenario, func(t *testing.T) {
			tree := parityTree(t)
			tree["v2-records/demo-orders/prod/release.json"] = string(fixture(t, "r42.json"))
			prod, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/prod/instance.json"]))
			if err != nil {
				t.Fatal(err)
			}
			current, err := kernel.DecodeRelease(fixture(t, "r42.json"))
			if err != nil {
				t.Fatal(err)
			}
			prod.Release = current.ReleaseID
			productionBody, err := kernel.EncodeInstance(prod)
			if err != nil {
				t.Fatal(err)
			}
			tree["v2-records/demo-orders/prod/instance.json"] = string(productionBody)
			tree["v2-records/demo-orders/staging/release.json"] = tree["v2-records/demo-orders/prod/release.json"]
			stage, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
			if err != nil {
				t.Fatal(err)
			}
			release, err := kernel.DecodeRelease([]byte(tree["v2-records/demo-orders/prod/release.json"]))
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "API path" {
				release.APIPath = "/api/spec.json"
			}
			if scenario == "repository change" {
				release.Artifact.Image = "ghcr.io/other/orders"
			}
			release.ReleaseID = ""
			release.ReleaseID, err = release.ID()
			if err != nil {
				t.Fatal(err)
			}
			body, err := kernel.EncodeRelease(release)
			if err != nil {
				t.Fatal(err)
			}
			tree["v2-records/demo-orders/staging/release.json"] = string(body)
			stage.Release = release.ReleaseID
			body, err = kernel.EncodeInstance(stage)
			if err != nil {
				t.Fatal(err)
			}
			tree["v2-records/demo-orders/staging/instance.json"] = string(body)
			if scenario == "offers" {
				tree["v2-records/demo-orders/staging/offers/openapi.json"] = `{"title":"new API<script>alert(1)</script>"}`
			}
			if scenario == "removed offers" {
				tree["v2-records/demo-orders/prod/offers/openapi.json"] = `{"title":"old API"}`
				tree["v2-apps/instances/demo-orders/prod/offers/openapi.json"] = `{"title":"old API"}`
			}
			if scenario == "invalid profile" {
				tree["v2/testdata/profile.json"] = `{}`
			}
			if scenario == "first" {
				for path := range tree {
					if strings.HasPrefix(path, "v2-records/demo-orders/prod/") || strings.HasPrefix(path, "v2-apps/instances/demo-orders/prod/") {
						delete(tree, path)
					}
				}
			}
			api := &bulkStatusAPI{}
			api.add("demo-orders-staging")
			endpoint := api.serve(t)
			cluster, err := kube.NewAPI(endpoint.URL, endpoint.Client(), "test-token")
			if err != nil {
				t.Fatal(err)
			}
			server, err := newConsoleServer(consoleConfig{Dev: true, Reader: cluster, Collector: cluster, Repository: "owner/repo", Token: "token"})
			if err != nil {
				t.Fatal(err)
			}
			source := &githubtest.ConsoleFake{Commit: observedRevision, Archive: changeTarball(t, tree)}
			server.github, server.hasGitHub = source, true
			server.pin(console.SourceOf{Console: source, Repository: "owner/repo", Token: "token"})
			request := httptest.NewRequest(http.MethodGet, "/apps/demo-orders/staging/promotion", nil)
			request.SetPathValue("app", "demo-orders")
			response := httptest.NewRecorder()
			server.promotion(response, request)
			text := response.Body.String()
			if scenario == "invalid profile" || scenario == "repository change" {
				if response.Code == http.StatusOK || strings.Contains(text, `class="primary"`) {
					t.Fatalf("invalid inputs offered promotion: %d %s", response.Code, text)
				}
				if scenario == "repository change" && (response.Code != http.StatusConflict || !strings.Contains(text, "image repository cannot change")) {
					t.Fatalf("delivery refusal not surfaced: %d %s", response.Code, text)
				}
				return
			}
			if response.Code != http.StatusOK {
				t.Fatalf("%d: %s", response.Code, text)
			}
			var wants []string
			switch scenario {
			case "same":
				wants = []string{"No production changes", "No promotion is needed"}
			case "API path":
				wants = []string{"Image unchanged; API path changes", "/api/spec.json", "/openapi.json", "Before", "After", "release.json", `action="/apps/demo-orders/staging/promote"`}
			case "offers":
				wants = []string{"Image unchanged", "new API&lt;script&gt;alert(1)&lt;/script&gt;", "openapi.json", "Before", "After", `action="/apps/demo-orders/staging/promote"`}
			case "removed offers":
				wants = []string{"old API", "Removed", "v2-records/demo-orders/prod/offers/openapi.json", "v2-apps/instances/demo-orders/prod/offers/openapi.json"}
			case "first":
				wants = []string{"Not created yet", "not a complete production diff", "fresh broker identity"}
			}
			for _, want := range wants {
				if !strings.Contains(text, want) {
					t.Errorf("%s review lacks %q", scenario, want)
				}
			}
			if scenario == "same" && strings.Contains(text, `class="primary"`) {
				t.Fatal("empty plan offers promotion")
			}
		})
	}
}

func TestSameImageKeepsPromotionReviewLinks(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	fixture := readAppFixture(t)
	app := appData{shell: fixtureShell("/apps/demo-shop/staging", "demo-shop/staging"),
		AppPage: appPageOf(t, fixture, fixture.tree(), "demo-shop", "staging")}
	app.Summary.Compare = "same"
	var rendered bytes.Buffer
	if err := server.templates["app.html"].ExecuteTemplate(&rendered, "base", app); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Review promotion") || strings.Contains(rendered.String(), "nothing to promote") || strings.Contains(rendered.String(), "In sync") {
		t.Fatal("same-image app hides promotion review or claims no changes")
	}
	rows := fixture.fixtureRows(t)
	for i := range rows {
		if rows[i].Instance.App == "demo-shop" && rows[i].Instance.Env == "prod" {
			for _, row := range rows {
				if row.Instance.App == "demo-shop" && row.Instance.Env == "staging" {
					rows[i].Inventory.Artifact = row.Inventory.Artifact
				}
			}
		}
	}
	list := appsData{shell: fixtureShell("/apps", "Deployments"), AppsPage: pages.AppsPageOf(pages.AppsInput{Rows: rows, View: "list", Env: "staging"})}
	rendered.Reset()
	if err := server.templates["apps.html"].ExecuteTemplate(&rendered, "base", list); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Same image") || !strings.Contains(rendered.String(), `href="/apps/demo-shop/staging/promotion"`) || strings.Contains(rendered.String(), "In sync") {
		t.Fatal("same-image list hides promotion review or claims release equality")
	}
}

// Submission carries exactly the page's pins, refusing changes before a proposal job can be queued.
func TestPromotionSubmitKeepsReviewedReleaseAndOffers(t *testing.T) {
	for _, move := range []string{"unchanged", "API path", "staging changed", "staging whitespace", "staging added", "staging removed", "staging renamed", "prod changed", "prod added", "prod removed", "missing release pin", "missing offers pin"} {
		t.Run(move, func(t *testing.T) {
			tree := changeTreeFiles(t)
			for _, env := range []string{"staging", "prod"} {
				tree["v2-records/demo-orders/"+env+"/instance.json"] = strings.Replace(string(fixture(t, "prod.json")), `"prod"`, `"`+env+`"`, 1)
				tree["v2-records/demo-orders/"+env+"/release.json"] = string(fixture(t, "r41.json"))
			}
			for _, env := range []string{"staging", "prod"} {
				tree["v2-records/demo-orders/"+env+"/offers/openapi.json"] = "{\n  \"title\": \"API\"\n}\n"
			}
			pinned := map[string][]byte{}
			for path, body := range tree {
				pinned[path] = []byte(body)
			}
			rows := []pages.AppRow{
				{Instance: pages.Instance{App: "demo-orders", Env: "staging"}, Inventory: &pages.Inventory{}},
				{Instance: pages.Instance{App: "demo-orders", Env: "prod"}, Inventory: &pages.Inventory{}},
			}
			review, problem := console.PromotionReview("demo-orders", rows, pinned)
			if problem != "" {
				t.Fatal(problem)
			}
			fields := map[string][]string{"image": {"ghcr.io/samclement/demo-orders@" + compiledDigest}, "staging-release": {review.StagingRelease}, "offers-revision": {review.OffersRevision}, "target-revision": {review.TargetRevision}}
			switch move {
			case "API path":
				path := "v2-records/demo-orders/staging/release.json"
				release, err := kernel.DecodeRelease([]byte(tree[path]))
				if err != nil {
					t.Fatal(err)
				}
				release.APIPath, release.ReleaseID = "/api/spec.json", ""
				release.Documents = []string{"api"}
				id, err := release.ID()
				if err != nil {
					t.Fatal(err)
				}
				body, err := kernel.EncodeRelease(release)
				if err != nil {
					t.Fatal(err)
				}
				tree[path] = string(body)
				path = "v2-records/demo-orders/staging/instance.json"
				instance, err := kernel.DecodeInstance([]byte(tree[path]))
				if err != nil {
					t.Fatal(err)
				}
				instance.Release = id
				body, err = kernel.EncodeInstance(instance)
				if err != nil {
					t.Fatal(err)
				}
				tree[path] = string(body)
			case "missing release pin":
				delete(fields, "staging-release")
			case "missing offers pin":
				delete(fields, "offers-revision")
			case "unchanged":
			default:
				env, action, _ := strings.Cut(move, " ")
				folder := "v2-records/demo-orders/" + env + "/offers/"
				path := folder + "openapi.json"
				switch action {
				case "changed":
					tree[path] = `{"title":"changed"}`
				case "whitespace":
					tree[path] += "\n"
				case "added":
					tree[folder+"flags.json"] = `{}`
				case "removed":
					delete(tree, path)
				case "renamed":
					tree[folder+"renamed.json"] = tree[path]
					delete(tree, path)
				}
			}
			api := &bulkStatusAPI{}
			api.add("demo-orders-staging")
			endpoint := api.serve(t)
			cluster, err := kube.NewAPI(endpoint.URL, endpoint.Client(), "test-token")
			if err != nil {
				t.Fatal(err)
			}
			source := &githubtest.ConsoleFake{Commit: observedRevision, Archive: changeTarball(t, tree)}
			server := console.Server{Bundle: &console.Bundle{Source: console.SourceOf{Console: source, Repository: "owner/repo", Token: "token"}}, Reader: cluster, Collector: cluster, Now: time.Now}
			change, _ := console.ChangeNamed("promote")
			proposal, problem, status := server.AppChange(context.Background(), pages.Instance{App: "demo-orders", Env: "staging"}, change, "promote", fields, "operator@example.test")
			if move == "unchanged" {
				if status != 0 || proposal == nil || proposal.StagingRelease != review.StagingRelease || proposal.OffersRevision != review.OffersRevision {
					t.Fatalf("status=%d problem=%s proposal present=%t", status, problem, proposal != nil)
				}
			} else if status != http.StatusConflict || !strings.Contains(problem, "stale_review") || proposal != nil {
				t.Fatalf("status=%d problem=%s proposal present=%t", status, problem, proposal != nil)
			}
		})
	}
}
