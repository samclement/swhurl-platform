package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

func TestPromoteReviewEffects(t *testing.T) {
	tree := parityTree(t)
	review := []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test", "--expect", changeRevision}

	var published *githubtest.PublisherFake
	for _, dry := range []bool{true, false} {
		runReview := func(args []string) (int, string, string, *githubtest.PublisherFake) {
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			if dry {
				args = append(append([]string{}, args...), "--dry-run")
			}
			status, out, diagnostic := changeRun(t, source, publisher, args...)
			return status, out, diagnostic, publisher
		}
		status, out, diagnostic, publisher := runReview(review)
		if status != 0 || diagnostic != "" {
			t.Fatalf("status=%d: %s%s", status, out, diagnostic)
		}
		if dry {
			if len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 || !strings.Contains(out, "Dry run") {
				t.Fatalf("dry run wrote: %+v %s", publisher, out)
			}
		} else {
			published = publisher
		}
	}
	if len(published.Pulls) != 1 || published.Commits[0].Parent != changeRevision || !strings.Contains(published.Commits[0].Message, "Requested-by: operator@example.test") {
		t.Fatalf("lost identity/base: %+v", published)
	}
	// The default effect still names production and guards its instance revision, not the review's Git base.
	dir := t.TempDir()
	for path, body := range tree {
		writeParityFile(t, filepath.Join(dir, path), []byte(body))
	}
	prod, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/prod/instance.json"]))
	if err != nil {
		t.Fatal(err)
	}
	revision, err := prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	args := []string{"promote", "--app", "demo-orders", "--env", "prod", "--records", filepath.Join(dir, "v2-records"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--calls", filepath.Join(dir, "v2-records/calls.json"), "--egress", filepath.Join(dir, "platform/egress/allocation.json"), "--out", dir, "--expect", string(revision)}
	if status := run(args, &out, &diagnostic, os.ReadFile, files.Disk{}); status != 0 {
		t.Fatalf("record exited %d: %s", status, diagnostic.String())
	}
	var report promoteDocument
	if err := json.Unmarshal(out.Bytes(), &report); err != nil || report.Kind != promoteKind || report.Version != 1 || report.Environment != "prod" || !report.Changed {
		t.Fatalf("record report changed: %+v %v", report, err)
	}
	carried := publishedContents(t, published)
	for path, body := range carried {
		if strings.HasPrefix(path, "v2-records/demo-orders/prod/") || strings.HasPrefix(path, "v2-apps/instances/demo-orders/prod/") {
			want, err := os.ReadFile(filepath.Join(dir, path))
			if err != nil || !bytes.Equal(body, want) {
				t.Errorf("record/review differ at %s: %v\n%s\nwant:\n%s", path, err, body, want)
			}
		}
	}
	for path, before := range tree {
		if strings.HasPrefix(path, "v2-records/demo-orders/staging/") {
			if _, changed := carried[path]; changed {
				t.Errorf("review changed staging: %s", path)
			}
			after, err := os.ReadFile(filepath.Join(dir, path))
			if err != nil || string(after) != before {
				t.Errorf("record changed staging: %s: %v", path, err)
			}
		}
	}
}

func TestPromoteReviewGuardsBeforeIO(t *testing.T) {
	valid := []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"}
	cases := [][]string{
		{"promote", "--app", "demo-orders", "--env", "prod", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"},
		{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr"},
		{"promote", "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"},
		{"promote", "--app", "demo-orders", "--env", "staging", "--image=", "--open-pr", "--requested-by", "operator@example.test"},
		{"promote", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"},
		{"promote", "--app", "demo-orders", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"},
	}
	for _, flag := range []string{"--records=", "--profile=", "--calls=", "--egress=", "--out=", "--expect=", "--repository=", "--requested-by=", "--env=", "--image=", "--revision=abc"} {
		cases = append(cases, append(append([]string{}, valid...), flag))
	}
	for _, identity := range []string{" ", "operator\nother", "operator\rother"} {
		cases = append(cases, []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", identity})
	}
	for _, flag := range []string{"--requested-by=x", "--repository=", "--image=", "--dry-run=false"} {
		cases = append(cases, []string{"promote", "--records=x", "--profile=x", "--out=x", "--app=x", "--env=prod", "--expect=x", flag})
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{readFile: func(string) ([]byte, error) { t.Fatal("file I/O"); return nil, nil }, getenv: func(string) string { t.Fatal("environment I/O"); return "" }}
			if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 {
				t.Fatalf("status=%d out=%s diagnostic=%s", status, out.String(), diagnostic.String())
			}
		})
	}
}

func TestPromoteReviewFailuresWriteNothing(t *testing.T) {
	for _, test := range []struct{ name, want string }{
		{"stale", "stale_review: staging selects " + parityReviewed},
		{"invalid", "image"},
		{"source", "fixture read failed"},
		{"pin", "invalid tarball reference"},
		{"missing", "io: release: cannot read input file"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, parityTree(t))}
			image, app := parityReviewed, "demo-orders"
			if test.name == "stale" {
				image = strings.ReplaceAll(parityReviewed, "bbbb", "aaaa")
			}
			if test.name == "invalid" {
				image = "not-an-image"
			}
			if test.name == "missing" {
				app = "missing"
			}
			if test.name == "source" {
				source.Err = errors.New("fixture read failed")
			}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			args := []string{"promote", "--app", app, "--env", "staging", "--image", image, "--open-pr", "--requested-by", "operator@example.test"}
			if test.name == "pin" {
				args = append(args, "--expect", strings.Repeat("f", 40))
			}
			status, _, diagnostic := changeRun(t, source, publisher, args...)
			if status != 2 || !strings.Contains(diagnostic, test.want) || len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 {
				t.Fatalf("status=%d: %s publisher=%+v", status, diagnostic, publisher)
			}
		})
	}
}

func TestPromoteReviewBase(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		base := changeRevision
		args := []string{"promote", "--app", "demo-orders", "--env", "staging", "--image", parityReviewed, "--open-pr", "--requested-by", "operator@example.test"}
		if explicit {
			base = strings.Repeat("a", 40)
			args = append(args, "--expect", base)
		}
		tree := parityTree(t)
		source := &githubtest.ConsoleFake{Commit: base, Archive: changeTarball(t, tree)}
		publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
		status, out, diagnostic := changeRun(t, source, publisher, args...)
		wantReads := "revision,tarball"
		if explicit {
			wantReads = "tarball"
		}
		if status != 0 || strings.Join(source.Reads, ",") != wantReads || len(publisher.Commits) != 1 || publisher.Commits[0].Parent != base {
			t.Fatalf("explicit=%v status=%d reads=%v: %s%s", explicit, status, source.Reads, out, diagnostic)
		}
		for _, path := range []string{"v2-records/calls.json", "platform/egress/allocation.json"} {
			var provenance struct{ Revision string }
			body, changed := publishedContents(t, publisher)[path]
			if !changed {
				body = []byte(tree[path])
			}
			if err := json.Unmarshal(body, &provenance); err != nil || provenance.Revision != base {
				t.Fatalf("%s base=%s: %v", path, provenance.Revision, err)
			}
		}
	}
}

// The review executor accepts a first-production step; constructing that step from an absent target is console's job.
func TestPromoteStepCreatesFirstProduction(t *testing.T) {
	root := promoteTree(t)
	if err := os.RemoveAll(filepath.Join(root, recordsFixture, "prod")); err != nil {
		t.Fatal(err)
	}
	writer, encrypter := filestest.New(), sopstest.New()
	c := cli{writer: writer, encrypter: encrypter, seed: func() ([32]byte, error) { return [32]byte{3}, nil }}
	summary, err := c.runStep(console.PromoteStep{App: recordsFixture, Env: "prod"},
		files.Checkout{Root: t.TempDir(), Records: root, Profile: "../../testdata/profile.json"}, changeRevision)
	if err != nil || !strings.Contains(summary, "created production selecting") {
		t.Fatalf("first promotion step: %s %v", summary, err)
	}
	instance, err := kernel.DecodeInstance(writer.Contents["v2-records/demo-orders/prod/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	if instance.Events.Key != kernel.NewUserKey([32]byte{3}).Public || len(encrypter.Calls) != 1 {
		t.Fatalf("step did not supply a fresh identity: key=%s encryptions=%d", instance.Events.Key, len(encrypter.Calls))
	}
	if !bytes.Equal(writer.Contents["v2-records/demo-orders/prod/events.sops.yaml"], encrypter.Output) {
		t.Fatal("step did not write the encrypted production seed")
	}
}
