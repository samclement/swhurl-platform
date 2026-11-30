package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/nats"
	"github.com/samclement/swhurl-platform/v2/adapters/nats/natstest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// flagsTestDocument is what a test instance's image declares: one flag of each kind, so the card's typing shows.
const flagsTestDocument = `{
  "checkout": {"type": "boolean", "description": "Offer the new checkout", "default": false, "prod": true},
  "batch-size": {"type": "integer", "default": 100, "min": 1, "max": 1000},
  "theme": {"type": "string", "default": "plain", "enum": ["plain", "dark"]}
}`

// flagsClock is the instant the card measures an override's age from.
var flagsClock = time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

// flagsRecords writes one instance's records tree, with the document its image offers.
func flagsRecords(t *testing.T, document string) string {
	t.Helper()
	root := t.TempDir()
	folder := filepath.Join(kernel.RecordFolder(root, "demo-shop", "staging"), "offers")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if document != "" {
		if err := os.WriteFile(filepath.Join(folder, kernel.DocumentRoles["flags"]), []byte(document), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// flagsCLI is the binary's own cli with the two effects a card has: an environment and a store.
func flagsCLI(seed string, store nats.KV) cli {
	return cli{readFile: os.ReadFile, getenv: func(name string) string {
		if name == "NATS_SEED" {
			return seed
		}
		return ""
	}, natsStore: func(_ context.Context, _, _, _ string) (nats.KV, error) { return store, nil },
		clock: func() time.Time { return flagsClock }}
}

// flagsRun goes through the binary's parser and dispatcher with an in-memory external store.
func flagsRun(t *testing.T, root string, store nats.KV, action string, arguments ...string) (flagsDocument, string, string, int) {
	t.Helper()
	var out, diagnostic bytes.Buffer
	args := append([]string{"app", "flag", action, "--records", root, "--app", "demo-shop", "--env", "staging",
		"--requested-by", "operator@example.test", "--json"}, arguments...)
	status := runWith(args, &out, &diagnostic, flagsCLI("a-seed", store))
	var report flagsDocument
	if status == 0 {
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatalf("the report: %v\n%s", err, out.String())
		}
	}
	return report, out.String(), diagnostic.String(), status
}

// Each form of value is typed by the declaration, stored, read back and audited once. False and zero are values.
func TestFlagsSetWritesAndReportsWhatIsStored(t *testing.T) {
	for _, test := range []struct {
		name, text, encoded string
		value               any
	}{
		{"checkout", "true", "true", true},
		{"checkout", "false", "false", false},
		{"batch-size", "25", "25", float64(25)},
		{"theme", "dark", `"dark"`, "dark"},
		{"message", "", `""`, ""},
		{"message", "a=b", `"a=b"`, "a=b"},
		{"zero", "0", "0", float64(0)},
	} {
		t.Run(test.name+"="+test.text, func(t *testing.T) {
			fake := natstest.New()
			document := strings.TrimSuffix(flagsTestDocument, "}") +
				`, "message": {"type": "string", "default": "hello"}, "zero": {"type": "integer", "default": 1}}`
			report, _, diagnostic, status := flagsRun(t, flagsRecords(t, document), fake, "set", "--name", test.name, "--value", test.text)
			if status != 0 || report.Kind != "v2-flags" || report.Version != 1 || !report.Writable || report.Problem != "" ||
				report.Instance.Application != "demo-shop" || report.Instance.Environment != "staging" {
				t.Fatalf("status %d, report %+v, diagnostic %q", status, report, diagnostic)
			}
			if len(fake.Writes) != 1 || fake.Writes[0].Subject != kernel.FlagSubject("staging", "demo-shop", test.name) ||
				string(fake.Writes[0].Value) != test.encoded || !fake.Closed {
				t.Fatalf("the write: %+v, closed %v", fake.Writes, fake.Closed)
			}
			found := false
			for _, row := range report.Rows {
				if row.Name == test.name {
					found = true
					if row.Override == nil || !row.Override.Readable || row.Override.Value != test.value || row.Effective != test.value ||
						!row.Overridden || row.StoredAt != natstest.StoredAt || row.Stale || row.Declaration == nil {
						t.Fatalf("read-back row: %+v", row)
					}
				}
			}
			wantAudit := "[AUDIT] operator@example.test flag demo-shop/staging " + test.name + " = " + test.encoded + "\n"
			if !found || diagnostic != wantAudit {
				t.Fatalf("found %v, audit %q, want %q", found, diagnostic, wantAudit)
			}
		})
	}
}

// A clear needs no declaration: it can remove an old override or recover from a malformed declaration.
func TestFlagsClearRemovesTheOverride(t *testing.T) {
	for _, document := range []string{flagsTestDocument, "", `{"checkout": {"type": "flag"}}`} {
		fake := natstest.New()
		fake.Entries[kernel.FlagSubject("staging", "demo-shop", "theme")] = nats.Message{Value: []byte(`"dark"`)}
		report, _, diagnostic, status := flagsRun(t, flagsRecords(t, document), fake, "clear", "--name", "theme")
		if status != 0 || len(fake.Writes) != 1 || fake.Writes[0].Headers["KV-Operation"] != "DEL" ||
			len(fake.Writes[0].Value) != 0 || !fake.Closed ||
			!strings.HasPrefix(diagnostic, "[AUDIT] operator@example.test flag demo-shop/staging theme cleared\n") {
			t.Fatalf("status %d, clear %+v, diagnostic %q", status, fake.Writes, diagnostic)
		}
		for _, row := range report.Rows {
			if row.Name == "theme" && (row.Overridden || row.Override != nil || row.Effective != "plain") {
				t.Fatalf("the row after the clear: %+v", row)
			}
		}
	}
}

// Text retains the card's useful context after a change; audit is on stderr, never mixed into stdout JSON or rows.
func TestFlagsTextStatesEachRow(t *testing.T) {
	fake := natstest.New()
	fake.Entries[kernel.FlagSubject("staging", "demo-shop", "old-banner")] = nats.Message{Value: []byte("true"),
		StoredAt: flagsClock.AddDate(0, 0, -20).Format(time.RFC3339Nano)}
	var out, diagnostic bytes.Buffer
	status := runWith([]string{"app", "flag", "set", "--records", flagsRecords(t, flagsTestDocument), "--app", "demo-shop",
		"--env", "staging", "--name", "theme", "--value", "dark", "--requested-by", "operator@example.test"},
		&out, &diagnostic, flagsCLI("a-seed", fake))
	wanted := "batch-size = 100\ncheckout = false\ntheme = dark (override \"dark\"), set today\n" +
		"old-banner = true (override true), set 20 days ago, stale (not declared: the app ignores this override)\n"
	if status != 0 || out.String() != wanted ||
		diagnostic.String() != "[AUDIT] operator@example.test flag demo-shop/staging theme = \"dark\"\n" {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), diagnostic.String())
	}
}

// A review refusal is exact and precedes files, environment/credentials, the store, and any output report.
func TestFlagsRefusesReviewBeforeIO(t *testing.T) {
	for _, action := range []string{"set", "clear"} {
		for _, inputs := range [][]string{nil, {"--records", "nowhere", "--app", "demo-shop", "--env", "staging",
			"--name", "theme", "--requested-by", "operator@example.test"}} {
			args := append([]string{"app", "flag", action, "--open-pr"}, inputs...)
			var out, diagnostic bytes.Buffer
			status := runWith(args, &out, &diagnostic, cli{
				readFile: func(string) ([]byte, error) { t.Fatal("read a file"); return nil, nil },
				getenv:   func(string) string { t.Fatal("read credentials"); return "" },
				natsStore: func(context.Context, string, string, string) (nats.KV, error) {
					t.Fatal("opened store")
					return nil, nil
				},
			})
			want := "refused: effect/unoffered: app flag writes the runtime store; review is not offered\n"
			if status != 2 || out.Len() != 0 || diagnostic.String() != want {
				t.Fatalf("%v: status %d, stdout %q, stderr %q", args, status, out.String(), diagnostic.String())
			}
		}
	}
}

// Runtime has neither a read-only spelling nor a review/concurrency alias. Identity and value cannot be implicit.
func TestFlagsGrammar(t *testing.T) {
	base := []string{"app", "flag", "set", "--records", "nowhere", "--app", "demo-shop", "--env", "staging", "--name", "theme"}
	for _, args := range [][]string{
		{"flags"}, {"flags", "--set", "theme=dark"}, {"app", "flag"}, {"app", "flag", "read"},
		append(append([]string{}, base...), "--value", "dark"),
		append(append([]string{}, base...), "--requested-by", "operator@example.test"),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", ""),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", " "),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", "one\n[AUDIT] two"),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", "operator", "--expect", "revision"),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", "operator", "--name", "other"),
		append(append([]string{}, base...), "--value", "dark", "--value", "plain", "--requested-by", "operator"),
		append(append([]string{}, base...), "--value", "dark", "--requested-by", "operator", "--requested-by", "other"),
		{"app", "flag", "clear", "--value", "dark"},
	} {
		var out, diagnostic bytes.Buffer
		status := runWith(args, &out, &diagnostic, cli{readFile: func(string) ([]byte, error) {
			t.Fatal("usage error read a file")
			return nil, nil
		}})
		if status != 2 || out.Len() != 0 || !strings.HasPrefix(diagnostic.String(), "usage:") {
			t.Errorf("%v: status %d, stdout %q, stderr %q", args, status, out.String(), diagnostic.String())
		}
	}
	for _, args := range [][]string{{"app", "flag", "--help"}, {"app", "flag", "set", "--help"}, {"app", "flag", "clear", "--help"}} {
		if _, outcome := parse(args); outcome != help {
			t.Errorf("%v: outcome %v", args, outcome)
		}
	}
}

// A refused value/name or failed write never prints a success report or an audit receipt.
func TestFlagsRefusesInTheCardsOwnWords(t *testing.T) {
	for _, test := range []struct{ action, name, value, want string }{
		{"set", "old-banner", "true", "demo-shop/staging runs an image that does not declare old-banner"},
		{"set", "batch-size", "0", "the value is outside min and max"},
		{"set", "checkout", "yes", "choose true or false"},
		{"set", "theme", "bright", "the value must be one of plain, dark"},
		{"clear", "bad/name", "", "not a flag name"},
	} {
		fake := natstest.New()
		args := []string{"--name", test.name}
		if test.action == "set" {
			args = append(args, "--value", test.value)
		}
		_, out, diagnostic, status := flagsRun(t, flagsRecords(t, flagsTestDocument), fake, test.action, args...)
		if status != 2 || out != "" || !strings.Contains(diagnostic, test.want) || strings.Contains(diagnostic, "[AUDIT]") || len(fake.Writes) != 0 {
			t.Errorf("%+v: status %d, stdout %q, stderr %q, writes %+v", test, status, out, diagnostic, fake.Writes)
		}
	}
}

// An environment the platform does not have is refused before reading any input.
func TestFlagsRefusesAnEnvironmentItDoesNotHave(t *testing.T) {
	var out, diagnostic bytes.Buffer
	status := runWith([]string{"app", "flag", "clear", "--records", "nowhere", "--app", "demo-shop", "--env", "qa",
		"--name", "theme", "--requested-by", "operator"}, &out, &diagnostic, cli{readFile: func(string) ([]byte, error) {
		t.Fatal("read a file")
		return nil, nil
	}})
	if status != 2 || !strings.Contains(diagnostic.String(), "qa is not an environment: staging or prod") {
		t.Fatalf("status %d, %q", status, diagnostic.String())
	}
}

// A broker can return a newer value than we put: the report and receipt must use the read, not echo the request.
type flagReadbackStore struct {
	*natstest.Fake
	readValue []byte
	readError error
}

func (f flagReadbackStore) Put(ctx context.Context, subject string, value []byte, headers map[string]string) error {
	if err := f.Fake.Put(ctx, subject, value, headers); err != nil {
		return err
	}
	if f.readValue != nil {
		f.Entries[subject] = nats.Message{Value: f.readValue}
	}
	f.Fail = f.readError
	return nil
}

func TestFlagsReadBackInsteadOfEchoingInput(t *testing.T) {
	for _, test := range []struct {
		stored string
		want   any
	}{
		{`"plain"`, "plain"}, {"null", nil},
	} {
		fake := flagReadbackStore{Fake: natstest.New(), readValue: []byte(test.stored)}
		report, out, diagnostic, status := flagsRun(t, flagsRecords(t, flagsTestDocument), fake, "set", "--name", "theme", "--value", "dark")
		if status != 0 || report.Rows[2].Override.Value != test.want || !report.Rows[2].Override.Readable ||
			!strings.Contains(out, `"value": `+test.stored) ||
			diagnostic != "[AUDIT] operator@example.test flag demo-shop/staging theme = "+test.stored+"\n" {
			t.Fatalf("status %d, report %+v, stdout %q, audit %q", status, report, out, diagnostic)
		}
	}
}

func TestFlagsReadBackFailureIsNotSuccess(t *testing.T) {
	fake := flagReadbackStore{Fake: natstest.New(), readError: errors.New("store read failed")}
	_, out, diagnostic, status := flagsRun(t, flagsRecords(t, flagsTestDocument), fake, "set", "--name", "theme", "--value", "dark")
	if status != 1 || out != "" || len(fake.Writes) != 1 || !fake.Closed ||
		diagnostic != "[AUDIT] operator@example.test flag demo-shop/staging theme = unknown\n"+
			"app flag: write completed, but read-back failed: Overrides could not be read: store read failed\n" {
		t.Fatalf("status %d, stdout %q, stderr %q, writes %+v", status, out, diagnostic, fake.Writes)
	}
}

func TestFlagsStoreFailuresDoNotAudit(t *testing.T) {
	for _, seed := range []string{"", "a-seed"} {
		fake := natstest.New()
		fake.Fail = errors.New("cannot write NATS")
		var out, diagnostic bytes.Buffer
		status := runWith([]string{"app", "flag", "clear", "--records", flagsRecords(t, flagsTestDocument), "--app", "demo-shop",
			"--env", "staging", "--name", "theme", "--requested-by", "operator"}, &out, &diagnostic, flagsCLI(seed, fake))
		if status != 2 || out.Len() != 0 || diagnostic.Len() == 0 || strings.Contains(diagnostic.String(), "[AUDIT]") || len(fake.Writes) != 0 {
			t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), diagnostic.String())
		}
	}
}

// File failures and sign-in failures are not absence and never become a successful runtime change.
func TestFlagsInputAndSignInFailures(t *testing.T) {
	for _, test := range []struct {
		name                 string
		fileError, openError error
		status               int
		want                 string
	}{
		{"file", errors.New("cannot read offers"), nil, 1, "io: the instance's offered flags document: cannot read input file"},
		{"sign-in", nil, errors.New("cannot reach NATS"), 2, "cannot reach NATS"},
	} {
		t.Run(test.name, func(t *testing.T) {
			opened := false
			c := flagsCLI("a-seed", nil)
			c.readFile = func(string) ([]byte, error) { return []byte(flagsTestDocument), test.fileError }
			c.natsStore = func(context.Context, string, string, string) (nats.KV, error) {
				opened = true
				return nil, test.openError
			}
			var out, diagnostic bytes.Buffer
			status := runWith([]string{"app", "flag", "set", "--records", "records", "--app", "demo-shop", "--env", "staging",
				"--name", "theme", "--value", "dark", "--requested-by", "operator"}, &out, &diagnostic, c)
			if status != test.status || out.Len() != 0 || diagnostic.String() != test.want+"\n" || opened != (test.fileError == nil) {
				t.Fatalf("status %d, stdout %q, stderr %q, opened %v", status, out.String(), diagnostic.String(), opened)
			}
		})
	}
}
