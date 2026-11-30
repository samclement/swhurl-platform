package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// appReport is the document an app operation writes.
type appReport struct {
	Kind            string `json:"kind"`
	Change          string `json:"change"`
	Application     string `json:"application"`
	Environment     string `json:"environment"`
	Before, After   string
	ResolutionStale bool     `json:"resolutionStale"`
	AllocationStale bool     `json:"allocationStale"`
	Instances       []string `json:"instances"`
	Files           []struct {
		Path  string `json:"path"`
		State string `json:"state"`
	} `json:"files"`
}

// operationTree is a records tree for one instance, as a checkout keeps it: the destination that writes it is its
// parent.
func operationTree(t *testing.T) string {
	t.Helper()
	return recordsTree(t)
}

// appRun runs one app operation and reports what the command made of it. The destination is the tree's parent, as a
// checkout names it: the record is written where it was read.
func appRun(t *testing.T, root, command string, extra ...string) (int, appReport, string, *filestest.Fake) {
	t.Helper()
	writer := filestest.New()
	var stdout, diagnostic bytes.Buffer
	args := append([]string{command, "--records", root, "--app", recordsFixture,
		"--profile", "../../testdata/profile.json", "--out", filepath.Dir(root)}, extra...)
	status := run(args, &stdout, &diagnostic, os.ReadFile, writer)
	var report appReport
	if stdout.Len() > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
			t.Fatalf("the report is not JSON: %v\n%s", err, stdout.String())
		}
	}
	return status, report, diagnostic.String(), writer
}

// writtenInstance is the record the run wrote.
func writtenInstance(t *testing.T, writer *filestest.Fake) kernel.InstanceSpec {
	t.Helper()
	record, written := writer.Contents["v2-records/"+recordsFixture+"/staging/instance.json"]
	if !written {
		t.Fatal("the record was not written")
	}
	instance, err := kernel.DecodeInstance(record)
	if err != nil {
		t.Fatalf("the written record is %s (%v)", record, err)
	}
	return instance
}

// One setting's operation writes the instance's record and the files it renders, and says what it changed.
func TestAppScaleCLI(t *testing.T) {
	root := operationTree(t)
	status, report, diagnostic, writer := appRun(t, root, "app scale", "--env", "staging", "--replicas", "3")
	if status != 0 {
		t.Fatalf("app scale exited %d: %s", status, diagnostic)
	}
	if report.Kind != "v2-edit" || report.Change != "replicas" || report.Application != recordsFixture ||
		report.Environment != "staging" {
		t.Fatalf("the report is %+v", report)
	}
	if report.Before == report.After || report.ResolutionStale || report.AllocationStale {
		t.Errorf("the report's identities are %s → %s (stale %v/%v)", report.Before, report.After,
			report.ResolutionStale, report.AllocationStale)
	}
	if instance := writtenInstance(t, writer); instance.Configuration.Replicas != 3 {
		t.Fatalf("the written record states %d replicas", instance.Configuration.Replicas)
	}
	if _, kept := writer.Contents["v2-records/demo-orders/staging/events.sops.yaml"]; kept {
		t.Error("the operation wrote the seed, which is a declared input it copies nowhere")
	}
	if _, written := writer.Contents["v2-apps/instances/demo-orders/staging/helmrelease.json"]; !written {
		t.Error("the compiled files were not written")
	}
}

// Every setting and declaration operation writes the fact it names, under the change its report states.
func TestAppOperationsWriteTheirFact(t *testing.T) {
	for _, test := range []struct {
		command string
		flags   []string
		seed    func(kernel.InstanceSpec) kernel.InstanceSpec
		change  string
		fact    func(kernel.InstanceSpec) any
		want    any
	}{
		{command: "app memory", flags: []string{"--env", "staging", "--limit", "512"}, change: "memoryMiB",
			fact: func(s kernel.InstanceSpec) any { return s.Configuration.MemoryMiB }, want: int32(512)},
		{command: "app expose", flags: []string{"--env", "staging", "--exposure", "authenticated-web"},
			change: "exposure", fact: func(s kernel.InstanceSpec) any { return s.Grants.Exposure },
			want: "authenticated-web"},
		{command: "app connect", flags: []string{"--env", "staging", "--call", "demo-shop", "--call", "demo-shopper"},
			change: "calls", fact: func(s kernel.InstanceSpec) any { return s.Calls },
			want: []string{"demo-shop", "demo-shopper"}},
		{command: "app disconnect", flags: []string{"--env", "staging", "--call", "demo-shop"},
			seed:   func(s kernel.InstanceSpec) kernel.InstanceSpec { s.Calls = []string{"demo-shop"}; return s },
			change: "calls", fact: func(s kernel.InstanceSpec) any { return s.Calls }, want: []string(nil)},
		{command: "app subscribe", flags: []string{"--env", "staging", "--event", "demo-shop.order"},
			seed:   func(s kernel.InstanceSpec) kernel.InstanceSpec { s.Events.Key = userKey; return s },
			change: "subscriptions", fact: func(s kernel.InstanceSpec) any { return s.Events.Subscriptions },
			want: []string{"demo-shop.order"}},
		{command: "app unsubscribe", flags: []string{"--env", "staging", "--event", "demo-shop.order"},
			seed: func(s kernel.InstanceSpec) kernel.InstanceSpec {
				s.Events = kernel.Events{Key: userKey, Subscriptions: []string{"demo-shop.order"}}
				return s
			},
			change: "subscriptions", fact: func(s kernel.InstanceSpec) any { return s.Events.Subscriptions },
			want: []string(nil)},
		{command: "app allow", flags: []string{"--env", "staging", "--name", "team:ops", "--name", "demo-shop"},
			change: "allows", fact: func(s kernel.InstanceSpec) any { return s.Allows },
			want: []string{"demo-shop", "team:ops"}},
		{command: "app disallow", flags: []string{"--env", "staging", "--name", "team:ops"},
			seed:   func(s kernel.InstanceSpec) kernel.InstanceSpec { s.Allows = []string{"team:ops"}; return s },
			change: "allows", fact: func(s kernel.InstanceSpec) any { return s.Allows }, want: []string(nil)},
		{command: "app egress", flags: []string{"--env", "staging", "--grant", "API.Stripe.COM",
			"--grant", "example.com:8443"}, change: "egress",
			fact: func(s kernel.InstanceSpec) any { return s.Grants.Egress },
			want: []string{"api.stripe.com", "example.com:8443"}},
		{command: "app egress", flags: []string{"--env", "staging", "--drop-grant", "API.Stripe.COM"},
			seed: func(s kernel.InstanceSpec) kernel.InstanceSpec {
				s.Grants.Egress = []string{"api.stripe.com", "example.com:8443"}
				return s
			},
			change: "egress", fact: func(s kernel.InstanceSpec) any { return s.Grants.Egress },
			want: []string{"example.com:8443"}},
	} {
		t.Run(test.command+" "+strings.Join(test.flags, " "), func(t *testing.T) {
			root := operationTree(t)
			if test.seed != nil {
				seedRecord(t, root, test.seed)
			}
			status, report, diagnostic, writer := appRun(t, root, test.command, test.flags...)
			if status != 0 {
				t.Fatalf("%s exited %d: %s", test.command, status, diagnostic)
			}
			if report.Change != test.change {
				t.Errorf("the report states the change %q, want %q", report.Change, test.change)
			}
			if got := test.fact(writtenInstance(t, writer)); !reflect.DeepEqual(got, test.want) {
				t.Errorf("the record states %v, want %v", got, test.want)
			}
		})
	}
}

// userKey is a user nkey's public half, which is all a record ever states.
const userKey = "U" + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// seedRecord puts the fixture record through change and writes it back where the tree holds it, with a seed for an
// instance that states a broker key: v2 never reads the ciphertext, so any encrypted value will do.
func seedRecord(t *testing.T, root string, change func(kernel.InstanceSpec) kernel.InstanceSpec) {
	t.Helper()
	folder := filepath.Join(root, recordsFixture, "staging")
	instance, err := kernel.DecodeInstance(fixture(t, "staging.json"))
	if err != nil {
		t.Fatal(err)
	}
	seeded := change(instance)
	record, err := kernel.EncodeInstance(seeded)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "instance.json"), record, 0o644); err != nil {
		t.Fatal(err)
	}
	if seeded.Events.Key != "" {
		seed := []byte("apiVersion: v1\nkind: Secret\nstringData:\n  SWHURL_EVENTS_SEED: ENC[AES256_GCM,data:x]\n")
		if err := os.WriteFile(filepath.Join(folder, kernel.EventsSecretFile), seed, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// An operation refuses what the record or the kernel refuses, and what it does not take, writing nothing.
func TestAppOperationsRefuse(t *testing.T) {
	root := operationTree(t)
	for _, refused := range []struct {
		command string
		flags   []string
		want    string
	}{
		{"app scale", []string{"--env", "staging", "--replicas", "2"}, "refused: replicas: already_set"},
		{"app scale", []string{"--env", "staging", "--replicas", "x"}, "invalid: replicas: expected an integer"},
		{"app scale", []string{"--env", "staging", "--replicas", "-1"}, "invalid: configuration.replicas"},
		{"app memory", []string{"--env", "staging", "--limit", "0"}, "invalid: configuration.memoryMiB"},
		{"app expose", []string{"--env", "staging", "--exposure", "public"},
			"unsupported: grants.exposure: only private and authenticated-web exposure are supported"},
		{"app connect", []string{"--env", "staging", "--call", "demo-orders"}, "invalid: calls: an app cannot name itself"},
		{"app subscribe", []string{"--env", "staging", "--event", "demo-shop.order"}, "invalid: subscriptions"},
		{"app egress", []string{"--env", "staging", "--grant", "10.0.0.1"},
			"invalid: grants.egress: expected a host name or *.domain, optionally with a port"},
		{"app disconnect", []string{"--env", "staging", "--call", "absent"},
			"refused: change: nothing_changed: calls already states exactly that"},
		{"app disallow", []string{"--env", "staging", "--name", "team:ops"},
			"refused: change: nothing_changed: allows already states exactly that"},
		{"app egress", []string{"--env", "staging", "--drop-grant", "api.example.com"},
			"refused: change: nothing_changed: egress already states exactly that"},
		{"app move", []string{"--team", "demo"}, "refused: team: already_set"},
	} {
		status, _, diagnostic, writer := appRun(t, root, refused.command, refused.flags...)
		if status != 2 || !strings.Contains(diagnostic, refused.want) {
			t.Errorf("%s %v exited %d: %s", refused.command, refused.flags, status, diagnostic)
		}
		if writer.Writes != 0 {
			t.Errorf("%s %v wrote something", refused.command, refused.flags)
		}
	}
}

// An operation reads the tree whole and names what it lacks: an instance it does not hold, an app with no instance, a
// flag its command does not take, and a scalar its flag states twice.
func TestAppOperationsRefuseWhatTheTreeDoesNotHold(t *testing.T) {
	root := operationTree(t)
	status, _, diagnostic, writer := appRun(t, root, "app scale", "--env", "prod", "--replicas", "3")
	if status != 2 || !strings.Contains(diagnostic, "demo-orders/prod has no instance.json") || writer.Writes != 0 {
		t.Errorf("an absent instance: exit %d, %d writes: %s", status, writer.Writes, diagnostic)
	}
	if err := os.Remove(filepath.Join(root, recordsFixture, "staging", "instance.json")); err != nil {
		t.Fatal(err)
	}
	status, _, diagnostic, writer = appRun(t, root, "app move", "--team", "payments")
	if status != 2 || !strings.Contains(diagnostic, "demo-orders holds no instance") || writer.Writes != 0 {
		t.Errorf("an app with no instance: exit %d, %d writes: %s", status, writer.Writes, diagnostic)
	}
	for _, refused := range [][]string{
		{"app scale", "--env", "staging", "--replicas", "3", "--set", "replicas=3"},
		{"app scale", "--env", "staging", "--replicas", "3", "--replicas", "3"},
		{"app move", "--env", "staging", "--team", "payments"},
		{"app connect", "--env", "staging"},
	} {
		var out, diagnostic bytes.Buffer
		status := run(append([]string{refused[0]}, append(refused[1:], "--records", root, "--app", recordsFixture,
			"--profile", "../../testdata/profile.json", "--out", filepath.Dir(root))...), &out, &diagnostic,
			os.ReadFile, filestest.New())
		if status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "usage:") {
			t.Errorf("%v: exit %d, %q", refused, status, diagnostic.String())
		}
	}
}

// A relationship change writes the record and says the resolution is older than it.
func TestAppConnectSaysTheResolutionIsStale(t *testing.T) {
	root := operationTree(t)
	status, report, diagnostic, _ := appRun(t, root, "app connect", "--env", "staging",
		"--call", "demo-shop", "--call", "demo-shopper")
	if status != 0 {
		t.Fatalf("app connect exited %d: %s", status, diagnostic)
	}
	if !report.ResolutionStale || strings.Contains(diagnostic, "allocation is older") ||
		!strings.Contains(diagnostic, "resolution is older") || len(report.Files) == 0 {
		t.Fatalf("the report is %+v (%s)", report, diagnostic)
	}
}

// An egress change writes the hosts the record grants and says the allocation is older than it: the proxy's port and
// configuration are the whole tree's render, so nothing else of this operation reaches the cluster's documents.
func TestAppEgressSaysTheAllocationIsStale(t *testing.T) {
	root := operationTree(t)
	status, report, diagnostic, writer := appRun(t, root, "app egress", "--env", "staging",
		"--grant", "API.Stripe.COM", "--grant", "example.com:8443")
	if status != 0 {
		t.Fatalf("app egress exited %d: %s", status, diagnostic)
	}
	if !report.AllocationStale || report.ResolutionStale || !strings.Contains(diagnostic, "egress allocation is older") {
		t.Fatalf("the report is %+v (%s)", report, diagnostic)
	}
	want := []string{"api.stripe.com", "example.com:8443"}
	if got := writtenInstance(t, writer).Grants.Egress; !reflect.DeepEqual(got, want) {
		t.Fatalf("the record grants %q, want %q", got, want)
	}
	if _, written := writer.Contents["v2-apps/instances/demo-orders/staging/helmrelease.json"]; !written {
		t.Error("the compiled files were not written")
	}
}

// A team names no environment: the operation rewrites the app record and every environment the app has.
func TestAppMoveCLI(t *testing.T) {
	root := operationTree(t)
	prod := filepath.Join(root, recordsFixture, "prod")
	if err := os.MkdirAll(prod, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, source := range map[string]string{"instance.json": "prod.json", "release.json": "r41.json"} {
		if err := os.WriteFile(filepath.Join(prod, name), fixture(t, source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	status, report, diagnostic, writer := appRun(t, root, "app move", "--team", "payments")
	if status != 0 {
		t.Fatalf("app move exited %d: %s", status, diagnostic)
	}
	if report.Change != "team" || len(report.Instances) != 2 {
		t.Fatalf("the report is %+v", report)
	}
	app, written := writer.Contents["v2-records/demo-orders/app.json"]
	if !written {
		t.Fatal("the app record was not written")
	}
	decoded, err := kernel.DecodeApp(app)
	if err != nil || decoded.Team != "payments" {
		t.Fatalf("the app record is %s (%v)", app, err)
	}
	if _, written := writer.Contents["v2-apps/instances/demo-orders/prod/namespace.json"]; !written {
		t.Error("production was not re-rendered")
	}
}
