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
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
)

// Both effects remove the same fixture instance; review uses the existing declaration, then renders the tree.
func TestRemoveReviewEffects(t *testing.T) {
	for _, env := range []string{"staging", "prod"} {
		t.Run(env, func(t *testing.T) {
			tree := parityTree(t)
			if env == "staging" {
				for path := range tree {
					if strings.Contains(path, "demo-orders/prod/") || strings.Contains(path, "demo-orders-prod.") {
						delete(tree, path)
					}
				}
				tree["platform/auth/kustomization.yaml"] = strings.Replace(tree["platform/auth/kustomization.yaml"], `,"swhurl-auth-demo-orders-prod.json"`, "", 1)
			}
			tree["clusters/home/kustomization.yaml"] = "resources:\n  - infra.yaml\n  - app-demo-caller-staging.json\n  - app-demo-orders-staging.json\n"
			if env == "prod" {
				tree["clusters/home/kustomization.yaml"] += "  - app-demo-orders-prod.json\n"
			}
			review := []string{"remove", "--app", "demo-orders", "--env", env, "--open-pr", "--requested-by", "operator@example.test", "--expect", changeRevision}
			legacy := []string{"change", "--kind", "remove", "--app", "demo-orders", "--env", env, "--requested-by", "operator@example.test", "--revision", changeRevision}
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
				oldStatus, oldOut, oldDiagnostic, oldPublisher := runReview(legacy)
				if status != 0 || oldStatus != 0 {
					t.Fatalf("status=%d/%d: %s%s / %s%s", status, oldStatus, out, diagnostic, oldOut, oldDiagnostic)
				}
				if got, want := parityTranscript(status, out, diagnostic, publisher), parityTranscript(oldStatus, oldOut, oldDiagnostic, oldPublisher); got != want {
					t.Fatalf("review differs:\n%s\nwant:\n%s", got, want)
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
			dir := t.TempDir()
			for path, body := range tree {
				writeParityFile(t, filepath.Join(dir, path), []byte(body))
			}
			var out, diagnostic bytes.Buffer
			args := []string{"remove", "--app", "demo-orders", "--env", env, "--records", filepath.Join(dir, "v2-records"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--calls", filepath.Join(dir, "v2-records/calls.json"), "--out", dir}
			if status := run(args, &out, &diagnostic, os.ReadFile, files.Disk{}); status != 0 {
				t.Fatalf("record status=%d: %s", status, diagnostic.String())
			}
			var report removeReport
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if report.Kind != "v2-remove" || len(report.Removed) == 0 {
				t.Fatalf("record report: %+v", report)
			}
			// Every record deletion is also carried as a deletion in the review, including last-environment app cleanup.
			for _, removed := range report.Removed {
				found := false
				for _, entry := range published.Trees[0].Entries {
					if entry.Path == removed.Path && entry.SHA == "" {
						found = true
					}
				}
				if !found {
					t.Errorf("review did not delete %s", removed.Path)
				}
				if _, err := os.Stat(filepath.Join(dir, removed.Path)); !os.IsNotExist(err) {
					t.Errorf("record retained %s: %v", removed.Path, err)
				}
			}
			_, appErr := os.Stat(filepath.Join(dir, "v2-records/demo-orders/app.json"))
			if env == "staging" && !os.IsNotExist(appErr) || env == "prod" && appErr != nil {
				t.Fatalf("last-environment app cleanup: env=%s err=%v", env, appErr)
			}
			if env == "prod" {
				path := "v2-records/demo-orders/staging/instance.json"
				retained, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil || string(retained) != tree[path] {
					t.Fatalf("retained environment changed: %v", err)
				}
			}
			carried := publishedContents(t, published)
			for _, path := range []string{"clusters/home/kustomization.yaml", "platform/auth/kustomization.yaml"} {
				want, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(carried[path], want) {
					t.Errorf("registration differs at %s: review=%s record=%s", path, carried[path], want)
				}
			}
		})
	}
}

func TestRemoveReviewRefusesBeforeIO(t *testing.T) {
	valid := []string{"remove", "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"}
	cases := [][]string{
		{"remove", "--app", "demo-orders", "--env", "staging", "--open-pr"},
		{"remove", "--app", "demo-orders", "--open-pr", "--requested-by", "operator@example.test"},
		{"remove", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"},
		{"remove", "--app", "demo-orders", "--env", "production", "--open-pr", "--requested-by", "operator@example.test"},
	}
	for _, flag := range []string{"--records=", "--profile=", "--calls=", "--out=", "--expect=", "--repository=", "--requested-by=", "--env=", "--revision=abc"} {
		cases = append(cases, append(append([]string{}, valid...), flag))
	}
	for _, identity := range []string{" ", "operator\nother", "operator\rother"} {
		cases = append(cases, []string{"remove", "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", identity})
	}
	for _, flag := range []string{"--requested-by=x", "--repository=", "--expect=", "--dry-run=false"} {
		cases = append(cases, []string{"remove", "--records=x", "--profile=x", "--calls=x", "--out=x", "--app=x", "--env=staging", flag})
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

func TestRemoveReviewFailuresWriteNothing(t *testing.T) {
	for _, test := range []struct {
		name, app, env, want string
		sourceError          bool
	}{
		{"dependency", "demo-orders", "staging", "called_by demo-caller", false},
		{"missing", "missing", "prod", "missing", false},
		{"source", "demo-orders", "prod", "fixture read failed", true},
		{"pin", "demo-orders", "prod", "invalid tarball reference", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, parityTree(t))}
			if test.name == "dependency" {
				tree := parityTree(t)
				tree["v2-records/calls.json"] = strings.Replace(emptyResolution, `"pairs":[]`, `"pairs":[{"caller":"demo-caller","callee":"demo-orders","environment":"staging","port":8080}]`, 1)
				source.Archive = changeTarball(t, tree)
			}
			if test.sourceError {
				source.Err = errors.New("fixture read failed")
			}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			args := []string{"remove", "--app", test.app, "--env", test.env, "--open-pr", "--requested-by", "operator@example.test"}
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

func TestRemoveReviewBase(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		base := changeRevision
		args := []string{"remove", "--app", "demo-orders", "--env", "prod", "--open-pr", "--requested-by", "operator@example.test"}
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
