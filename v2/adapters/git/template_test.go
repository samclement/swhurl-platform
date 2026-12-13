package git_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/git"
	"github.com/samclement/swhurl-platform/v2/adapters/git/gittest"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

func TestFetchTemplateContract(t *testing.T) {
	repo, revision := templateRepository(t, "regular")
	command, log := templateCommand(t, repo, revision)
	// These ambient settings must not reach Git, even through a subprocess helper.
	t.Setenv("GH_TOKEN", "fixture-token")
	t.Setenv("APP_REPOS_TOKEN", "fixture-token")
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_DIR", "not-the-scratch-repository")
	t.Setenv("HTTPS_PROXY", "not-a-real-proxy")
	gittest.TemplateContract(t, command, revision)
	if !strings.Contains(readTestFile(t, log), "cat-file --batch") {
		t.Fatal("the template was not read as literal Git blobs")
	}
}

func TestFetchTemplateRefusesUnsafeTreeBeforeReadingBlobs(t *testing.T) {
	for _, test := range []struct{ fixture, reason string }{
		{"wrong SHA", "template_revision_mismatch"},
		{"symlink", "not a regular file"},
		{"submodule", "not a regular file"},
		{"wrong root", "template_is_not_a_directory"},
		{"unsafe path", "unsafe output path component"},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			repo, revision := templateRepository(t, test.fixture)
			command, log := templateCommand(t, repo, revision)
			pin := revision
			if test.fixture == "wrong SHA" {
				pin = strings.Repeat("a", 40)
			}
			_, tree, err := command.FetchTemplate(context.Background(), t.TempDir(), "fixture/template", pin)
			if err == nil || !strings.Contains(err.Error(), test.reason) || tree != nil {
				t.Fatalf("acquired %+v, %v; want %q", tree, err, test.reason)
			}
			commands := readTestFile(t, log)
			if strings.Contains(commands, "cat-file") || test.fixture == "wrong SHA" && strings.Contains(commands, "ls-tree") {
				t.Fatalf("read unverified template: %s", commands)
			}
		})
	}
}

func TestFetchTemplateHardLimitsTheDecodedTree(t *testing.T) {
	repo, revision := templateRepository(t, "large")
	command, _ := templateCommand(t, repo, revision)
	work := t.TempDir()
	_, tree, err := command.FetchTemplate(context.Background(), work, "fixture/template", revision)
	if !refused(err, "template_byte_limit_exceeded") || tree != nil {
		t.Fatalf("acquired tree size %d, error %v", len(tree), err)
	}
	if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
		t.Fatalf("scratch not cleaned: %v, %v", entries, err)
	}
}

func templateRepository(t *testing.T, fixture string) (string, string) {
	t.Helper()
	requireGit(t)
	repo := t.TempDir()
	gitIn(t, repo, "init", "--quiet", "--object-format=sha1")
	write(t, repo, "unrelated", "outside template/")
	if fixture == "wrong root" {
		write(t, repo, "template", "not a tree")
	} else {
		write(t, repo, "template/.hidden", "literal $Format:%H$\n")
		write(t, repo, ".gitattributes", "template/.hidden export-ignore export-subst\n")
		path := filepath.Join(repo, "template", "run")
		if err := os.WriteFile(path, []byte{0, 1, 255}, 0o755); err != nil {
			t.Fatal(err)
		}
		editTemplateFixture(t, repo, fixture)
	}
	commitAll(t, repo, "template fixture")
	if fixture == "submodule" {
		commit, err := git.New().Head(repo)
		if err != nil {
			t.Fatal(err)
		}
		gitIn(t, repo, "update-index", "--add", "--cacheinfo", "160000,"+commit+",template/submodule")
		gitIn(t, repo, "commit", "--quiet", "-m", "gitlink")
	}
	revision, err := git.New().Head(repo)
	if err != nil {
		t.Fatal(err)
	}
	return repo, revision
}

func editTemplateFixture(t *testing.T, repo, fixture string) {
	t.Helper()
	switch fixture {
	case "symlink":
		if err := os.Symlink("/dev/null", filepath.Join(repo, "template", "link")); err != nil {
			t.Fatal(err)
		}
	case "unsafe path":
		write(t, repo, "template/a:b", "unsafe name")
	case "large":
		if err := os.Truncate(filepath.Join(repo, "template", "run"), appsrules.MaxTemplateBytes+1); err != nil {
			t.Fatal(err)
		}
	}
}

// Only the transport's endpoint is substituted. Real Git verifies and reads the fixture's immutable objects.
func templateCommand(t *testing.T, repo, revision string) (*git.Command, string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "commands")
	script := filepath.Join(dir, "fixture-git")
	body := fmt.Sprintf(`#!/bin/sh
set -eu
printf '%%s\n' "$*" >> %s
[ -z "${APP_REPOS_TOKEN-}${GH_TOKEN-}${GIT_CONFIG_COUNT-}${GIT_DIR-}${HTTPS_PROXY-}" ]
[ "$GIT_CONFIG_NOSYSTEM:$GIT_CONFIG_GLOBAL:$GIT_TERMINAL_PROMPT:$GIT_ALLOW_PROTOCOL" = "1:/dev/null:0:https" ]
case "$*" in
  *'fetch --depth=1 --no-tags --no-recurse-submodules --no-auto-maintenance https://github.com/fixture/template.git '*)
    GIT_ALLOW_PROTOCOL=file exec git -c fetch.fsckObjects=true fetch --depth=1 %s %s ;;
  *' fetch '*) exit 1 ;;
  *) exec git "$@" ;;
esac
`, shQuote(log), shQuote("file://"+repo), shQuote(revision))
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	return &git.Command{Binary: script}, log
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestFetchTemplateCancelsGitHelpers(t *testing.T) {
	dir := t.TempDir()
	ready, escaped := filepath.Join(dir, "ready"), filepath.Join(dir, "escaped")
	script := filepath.Join(dir, "slow-git")
	body := fmt.Sprintf("#!/bin/sh\n(sleep 1; touch %s) &\ntouch %s\nwait\n", shQuote(escaped), shQuote(ready))
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()
	work := t.TempDir()
	command := &git.Command{Binary: script}
	_, _, err := command.FetchTemplate(ctx, work, "fixture/template", strings.Repeat("a", 40))
	if !refused(err, "template_acquisition_cancelled_or_timed_out") {
		t.Fatalf("expected acquisition deadline, got %v", err)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatal("the helper was not launched", err)
	}
	time.Sleep(250 * time.Millisecond)
	if _, err := os.Stat(escaped); !os.IsNotExist(err) {
		t.Fatalf("Git helper escaped the deadline: %v", err)
	}
}
