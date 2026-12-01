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
	"github.com/samclement/swhurl-platform/v2/adapters/registry"
	"github.com/samclement/swhurl-platform/v2/adapters/registry/registrytest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/provisioning"
)

func deployReviewArgs() []string {
	return []string{"app", "deploy", "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"}
}

func deployReviewImages() *registrytest.Fake {
	return registrytest.New(registrytest.Scenario{Tags: []string{newTag}, Images: map[string]registry.Image{newTag: deployedImage(newDigest, newCommit)}})
}

func deployReviewRun(t *testing.T, source *githubtest.ConsoleFake, publisher *githubtest.PublisherFake, images *registrytest.Fake, args ...string) (int, string, string) {
	t.Helper()
	var out, diagnostic bytes.Buffer
	c := cli{readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: publisher,
		registries: func(image string) (registry.Reader, error) {
			if image != "ghcr.io/samclement/demo-orders" {
				t.Fatalf("unexpected registry: %s", image)
			}
			return images, nil
		}, getenv: func(name string) string {
			if name == consoleTokenEnv {
				return "fixture-token"
			}
			if name == consoleRepositoryEnv {
				return "owner/repo"
			}
			return ""
		}}
	status := runWith(args, &out, &diagnostic, c)
	return status, out.String(), diagnostic.String()
}

func TestDeployReviewEffects(t *testing.T) {
	tree := parityTree(t)
	for _, explicit := range []bool{false, true} {
		for _, dry := range []bool{false, true} {
			base := changeRevision
			args := deployReviewArgs()
			if explicit {
				base = strings.Repeat("a", 40)
				args = append(args, "--expect", base)
			}
			if dry {
				args = append(args, "--dry-run")
			}
			source := &githubtest.ConsoleFake{Commit: base, Archive: changeTarball(t, tree)}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			images := deployReviewImages()
			status, out, diagnostic := deployReviewRun(t, source, publisher, images, args...)
			if status != 0 {
				t.Fatalf("explicit=%v dry=%v status=%d: %s%s", explicit, dry, status, out, diagnostic)
			}
			reads := "revision,tarball"
			if explicit {
				reads = "tarball"
			}
			if strings.Join(source.Reads, ",") != reads || images.TagCalls != 1 || strings.Join(images.Described, ",") != newTag {
				t.Fatalf("reads=%v registry=%+v", source.Reads, images)
			}
			if dry {
				if len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 || !strings.Contains(out, "Dry run") {
					t.Fatalf("dry run wrote: %+v %s", publisher, out)
				}
				continue
			}
			if len(publisher.Pulls) != 1 || publisher.Commits[0].Parent != base || !strings.Contains(publisher.Commits[0].Message, "Requested-by: operator@example.test") || !strings.Contains(publisher.Pulls[0].Body, "swhurl-v2 app deploy --instance v2-records/demo-orders/staging/instance.json") {
				t.Fatalf("lost identity/base/command: %+v", publisher)
			}
			if change, name, env, ok := console.ParseConsoleBranch(publisher.Refs[0].Name); !ok || change.Name != "deploy" || name != "demo-orders" || env != "staging" {
				t.Fatalf("unreadable deploy branch: %+v", publisher.Refs)
			}
			// Independently run the unchanged single-instance record entry point, then the shared render.
			dir := t.TempDir()
			for path, body := range tree {
				writeParityFile(t, filepath.Join(dir, path), []byte(body))
			}
			spec, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
			if err != nil {
				t.Fatal(err)
			}
			revision, err := spec.Revision()
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			recordArgs := []string{"app", "deploy", "--instance", filepath.Join(dir, "v2-records/demo-orders/staging/instance.json"), "--current-release", filepath.Join(dir, "v2-records/demo-orders/staging/release.json"), "--app", filepath.Join(dir, "v2-records/demo-orders/app.json"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--calls", filepath.Join(dir, "v2-records/calls.json"), "--egress", filepath.Join(dir, "platform/egress/allocation.json"), "--expect", string(revision), "--out", dir}
			if code := runWithRegistry(recordArgs, &stdout, &stderr, os.ReadFile, files.Disk{}, func(string) (registry.Reader, error) { return deployReviewImages(), nil }); code != 0 {
				t.Fatalf("record: %d %s", code, stderr.String())
			}
			var report deployDocument
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || !report.Changed {
				t.Fatalf("record report: %s %v", stdout.String(), err)
			}
			if _, err := provisioning.Render(console.WorkingCopy(dir), base, files.Disk{}); err != nil {
				t.Fatal(err)
			}
			carried := publishedContents(t, publisher)
			for path, body := range carried {
				if strings.Contains(path, "/prod/") || strings.Contains(path, "demo-caller/") {
					t.Fatalf("carried another instance: %s", path)
				}
				want, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil || !bytes.Equal(body, want) {
					t.Errorf("record/review differ at %s: %v", path, err)
				}
			}
			for _, path := range []string{"v2-records/demo-orders/staging/instance.json", "v2-records/demo-orders/staging/release.json"} {
				if _, ok := carried[path]; !ok {
					t.Errorf("missing %s", path)
				}
			}
		}
	}
}

func TestDeployReviewContextBeforeIO(t *testing.T) {
	cases := [][]string{}
	for _, flag := range []string{"--records=x", "--profile=x", "--out=x", "--calls=x", "--egress=x", "--instance=x", "--release=x", "--current-release=x", "--records=", "--profile=", "--out=", "--calls=", "--egress=", "--instance=", "--release=", "--current-release=", "--expect=", "--repository=", "--image=x", "--revision=x"} {
		cases = append(cases, append(deployReviewArgs(), flag))
	}
	for _, env := range []string{"prod", ""} {
		cases = append(cases, []string{"app", "deploy", "--app", "demo-orders", "--env", env, "--open-pr", "--requested-by", "operator@example.test"})
	}
	for _, identity := range []string{"", " ", "operator\nother", "operator\rother"} {
		cases = append(cases, []string{"app", "deploy", "--app", "demo-orders", "--env", "staging", "--open-pr", "--requested-by", identity})
	}
	cases = append(cases, []string{"app", "deploy", "--env", "staging", "--open-pr", "--requested-by", "operator@example.test"})
	for _, flag := range []string{"--requested-by=x", "--repository=", "--dry-run=false", "--env=staging", "--env="} {
		cases = append(cases, []string{"app", "deploy", "--instance=x", "--current-release=x", "--app=x", "--profile=x", "--expect=x", "--out=x", flag})
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{readFile: func(string) ([]byte, error) { t.Fatal("file I/O"); return nil, nil }, getenv: func(string) string { t.Fatal("environment I/O"); return "" }, registries: func(string) (registry.Reader, error) { t.Fatal("registry I/O"); return nil, nil }}
			if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 {
				t.Fatalf("status=%d %s%s", status, out.String(), diagnostic.String())
			}
		})
	}
}

func TestDeployReviewFailuresWriteNothing(t *testing.T) {
	for _, name := range []string{"noop", "reader", "registry", "tag", "metadata", "source", "pin", "missing", "folder", "token", "writer", "render", "publisher"} {
		t.Run(name, func(t *testing.T) {
			tree := parityTree(t)
			images := deployReviewImages()
			args := deployReviewArgs()
			want := ""
			switch name {
			case "noop":
				images.Images[newTag] = deployedImage("sha256:"+strings.Repeat("b", 64), newCommit)
				want = "nothing to propose"
			case "reader":
				want = "fixture registry setup failed"
			case "render":
				tree["v2-records/demo-orders/prod/instance.json"] = "{"
				want = "invalid:"
			case "registry":
				images.Fail = errors.New("fixture registry failed")
				want = "fixture registry failed"
			case "tag":
				images.Scenario.Tags = nil
				want = "no_tag_matches"
			case "metadata":
				image := images.Images[newTag]
				image.Labels = nil
				images.Images[newTag] = image
				want = "declaration"
			case "source":
				want = "fixture read failed"
			case "pin":
				args = append(args, "--expect", strings.Repeat("f", 40))
				want = "invalid tarball reference"
			case "missing":
				delete(tree, "v2-records/demo-orders/staging/release.json")
				want = "release"
			case "folder":
				tree["v2-records/demo-orders/staging/instance.json"] = strings.ReplaceAll(tree["v2-records/demo-orders/staging/instance.json"], "demo-orders", "wrong-app")
				want = "holds wrong-app/staging"
			case "token":
				want = "CONSOLE_TOKEN"
			case "writer":
				want = "fixture write failed"
			case "publisher":
				want = "refused by the fixture"
			}
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
			if name == "source" {
				source.Err = errors.New(want)
			}
			publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
			if name == "publisher" {
				publisher.FailAt = "basetree"
			}
			var out, diagnostic bytes.Buffer
			writer := files.Writer(files.Disk{})
			if name == "writer" {
				writer = &filestest.Fake{Fail: errors.New(want)}
			}
			c := cli{readFile: os.ReadFile, writer: writer, consoleSource: source, publisher: publisher, registries: func(string) (registry.Reader, error) {
				if name == "reader" {
					return nil, errors.New(want)
				}
				return images, nil
			}, getenv: func(key string) string {
				if key == consoleTokenEnv && name != "token" {
					return "fixture-token"
				}
				if key == consoleRepositoryEnv {
					return "owner/repo"
				}
				return ""
			}}
			status := runWith(args, &out, &diagnostic, c)
			if status == 0 || !strings.Contains(diagnostic.String(), want) || len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 {
				t.Fatalf("status=%d %s%s publisher=%+v", status, out.String(), diagnostic.String(), publisher)
			}
			if name == "render" && !strings.Contains(out.String(), "deploy: demo-orders/staging: image ") {
				t.Fatal("failed before reaching render")
			}
			if (name == "missing" || name == "folder" || name == "token" || name == "source" || name == "pin") && images.TagCalls != 0 {
				t.Fatalf("read registry before validating inputs")
			}
		})
	}
}
