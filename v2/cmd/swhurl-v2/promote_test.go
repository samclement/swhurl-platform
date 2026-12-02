package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// promoteTree lays the fixture pair out as a checkout keeps them: demo-orders staging selects r42, production r41.
func promoteTree(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "v2-records")
	for name, files := range map[string]map[string]string{
		"":        {"app.json": "app.json"},
		"staging": {"instance.json": "staging.json", "release.json": "r42.json"},
		"prod":    {"instance.json": "prod.json", "release.json": "r41.json"},
	} {
		folder := filepath.Join(root, recordsFixture, name)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		for to, from := range files {
			if err := os.WriteFile(filepath.Join(folder, to), fixture(t, from), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

// promote runs the command against one tree; the expectation is production's own revision unless a test says otherwise.
func promote(t *testing.T, root string, extra ...string) (int, promoteDocument, string, *filestest.Fake) {
	t.Helper()
	if !slices.Contains(extra, "--expect") {
		// The revision the caller reviewed is production's, as the tree holds it now.
		revision := "inst-sha256:" + strings.Repeat("0", 64)
		if recorded, err := os.ReadFile(filepath.Join(root, recordsFixture, "prod", "instance.json")); err == nil {
			prod, err := kernel.DecodeInstance(recorded)
			if err != nil {
				t.Fatal(err)
			}
			if computed, err := prod.Revision(); err != nil {
				t.Fatal(err)
			} else {
				revision = string(computed)
			}
		}
		extra = append(extra, "--expect", revision)
	}
	writer := filestest.New()
	var stdout, diagnostic bytes.Buffer
	args := append([]string{"promote", "--records", root, "--app", recordsFixture, "--env", "prod",
		"--profile", "../../testdata/profile.json", "--out", t.TempDir()}, extra...)
	status := runWithEncrypter(args, &stdout, &diagnostic, os.ReadFile, writer, sopstest.New(),
		func() ([32]byte, error) { return [32]byte{3}, nil })
	var document promoteDocument
	if stdout.Len() > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
			t.Fatalf("the report is not JSON: %v\n%s", err, stdout.String())
		}
	}
	return status, document, diagnostic.String(), writer
}

func TestPromoteMovesProductionToStagingsRelease(t *testing.T) {
	status, document, diagnostic, writer := promote(t, promoteTree(t))
	if status != 0 {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
	candidate, err := kernel.DecodeRelease(fixture(t, "r42.json"))
	if err != nil {
		t.Fatal(err)
	}
	current, err := kernel.DecodeRelease(fixture(t, "r41.json"))
	if err != nil {
		t.Fatal(err)
	}
	if document.Kind != promoteKind || document.Version != 1 || !document.Changed {
		t.Fatalf("not one promotion: %+v", document)
	}
	if document.Staging.ReleaseID != string(candidate.ReleaseID) || document.Before.ReleaseID != string(current.ReleaseID) {
		t.Fatalf("staging %s, before %s", document.Staging.ReleaseID, document.Before.ReleaseID)
	}
	if _, found := writer.Contents["v2-records/demo-orders/prod/release.json"]; !found {
		t.Fatalf("no production record was written: %v", keys(writer.Contents))
	}
	release, err := kernel.DecodeRelease(writer.Contents["v2-records/demo-orders/prod/release.json"])
	if err != nil {
		t.Fatal(err)
	}
	if release.ReleaseID != candidate.ReleaseID {
		t.Fatalf("production selects %s, want %s", release.ReleaseID, candidate.ReleaseID)
	}
	if !strings.Contains(string(writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"]),
		candidate.Artifact.Digest) {
		t.Error("the compiled production HelmRelease does not name the promoted digest")
	}
}

// A promotion compiles production from the allocation only when the document records a grant for production, which
// is render's and deploy's rule too: the allocation keeps a port for an instance whose records are gone, and a port
// with nothing to reach must not put that instance behind the proxy. Before this rule promotion passed the document
// whole, so a promoted worker gained proxy variables and a policy rule the next whole-tree render removed.
func TestPromoteGivesProductionTheAllocationOnlyWhenItGrantsSomething(t *testing.T) {
	for _, test := range []struct {
		name        string
		grants      []string
		expectProxy bool
	}{
		{"a port with nothing to reach stays unused", []string{}, false},
		{"a granted host puts production behind the proxy", []string{"example.com:443"}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			allocation := filepath.Join(t.TempDir(), "allocation.json")
			document := map[string]any{"kind": "v2-egress", "version": 1, "revision": strings.Repeat("c", 40),
				"instances": []map[string]any{{"application": recordsFixture, "environment": "prod",
					"port": 30107, "grants": test.grants}}}
			data, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(allocation, data, 0o644); err != nil {
				t.Fatal(err)
			}
			status, _, diagnostic, writer := promote(t, promoteTree(t), "--egress", allocation)
			if status != 0 {
				t.Fatalf("exit %d: %s", status, diagnostic)
			}
			helmrelease := string(writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"])
			if got := strings.Contains(helmrelease, "HTTP_PROXY"); got != test.expectProxy {
				t.Fatalf("HTTP_PROXY present: %v, want %v", got, test.expectProxy)
			}
		})
	}
}

func TestPromoteSaysWhenProductionAlreadySelectsIt(t *testing.T) {
	root := promoteTree(t)
	status, _, diagnostic, first := promote(t, root)
	if status != 0 {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
	if err := os.WriteFile(filepath.Join(root, recordsFixture, "prod", "instance.json"),
		first.Contents["v2-records/demo-orders/prod/instance.json"], 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, recordsFixture, "prod", "release.json"),
		first.Contents["v2-records/demo-orders/prod/release.json"], 0o644); err != nil {
		t.Fatal(err)
	}
	status, document, diagnostic, writer := promote(t, root)
	if status != 0 || document.Changed || writer.Writes != 0 {
		t.Fatalf("exit %d, changed %v, %d writes: %s", status, document.Changed, writer.Writes, diagnostic)
	}
	if !strings.Contains(diagnostic, "already selects") {
		t.Fatalf("the summary does not say it was already selected: %q", diagnostic)
	}
}

func TestPromoteRefusesAReleaseStagingDoesNotSelect(t *testing.T) {
	root := promoteTree(t)
	if err := os.WriteFile(filepath.Join(root, recordsFixture, "staging", "release.json"),
		fixture(t, "r41.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	status, _, diagnostic, writer := promote(t, root)
	if status != 2 || !strings.Contains(diagnostic, "not the release staging selects") {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
	if writer.Writes != 0 {
		t.Fatalf("a refusal wrote %d times", writer.Writes)
	}
}

func TestPromoteRefusesAStaleProductionRevision(t *testing.T) {
	stale := "inst-sha256:" + strings.Repeat("0", 64)
	status, _, diagnostic, _ := promote(t, promoteTree(t), "--expect", stale)
	if status != 2 || !strings.Contains(diagnostic, "instance changed") {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
}

func TestPromoteRefusesProductionThatDisappearedAfterReview(t *testing.T) {
	root := promoteTree(t)
	if err := os.RemoveAll(filepath.Join(root, recordsFixture, "prod")); err != nil {
		t.Fatal(err)
	}
	status, _, diagnostic, writer := promote(t, root)
	if status != 2 || !strings.Contains(diagnostic, "production_no_longer_exists") || writer.Writes != 0 {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
}

// A folder holds the instance its path names: production's folder holding staging's record is refused.
func TestPromoteRefusesAFolderHoldingAnotherInstance(t *testing.T) {
	root := promoteTree(t)
	if err := os.WriteFile(filepath.Join(root, recordsFixture, "prod", "instance.json"), fixture(t, "staging.json"),
		0o644); err != nil {
		t.Fatal(err)
	}
	status, _, diagnostic, writer := promote(t, root)
	if status != 2 || !strings.Contains(diagnostic, "demo-orders/prod holds demo-orders/staging") || writer.Writes != 0 {
		t.Fatalf("exit %d: %s", status, diagnostic)
	}
}

func TestPromoteRefusesAnIncompleteCommandLine(t *testing.T) {
	writer := filestest.New()
	var stdout, diagnostic bytes.Buffer
	status := run([]string{"promote", "--records", promoteTree(t), "--app", recordsFixture,
		"--profile", "../../testdata/profile.json", "--expect", "x", "--out", t.TempDir()},
		&stdout, &diagnostic, os.ReadFile, writer)
	if status != 2 || !strings.Contains(diagnostic.String(), "usage:") {
		t.Fatalf("a command line without --env: exit %d", status)
	}
}

// The image a person reviewed travels from the console's proposal to the job, which checks it against the commit it
// downloads: a staging that still selects it opens the promotion, one that moved since the review opens nothing.
func TestPromoteProposalCarriesTheReviewedImage(t *testing.T) {
	tree := changeTreeFiles(t)
	tree["v2-records/demo-orders/prod/instance.json"] = string(fixture(t, "prod.json"))
	tree["v2-records/demo-orders/prod/release.json"] = string(fixture(t, "r41.json"))
	staging := "ghcr.io/samclement/demo-orders@sha256:" + strings.Repeat("b", 64)
	stale := "ghcr.io/samclement/demo-orders@sha256:" + strings.Repeat("a", 64)
	for _, test := range []struct {
		image   string
		refusal string
	}{{staging, ""}, {stale, "refused: image: stale_review: staging selects " + staging + ", not the reviewed " + stale}} {
		source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
		publisher := githubtest.NewPublisher(githubtest.PublisherScenario())
		var stdout, diagnostic bytes.Buffer
		c := cli{out: &stdout, diagnostic: &diagnostic, readFile: os.ReadFile, writer: files.Disk{},
			consoleSource: source, publisher: publisher, stdin: strings.NewReader(""),
			getenv: func(name string) string {
				if name == consoleTokenEnv {
					return "fixture-token"
				}
				return ""
			}}
		operation, _ := console.ChangeNamed("promote")
		proposal := console.ChangeProposal{Operation: operation, Identity: "operator@example.test", Repository: "owner/repo",
			Request: console.Request{App: "demo-orders", Env: "staging", Image: test.image}}
		_, status := c.openChange(proposalSpec(proposal))
		if test.refusal == "" && (status != 0 || len(publisher.Pulls) != 1) {
			t.Fatalf("the reviewed image exited %d with %d pull requests: %s", status, len(publisher.Pulls), &diagnostic)
		}
		if test.refusal != "" && (status == 0 || len(publisher.Pulls) != 0 || !strings.Contains(diagnostic.String(), test.refusal)) {
			t.Fatalf("a stale review exited %d with %d pull requests: %s", status, len(publisher.Pulls), &diagnostic)
		}
	}
}

func TestPromoteCreatesFirstProductionWithoutAnExpectation(t *testing.T) {
	root := promoteTree(t)
	if err := os.RemoveAll(filepath.Join(root, recordsFixture, "prod")); err != nil {
		t.Fatal(err)
	}
	writer, encrypter := filestest.New(), sopstest.New()
	var stdout, diagnostic bytes.Buffer
	args := []string{"promote", "--records", root, "--app", recordsFixture, "--env", "prod",
		"--profile", "../../testdata/profile.json", "--out", t.TempDir()}
	status := runWithEncrypter(args, &stdout, &diagnostic, os.ReadFile, writer, encrypter,
		func() ([32]byte, error) { return [32]byte{3}, nil })
	if status != 0 {
		t.Fatalf("exit %d: %s", status, &diagnostic)
	}
	var document promoteDocument
	if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if document.Before != nil || !strings.Contains(stdout.String(), `"before":null`) || !document.Changed ||
		document.Kind != promoteKind || document.Environment != "prod" ||
		!strings.Contains(diagnostic.String(), "created production selecting") || !strings.Contains(document.Note, "fresh broker identity") {
		t.Fatalf("first production was not reported honestly: %s %s", &stdout, &diagnostic)
	}
	instance, err := kernel.DecodeInstance(writer.Contents["v2-records/demo-orders/prod/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	if instance.Environment != "prod" || instance.Events.Key != kernel.NewUserKey([32]byte{3}).Public || len(encrypter.Calls) != 1 {
		t.Fatalf("production lacks its own identity: %+v; encryptions=%d", instance, len(encrypter.Calls))
	}
	for _, path := range []string{"v2-records/demo-orders/prod/events.sops.yaml", "v2-apps/instances/demo-orders/prod/events.sops.yaml"} {
		if !bytes.Equal(writer.Contents[path], encrypter.Output) {
			t.Errorf("missing encrypted production seed at %s", path)
		}
	}
	for path := range writer.Contents {
		if strings.Contains(path, "/staging/") {
			t.Errorf("promotion wrote staging: %s", path)
		}
	}
	if strings.Contains(stdout.String()+diagnostic.String(), kernel.NewUserKey([32]byte{3}).Seed) {
		t.Fatal("promotion printed its seed")
	}
	for _, name := range []string{"instance.json", "release.json", "events.sops.yaml"} {
		writeParityFile(t, filepath.Join(root, recordsFixture, "prod", name), writer.Contents["v2-records/demo-orders/prod/"+name])
	}
	revision, err := instance.Revision()
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	diagnostic.Reset()
	writes := writer.Writes
	status = runWithEncrypter(append(args, "--expect", string(revision)), &stdout, &diagnostic, os.ReadFile, writer, encrypter,
		func() ([32]byte, error) { t.Fatal("existing production requested randomness"); return [32]byte{}, nil })
	var repeated promoteDocument
	if err := json.Unmarshal(stdout.Bytes(), &repeated); err != nil {
		t.Fatal(err)
	}
	if status != 0 || repeated.Changed || repeated.Before == nil || writer.Writes != writes || len(encrypter.Calls) != 1 {
		t.Fatalf("repeat changed production: status=%d writes=%d encryptions=%d %s %s", status, writer.Writes, len(encrypter.Calls), &stdout, &diagnostic)
	}
}

func TestPromoteFirstFailuresWriteNothing(t *testing.T) {
	for _, failure := range []string{"randomness", "encryption", "incomplete production", "existing without expectation"} {
		t.Run(failure, func(t *testing.T) {
			root := promoteTree(t)
			if failure != "existing without expectation" {
				if err := os.RemoveAll(filepath.Join(root, recordsFixture, "prod")); err != nil {
					t.Fatal(err)
				}
			}
			if failure == "incomplete production" {
				writeParityFile(t, filepath.Join(root, recordsFixture, "prod", "release.json"), fixture(t, "r41.json"))
			}
			seed := func() ([32]byte, error) { return [32]byte{3}, nil }
			want, wantStatus := "expected an instance revision", 2
			encrypter, writer := sopstest.New(), filestest.New()
			switch failure {
			case "randomness":
				seed = func() ([32]byte, error) { return [32]byte{}, errors.New("private random failure") }
				want, wantStatus = "cannot read a seed", 1
			case "encryption":
				encrypter.Err = errors.New("fixture encryption failure")
				want = "fixture encryption failure"
			case "incomplete production":
				want = "expected one valid UTF-8 JSON document"
			}
			var stdout, diagnostic bytes.Buffer
			status := runWithEncrypter([]string{"promote", "--records", root, "--app", recordsFixture, "--env", "prod",
				"--profile", "../../testdata/profile.json", "--out", t.TempDir()}, &stdout, &diagnostic, os.ReadFile, writer, encrypter, seed)
			if status != wantStatus || !strings.Contains(diagnostic.String(), want) || writer.Writes != 0 || stdout.Len() != 0 || strings.Contains(diagnostic.String(), "private random failure") {
				t.Fatalf("exit %d, writes=%d: %s%s", status, writer.Writes, &stdout, &diagnostic)
			}
		})
	}
}

func TestPromoteFirstVolumeSize(t *testing.T) {
	for _, test := range []struct {
		name, size         string
		supplied, succeeds bool
	}{
		{"stated", "2048", true, true},
		{"missing", "", false, false},
		{"empty", "", true, false},
		{"zero", "0", true, false},
		{"negative", "-1", true, false},
		{"fraction", "1.5", true, false},
		{"overflow", "2147483648", true, false},
		{"not a size", "bad", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := promoteTree(t)
			if err := os.RemoveAll(filepath.Join(root, recordsFixture, "prod")); err != nil {
				t.Fatal(err)
			}
			staging, err := kernel.DecodeInstance(fixture(t, "staging.json"))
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
			writeParityFile(t, filepath.Join(root, recordsFixture, "staging", "instance.json"), body)
			writeParityFile(t, filepath.Join(root, recordsFixture, "staging", "release.json"), fixture(t, "r43.json"))
			writer, encrypter := filestest.New(), sopstest.New()
			var stdout, diagnostic bytes.Buffer
			args := []string{"promote", "--records", root, "--app", recordsFixture, "--env", "prod", "--profile", "../../testdata/profile.json", "--out", t.TempDir()}
			if test.supplied {
				args = append(args, "--volume-size", test.size)
			}
			status := runWithEncrypter(args, &stdout, &diagnostic, os.ReadFile, writer, encrypter,
				func() ([32]byte, error) { return [32]byte{3}, nil })
			if !test.succeeds {
				if status == 0 || writer.Writes != 0 || len(encrypter.Calls) != 0 || !strings.Contains(diagnostic.String(), "volume-size") {
					t.Fatalf("bad size: status=%d writes=%d encryptions=%d %s", status, writer.Writes, len(encrypter.Calls), &diagnostic)
				}
				return
			}
			if status != 0 {
				t.Fatalf("exit %d: %s", status, &diagnostic)
			}
			production, err := kernel.DecodeInstance(writer.Contents["v2-records/demo-orders/prod/instance.json"])
			if err != nil {
				t.Fatal(err)
			}
			if production.Storage.SizeMiB != 2048 || production.Storage.ClaimName != "" {
				t.Fatalf("production storage %+v", production.Storage)
			}
			helm := writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"]
			profile, err := kernel.DecodeProfile(fixture(t, "profile.json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(helm, []byte("2048Mi")) || bytes.Contains(helm, []byte("staging-data")) || !bytes.Contains(helm, []byte(profile.Backup.Host())) || !bytes.Contains(helm, []byte("HTTP_PROXY")) {
				t.Fatal("new volume or backup allocation was not compiled")
			}
			for _, name := range []string{"instance.json", "release.json", "events.sops.yaml"} {
				writeParityFile(t, filepath.Join(root, recordsFixture, "prod", name), writer.Contents["v2-records/demo-orders/prod/"+name])
			}
			allocation := filepath.Join(t.TempDir(), "allocation.json")
			document := map[string]any{"kind": "v2-egress", "version": 1, "revision": strings.Repeat("a", 40),
				"instances": []map[string]any{{"application": recordsFixture, "environment": "prod", "port": 30101, "grants": []string{profile.Backup.Host()}}}}
			allocated, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			writeParityFile(t, allocation, allocated)
			again, report, detail, repeated := promote(t, root, "--egress", allocation)
			if again != 0 || report.Changed || repeated.Writes != 0 {
				t.Fatalf("recorded size was not reusable without the flag: %d %s", again, detail)
			}
			retained, err := os.ReadFile(filepath.Join(root, recordsFixture, "staging", "instance.json"))
			if err != nil || !bytes.Equal(retained, body) {
				t.Fatalf("staging changed: %v", err)
			}
		})
	}
}

func TestPromoteVolumeSizeDoesNotResizeExistingProduction(t *testing.T) {
	status, _, diagnostic, writer := promote(t, promoteTree(t), "--volume-size", "2048")
	if status == 0 || writer.Writes != 0 || !strings.Contains(diagnostic, "volume-size") {
		t.Fatalf("existing volume-size: status=%d writes=%d %s", status, writer.Writes, diagnostic)
	}
}

func TestPromoteReviewRefusesRecordOnlyVolumeSizeBeforeIO(t *testing.T) {
	for _, size := range []string{"2048", ""} {
		t.Run("size="+size, func(t *testing.T) {
			var stdout, diagnostic bytes.Buffer
			writer, encrypter := filestest.New(), sopstest.New()
			status := runWithEncrypter([]string{"promote", "--app", recordsFixture, "--env", "staging", "--image", "ghcr.io/samclement/demo-orders@sha256:" + strings.Repeat("b", 64), "--open-pr", "--requested-by", "test", "--volume-size", size},
				&stdout, &diagnostic, func(string) ([]byte, error) { t.Fatal("refused review read a file"); return nil, nil }, writer, encrypter,
				func() ([32]byte, error) { t.Fatal("refused review requested randomness"); return [32]byte{}, nil })
			if status != 2 || writer.Writes != 0 || len(encrypter.Calls) != 0 || !strings.Contains(diagnostic.String(), "refused: volume-size:") || !strings.Contains(diagnostic.String(), "reviewed-target change") {
				t.Fatalf("review size: status=%d %s", status, &diagnostic)
			}
		})
	}
}
