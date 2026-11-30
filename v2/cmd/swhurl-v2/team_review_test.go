package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github/githubtest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// Each action keeps its record grammar and JSON; review carries exactly the same registry/routes/Secrets.
func TestTeamReviewEffects(t *testing.T) {
	for _, test := range []struct {
		action, team, kind string
		values             []string
	}{
		{"add", "payments", "team-add", []string{"--description", "Payments"}},
		{"describe", "spare", "team-edit", []string{"--description", "Spare parts"}},
		{"describe", "spare", "team-edit", nil},
		{"rename", "spare", "team-edit", []string{"--rename", "billing"}},
		{"remove", "spare", "team-remove", nil},
		{"channel", "demo", "team-channel-set", nil},
		{"drop-channel", "ops", "team-channel-remove", nil},
	} {
		t.Run(test.action+strings.Join(test.values, ""), func(t *testing.T) {
			args := append([]string{"team", "--team", test.team, "--action", test.action}, test.values...)
			review := append(append([]string{}, args...), "--open-pr", "--requested-by", "operator@example.test")
			status, out, diagnostic, _, p := parityRun(t, review...)
			if status != 0 || len(p.Pulls) != 1 || strings.Contains(out+diagnostic, teamAddress) {
				t.Fatalf("status=%d: %s%s", status, out, diagnostic)
			}
			if test.action == "rename" && strings.Contains(out, "--action describe") {
				t.Fatal("rename must not describe")
			}
			tree := parityTree(t)
			dir := t.TempDir()
			for path, body := range tree {
				writeParityFile(t, filepath.Join(dir, path), []byte(body))
			}
			var stdout, stderr bytes.Buffer
			recordArgs := append(append([]string{}, args...), "--records", filepath.Join(dir, "v2-records"), "--profile", filepath.Join(dir, "v2/testdata/profile.json"), "--out", dir)
			c := cli{readFile: os.ReadFile, writer: files.Disk{}, encrypter: sopstest.New(), stdin: strings.NewReader(teamAddress + "\n")}
			if status := runWith(recordArgs, &stdout, &stderr, c); status != 0 {
				t.Fatalf("record: %s", &stderr)
			}
			var doc teamDocument
			if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil || doc.Kind != "v2-team" || doc.Version != 1 || doc.Team != test.team || doc.Action != test.action || doc.Note != teamNote || len(doc.Files) == 0 {
				t.Fatalf("record JSON: %s: %v", &stdout, err)
			}
			if test.action == "rename" {
				registry, err := kernel.DecodeTeams([]byte(treeContents(t, dir)["v2-records/teams.json"]))
				if err != nil || registry.Teams["billing"].Description != "spare" {
					t.Fatalf("rename lost description: %+v %v", registry, err)
				}
			}
			after := treeContents(t, dir)
			carried := publishedContents(t, p)
			changed := 0
			for path, before := range tree {
				body, exists := after[path]
				if exists && body == before {
					continue
				}
				changed++
				if exists {
					if !bytes.Equal(carried[path], []byte(body)) {
						t.Fatalf("record/review differ: %s", path)
					}
				} else {
					found := false
					for _, entry := range p.Trees[0].Entries {
						if entry.Path == path && entry.SHA == "" {
							found = true
						}
					}
					if !found {
						t.Fatalf("missing deletion %s", path)
					}
				}
			}
			for path, body := range after {
				if _, exists := tree[path]; !exists {
					changed++
					if !bytes.Equal(carried[path], []byte(body)) {
						t.Fatalf("new file differs: %s", path)
					}
				}
			}
			if len(p.Trees[0].Entries) != changed {
				t.Fatalf("review carried %d entries, record changed %d", len(p.Trees[0].Entries), changed)
			}
			legacy := append([]string{"change", "--kind", test.kind, "--team", test.team, "--requested-by", "operator@example.test"}, test.values...)
			if test.action == "rename" {
				legacy = append(legacy, "--description", "spare")
			}
			status, _, diagnostic, _, other := parityRun(t, legacy...)
			if status != 0 || !reflect.DeepEqual(p.Blobs, other.Blobs) || !reflect.DeepEqual(p.Trees, other.Trees) {
				t.Fatalf("legacy parity: %d %s", status, diagnostic)
			}
			status, out, diagnostic, _, dry := parityRun(t, append(review, "--dry-run")...)
			if status != 0 || !strings.Contains(out, "Dry run: would commit") || strings.Contains(out+diagnostic, teamAddress) || len(dry.Blobs)+len(dry.Trees)+len(dry.Commits)+len(dry.Refs)+len(dry.Pulls) != 0 {
				t.Fatalf("dry run: %d %s%s", status, out, diagnostic)
			}
		})
	}
}

func TestTeamReviewContextRefusedBeforeIO(t *testing.T) {
	valid := []string{"team", "--team", "spare", "--action", "describe", "--open-pr", "--requested-by", "operator@example.test"}
	var cases [][]string
	for _, flag := range []string{"--records=", "--profile=x", "--out=", "--expect=", "--repository=", "--env=staging", "--address=private", "--rename=x", "--transport=ntfy"} {
		cases = append(cases, append(append([]string{}, valid...), flag))
	}
	for _, identity := range []string{"", " ", "x\ny", "x\ry"} {
		args := append([]string{}, valid...)
		args[len(args)-1] = identity
		cases = append(cases, args)
	}
	cases = append(cases, valid[:len(valid)-2])
	for _, args := range [][]string{
		{"team", "--action", "describe", "--open-pr", "--requested-by", "x"},
		{"team", "--team", "spare", "--action", "rename", "--open-pr", "--requested-by", "x"},
		{"team", "--team", "spare", "--action", "merge", "--open-pr", "--requested-by", "x"},
		{"team", "--team", "spare", "--action", "remove", "--description=", "--open-pr", "--requested-by", "x"},
	} {
		cases = append(cases, args)
	}
	for _, flag := range []string{"--requested-by=x", "--repository=", "--expect=x", "--dry-run=false"} {
		cases = append(cases, []string{"team", "--team", "spare", "--action", "describe", "--records=x", "--profile=x", "--out=x", flag})
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			c := cli{getenv: func(string) string { t.Fatal("environment I/O"); return "" }, readFile: func(string) ([]byte, error) { t.Fatal("file I/O"); return nil, nil }, stdin: teamReviewNoRead{t}}
			if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 {
				t.Fatalf("status=%d: %s%s", status, &out, &diagnostic)
			}
		})
	}
}

type teamReviewNoRead struct{ t *testing.T }

func (r teamReviewNoRead) Read([]byte) (int, error) { r.t.Fatal("stdin I/O"); return 0, nil }

func TestTeamReviewFailuresWriteNothing(t *testing.T) {
	for _, test := range []struct {
		team, action, want string
		values             []string
	}{
		{"demo", "remove", "team_in_use", nil},
		{"demo", "rename", "team_in_use", []string{"--rename", "billing"}},
		{"spare", "rename", "team_exists", []string{"--rename", "demo"}},
		{"ops", "remove", "team_in_use", nil},
		{"demo", "add", "team_exists", nil},
		{"missing", "describe", "no_team", nil},
		{"spare", "drop-channel", "the team has no channel", nil},
	} {
		t.Run(test.team+test.action, func(t *testing.T) {
			args := append([]string{"team", "--team", test.team, "--action", test.action, "--open-pr", "--requested-by", "x"}, test.values...)
			status, out, diagnostic, _, p := parityRun(t, args...)
			if status != 2 || !strings.Contains(diagnostic, test.want) || strings.Contains(out+diagnostic, teamAddress) || len(p.Blobs)+len(p.Trees)+len(p.Commits)+len(p.Refs)+len(p.Pulls) != 0 {
				t.Fatalf("status=%d: %s%s", status, out, diagnostic)
			}
		})
	}
	for _, pin := range []bool{false, true} {
		source, p := changeSources(t)
		args := []string{"team", "--team", "payments", "--action", "add", "--open-pr", "--requested-by", "x"}
		want := "fixture read failed"
		if pin {
			args = append(args, "--expect", strings.Repeat("f", 40))
			want = "invalid tarball reference"
		} else {
			source.Err = errors.New(want)
		}
		status, out, diagnostic := changeRun(t, source, p, args...)
		if status != 2 || !strings.Contains(diagnostic, want) || len(p.Blobs)+len(p.Trees)+len(p.Commits)+len(p.Refs)+len(p.Pulls) != 0 {
			t.Fatalf("status=%d: %s%s", status, out, diagnostic)
		}
	}
}

func TestTeamReviewBase(t *testing.T) {
	for _, pin := range []bool{false, true} {
		args := []string{"team", "--team", "payments", "--action", "add", "--open-pr", "--requested-by", "x"}
		reads := "revision,tarball"
		if pin {
			args = append(args, "--expect", changeRevision)
			reads = "tarball"
		}
		status, out, diagnostic, source, p := parityRun(t, args...)
		if status != 0 || strings.Join(source.Reads, ",") != reads || len(p.Commits) != 1 || p.Commits[0].Parent != changeRevision {
			t.Fatalf("pin=%v status=%d reads=%v: %s%s", pin, status, source.Reads, out, diagnostic)
		}
	}
}

func TestTeamReviewChannelInputAndEncryption(t *testing.T) {
	for _, test := range []struct {
		name, input, want string
		failEncryption    bool
	}{
		{"missing", "", "standard input", false},
		{"invalid", "http://ntfy.sh/a-private-topic\n", "invalid: address", false},
		{"too long", strings.Repeat("x", maxAddress+1), "longer than 1024", false},
		{"failed encryption", teamAddress + "\n", "sops_not_available", true},
		{"valid", teamAddress + "\nignored second line\n", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, parityTree(t))}
			p := githubtest.NewPublisher(githubtest.PublisherScenario())
			encryption := sopstest.New()
			if test.failEncryption {
				encryption.Err = errors.New("refused_encryption: sops_not_available")
			}
			c := cli{readFile: os.ReadFile, writer: files.Disk{}, consoleSource: source, publisher: p, encrypter: encryption, stdin: strings.NewReader(test.input), getenv: func(name string) string {
				return map[string]string{consoleTokenEnv: "fixture-token", consoleRepositoryEnv: "owner/repo"}[name]
			}}
			var out, diagnostic bytes.Buffer
			status := runWith([]string{"team", "--team", "demo", "--action", "channel", "--open-pr", "--requested-by", "operator@example.test"}, &out, &diagnostic, c)
			if test.want != "" {
				if status != 2 || !strings.Contains(diagnostic.String(), test.want) || len(p.Blobs)+len(p.Trees)+len(p.Commits)+len(p.Refs)+len(p.Pulls) != 0 {
					t.Fatalf("status=%d: %s%s", status, &out, &diagnostic)
				}
			} else if status != 0 || len(p.Pulls) != 1 || len(encryption.Calls) != 1 || !bytes.Contains(encryption.Calls[0].Document, []byte(teamAddress)) || bytes.Contains(encryption.Calls[0].Document, []byte("ignored second line")) {
				t.Fatal("channel did not encrypt only stdin's first line")
			}
			published, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String()+diagnostic.String()+string(published), "a-private-topic") {
				t.Fatal("channel address leaked into transcript or publication")
			}
		})
	}
}

func TestTeamReviewGrantAndNoopGuards(t *testing.T) {
	tree := parityTree(t)
	registry, err := kernel.DecodeTeams([]byte(tree["v2-records/teams.json"]))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := kernel.EncodeTeams(registry)
	if err != nil {
		t.Fatal(err)
	}
	tree["v2-records/teams.json"] = string(encoded)
	instance, err := kernel.DecodeInstance([]byte(tree["v2-records/demo-orders/staging/instance.json"]))
	if err != nil {
		t.Fatal(err)
	}
	instance.Allows = []string{"team:spare"}
	body, err := kernel.EncodeInstance(instance)
	if err != nil {
		t.Fatal(err)
	}
	tree["v2-records/demo-orders/staging/instance.json"] = string(body)
	for _, test := range []struct {
		action, want string
		values       []string
	}{
		{"remove", "team_in_use", nil},
		{"rename", "team_in_use", []string{"--rename", "billing"}},
		{"rename", "no files changed", []string{"--rename", "spare"}},
		{"describe", "no files changed", []string{"--description", "spare"}},
	} {
		t.Run(test.action+test.want, func(t *testing.T) {
			source := &githubtest.ConsoleFake{Commit: changeRevision, Archive: changeTarball(t, tree)}
			p := githubtest.NewPublisher(githubtest.PublisherScenario())
			args := append([]string{"team", "--team", "spare", "--action", test.action, "--open-pr", "--requested-by", "x"}, test.values...)
			status, out, diagnostic := changeRun(t, source, p, args...)
			if status != 2 || !strings.Contains(diagnostic, test.want) || len(p.Blobs)+len(p.Trees)+len(p.Commits)+len(p.Refs)+len(p.Pulls) != 0 {
				t.Fatalf("status=%d: %s%s", status, out, diagnostic)
			}
		})
	}
}
