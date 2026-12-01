package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/registry"
	"github.com/samclement/swhurl-platform/v2/adapters/registry/registrytest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// Each argv reaches the same declaration and typed steps for both a fake-GitHub dry run and publication.
// The record effect keeps its report and states the same fact; review additionally renders the whole pinned tree.
func TestAppSettingReviewEffects(t *testing.T) {
	tree := parityTree(t)
	instance, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
	if err != nil {
		t.Fatal(err)
	}
	instance.Calls, instance.Allows = []string{"demo-caller"}, []string{"team:demo"}
	instance.Events = kernel.Events{Key: "UA7ZLBBXHVDXOTNNDGOPVWCXCH4OBVFBR7TQFRDUKWJ3NAZVV64DXEV4", Subscriptions: []string{"demo-shop.order"}}
	instance.Grants.Egress = []string{"old.example.test"}
	data, err := kernel.EncodeInstance(instance)
	if err != nil {
		t.Fatal(err)
	}
	tree["v2-records/demo-orders/staging/instance.json"] = string(data)
	tree["v2-records/demo-orders/staging/events.sops.yaml"] = "sops:\n"
	for _, test := range []struct {
		command string
		flags   []string
	}{
		{"scale", []string{"--replicas", "3"}},
		{"memory", []string{"--limit", "256"}},
		{"expose", []string{"--exposure", "authenticated-web"}},
		{"connect", []string{"--call", "billing"}},
		{"disconnect", []string{"--call", "demo-caller"}},
		{"subscribe", []string{"--event", "billing.charged"}},
		{"unsubscribe", []string{"--event", "demo-shop.order"}},
		{"allow", []string{"--name", "team:ops"}},
		{"disallow", []string{"--name", "team:demo"}},
		{"egress", []string{"--grant", "NEW.EXAMPLE.TEST.:443", "--drop-grant", "old.example.test"}},
		{"move", []string{"--team", "ops"}},
	} {
		t.Run(test.command, func(t *testing.T) {
			runReview := func(args []string) (int, string, string, *githubtest.PublisherFake) {
				source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
				publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
				status, out, diagnostic := changeRun(t, source, publisher, args...)
				return status, out, diagnostic, publisher
			}
			args := append([]string{"app", test.command, "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"}, test.flags...)
			var published *githubtest.PublisherFake
			for _, dry := range []bool{true, false} {
				one := append([]string{}, args...)
				if dry {
					one = append(one, "--dry-run")
				}
				status, out, diagnostic, publisher := runReview(one)
				if status != 0 || diagnostic != "" {
					t.Fatalf("status=%d: %s%s", status, out, diagnostic)
				}
				if dry {
					if len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 || !strings.Contains(out, "Dry run") {
						t.Fatalf("dry run wrote to GitHub: %+v\n%s", publisher, out)
					}
				} else {
					published = publisher
				}
			}
			if len(published.Pulls) != 1 || published.Commits[0].Parent != changeRevision || !strings.Contains(published.Commits[0].Message, "Requested-by: operator@example.test") {
				t.Fatalf("publication lost identity/base: %+v", published)
			}
			dir := t.TempDir()
			for path, body := range tree {
				writeParityFile(t, filepath.Join(dir, path), []byte(body))
			}
			recordArgs := append([]string{"app", test.command, "--app", "demo-orders", "--records", filepath.Join(dir, "v2-records"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--out", dir}, test.flags...)
			if test.command != "move" {
				recordArgs = append(recordArgs, "--env", "staging")
			}
			var out, diagnostic bytes.Buffer
			if status := run(recordArgs, &out, &diagnostic, os.ReadFile, files.Disk{}); status != 0 {
				t.Fatalf("record exited %d: %s", status, diagnostic.String())
			}
			var report appReport
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if test.command != "move" && (report.Kind != "v2-edit" || report.Before == report.After) {
				t.Fatalf("record report changed: %+v", report)
			}
			carried := publishedContents(t, published)
			paths := []string{"v2-records/demo-orders/staging/instance.json"}
			if test.command == "move" {
				paths = []string{"v2-records/demo-orders/app.json", "v2-apps/instances/demo-orders/staging/namespace.json", "v2-apps/instances/demo-orders/prod/namespace.json"}
			}
			for _, path := range paths {
				want, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(carried[path], want) {
					t.Errorf("record/review differ at %s:\n%s\nwant:\n%s", path, carried[path], want)
				}
			}
		})
	}
}

func publishedContents(t *testing.T, p *githubtest.PublisherFake) map[string][]byte {
	t.Helper()
	found := map[string][]byte{}
	i := 0
	for _, entry := range p.Trees[0].Entries {
		if entry.SHA != "" {
			found[entry.Path] = p.Blobs[i]
			i++
		}
	}
	return found
}

// Pins select the downloaded Git base and publication parent; they do not assert the current HEAD or instance ID.
func TestAppReviewBase(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		source, publisher := changeSources(t)
		base := changeRevision
		args := []string{"app", "scale", "--app", "demo-orders", "--env", "staging", "--replicas", "3", "--open-pr", "--requested-by", "operator@example.test"}
		wantReads := []string{"revision", "tarball"}
		if explicit {
			base = strings.Repeat("a", 40)
			source.Commit = base
			args = append(args, "--expect", base)
			wantReads = []string{"tarball"}
		}
		status, out, diagnostic := changeRun(t, source, publisher, args...)
		if status != 0 || !reflect.DeepEqual(source.Reads, wantReads) || len(publisher.Commits) != 1 || publisher.Commits[0].Parent != base {
			t.Fatalf("pin=%v status=%d reads=%v: %s%s", explicit, status, source.Reads, out, diagnostic)
		}
		for _, path := range []string{"v2-records/calls.json", "platform/egress/allocation.json"} {
			var provenance struct{ Revision string }
			if err := json.Unmarshal(publishedContents(t, publisher)[path], &provenance); err != nil || provenance.Revision != base {
				t.Fatalf("%s base=%s: %v", path, provenance.Revision, err)
			}
		}
	}
}

func TestAppReviewGuardsBeforeIO(t *testing.T) {
	valid := []string{"app", "scale", "--app", "demo-orders", "--env", "staging", "--replicas", "3", "--open-pr", "--requested-by", "operator@example.test"}
	for _, args := range [][]string{
		{"app", "move", "--app", "demo-orders", "--team", "ops", "--open-pr", "--requested-by", "operator@example.test"},
		{"app", "move", "--app", "demo-orders", "--env", "production", "--team", "ops", "--open-pr", "--requested-by", "operator@example.test"},
		{"app", "move", "--records", "ignored", "--app", "demo-orders", "--team", "ops", "--env", "staging", "--profile", "ignored", "--out", "ignored"},
		{"app", "scale", "--app", "demo-orders", "--env", "staging", "--replicas", "3", "--open-pr"},
		append(append([]string{}, valid[:len(valid)-1]...), " \nInjected: yes"),
		append(append([]string{}, valid[:len(valid)-1]...), "   "),
		append(append([]string{}, valid...), "--records", "ignored"),
		append(append([]string{}, valid...), "--out="),
		append(append([]string{}, valid...), "--profile", "ignored"),
		append(append([]string{}, valid...), "--calls", "ignored"),
		append(append([]string{}, valid...), "--egress", "ignored"),
		append(append([]string{}, valid...), "--expect="),
		append(append([]string{}, valid...), "--repository="),
		append(append([]string{}, valid...), "--revision", changeRevision),
		{"app", "scale", "--app", "demo-orders", "--env", "staging", "--replicas", "bad", "--open-pr", "--requested-by", "operator@example.test"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{readFile: func(string) ([]byte, error) { t.Fatal("read a file"); return nil, nil }, getenv: func(string) string { t.Fatal("read environment"); return "" }}
			if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 {
				t.Fatalf("status=%d out=%s diagnostic=%s", status, out.String(), diagnostic.String())
			}
		})
	}
}

// Every nonreviewable entry point gets the named effect refusal, even without its mandatory files or credentials.
func TestUnofferedReviewBeforeIO(t *testing.T) {
	for command := range commands() {
		args := append(strings.Fields(command), "--open-pr")
		r, _ := parse(args)
		if r.review != nil {
			continue
		}
		t.Run(command, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{readFile: func(string) ([]byte, error) { t.Fatal("read a file"); return nil, nil }, getenv: func(string) string { t.Fatal("read environment"); return "" }}
			status := runWith(args, &out, &diagnostic, c)
			want := "refused: effect/unoffered: " + command + " does not offer --open-pr\n"
			if strings.HasPrefix(command, "app flag ") {
				want = "refused: effect/unoffered: app flag writes the runtime store; review is not offered\n"
			}
			if status != 2 || out.Len() != 0 || diagnostic.String() != want {
				t.Fatalf("status=%d out=%q diagnostic=%q want=%q", status, out.String(), diagnostic.String(), want)
			}
		})
	}
}

func TestAppReviewFailuresWriteNothing(t *testing.T) {
	for _, test := range []struct {
		flags       []string
		sourceError bool
		want        string
	}{
		{[]string{"scale", "--replicas", "2"}, false, "already_set"},
		{[]string{"disconnect", "--call", "missing"}, false, "nothing_changed"},
		{[]string{"egress", "--drop-grant", "missing.example.test"}, false, "nothing_changed"},
		{[]string{"scale", "--replicas", "3"}, true, "fixture read failed"},
		{[]string{"scale", "--replicas", "3", "--expect", strings.Repeat("f", 40)}, false, "invalid tarball reference"},
	} {
		source, publisher := changeSources(t)
		if test.sourceError {
			source.Err = errors.New("fixture read failed")
		}
		args := append([]string{"app", test.flags[0], "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"}, test.flags[1:]...)
		status, _, diagnostic := changeRun(t, source, publisher, args...)
		if status != 2 || !strings.Contains(diagnostic, test.want) || len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 {
			t.Fatalf("%v status=%d: %s", test.flags, status, diagnostic)
		}
	}
	// Dropping the final declared host is a real edit, never a no-op or the profile's implicit grant.
	tree := changeTreeFiles(t)
	instance, _ := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
	instance.Grants.Egress = []string{"old.example.test"}
	data, err := kernel.EncodeInstance(instance)
	if err != nil {
		t.Fatal(err)
	}
	tree["v2-records/demo-orders/staging/instance.json"] = string(data)
	source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
	publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
	status, out, diagnostic := changeRun(t, source, publisher, "app", "egress", "--app", "demo-orders", "--env", "staging", "--drop-grant", "old.example.test", "--open-pr", "--requested-by", "operator@example.test")
	if status != 0 {
		t.Fatalf("drop last status=%d: %s%s", status, out, diagnostic)
	}
	written, err := kernel.DecodeInstance(publishedContents(t, publisher)["v2-records/demo-orders/staging/instance.json"])
	if err != nil || len(written.Grants.Egress) != 0 || !strings.Contains(publisher.Pulls[0].Body, "--drop-grant old.example.test") {
		t.Fatalf("last host not dropped: %+v %v", written.Grants, err)
	}
}

const changeRevision = "0123456789abcdef0123456789abcdef01234567"

const parityReviewed = "ghcr.io/samclement/demo-orders@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func changeTreeFiles(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"v2-records/demo-orders/staging/instance.json": string(fixture(t, "staging.json")),
		"v2-records/demo-orders/staging/release.json":  string(fixture(t, "r42.json")),
		"v2-records/demo-orders/app.json":              string(fixture(t, "app.json")),
		"v2-records/teams.json":                        `{"schemaVersion":1,"teams":{"demo":{"description":"demo"}}}`,
		"v2-records/calls.json":                        `{"kind":"v2-calls","version":1,"revision":"` + changeRevision + `","pairs":[]}`,
		"platform/egress/allocation.json":              `{"kind":"v2-egress","version":1,"revision":"` + changeRevision + `","instances":[]}`,
		"v2/testdata/profile.json":                     string(fixture(t, "profile.json")),
	}
}

func changeTarball(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var archive bytes.Buffer
	gzipped := gzip.NewWriter(&archive)
	written := tar.NewWriter(gzipped)
	for path, body := range files {
		header := &tar.Header{Name: "owner-repo-" + changeRevision[:7] + "/" + path, Mode: 0o755,
			Size: int64(len(body)), Typeflag: tar.TypeReg}
		if err := written.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := written.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipped.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func changeSources(t *testing.T) (*githubtest.ConsoleFake, *githubtest.PublisherFake) {
	t.Helper()
	source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, changeTreeFiles(t))}
	return source, githubtest.NewPublisher(githubtest.PublisherScenario())
}

func changeRun(t *testing.T, source *githubtest.ConsoleFake, publisher *githubtest.PublisherFake,
	args ...string) (int, string, string) {
	t.Helper()
	var stdout, diagnostic bytes.Buffer
	c := cli{readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: publisher,
		stdin: strings.NewReader(""),
		getenv: func(name string) string {
			switch name {
			case consoleTokenEnv:
				return "fixture-token"
			case consoleRepositoryEnv:
				return "owner/repo"
			}
			return ""
		}}
	status := runWith(args, &stdout, &diagnostic, c)
	return status, stdout.String(), diagnostic.String()
}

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

func writeParityFile(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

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

func TestOpenChangeAnswersThePullRequest(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		source, publisher := changeSources(t)
		var stdout, diagnostic bytes.Buffer
		c := cli{out: &stdout, diagnostic: &diagnostic, readFile: os.ReadFile, writer: files.Disk{},
			consoleSource: source, publisher: publisher, stdin: strings.NewReader(""),
			getenv: func(name string) string {
				return map[string]string{consoleTokenEnv: "fixture-token", consoleRepositoryEnv: "owner/repo"}[name]
			}}
		opened, status := c.openChange(&changeSpec{kind: "scale", app: "demo-orders", env: "staging",
			replicas: "3", requestedBy: "operator@example.test", dryRun: dryRun})
		want := githubtest.PublisherScenario().PullURL
		if dryRun {
			want = ""
		}
		if status != 0 || opened != want {
			t.Errorf("dry run %v: opened %q (%d), want %q: %s", dryRun, opened, status, want, &diagnostic)
		}
		// each typed step reports its one line, and no command's report reaches the job's log
		if !strings.Contains(stdout.String(), "demo-orders/staging replicas: ") ||
			!strings.Contains(stdout.String(), "render: ") || strings.Contains(stdout.String(), `"kind"`) {
			t.Errorf("dry run %v printed:\n%s", dryRun, &stdout)
		}
	}
}
