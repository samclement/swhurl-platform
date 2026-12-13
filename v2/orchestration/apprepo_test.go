package orchestration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/git/gittest"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/registry"
	"github.com/samclement/swhurl-platform/v2/adapters/registry/registrytest"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

const (
	appRevision = "c28c7a0d1b08353f5238a150ef6950efe287077b"
	appHead     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	appCommit   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	appDigest   = "sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
	appShort    = "bbbbbbb"
)

// appContract is the stack catalogue in miniature: one stack and one type, as v2/contract/stacks.json states them.
const appContract = `{"kind":"platform-stacks","version":1,"copier":"copier@9.18.2",
 "stacks":{"typescript":{"repository":"samclement/swhurl-app-template-typescript","revision":"` + appRevision + `","description":"Node and TypeScript."}},
 "types":{"web-app":{"title":"Web app","text":"A site people use.","stacks":["typescript"],
   "answers":{"kind":"web","database":"sqlite","api":"openapi","frontend":"vite"},"exposure":"authenticated-web"},
  "worker":{"title":"Worker","text":"No web address.","stacks":["typescript"],
   "answers":{"kind":"worker","database":"none","api":"none"},"exposure":"private"}}}`

// appFixture fakes remote effects but uses the real selection, renderer and scratch output.
type appFixture struct {
	inputs orchestration.AppRepoInputs
	source *gittest.TemplateFake
	repos  *githubtest.RepositoryFake
	images *registrytest.Fake
	now    time.Time
	notes  []string
}

func newAppFixture(t *testing.T) *appFixture {
	t.Helper()
	f := &appFixture{now: time.Unix(0, 0), source: &gittest.TemplateFake{Commit: appRevision, Source: []appsrules.TemplateFile{
		{Path: "README.md.tmpl", Data: []byte("# [[ .AppName ]]\n[[ .Description ]]\n[[ .Kind ]] [[ .Database ]] [[ .API ]] [[ .Frontend ]]\n")},
		{Path: "bin/start", Data: []byte("#!/bin/sh\n"), Executable: true},
		{Path: "data.bin", Data: []byte{0, 1, 0xff}},
	}},
		repos: githubtest.NewRepository(githubtest.RepositoryFixture{Repository: "samclement/notes",
			Missing: "samclement/taken", CreatedURL: "https://github.com/samclement/notes",
			Head: appHead, Commit: appCommit}),
		images: registrytest.New(publishedScenario("1-"+appShort, appDigest))}
	f.repos.Existing = nil
	f.inputs = orchestration.AppRepoInputs{
		Name: "notes", Type: "web-app", Description: "Notes", Owner: "samclement",
		Identity: "sam@swhurl.com",
		Team:     "platform", Contract: []byte(appContract),
		Work: t.TempDir(), ReposToken: "repos-token", HookToken: "hook-token", HookHost: "flux-webhook.example.test",
		Templates: f.source, Repos: f.repos,
		Images: func(string) (registry.Reader, error) { return f.images, nil },
		Now:    func() time.Time { return f.now },
		Sleep:  func(d time.Duration) { f.now = f.now.Add(d) },
		Note:   func(line string) { f.notes = append(f.notes, line) },
	}
	return f
}

// publishedScenario is a registry holding one tag that resolves to one digest.
func publishedScenario(tag, digest string) registrytest.Scenario {
	return registrytest.Scenario{Tags: []string{tag},
		Images:  map[string]registry.Image{tag: {Digest: digest, MediaType: "application/vnd.oci.image.manifest.v1+json"}},
		Missing: "no-such-tag"}
}

func (f *appFixture) run(t *testing.T) orchestration.AppRepository {
	t.Helper()
	found, err := orchestration.AppRepo(context.Background(), f.inputs)
	if err != nil {
		t.Fatalf("app repo: %v", err)
	}
	return found
}

func (f *appFixture) refused(t *testing.T, contains string) {
	t.Helper()
	_, err := orchestration.AppRepo(context.Background(), f.inputs)
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Fatalf("refusal = %v, want %q", err, contains)
	}
}

func TestAppRepoRendersCreatesPushesAndWaitsForTheAppsOwnImage(t *testing.T) {
	f := newAppFixture(t)
	found := f.run(t)
	if found.Image != "ghcr.io/samclement/notes:1-"+appShort || found.Digest != appDigest {
		t.Fatalf("image = %q", found.Image)
	}
	if len(f.repos.Created) != 1 || f.repos.Created[0].Name != "notes" ||
		f.repos.Created[0].Description != "Notes" {
		t.Fatalf("created = %#v", f.repos.Created)
	}
	if len(f.source.Pins) != 1 || f.source.Pins[0] != "samclement/swhurl-app-template-typescript@"+appRevision {
		t.Fatalf("acquired %+v", f.source)
	}
	want := []github.NewFile{
		{Path: ".copier-answers.yml", Body: []byte("_commit: " + appRevision + "\nkind: web\ndatabase: sqlite\napi: openapi\nfrontend: vite\n")},
		{Path: "README.md", Body: []byte("# notes\nNotes\nweb sqlite openapi vite\n")},
		{Path: "bin/start", Body: []byte("#!/bin/sh\n"), Executable: true},
		{Path: "data.bin", Body: []byte{0, 1, 0xff}},
	}
	if len(f.repos.Firsts) != 1 || !reflect.DeepEqual(f.repos.Firsts[0].Files, want) || f.repos.Firsts[0].Parent != appHead {
		t.Fatalf("first commit = %#v, want %+v", f.repos.Firsts, want)
	}
	for _, file := range want {
		path := filepath.Join(f.inputs.Work, "rendered", file.Path)
		info, err := os.Stat(path)
		if err != nil || (info.Mode()&0o100 != 0) != file.Executable {
			t.Fatalf("staged mode for %q: %v, %v", file.Path, info, err)
		}
		if body, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(body, file.Body) {
			t.Fatalf("staged bytes for %q: %q, %v", file.Path, body, err)
		}
	}
	if hook := f.repos.NewHooks[0]; hook.Secret != "hook-token" || !strings.HasPrefix(hook.URL, "https://flux-webhook.example.test/hook/") ||
		strings.Join(hook.Events, ",") != "package,registry_package" {
		t.Fatalf("hook = %#v", hook)
	}
	for _, wanted := range []string{"Created https://github.com/samclement/notes", "Added the image webhook", "Published "} {
		if !containsLine(f.notes, wanted) {
			t.Errorf("no line %q in %q", wanted, f.notes)
		}
	}
}

func containsLine(lines []string, wanted string) bool {
	for _, line := range lines {
		if strings.Contains(line, wanted) {
			return true
		}
	}
	return false
}

func TestAppRepoUsesTheAppsOwnImageNotTheTemplateSeed(t *testing.T) {
	f := newAppFixture(t)
	f.images = registrytest.New(registrytest.Scenario{Tags: []string{"0-" + appShort, "1-" + appShort},
		Images: map[string]registry.Image{
			"0-" + appShort: {Digest: appDigest, MediaType: "application/vnd.oci.image.manifest.v1+json"},
			"1-" + appShort: {Digest: appDigest, MediaType: "application/vnd.oci.image.manifest.v1+json"},
		}})
	f.inputs.Images = func(string) (registry.Reader, error) { return f.images, nil }
	if found := f.run(t); found.Image != "ghcr.io/samclement/notes:1-"+appShort || found.Digest != appDigest {
		t.Fatalf("image = %q", found.Image)
	}
}

func TestAppRepoRefusesWhenOnlyTheTemplateSeedIsPublished(t *testing.T) {
	f := newAppFixture(t)
	f.images = registrytest.New(publishedScenario("0-"+appShort, appDigest))
	f.inputs.Images = func(string) (registry.Reader, error) { return f.images, nil }
	f.refused(t, "no image after 10 minutes")
	if containsLine(f.notes, "Published ") {
		t.Fatalf("the seed was published as the app's image: %q", f.notes)
	}
}

func TestAppRepoRefusesATakenNameBeforeAnythingIsRendered(t *testing.T) {
	f := newAppFixture(t)
	f.repos.Existing = []string{"samclement/notes"}
	f.refused(t, "already exists on GitHub")
	if len(f.source.Pins) != 0 || len(f.repos.Created) != 0 {
		t.Fatalf("a taken name rendered %#v and created %#v", len(f.source.Pins), f.repos.Created)
	}
}

func TestAppRepoResumeFindsTheRepositoryAndWritesNothingToIt(t *testing.T) {
	f := newAppFixture(t)
	f.repos.Existing = []string{"samclement/notes"}
	f.images = registrytest.New(publishedScenario("1-aaaaaaa", appDigest))
	f.inputs.Images = func(string) (registry.Reader, error) { return f.images, nil }
	f.inputs.Resume = true
	f.source.Err = errors.New("the original template cannot be read")
	if found := f.run(t); found.Image == "" {
		t.Fatal("no image")
	}
	if len(f.source.Pins) != 0 || len(f.repos.Created) != 0 || len(f.repos.Firsts) != 0 || len(f.repos.NewHooks) != 0 {
		t.Fatalf("a resume wrote: %#v %#v", f.repos.Created, f.repos.Firsts)
	}
	if _, err := os.Stat(filepath.Join(f.inputs.Work, "rendered")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("resume prepared scratch output: %v", err)
	}
	if !containsLine(f.notes, "exists; its newest commit is "+"aaaaaaa") {
		t.Fatalf("notes = %q", f.notes)
	}
}

func TestAppRepoResumeRefusesARepositoryAnEarlierJobNeverCreated(t *testing.T) {
	f := newAppFixture(t)
	f.inputs.Resume = true
	f.refused(t, "does not exist on GitHub")
}

func TestAppRepoPreparationFailuresMakeNoGitHubWrites(t *testing.T) {
	for _, test := range []struct {
		name, want string
		arrange    func(*testing.T, *appFixture)
	}{
		{"acquire failed", "fetch unavailable", func(_ *testing.T, f *appFixture) { f.source.Err = errors.New("fetch unavailable") }},
		{"wrong pin", "does not match", func(_ *testing.T, f *appFixture) {
			f.source.Commit = appHead
			f.source.Source = []appsrules.TemplateFile{{Path: "bad.tmpl", Data: []byte("[[ broken")}}
		}},
		{"invalid answer", "unsupported type answer", func(_ *testing.T, f *appFixture) {
			f.inputs.Contract = []byte(strings.Replace(appContract, `"vite"`, `"legacy"`, 1))
		}},
		{"broken render", "can't evaluate field", func(_ *testing.T, f *appFixture) {
			f.source.Source[0].Data = []byte("[[ .NotAnAnswer ]]")
		}},
		{"source limit", "source exceeds byte limit", func(_ *testing.T, f *appFixture) {
			f.source.Source[0].Data = make([]byte, appsrules.MaxTemplateBytes+1)
		}},
		{"render limit", "rendered output exceeds byte limit", func(_ *testing.T, f *appFixture) {
			f.source.Source[0].Data = []byte(strings.Repeat("[[ .Description ]]", 50000))
			f.inputs.Description = strings.Repeat("d", 200)
		}},
		{"provenance exceeds combined limit", "rendered tree with provenance exceeds byte limit", func(_ *testing.T, f *appFixture) {
			f.source.Source = []appsrules.TemplateFile{{Path: "data.bin", Data: make([]byte, appsrules.MaxTemplateBytes)}}
		}},
		{"scratch failure", "could not stage template output", func(t *testing.T, f *appFixture) {
			if err := os.Mkdir(filepath.Join(f.inputs.Work, "rendered"), 0o700); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newAppFixture(t)
			test.arrange(t, f)
			f.refused(t, test.want)
			f.noWrites(t)
		})
	}
}

func TestAppRepoPreflightsFirstCommitPathsBeforeWriting(t *testing.T) {
	f := newAppFixture(t)
	f.source.Source = append(f.source.Source, appsrules.TemplateFile{Path: "a..b.tmpl"})
	_, err := orchestration.AppRepo(t.Context(), f.inputs)
	f.noWrites(t)
	if err == nil || !strings.Contains(err.Error(), `invalid commit: unsafe file path "a..b"`) {
		t.Fatalf("expected a first-commit path refusal for the rendered path, got %v", err)
	}
}

func TestAppRepoRefusesTemplateOwnedProvenance(t *testing.T) {
	for _, path := range []string{".copier-answers.yml", ".copier-answers.yml.tmpl", ".Copier-Answers.YML", ".COPIER-ANSWERS.YML/nested"} {
		t.Run(path, func(t *testing.T) {
			f := newAppFixture(t)
			f.source.Source = append(f.source.Source, appsrules.TemplateFile{Path: path})
			f.refused(t, "reserved for source provenance")
			f.noWrites(t)
		})
	}
}

func (f *appFixture) noWrites(t *testing.T) {
	t.Helper()
	if len(f.repos.Created)+len(f.repos.Firsts)+len(f.repos.NewHooks)+len(f.repos.Updated) != 0 {
		t.Fatalf("unexpected writes: %+v", f.repos)
	}
}

func TestAppRepoRefusesASettingWithoutATeam(t *testing.T) {
	f := newAppFixture(t)
	f.inputs.Team = ""
	f.refused(t, "needs its team")
}

func TestAppRepoRefusesANameThatIsNotADNSLabel(t *testing.T) {
	for _, name := range []string{"", "Notes", "-notes", "notes-", strings.Repeat("a", 41)} {
		f := newAppFixture(t)
		f.inputs.Name = name
		f.refused(t, "name")
	}
	f := newAppFixture(t)
	f.inputs.Name = "notify"
	f.refused(t, "reserved for the platform notification service")
}

func TestAppRepoRefusesATypeOrStackTheCatalogueDoesNotState(t *testing.T) {
	f := newAppFixture(t)
	f.inputs.Type = "job"
	f.refused(t, "type must be one of")
	f = newAppFixture(t)
	f.inputs.Stack = "kotlin"
	f.refused(t, "stack must be one of")
}

func TestAppRepoDryRunWritesNothingToGitHub(t *testing.T) {
	f := newAppFixture(t)
	f.inputs.DryRun = true
	if found := f.run(t); found.Repository != "samclement/notes" {
		t.Fatalf("found = %#v", found)
	}
	if len(f.source.Pins) != 0 || len(f.repos.Created) != 0 || len(f.repos.Firsts) != 0 || len(f.repos.NewHooks) != 0 {
		t.Fatal("a dry run wrote to GitHub")
	}
	if !containsLine(f.notes, "Plan (app-repo samclement/notes)") {
		t.Fatalf("notes = %q", f.notes)
	}
}

func TestAppRepoWaitsForTheInitialCommitGitHubMakes(t *testing.T) {
	f := newAppFixture(t)
	f.repos.HeadMissing = 2
	f.run(t)
	if f.repos.HeadCalls != 3 {
		t.Fatalf("head reads = %d", f.repos.HeadCalls)
	}
}

func TestAppRepoRefusesWhenNoImageAppears(t *testing.T) {
	f := newAppFixture(t)
	f.images = registrytest.New(registrytest.Scenario{Missing: "none"})
	f.inputs.Images = func(string) (registry.Reader, error) { return f.images, nil }
	f.refused(t, "no image after 10 minutes: see https://github.com/samclement/notes/actions")
}

func TestAppRepoAClosedWebhookIsAWarningNotAFailure(t *testing.T) {
	f := newAppFixture(t)
	f.repos.FailAt = "createhook"
	if found := f.run(t); found.Image == "" {
		t.Fatal("no image")
	}
	if !containsLine(f.notes, "Warning: no image webhook") {
		t.Fatalf("notes = %q", f.notes)
	}
}
