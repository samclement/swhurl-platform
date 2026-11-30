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

func TestCreateReviewEffects(t *testing.T) {
	for _, exposure := range []string{"", "authenticated-web"} {
		t.Run("exposure="+exposure, func(t *testing.T) {
			inputs := []string{"--app", "example", "--team", "demo", "--image", createRepo + ":" + createTag}
			if exposure != "" {
				inputs = append(inputs, "--exposure", exposure)
			}
			review := append([]string{"create", "--open-pr", "--requested-by", "operator@example.test"}, inputs...)
			legacy := append([]string{"change", "--kind", "new", "--env", "staging", "--requested-by", "operator@example.test"}, inputs...)
			var published *githubtest.PublisherFake
			for _, dry := range []bool{true, false} {
				one, old := append([]string{}, review...), append([]string{}, legacy...)
				if dry {
					one, old = append(one, "--dry-run"), append(old, "--dry-run")
				}
				status, out, diagnostic, _, publisher := parityRun(t, one...)
				oldStatus, oldOut, oldDiagnostic, _, oldPublisher := parityRun(t, old...)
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
			// Record mode still writes records only; its explicit next render matches review's typed render step.
			status, out, diagnostic, writer, _ := createCommand(t, append(append([]string{}, inputs...), "--profile", "../../testdata/profile.json"))
			if status != 0 {
				t.Fatalf("record exited %d: %s", status, diagnostic)
			}
			var report createDocument
			if err := json.Unmarshal([]byte(out), &report); err != nil || report.Kind != "v2-create" || report.Version != 1 || report.Environment != "staging" || report.Note != createNote || len(report.Files) != 6 {
				t.Fatalf("record report changed: %+v %v", report, err)
			}
			dir := t.TempDir()
			for path, body := range parityTree(t) {
				writeParityFile(t, filepath.Join(dir, path), []byte(body))
			}
			carried := publishedContents(t, published)
			for path, body := range writer.Contents {
				record := path[strings.Index(path, "v2-records/"):]
				if !bytes.Equal(carried[record], body) {
					t.Errorf("record/review differ at %s", record)
				}
				writeParityFile(t, filepath.Join(dir, record), body)
			}
			var stdout, stderr bytes.Buffer
			args := []string{"records", "render", "--records", filepath.Join(dir, "v2-records"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--out", dir, "--revision", changeRevision}
			if status := run(args, &stdout, &stderr, os.ReadFile, files.Disk{}); status != 0 {
				t.Fatalf("record render exited %d: %s", status, stderr.String())
			}
			for path, body := range carried {
				want, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil || !bytes.Equal(body, want) {
					t.Errorf("record/render and review differ at %s: %v", path, err)
				}
			}
		})
	}
}

func TestCreateReviewContextRefusesBeforeIO(t *testing.T) {
	valid := []string{"create", "--app", "example", "--team", "demo", "--image", createRepo + ":" + createTag, "--open-pr", "--requested-by", "operator@example.test"}
	cases := [][]string{{"create", "--open-pr"}}
	for _, flag := range []string{"--records=", "--profile=", "--out=", "--calls=", "--egress=", "--expect=", "--repository=", "--env=staging", "--env=prod", "--revision=abc"} {
		cases = append(cases, append(append([]string{}, valid...), flag))
	}
	for _, identity := range []string{" ", "operator\nother", "operator\rother"} {
		cases = append(cases, append(append([]string{}, valid[:len(valid)-1]...), identity))
	}
	for _, required := range []string{"--app", "--team", "--image", "--requested-by"} {
		empty := append([]string{}, valid...)
		for i := range empty {
			if empty[i] == required {
				empty[i+1] = ""
			}
		}
		cases = append(cases, empty)
		var args []string
		for i := 0; i < len(valid); i++ {
			if valid[i] == required {
				i++
				continue
			}
			args = append(args, valid[i])
		}
		cases = append(cases, args)
	}
	for _, flag := range []string{"--requested-by=x", "--repository=", "--expect=x", "--dry-run=false"} {
		cases = append(cases, append([]string{"create", "--records=x", "--profile=x", "--out=x", "--app=x", "--team=x", "--image=x"}, flag))
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{readFile: func(string) ([]byte, error) { t.Fatal("file I/O"); return nil, nil }, getenv: func(string) string { t.Fatal("environment I/O"); return "" }, seed: func() ([32]byte, error) { t.Fatal("randomness I/O"); return [32]byte{}, nil }}
			if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 {
				t.Fatalf("status=%d out=%s diagnostic=%s", status, out.String(), diagnostic.String())
			}
		})
	}
}

func TestCreateReviewFailuresWriteNothing(t *testing.T) {
	for _, test := range []struct{ flag, value, want string }{
		{"--app", "demo-orders", "the_app_already_has_records"},
		{"--team", "missing", "team"},
		{"--image", "not-an-image", "artifact.image"},
		{"--exposure", "public", "exposure"},
	} {
		t.Run(test.flag, func(t *testing.T) {
			args := []string{"create", "--app", "example", "--team", "demo", "--image", createRepo + ":" + createTag, "--open-pr", "--requested-by", "operator@example.test"}
			if test.flag == "--exposure" {
				args = append(args, test.flag, test.value)
			} else {
				for i := range args {
					if args[i] == test.flag {
						args[i+1] = test.value
					}
				}
			}
			status, out, diagnostic, _, publisher := parityRun(t, args...)
			if status != 2 || !strings.Contains(diagnostic, test.want) || len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 {
				t.Fatalf("status=%d: %s%s publisher=%+v", status, out, diagnostic, publisher)
			}
		})
	}
	for _, pin := range []bool{false, true} {
		source, publisher := changeSources(t)
		args := []string{"create", "--app", "example", "--team", "demo", "--image", createRepo + ":" + createTag, "--open-pr", "--requested-by", "operator@example.test"}
		want := "fixture read failed"
		if pin {
			args = append(args, "--expect", strings.Repeat("f", 40))
			want = "invalid tarball reference"
		} else {
			source.Err = errors.New(want)
		}
		status, out, diagnostic := changeRun(t, source, publisher, args...)
		if status != 2 || !strings.Contains(diagnostic, want) || len(publisher.Blobs)+len(publisher.Trees)+len(publisher.Commits)+len(publisher.Refs)+len(publisher.Pulls) != 0 {
			t.Fatalf("status=%d: %s%s publisher=%+v", status, out, diagnostic, publisher)
		}
	}
}

func TestCreateReviewBase(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		args := []string{"create", "--app", "example", "--team", "demo", "--image", createRepo + ":" + createTag, "--open-pr", "--requested-by", "operator@example.test"}
		wantReads := "revision,tarball"
		if explicit {
			args = append(args, "--expect", changeRevision)
			wantReads = "tarball"
		}
		status, out, diagnostic, source, publisher := parityRun(t, args...)
		if status != 0 || strings.Join(source.Reads, ",") != wantReads || len(publisher.Commits) != 1 || publisher.Commits[0].Parent != changeRevision {
			t.Fatalf("explicit=%v status=%d reads=%v: %s%s", explicit, status, source.Reads, out, diagnostic)
		}
		for _, path := range []string{"v2-records/calls.json", "platform/egress/allocation.json"} {
			var provenance struct{ Revision string }
			body, changed := publishedContents(t, publisher)[path]
			if !changed {
				body = []byte(parityTree(t)[path])
			}
			if err := json.Unmarshal(body, &provenance); err != nil || provenance.Revision != changeRevision {
				t.Fatalf("%s base=%s: %v", path, provenance.Revision, err)
			}
		}
	}
}
