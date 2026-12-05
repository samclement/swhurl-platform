package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	path := "../../testdata/" + name
	if name == "profile.json" {
		path = "../../profile.json"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// profilePath writes the platform profile to a temporary file, for the commands that take one by path.
func profilePath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(path, fixture(t, "profile.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLI(t *testing.T) {
	prod, r42, r41, profile := fixture(t, "prod.json"), fixture(t, "r42.json"), fixture(t, "r41.json"), fixture(t, "profile.json")
	before := bytes.Clone(prod)
	s, err := kernel.DecodeInstance(prod)
	if err != nil {
		t.Fatal(err)
	}
	revision, _ := s.Revision()
	for _, tt := range []struct {
		args            []string
		status          int
		out, diagnostic string
	}{
		{[]string{"release", "id", "release"}, 0, "rel-sha256:", ""},
		{[]string{"instance", "id", "prod"}, 0, string(revision), ""},
		{[]string{"app", "deploy", "--instance", "prod", "--release", "release", "--expect", string(revision)}, 0, `"release":`, ""},
		{[]string{"app", "deploy", "--instance", "prod", "--release", "release", "--expect", "inst-sha256:" + strings.Repeat("0", 64)}, 2, "", "stale_instance"},
		{[]string{"app", "deploy", "--instance", "prod", "--release", "release"}, 2, "", "usage"},
		{[]string{"app", "deploy", "--instance", "prod", "--instance", "prod", "--release", "release", "--expect", string(revision)}, 2, "", "usage"},
		{[]string{"app", "deploy", "--instance", "prod", "--release", "huge", "--expect", string(revision)}, 2, "", "invalid: release: input file is larger than 1 MiB"},
		{[]string{"app", "deploy", "--instance", "", "--release", "release", "--expect", string(revision)}, 2, "", "usage"},
		{[]string{"instance", "id", ""}, 1, "", "io: instance: cannot read input file"},
		{[]string{"instance", "id", "huge"}, 2, "", "invalid: instance: input file is larger than 1 MiB"},
		{[]string{"app", "deploy", "--instance", "prod", "--release", "release", "--expect", string(revision), "extra"}, 2, "", "usage"},
		{[]string{"release", "id", "unreadable"}, 1, "", "io"},
		{[]string{"instance", "id", "unreadable"}, 1, "", "io"},
		{[]string{"release", "id", "bad"}, 2, "", "invalid"},
		{[]string{"instance", "id", "bad"}, 2, "", "invalid"},
		{[]string{"release", "id", "unsupported"}, 2, "", "unsupported"},
		{[]string{"release", "id", "--unknown=do-not-echo"}, 2, "", "usage"},
		{[]string{"release", "id"}, 2, "", "usage"},
		{[]string{"release", "id", "release", "extra"}, 2, "", "usage"},
		{[]string{"promote"}, 2, "", "usage"},
		{nil, 2, "", "usage"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "profile"}, 0, `"kind": "v2-compilation"`, ""},
		{[]string{"records", "compile", "--instance", "prod", "--release", "release", "--app", "app", "--profile", "profile"}, 2, "", "wrong_release: release:"},
		// A refusal is a refusal with --out too: the destination is only an effect, not a different answer.
		{[]string{"records", "compile", "--instance", "prod", "--release", "release", "--app", "app", "--profile", "profile", "--out", "destination"}, 2, "", "wrong_release: release:"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "bad"}, 2, "", "invalid: document:"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "huge"}, 2, "", "invalid: profile: input file is larger than 1 MiB"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "unreadable"}, 1, "", "io: profile: cannot read input file"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app"}, 2, "", "usage"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "profile", "--profile", "profile"}, 2, "", "usage"},
		{[]string{"records", "compile", "--instance", "prod", "--release", "r41", "--app", "app", "--profile", "profile", "--expect", "x"}, 2, "", "usage"},
		{[]string{"--help"}, 0, "usage", ""},
		{[]string{"app", "deploy", "--help"}, 0, "usage", ""},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			read := func(name string) ([]byte, error) {
				switch name {
				case "prod":
					return prod, nil
				case "release":
					return r42, nil
				case "r41":
					return r41, nil
				case "app":
					return fixture(t, "app.json"), nil
				case "profile":
					return profile, nil
				case "bad":
					return []byte(`{"secret":"do-not-echo"`), nil
				case "unsupported":
					return bytes.ReplaceAll(r42, []byte(`"web"`), []byte(`"do-not-echo"`)), nil
				case "unreadable", "":
					return nil, errors.New("do-not-echo")
				case "huge":
					return nil, errTooLarge
				default:
					t.Fatalf("unexpected file read: %s", name)
					return nil, nil
				}
			}
			status := run(tt.args, &out, &diagnostic, read, filestest.New())
			if status != tt.status {
				t.Fatalf("status %d, want %d; %s", status, tt.status, &diagnostic)
			}
			if tt.out == "" && out.Len() != 0 || !strings.Contains(out.String(), tt.out) {
				t.Fatalf("stdout: %q", out.String())
			}
			if tt.diagnostic == "" && diagnostic.Len() != 0 || !strings.Contains(diagnostic.String(), tt.diagnostic) {
				t.Fatalf("stderr: %q", diagnostic.String())
			}
			if strings.Contains(diagnostic.String(), "do-not-echo") {
				t.Fatal("diagnostic leaked rejected values")
			}
			if !bytes.Equal(prod, before) {
				t.Fatal("input bytes mutated")
			}
		})
	}
}

// A noun and its operation are one command; the seven spellings they replaced are unknown commands, not known ones
// given bad flags, and a noun asks for the usage, or names nothing on its own or with a word it does not take.
func TestCommandWords(t *testing.T) {
	for _, tt := range []struct {
		args    []string
		outcome outcome
		command string
	}{
		{[]string{"render", "--records", "r", "--profile", "p", "--out", "o"}, misuse, ""},
		{[]string{"compile", "--instance", "i", "--release", "r", "--app", "a", "--profile", "p"}, misuse, ""},
		{[]string{"policy", "--records", "r", "--profile", "p", "--out", "o", "--chart", "c"}, misuse, ""},
		{[]string{"proxy", "--allocation", "a", "--profile", "p"}, misuse, ""},
		{[]string{"chart", "--profile", "p", "--repositories", "r", "--cache", "c"}, misuse, ""},
		{[]string{"release-id", "r42.json"}, misuse, ""},
		{[]string{"instance-revision", "prod.json"}, misuse, ""},
		{[]string{"records", "release-id", "r42.json"}, misuse, ""},
		{[]string{"records"}, misuse, ""},
		{[]string{"release"}, misuse, ""},
		{[]string{"instance"}, misuse, ""},
		{[]string{"records", "deploy"}, misuse, ""},
		{[]string{"deploy", "--help"}, misuse, ""},
		{[]string{"select-release", "--help"}, misuse, ""},
		{[]string{"instance", "--records", "r"}, misuse, ""},
		{[]string{"records", "--help"}, help, ""},
		{[]string{"release", "-h"}, help, ""},
		{[]string{"records", "--help", "extra"}, misuse, ""},
		{[]string{"records", "render", "--help"}, help, "records render"},
		{[]string{"records", "render", "--records", "r"}, misuse, "records render"},
		{[]string{"records", "render", "--records", "r", "--profile", "p", "--out", "o"}, parsed, "records render"},
		{[]string{"records", "compile", "--instance", "i", "--release", "r", "--app", "a", "--profile", "p"}, parsed,
			"records compile"},
		{[]string{"records", "policy", "--records", "r", "--profile", "p", "--out", "o", "--chart", "c"}, parsed,
			"records policy"},
		{[]string{"records", "proxy", "--allocation", "a", "--profile", "p"}, parsed, "records proxy"},
		{[]string{"records", "chart", "--profile", "p", "--repositories", "r", "--cache", "c"}, parsed, "records chart"},
		{[]string{"release", "id", "r42.json"}, parsed, "release id"},
		{[]string{"instance", "id", "prod.json"}, parsed, "instance id"},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			r, got := parse(tt.args)
			if got != tt.outcome || r.command != tt.command {
				t.Fatalf("outcome %d command %q, want %d %q", got, r.command, tt.outcome, tt.command)
			}
			if _, known := commands()[tt.args[0]]; known {
				t.Fatalf("%s is still a command", tt.args[0])
			}
		})
	}
	if r, _ := parse([]string{"release", "id", "r42.json"}); r.release != "r42.json" || r.instance != "" {
		t.Errorf("release id read %+v", r)
	}
	if r, _ := parse([]string{"instance", "id", "prod.json"}); r.instance != "prod.json" || r.release != "" {
		t.Errorf("instance id read %+v", r)
	}
}

// The usage names every command the dispatcher runs as it is typed, and none of the spellings they replaced.
func TestUsageNamesEveryCommand(t *testing.T) {
	for command := range commands() {
		if !strings.Contains(usage, "\n  swhurl-v2 "+command+" ") && !strings.Contains(usage, "\n  swhurl-v2 "+command+"\n") {
			t.Errorf("usage has no line for %s", command)
		}
	}
	for _, stale := range []string{"change remains for composite requests", "console routes/jobs are unchanged", "record mode only"} {
		if strings.Contains(usage, stale) {
			t.Errorf("usage contains stale review guidance: %s", stale)
		}
	}
	for _, want := range []string{
		"  swhurl-v2 promote --app APPLICATION --env staging --image REPOSITORY@sha256:DIGEST --open-pr \\\n" +
			"      --requested-by IDENTITY [--volume-size MIB] [--repository OWNER/REPO] [--expect COMMIT] [--dry-run]\n",
		"  swhurl-v2 promote --records DIR --app APPLICATION --env prod --profile PROFILE.json [--expect REVISION] [--volume-size MIB] \\\n" +
			"      --out DIR [--calls CALLS.json] [--egress EGRESS.json]\n",
	} {
		if !strings.Contains(usage, want) {
			t.Errorf("usage missing promote synopsis:\n%s", want)
		}
	}

	for _, old := range []string{"render", "compile", "policy", "proxy", "chart", "release-id", "instance-revision",
		"edit", "deploy", "select-release"} {
		if strings.Contains(usage, "swhurl-v2 "+old+" ") {
			t.Errorf("usage still spells %s", old)
		}
	}
}

type failedWriter struct{ short bool }

func (w failedWriter) Write(b []byte) (int, error) {
	if w.short {
		return len(b) - 1, nil
	}
	return 0, io.ErrClosedPipe
}

func TestOutputFailure(t *testing.T) {
	for _, writer := range []io.Writer{failedWriter{}, failedWriter{true}} {
		var diagnostic bytes.Buffer
		status := run([]string{"release", "id", "r42"}, writer, &diagnostic, func(string) ([]byte, error) { return fixture(t, "r42.json"), nil }, filestest.New())
		if status != 1 || !strings.Contains(diagnostic.String(), "io") {
			t.Fatalf("output failure: %d %s", status, &diagnostic)
		}
	}
}

func TestReadInputLimit(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		size     int
		tooLarge bool
	}{{maxInput, false}, {maxInput + 1, true}} {
		path := filepath.Join(dir, "input.json")
		if err := os.WriteFile(path, bytes.Repeat([]byte(" "), tt.size), 0600); err != nil {
			t.Fatal(err)
		}
		data, err := readInput(path)
		if errors.Is(err, errTooLarge) != tt.tooLarge || !tt.tooLarge && (err != nil || len(data) != tt.size) {
			t.Fatalf("size %d: %d bytes, %v", tt.size, len(data), err)
		}
	}
	if _, err := readInput(filepath.Join(dir, "missing.json")); err == nil || errors.Is(err, errTooLarge) {
		t.Fatalf("a missing file is an I/O error: %v", err)
	}
}

func TestBinary(t *testing.T) {
	// Build once, then invoke the real binary with no PATH, service configuration or credentials.
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "swhurl-v2")
	build := exec.Command(goTool, "build", "-trimpath", "-buildvcs=false", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=go1.26.0", "GOPROXY=off", "GOSUMDB=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	dir := t.TempDir()
	originals := map[string][]byte{}
	for _, file := range []string{"r41.json", "r42.json", "staging.json", "prod.json", "app.json", "profile.json"} {
		b := fixture(t, file)
		originals[file] = b
		if err := os.WriteFile(filepath.Join(dir, file), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// invoke runs the binary; a refusal must print its code (or "io: ...") on stderr.
	invoke := func(want int, diagnosticWant string, args ...string) []byte {
		t.Helper()
		command := exec.Command(binary, args...)
		command.Dir = dir
		command.Env = []string{"PATH=", "HOME=" + dir}
		var out, diagnostic bytes.Buffer
		command.Stdout = &out
		command.Stderr = &diagnostic
		err := command.Run()
		status := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			status = exit.ExitCode()
		}
		if status != want {
			t.Fatalf("%v: exit %d, want %d: %s", args, status, want, &diagnostic)
		}
		if want != 0 && out.Len() != 0 {
			t.Fatal("refusal emitted a result")
		}
		if want == 0 && diagnostic.Len() != 0 {
			t.Fatalf("success diagnostic: %s", &diagnostic)
		}
		if !strings.HasPrefix(diagnostic.String(), diagnosticWant) {
			t.Fatalf("%v: stderr %q, want it to start with %q", args, &diagnostic, diagnosticWant)
		}
		return out.Bytes()
	}
	id := strings.TrimSpace(string(invoke(0, "", "release", "id", "r42.json")))
	revision := strings.TrimSpace(string(invoke(0, "", "instance", "id", "prod.json")))
	out := invoke(0, "", "app", "deploy", "--instance", "prod.json", "--release", "r42.json", "--expect", revision)
	after, err := kernel.DecodeInstance(out)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := kernel.DecodeInstance(originals["prod.json"])
	want := before
	want.Release = kernel.ReleaseID(id)
	// A record carrying declaration lists is not comparable: "more than the release changed" is a deep
	// comparison.
	if !reflect.DeepEqual(after, want) {
		t.Fatal("binary changed more than release")
	}
	if err := os.WriteFile(filepath.Join(dir, "selected.json"), out, 0600); err != nil {
		t.Fatal(err)
	}
	newRevision := strings.TrimSpace(string(invoke(0, "", "instance", "id", "selected.json")))
	again := invoke(0, "", "app", "deploy", "--instance", "selected.json", "--release", "r42.json", "--expect", newRevision)
	if !bytes.Equal(out, again) {
		t.Fatal("binary no-op changed output")
	}
	invoke(2, "stale_instance:", "app", "deploy", "--instance", "selected.json", "--release", "r42.json", "--expect", revision)
	for _, bad := range []struct {
		data []byte
		want string
	}{
		{bytes.ReplaceAll(originals["r42.json"], []byte("demo-orders"), []byte("other")), "wrong_application:"},
		{bytes.ReplaceAll(originals["r42.json"], []byte(`"web"`), []byte(`"job"`)), "unsupported: runtime.kind:"},
		{bytes.ReplaceAll(originals["r42.json"], []byte(`"runtime":`), []byte(`"grants":{"exposure":"public"},"runtime":`)), "unsupported: release:"},
	} {
		if err := os.WriteFile(filepath.Join(dir, "bad.json"), bad.data, 0600); err != nil {
			t.Fatal(err)
		}
		invoke(2, bad.want, "app", "deploy", "--instance", "prod.json", "--release", "bad.json", "--expect", revision)
		actual, _ := os.ReadFile(filepath.Join(dir, "bad.json"))
		if !bytes.Equal(actual, bad.data) {
			t.Fatal("refusal changed candidate file")
		}
	}
	compiled := invoke(0, "", "records", "compile", "--instance", "prod.json", "--release", "r41.json", "--app", "app.json", "--profile", "profile.json")
	if !bytes.Equal(compiled, fixture(t, "compiled/prod.json")) {
		t.Fatal("the binary's compilation differs from the golden document")
	}
	invoke(2, "wrong_release:", "records", "compile", "--instance", "staging.json", "--release", "r41.json", "--app", "app.json", "--profile", "profile.json")
	invoke(1, "io: release:", "release", "id", "missing.json")
	if err := os.WriteFile(filepath.Join(dir, "huge.json"), bytes.Repeat([]byte(" "), maxInput+1), 0600); err != nil {
		t.Fatal(err)
	}
	invoke(2, "invalid: release: input file is larger than 1 MiB", "release", "id", "huge.json")
	for file, before := range originals {
		after, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("input file changed: %s", file)
		}
	}
	selected, _ := os.ReadFile(filepath.Join(dir, "selected.json"))
	if !bytes.Equal(out, selected) {
		t.Fatal("stale refusal changed instance file")
	}
}

// inputs are the fixture files compile reads, by the name the command line uses.
func inputs(t *testing.T) func(string) ([]byte, error) {
	t.Helper()
	docs := map[string][]byte{"prod.json": fixture(t, "prod.json"), "r41.json": fixture(t, "r41.json"),
		"app.json": fixture(t, "app.json"), "profile.json": fixture(t, "profile.json")}
	return func(name string) ([]byte, error) { return docs[name], nil }
}

func compileArgs(dir string) []string {
	return []string{"records", "compile", "--instance", "prod.json", "--release", "r41.json", "--app", "app.json", "--profile", "profile.json", "--out", dir}
}

// --out writes the compiled files and prints one line per path, not the document.
func TestCompileOut(t *testing.T) {
	dir := t.TempDir()
	var out, diagnostic bytes.Buffer
	if status := run(compileArgs(dir), &out, &diagnostic, inputs(t), files.New()); status != 0 {
		t.Fatalf("status %d: %s", status, &diagnostic)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 6 {
		t.Fatalf("%d lines for 6 files: %q", len(lines), out.String())
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "written ") {
			t.Errorf("line %q, want a written outcome", line)
		}
	}
	if strings.Contains(out.String(), "v2-compilation") {
		t.Error("--out printed the document")
	}
	// The unit lands where kustomize can list it; the instance files stay under the profile's root.
	for _, path := range []string{"clusters/home/app-demo-orders-prod.json", "v2-apps/instances/demo-orders/prod/networkpolicy.json"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	// A repeat changes nothing.
	out.Reset()
	if status := run(compileArgs(dir), &out, &diagnostic, inputs(t), files.New()); status != 0 {
		t.Fatalf("repeat status %d: %s", status, &diagnostic)
	}
	for _, line := range strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n") {
		if !strings.HasPrefix(line, "unchanged ") {
			t.Errorf("repeat line %q, want unchanged", line)
		}
	}
}

// A destination may not resolve into a checkout's apps/, where v1 records its instances: not when it
// is named as apps/, not through a symlink, and not when it only looks like one.
func TestCompileOutRefusesTheAppTree(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"clusters", "apps"} {
		if err := os.MkdirAll(filepath.Join(repo, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(repo, "out-link")
	if err := os.Symlink(filepath.Join(repo, "apps"), link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	for _, dir := range []string{filepath.Join(repo, "apps"), filepath.Join(repo, "apps", "demo"), link} {
		t.Run(dir, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			if status := run(compileArgs(dir), &out, &diagnostic, inputs(t), files.New()); status != 2 {
				t.Fatalf("status %d, want 2: %s", status, &diagnostic)
			}
			if !strings.Contains(diagnostic.String(), files.RefusedDestination) || out.Len() != 0 {
				t.Fatalf("stdout %q, stderr %q", out.String(), diagnostic.String())
			}
			if strings.Contains(diagnostic.String(), dir) {
				t.Error("the refusal echoed the destination")
			}
		})
	}
	entries, err := os.ReadDir(filepath.Join(repo, "apps"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("a refused destination wrote %d entries into apps/", len(entries))
	}
	// A folder that merely has "apps" in its path, outside any checkout, is an ordinary destination.
	elsewhere := filepath.Join(t.TempDir(), "home", "apps", "project", "out")
	var out, diagnostic bytes.Buffer
	if status := run(compileArgs(elsewhere), &out, &diagnostic, inputs(t), files.New()); status != 0 {
		t.Fatalf("a non-checkout apps/ path: status %d: %s", status, &diagnostic)
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "clusters", "home", "app-demo-orders-prod.json")); err != nil {
		t.Errorf("the unit was not written: %v", err)
	}
}

// An explicitly empty destination is a usage error, not a request to print the document.
func TestCompileOutRejectsAnEmptyDestination(t *testing.T) {
	var out, diagnostic bytes.Buffer
	args := []string{"records", "compile", "--instance", "prod.json", "--release", "r41.json", "--app", "app.json", "--profile", "profile.json", "--out", ""}
	if status := run(args, &out, &diagnostic, inputs(t), files.New()); status != 2 {
		t.Fatalf("status %d, want 2", status)
	}
	if !strings.Contains(diagnostic.String(), "usage") || strings.Contains(out.String(), "v2-compilation") {
		t.Fatalf("stdout %q, stderr %q", out.String(), diagnostic.String())
	}
}

// The command hands the compiled files to the adapter and maps its failures to exit codes.
func TestCompileOutAdapterOutcomes(t *testing.T) {
	var out, diagnostic bytes.Buffer
	fake := filestest.New()
	if status := run(compileArgs("/destination"), &out, &diagnostic, inputs(t), fake); status != 0 {
		t.Fatalf("status %d: %s", status, &diagnostic)
	}
	if fake.Writes != 1 || len(fake.Files) != 6 {
		t.Fatalf("%d writes of %d files", fake.Writes, len(fake.Files))
	}
	for _, tt := range []struct {
		fail   error
		status int
	}{{&files.Error{Code: files.RefusedDestination, Path: "x", Reason: "symlink_in_path"}, 2},
		{&files.Error{Code: files.IO, Path: "x", Reason: "cannot write the file"}, 1}} {
		diagnostic.Reset()
		fake.Fail = tt.fail
		if status := run(compileArgs("/destination"), &out, &diagnostic, inputs(t), fake); status != tt.status {
			t.Errorf("status %d, want %d: %s", status, tt.status, &diagnostic)
		}
	}
}

// A folder named on the line is read or the command fails: an absent one is an I/O error, never an instance that
// silently publishes nothing. The documents themselves reach the compiled folder through the same flag.
func TestCompileReadsTheOffersFolderItIsGiven(t *testing.T) {
	args := []string{"records", "compile", "--instance", "../../testdata/staging.json", "--release", "../../testdata/r42.json",
		"--app", "../../testdata/app.json", "--profile", "../../profile.json", "--out", t.TempDir()}
	var out, diagnostic bytes.Buffer
	absent := append(slices.Clone(args), "--offers", filepath.Join(t.TempDir(), "absent"))
	if status := run(absent, &out, &diagnostic, os.ReadFile, files.New()); status != 1 ||
		!strings.Contains(diagnostic.String(), "io: offers") {
		t.Fatalf("status %d: %s", status, diagnostic.String())
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "openapi.json"), []byte("{\"openapi\":\"3.0.0\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	destination := t.TempDir()
	given := append(slices.Clone(args[:len(args)-2]), "--offers", folder, "--out", destination)
	if status := run(given, &out, &diagnostic, os.ReadFile, files.New()); status != 0 {
		t.Fatalf("status %d: %s", status, diagnostic.String())
	}
	written, err := os.ReadFile(filepath.Join(destination, "v2-apps/instances/demo-orders/staging/offers/openapi.json"))
	if err != nil || len(written) == 0 {
		t.Fatalf("the document was not written beside the manifests: %v", err)
	}
}

// The retired verb is unknown even with formerly valid flags; it cannot reach I/O.
func TestChangeVerbIsRefused(t *testing.T) {
	for _, args := range [][]string{{"change"}, {"change", "--help"}, {"change", "--kind", "scale", "--app", "demo-orders", "--env", "staging", "--replicas", "3", "--requested-by", "operator@example.test"}} {
		r, outcome := parse(args)
		if outcome != misuse || r.command != "" {
			t.Fatalf("%v: outcome=%v command=%q", args, outcome, r.command)
		}
		var out, diagnostic bytes.Buffer
		c := cli{readFile: func(string) ([]byte, error) { t.Fatal("file I/O"); return nil, nil }, getenv: func(string) string { t.Fatal("environment I/O"); return "" }}
		if status := runWith(args, &out, &diagnostic, c); status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "usage") {
			t.Fatalf("%v: status=%d out=%q diagnostic=%q", args, status, out.String(), diagnostic.String())
		}
	}
}
