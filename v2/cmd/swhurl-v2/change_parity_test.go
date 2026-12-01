package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/registry"
	"github.com/samclement/swhurl-platform/v2/adapters/registry/registrytest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// The parity baseline of the console's 14 kinds of change, pinned before their meaning moves into the capabilities'
// declarations: each kind's job lines, pull request and carried files, its refusals, and the form that starts it. A
// difference here is a change in behaviour, not a refactoring; testdata/change-parity/<kind>.txt is the run on main.

// parityReviewed is the image staging's r42 release selects, which a promotion's form was reviewed at.
const parityReviewed = "ghcr.io/samclement/demo-orders@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

// parityRuns is one request per kind, as the console's forms state them.
var parityRuns = map[string][]string{
	"egress": {"--app", "demo-orders", "--env", "staging", "--grant", "api.example.test"},
	"new": {"--app", "example", "--env", "staging", "--image", createRepo + ":" + createTag, "--team", "demo",
		"--exposure", "authenticated-web", "--preface", "The console created https://github.com/owner/example.\n\n"},
	"team-add":            {"--team", "payments", "--description", "Payments"},
	"team-edit":           {"--team", "spare", "--description", "Spare parts", "--rename", "billing"},
	"team-remove":         {"--team", "spare"},
	"team-channel-set":    {"--team", "demo", "--transport", "ntfy"},
	"team-channel-remove": {"--team", "ops"},
	"scale":               {"--app", "demo-orders", "--env", "staging", "--replicas", "3", "--limit", "256"},
	"expose":              {"--app", "demo-orders", "--env", "prod", "--exposure", "authenticated-web"},
	"connect":             {"--app", "demo-orders", "--env", "staging", "--call", "demo-caller"},
	"disconnect":          {"--app", "demo-caller", "--env", "staging", "--drop-call", "demo-orders"},
	"allow":               {"--app", "demo-orders", "--env", "staging", "--allow", "demo-caller", "--allow", "team:ops"},
	"team":                {"--app", "demo-orders", "--env", "staging", "--team", "ops"},
	"remove":              {"--app", "demo-orders", "--env", "prod"},
	"promote":             {"--app", "demo-orders", "--env", "staging", "--image", parityReviewed},
}

// parityTree is the repository every kind runs against, rendered as main holds it: demo-orders in both environments,
// demo-caller calling it, and teams with and without a channel, so every kind has something to change.
func parityTree(t *testing.T) map[string]string {
	t.Helper()
	tree := changeTreeFiles(t)
	tree["v2-records/demo-orders/prod/instance.json"] = string(fixture(t, "prod.json"))
	tree["v2-records/demo-orders/prod/release.json"] = string(fixture(t, "r41.json"))
	tree["v2-records/demo-caller/app.json"] = `{"schemaVersion":1,"application":"demo-caller","team":"demo"}`
	release := strings.ReplaceAll(string(fixture(t, "r42.json")), "demo-orders", "demo-caller")
	tree["v2-records/demo-caller/staging/release.json"] = release
	tree["v2-records/demo-caller/staging/instance.json"] = parityCaller(t, release)
	tree["v2-records/teams.json"] = `{"schemaVersion":1,"teams":{"demo":{"description":"demo"},` +
		`"ops":{"description":"ops","channel":{"name":"ops","transport":"ntfy"}},"spare":{"description":"spare"}}}`
	tree["platform/notify/channels/channel-ops.sops.yaml"] = "address: ENC[fixture]\n"
	dir := t.TempDir()
	for path, body := range tree {
		writeParityFile(t, filepath.Join(dir, path), []byte(body))
	}
	var stdout, diagnostic bytes.Buffer
	if status := run([]string{"records", "render", "--records", filepath.Join(dir, "v2-records"), "--profile",
		filepath.Join(dir, "v2/testdata/profile.json"), "--out", dir, "--revision", changeRevision},
		&stdout, &diagnostic, os.ReadFile, files.Disk{}); status != 0 {
		t.Fatalf("the parity tree does not render: %s", &diagnostic)
	}
	rendered := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		relative, _ := filepath.Rel(dir, path)
		rendered[filepath.ToSlash(relative)] = string(body)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return rendered
}

// parityCaller is demo-caller's staging record: staging's fixture, selecting its own release and calling demo-orders.
func parityCaller(t *testing.T, release string) string {
	t.Helper()
	bundle, err := kernel.DecodeRelease([]byte(release))
	if err != nil {
		t.Fatal(err)
	}
	id, err := bundle.ID()
	if err != nil {
		t.Fatal(err)
	}
	record := map[string]any{}
	if err := json.Unmarshal(fixture(t, "staging.json"), &record); err != nil {
		t.Fatal(err)
	}
	record["application"], record["release"], record["calls"] = "demo-caller", string(id), []string{"demo-orders"}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeParityFile writes one file of the parity tree, with its folders.
func writeParityFile(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

// parityRun runs one kind's change as the console's job does, with every port a kind may need: the registry a new app's
// image is read from, a fixed seed, an encrypter and the channel address on standard input.
func parityRun(t *testing.T, args ...string) (int, string, string, *githubtest.ConsoleFake, *githubtest.PublisherFake) {
	t.Helper()
	source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, parityTree(t))}
	publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
	images := registrytest.New(registrytest.Scenario{Tags: []string{createTag},
		Images: map[string]registry.Image{createTag: {Digest: createDigest,
			MediaType: "application/vnd.oci.image.manifest.v1+json",
			Labels: map[string]string{"platform.swhurl.com/declaration": createLabel,
				"org.opencontainers.image.revision": createCommit}}}})
	var stdout, diagnostic bytes.Buffer
	c := cli{readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: publisher,
		stdin:      strings.NewReader(teamAddress + "\n"),
		seed:       func() ([32]byte, error) { return [32]byte{3}, nil },
		encrypter:  sopstest.New(),
		registries: func(string) (registry.Reader, error) { return images, nil },
		getenv: func(name string) string {
			return map[string]string{consoleTokenEnv: "fixture-token", consoleRepositoryEnv: "owner/repo"}[name]
		}}
	status := runWith(args, &stdout, &diagnostic, c)
	return status, stdout.String(), diagnostic.String(), source, publisher
}

// parityTranscript is what one run did, in the order a reviewer reads it: the exit, the job's lines, the diagnostic,
// then each write to GitHub with every carried file's path, mode and content digest.
func parityTranscript(status int, stdout, diagnostic string, publisher *githubtest.PublisherFake) string {
	var out strings.Builder
	fmt.Fprintf(&out, "status: %d\n--- job lines\n%s--- diagnostic\n%s", status, stdout, diagnostic)
	for _, pull := range publisher.Pulls {
		fmt.Fprintf(&out, "--- pull request\ntitle: %s\nhead: %s\nbase: %s\nbody:\n%s\n", pull.Title, pull.Head,
			pull.Base, pull.Body)
	}
	for _, ref := range publisher.Refs {
		fmt.Fprintf(&out, "--- branch\n%s at %s\n", ref.Name, ref.Commit)
	}
	for _, commit := range publisher.Commits {
		fmt.Fprintf(&out, "--- commit\nparent: %s\nauthor: %s <%s>\nmessage:\n%s", commit.Parent, commit.Author.Name,
			commit.Author.Email, commit.Message)
	}
	blobs := publisher.Blobs
	for _, tree := range publisher.Trees {
		fmt.Fprintf(&out, "--- tree over %s\n", tree.Base)
		for _, entry := range tree.Entries {
			// a written path has a blob, written in the entries' order; a deleted one has none
			content := "deleted"
			if entry.SHA != "" && len(blobs) > 0 {
				content = fmt.Sprintf("sha256:%x", sha256.Sum256(blobs[0]))[:19]
				blobs = blobs[1:]
			}
			fmt.Fprintf(&out, "%s %s %s\n", entry.Mode, content, entry.Path)
		}
	}
	return out.String()
}

// Every kind runs end to end as it does on main: the same job lines, the same pull request and commit, and the same
// files with the same contents. A run against main twice gives the same transcript, so a difference is a change.
func TestChangeKindsParity(t *testing.T) {
	for _, change := range console.Changes() {
		if change.Name == "deploy" {
			continue // New CLI-only review has no pre-migration transcript; deploy_review_test pins record parity.
		}
		t.Run(change.Name, func(t *testing.T) {
			flags, found := parityRuns[change.Name]
			if !found {
				t.Fatalf("%s is a kind with no parity run", change.Name)
			}
			args := append([]string{"change", "--kind", change.Name}, flags...)
			args = append(args, "--requested-by", "operator@example.test")
			status, stdout, diagnostic, _, publisher := parityRun(t, args...)
			if status != 0 || len(publisher.Pulls) != 1 {
				t.Fatalf("change exited %d with %d pull requests: %s%s", status, len(publisher.Pulls), diagnostic, stdout)
			}
			got := parityTranscript(status, stdout, diagnostic, publisher)
			if strings.Contains(got, teamAddress) || strings.Contains(got, "fixture-token") {
				t.Fatal("the job's lines or the pull request hold the channel address or the token")
			}
			if _, _, _, _, again := parityRun(t, args...); parityTranscript(status, stdout, diagnostic, again) != got {
				t.Fatal("two runs of the same change differ, so the transcript cannot pin it")
			}
			golden := "testdata/change-parity/" + change.Name + ".txt"
			// a missing golden reads as empty, so the run is written out for review rather than lost
			if want, _ := os.ReadFile(golden); got != string(want) {
				written := "/tmp/change-parity-" + change.Name + ".txt"
				os.WriteFile(written, []byte(got), 0o644)
				t.Fatalf("%s differs from main's run; wrote %s", golden, written)
			}
		})
	}
	if len(parityRuns) != len(console.Changes())-1 {
		t.Errorf("%d parity runs for %d kinds", len(parityRuns), len(console.Changes()))
	}
}

// Every kind refuses, in the same words and with the same status, a flag it does not take, one it needs, and an
// environment it does not name, before it reads anything from GitHub.
func TestChangeKindsRefusalParity(t *testing.T) {
	app := []string{"--app", "demo-orders", "--env", "staging"}
	team := []string{"--team", "demo"}
	for _, one := range []struct {
		kind string
		args []string
		want string
	}{
		{"new", []string{"--app", "example", "--env", "staging", "--team", "demo"}, "invalid: --image: new needs it"},
		{"new", []string{"--app", "example", "--env", "staging", "--image", "i:1"}, "invalid: --team: new needs it"},
		{"new", []string{"--app", "example", "--env", "staging", "--image", "i:1", "--team", "demo", "--drop-call", "x"},
			"invalid: --drop-call: new does not take it"},
		{"new", []string{"--app", "example", "--env", "prod", "--image", "i:1", "--team", "demo"},
			`invalid: env: new does not name "prod"`},
		{"team-add", append(team, "--rename", "x"), "invalid: --rename: team-add does not take it"},
		{"team-edit", append(team, "--transport", "ntfy"), "invalid: --transport: team-edit does not take it"},
		{"team-remove", append(team, "--description", "x"), "invalid: --description: team-remove does not take it"},
		{"team-channel-set", append(team, "--description", "x"), "invalid: --description: team-channel-set does not take it"},
		{"team-channel-remove", append(team, "--transport", "ntfy"),
			"invalid: --transport: team-channel-remove does not take it"},
		{"scale", app, "invalid: scale needs one of --replicas, --limit"},
		{"scale", append(app, "--replicas", "3", "--image", "i:1"), "invalid: --image: scale does not take it"},
		{"expose", app, "invalid: --exposure: expose needs it"},
		{"expose", append(app, "--exposure", "authenticated-web", "--call", "x"),
			"invalid: --call: expose does not take it"},
		{"connect", app, "invalid: connect needs one of --call, --subscribe"},
		{"connect", append(app, "--drop-call", "x"), "invalid: --drop-call: connect does not take it"},
		{"disconnect", app, "invalid: disconnect needs one of --drop-call, --drop-subscription"},
		{"disconnect", append(app, "--call", "x"), "invalid: --call: disconnect does not take it"},
		{"allow", app, "invalid: allow needs one of --allow, --disallow"},
		{"allow", append(app, "--replicas", "1"), "invalid: --replicas: allow does not take it"},
		{"team", app, "invalid: --team: team needs it"},
		{"team", append(app, "--allow", "x"), "invalid: --allow: team does not take it"},
		{"team", []string{"--app", "demo-orders", "--env", "production", "--team", "ops"},
			`invalid: env: team does not name "production"`},
		{"remove", append(app, "--replicas", "3"), "invalid: --replicas: remove does not take it"},
		{"remove", []string{"--app", "demo-orders", "--env", "production"}, `invalid: env: remove does not name "production"`},
		{"promote", append(app, "--replicas", "3"), "invalid: --replicas: promote does not take it"},
		{"promote", []string{"--app", "demo-orders", "--env", "prod"}, `invalid: env: promote does not name "prod"`},
		{"v2-nowhere", app, `invalid: kind: "v2-nowhere" is not a change the console opens`},
	} {
		args := append([]string{"change", "--kind", one.kind}, one.args...)
		status, stdout, diagnostic, source, publisher := parityRun(t, append(args, "--requested-by", "operator@example.test")...)
		if status != 2 || stdout != "" || !strings.Contains(diagnostic, one.want) {
			t.Errorf("%v: %d %q %q, want 2 and %q", one.args, status, stdout, diagnostic, one.want)
		}
		if len(source.Reads)+len(publisher.Blobs)+len(publisher.Pulls) != 0 {
			t.Errorf("%v: a refused change read or wrote GitHub", one.args)
		}
	}
}

// Every kind is started by a form a pinned page renders: the byte-for-byte goldens below hold each kind's form, and an
// app form's route names its kind as v2-<change>.
func TestChangeKindFormsParity(t *testing.T) {
	forms := map[string]struct{ golden, action string }{
		"new":                 {"new-repo.html", "/new/repo"},
		"team-add":            {"teams.html", "/teams/add"},
		"team-edit":           {"teams.html", "/teams/edit"},
		"team-remove":         {"teams.html", "/teams/remove"},
		"team-channel-set":    {"teams.html", "/team-channel/set"},
		"team-channel-remove": {"teams-channel.html", "/team-channel/remove"},
		"scale":               {"app.html", "/apps/demo-shop/staging/scale"},
		"expose":              {"app-prod.html", "/apps/demo-shop/prod/expose"},
		"connect":             {"app.html", "/apps/demo-shop/staging/connect"},
		"disconnect":          {"app.html", "/apps/demo-shop/staging/disconnect"},
		"allow":               {"app.html", "/apps/demo-shop/staging/allow"},
		"team":                {"app.html", "/apps/demo-shop/staging/team"},
		"remove":              {"app-prod.html", "/apps/demo-shop/prod/remove"},
		"promote":             {"promotion.html", "/apps/demo-shop/staging/promote"},
	}
	for _, change := range console.Changes() {
		if change.Name == "egress" || change.Name == "deploy" {
			continue // CLI review only; neither has a console form.
		}
		form, found := forms[change.Name]
		if !found {
			t.Errorf("%s is a kind no pinned page starts", change.Name)
			continue
		}
		page, err := os.ReadFile("testdata/" + form.golden)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(page), `method="post" action="`+form.action+`"`) {
			t.Errorf("%s: %s renders no form posting to %s", change.Name, form.golden, form.action)
		}
		if app := strings.TrimPrefix(form.action, "/apps/demo-shop/"); app != form.action {
			if kind := app[strings.Index(app, "/")+1:]; kind != change.Name || !oneOf(kind, appChanges) {
				t.Errorf("%s: %s starts %s", change.Name, form.action, kind)
			}
		}
	}
	if len(forms) != len(console.Changes())-2 {
		t.Errorf("%d forms for %d kinds", len(forms), len(console.Changes()))
	}
}

// The Teams page of a registry whose team has a channel, signed in with GitHub: the only page that renders the form a
// channel's removal starts from, pinned byte for byte as the other goldens are.
func TestTeamsWithAChannelIsPinned(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	site := pages.Site{Domain: "homelab.swhurl.com", Owner: "samclement"}
	// every team the apps name is registered: the page's unregistered table cannot render (it reads $.Apps)
	registry := map[string]pages.TeamInfo{"demo": {Description: "The demo apps", Channel: "demo", Transport: "ntfy"},
		"spare": {Description: "Owns nothing"}}
	data := teamsData{shell: fixtureShell("/teams", "Teams"),
		TeamsPage: pages.TeamsPageOf(registry, true, appsRows(t), site,
			map[string]string{"web": "typescript", "my-api": "typescript"}, map[string]string{})}
	var rendered bytes.Buffer
	if err := server.templates["teams.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
		t.Fatal(err)
	}
	if want, _ := os.ReadFile("testdata/teams-channel.html"); rendered.String() != string(want) {
		os.WriteFile("/tmp/teams-channel-go.html", rendered.Bytes(), 0o644)
		t.Fatal("the page differs from main's; wrote /tmp/teams-channel-go.html")
	}
}
