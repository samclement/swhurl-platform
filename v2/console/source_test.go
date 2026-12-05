package console_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/pages"

	"github.com/samclement/swhurl-platform/v2/console"
)

// Only the paths a page may show are kept, a path that leaves the tree is refused and a link is never read.
func TestFilterTarball(t *testing.T) {
	files, err := console.FilterTarball(archive(map[string]string{
		"v2-records/web/staging/instance.json":           `{"kind":"instance"}`,
		"v2-records/teams.json":                          `{"teams":{}}`,
		"v2-records/web/staging/release.json":            `{"kind":"release"}`,
		"v2-apps/instances/web/staging/helmrelease.json": `{"kind":"HelmRelease"}`,
		"v2-apps/instances/web/staging/offers/api.json":  `{"openapi":"3"}`,
		"v2-apps/instances/web/staging/deployment.json":  `{"kind":"Deployment"}`,
		"v2/testdata/profile.json":                       `{"kind":"profile"}`,
		"platform/egress/allocation.json":                `{"kind":"allocation"}`,
		"docs/notes.md":                                  "not a page's file",
		"v2-records/web/staging/link.json/":              "",
	}), true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"platform/egress/allocation.json", "v2-apps/instances/web/staging/helmrelease.json",
		"v2-apps/instances/web/staging/offers/api.json", "v2-records/teams.json", "v2-records/web/staging/instance.json",
		"v2-records/web/staging/release.json", "v2/testdata/profile.json"}
	got := make([]string, 0, len(files))
	for file := range files {
		got = append(got, file)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("filtered = %q, want %q", got, want)
	}
	if _, err := console.FilterTarball(archive(map[string]string{"../escape": "x"}), true); err == nil {
		t.Fatal("a path leaving the tree was accepted")
	}
}

// A commit's tree is read once and kept; the oldest goes when the bound is reached, and a failed read is not kept.
func TestBundle(t *testing.T) {
	source := &source{revision: "a", trees: map[string]map[string][]byte{"a": {"a": {}}, "b": {"b": {}}}}
	bundle := &console.Bundle{Source: source, Max: 1}
	if revision, err := bundle.Revision(context.Background()); err != nil || revision != "a" {
		t.Fatalf("revision = %q, %v", revision, err)
	}
	for range 2 {
		if _, err := bundle.Tree(context.Background(), "a"); err != nil {
			t.Fatal(err)
		}
	}
	if len(source.reads) != 1 {
		t.Fatalf("the tree was read %d times", len(source.reads))
	}
	if _, err := bundle.Tree(context.Background(), "b"); err != nil {
		t.Fatal(err)
	}
	_, _ = bundle.Tree(context.Background(), "a")
	if len(source.reads) != 3 {
		t.Fatalf("the bound did not evict the oldest: %q", source.reads)
	}
	source.err = errors.New("GitHub is away")
	if _, err := bundle.Tree(context.Background(), "c"); err == nil {
		t.Fatal("a failed read was answered")
	}
	source.err = nil
	if _, err := bundle.Tree(context.Background(), "c"); err != nil {
		t.Fatal(err)
	}
}

// A complete preview keeps both copies of offers and production's generated files, not credentials or other trees.
func TestFilterTarballPromotion(t *testing.T) {
	keep := map[string]string{
		"v2-records/web/app.json":              `{"kind":"app"}`,
		"v2-records/web/staging/instance.json": `{"env":"staging"}`,
		"v2-records/web/prod/release.json":     `{"env":"prod"}`,
	}
	for _, root := range []string{"v2-records", "v2-apps/instances"} {
		for _, env := range []string{"staging", "prod"} {
			folder := root + "/web/" + env + "/offers/"
			keep[folder+"openapi.json"] = `{"openapi":"3.1.0","paths":{}}`
			keep[folder+"asyncapi.yaml"] = "asyncapi: 3.0.0\nchannels: {}\n"
			keep[folder+"flags.json"] = `{"flags":[]}`
		}
	}
	for _, name := range []string{"namespace.json", "helmrelease.json", "resourcequota.json", "networkpolicy.json",
		"ingress.json", "callers.json", "stream.json", "consumer-api-created.json", "backup-secret.json",
		"backup-cronjob.json", "backup-networkpolicy.json", "kustomization.yaml"} {
		keep["v2-apps/instances/web/prod/"+name] = "{\n  \"generated\": \"" + name + "\"\n}\n"
	}
	keep["clusters/home/app-web-prod.json"] = `{"kind":"Kustomization"}`
	skip := []string{
		"v2-records/web/prod/events.sops.yaml", "v2-records/web/prod/asyncapi.yaml",
		"v2-records/web/prod/offers/notes.yaml", "v2-records/web/prod/offers/nested/asyncapi.yaml",
		"v2-apps/instances/web/prod/events.sops.yaml", "v2-apps/instances/web/prod/notes.json",
		"v2-apps/instances/web/prod/nested/namespace.json", "v2-apps/instances/web/prod/ingress.json/",
		"v2-apps/instances/web/staging/networkpolicy.json", "v2-apps/instances/web/staging/kustomization.yaml",
		"v2-apps/instances/web/production/namespace.json", "clusters/home/app-web-staging.json",
		"clusters/home/nested/app-web-prod.json", "clusters/home/flux-system/app-web-prod.json",
		"clusters/home/kustomization.yaml", "platform/nats/users.yaml", "docs/notes.md",
	}
	entries := map[string]string{}
	for path, body := range keep {
		entries[path] = body
	}
	for _, path := range skip {
		entries[path] = "not preview evidence"
	}
	tree, err := console.FilterTarball(archive(entries), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != len(keep) {
		t.Fatalf("kept %d paths, want %d", len(tree), len(keep))
	}
	for path, body := range keep {
		if string(tree[path]) != body {
			t.Errorf("missing or changed bytes: %s", path)
		}
	}
	for _, path := range skip {
		if _, found := tree[path]; found {
			t.Errorf("kept unrelated path: %s", path)
		}
	}
}

// Offers and generated output come from the requested archive; a later commit cannot fill absent production.
func TestBundlePromotionPinnedTree(t *testing.T) {
	const offer = "v2-records/web/staging/offers/asyncapi.yaml"
	const compiled = "v2-apps/instances/web/prod/networkpolicy.json"
	const events = `asyncapi: 3.0.0
channels: {created: {address: created}}
operations: {sendCreated: {action: send, channel: {$ref: '#/channels/created'}}}
`
	fake := &githubtest.ConsoleFake{Commit: "a", Archive: archive(map[string]string{
		offer: events,
		"v2-apps/instances/web/staging/offers/asyncapi.yaml": events,
		compiled: `{"revision":"a"}`,
	})}
	bundle := &console.Bundle{Source: console.SourceOf{Console: fake, Repository: "owner/repo", Token: "tok"}}
	revision, err := bundle.Revision(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tree, err := bundle.Tree(context.Background(), revision)
	if err != nil || len(tree[offer]) == 0 || string(tree[compiled]) != `{"revision":"a"}` {
		t.Fatalf("incomplete pinned tree: %v, %v", tree, err)
	}
	rows := []pages.AppRow{{Instance: pages.Instance{App: "web", Env: "staging"}}}
	if got := console.Offers(tree, rows, "staging")["web"]; got.Problem != "" || len(got.Events) != 1 || got.Events[0].Name != "created" {
		t.Fatalf("unreadable pinned offer: %+v", got)
	}
	fake.Commit, fake.Archive = "b", archive(map[string]string{offer: "asyncapi: 3.0.0\nchannels: {}\n"})
	old, err := bundle.Tree(context.Background(), revision)
	if err != nil || string(old[compiled]) != `{"revision":"a"}` || string(old[offer]) != events {
		t.Fatalf("cached revision changed: %v, %v", old, err)
	}
	fresh, err := bundle.Tree(context.Background(), "b")
	if err != nil || len(fresh) != 1 || len(fresh[offer]) == 0 {
		t.Fatalf("absent production was not preserved: %v, %v", fresh, err)
	}
	if _, err := bundle.Tree(context.Background(), "missing"); err == nil {
		t.Fatal("an unavailable commit became an absent production")
	}
	if !slices.Equal(fake.Reads, []string{"revision", "tarball", "tarball", "tarball"}) {
		t.Fatalf("unexpected reads: %q", fake.Reads)
	}
}
