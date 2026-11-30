package apps

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/kernel"
	provisioningrules "github.com/samclement/swhurl-platform/v2/provisioning/rules"
)

// testdata is one of the module's raw fixtures.
func testdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// instanceInputs is one instance's documents as an edit reads them from the tree.
func instanceInputs(t *testing.T, instance, release string) provisioningrules.Inputs {
	t.Helper()
	return provisioningrules.Inputs{Instance: testdata(t, instance), Release: testdata(t, release),
		App: testdata(t, "app.json"), Profile: testdata(t, "profile.json")}
}

// applyFor is a kernel change bound to one value, as a command binds it.
func applyFor(rule func(kernel.InstanceSpec, int32) (kernel.InstanceSpec, error), value int32) func(kernel.InstanceSpec, kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
	return func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return rule(spec, value)
	}
}

func editable(t *testing.T, rule func(kernel.InstanceSpec, int32) (kernel.InstanceSpec, error), value int32) Editable {
	t.Helper()
	return Editable{
		InstanceInputs: InstanceInputs{Inputs: instanceInputs(t, "staging.json", "r42.json"),
			InstancePath: "v2-records/demo-orders/staging/instance.json"},
		Change: "replicas", Apply: applyFor(rule, value)}
}

// One change writes the record it changed and the files it renders, in one write, and prunes the folder.
func TestEditWritesTheRecordAndItsFiles(t *testing.T) {
	writer := filestest.New()
	result, err := Edit(editable(t, kernel.WithReplicas, 3), t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	if result.After.Configuration.Replicas != 3 {
		t.Fatalf("the report's record has %d replicas", result.After.Configuration.Replicas)
	}
	if writer.Writes != 1 || writer.Prunes != 1 {
		t.Fatalf("%d writes and %d prunes, want one of each", writer.Writes, writer.Prunes)
	}
	record, written := writer.Contents["v2-records/demo-orders/staging/instance.json"]
	if !written {
		t.Fatal("the record was not written")
	}
	decoded, err := kernel.DecodeInstance(record)
	if err != nil || decoded.Configuration.Replicas != 3 {
		t.Fatalf("the written record is %s (%v)", record, err)
	}
	if _, written := writer.Contents["v2-apps/instances/demo-orders/staging/helmrelease.json"]; !written {
		t.Error("the compiled files were not written")
	}
	if result.ResolutionStale {
		t.Error("a replica change made the resolution stale")
	}
}

// A file the records no longer render does not outlive the change: the folder is pruned, and the change reports it.
func TestEditPrunesWhatTheRecordsStoppedRendering(t *testing.T) {
	writer := filestest.New()
	writer.Contents["v2-apps/instances/demo-orders/staging/callers.json"] = []byte(`{"kind":"ConfigMap"}`)
	writer.Contents["v2-apps/instances/demo-orders/staging/events.sops.yaml"] = []byte("sops:\n")
	result, err := Edit(editable(t, kernel.WithReplicas, 4), t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	if _, kept := writer.Contents["v2-apps/instances/demo-orders/staging/callers.json"]; kept {
		t.Error("the stale callers.json survived the change")
	}
	if _, kept := writer.Contents["v2-apps/instances/demo-orders/staging/events.sops.yaml"]; !kept {
		t.Error("the prune removed the folder's seed")
	}
	removed := false
	for _, outcome := range result.Written {
		if strings.HasSuffix(outcome.Path, "callers.json") {
			removed = outcome.State == "removed"
		}
	}
	if !removed {
		t.Errorf("the report does not name the removal: %+v", result.Written)
	}
}

// A change that leaves the record as it was is refused: repeating a command is not a rewrite.
func TestEditRefusesAChangeThatChangesNothing(t *testing.T) {
	writer := filestest.New()
	_, err := Edit(editable(t, kernel.WithReplicas, 2), t.TempDir(), writer)
	if err == nil || !strings.Contains(err.Error(), "already_set") {
		t.Fatalf("the repeated change was not refused: %v", err)
	}
	if writer.Writes != 0 {
		t.Error("a refused change wrote something")
	}
}

// change is a named edit bound to its value, as a command binds it.
func change(t *testing.T, name string, apply func(kernel.InstanceSpec) (kernel.InstanceSpec, error)) Editable {
	t.Helper()
	one := editable(t, kernel.WithReplicas, 3)
	one.Change = name
	one.Apply = func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return apply(spec)
	}
	return one
}

// A relationship change leaves the committed resolution older than the record, and an egress change the allocation;
// the report says which, keeps the record it read as Before, and leaves the caller's documents as they were.
func TestEditSaysWhatIsStale(t *testing.T) {
	for _, test := range []struct {
		edit                   Editable
		resolution, allocation bool
	}{
		{edit: change(t, "memoryMiB", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithMemory(spec, 256)
		})},
		{edit: change(t, "calls", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithCalls(spec, []string{"demo-shop"})
		}), resolution: true},
		{edit: change(t, "allows", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithAllows(spec, []string{"team:payments"})
		}), resolution: true},
		{edit: change(t, "egress", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithEgress(spec, []string{"api.example.com"})
		}), allocation: true},
	} {
		document := string(test.edit.Instance)
		result, err := Edit(test.edit, t.TempDir(), filestest.New())
		if err != nil {
			t.Fatalf("%s: %v", test.edit.Change, err)
		}
		if result.Change != test.edit.Change || result.ResolutionStale != test.resolution ||
			result.AllocationStale != test.allocation {
			t.Errorf("%s reports change %q, resolution stale %v, allocation stale %v", test.edit.Change, result.Change,
				result.ResolutionStale, result.AllocationStale)
		}
		if before, err := kernel.DecodeInstance(test.edit.Instance); err != nil || !reflect.DeepEqual(result.Before, before) {
			t.Errorf("%s reports Before %+v, not the record it read (%v)", test.edit.Change, result.Before, err)
		}
		if string(test.edit.Instance) != document {
			t.Errorf("%s rewrote the caller's document", test.edit.Change)
		}
	}
}

// A change its rule refuses returns the rule's refusal, naming the setting, and writes and prunes nothing.
func TestEditRefusesWhatTheRuleRefuses(t *testing.T) {
	for _, test := range []struct {
		edit Editable
		want string
	}{
		{change(t, "calls", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithCalls(spec, []string{"demo-orders"})
		}), "calls"},
		{change(t, "subscriptions", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithSubscriptions(spec, []string{"demo-shop.order"})
		}), "subscriptions"},
		{change(t, "egress", func(spec kernel.InstanceSpec) (kernel.InstanceSpec, error) {
			return kernel.WithEgress(spec, []string{"not a host"})
		}), "egress"},
	} {
		writer := filestest.New()
		if _, err := Edit(test.edit, t.TempDir(), writer); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s gave %v, want a refusal naming %s", test.edit.Change, err, test.want)
		}
		if writer.Writes != 0 || writer.Prunes != 0 {
			t.Errorf("a refused %s wrote %d times and pruned %d times", test.edit.Change, writer.Writes, writer.Prunes)
		}
	}
}

// A team is the app's fact: one change writes the app record and re-renders every environment, and no instance record
// is rewritten.
func TestSetTeamReachesEveryEnvironment(t *testing.T) {
	writer := filestest.New()
	inputs := TeamInputs{App: testdata(t, "app.json"), AppPath: "v2-records/demo-orders/app.json",
		Team: "payments"}
	for _, pair := range []struct{ instance, release string }{{"staging.json", "r42.json"}, {"prod.json", "r41.json"}} {
		inputs.Instances = append(inputs.Instances, InstanceInputs{
			Inputs:       instanceInputs(t, pair.instance, pair.release),
			InstancePath: "v2-records/demo-orders/" + pair.instance})
	}
	result, err := SetTeam(inputs, t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	if result.After.Team != "payments" || len(result.Instances) != 2 {
		t.Fatalf("the report is %+v", result)
	}
	app, written := writer.Contents["v2-records/demo-orders/app.json"]
	if !written {
		t.Fatal("the app record was not written")
	}
	decoded, err := kernel.DecodeApp(app)
	if err != nil || decoded.Team != "payments" {
		t.Fatalf("the written app record is %s (%v)", app, err)
	}
	for _, environment := range []string{"staging", "prod"} {
		if _, written := writer.Contents["v2-apps/instances/demo-orders/"+environment+"/namespace.json"]; !written {
			t.Errorf("%s was not re-rendered", environment)
		}
		if _, written := writer.Contents["v2-records/demo-orders/"+environment+"/instance.json"]; written {
			t.Errorf("%s's instance record was rewritten", environment)
		}
	}
	if writer.Prunes != 2 {
		t.Errorf("%d prunes, want one per environment", writer.Prunes)
	}
	// The fixture's app record already names the team "demo", so asking for it is a change that changes nothing.
	again := filestest.New()
	_, err = SetTeam(TeamInputs{App: testdata(t, "app.json"), Team: "demo",
		AppPath: "v2-records/demo-orders/app.json", Instances: inputs.Instances}, t.TempDir(), again)
	var refusal *Refusal
	if !errors.As(err, &refusal) || refusal.Subject != "team" || refusal.Reason != "already_set" {
		t.Errorf("the same team again gave %v", err)
	}
	if again.Writes != 0 || again.Prunes != 0 {
		t.Errorf("the same team again wrote %d times and pruned %d times", again.Writes, again.Prunes)
	}
}

// A tree whose record names another app than its release is refused before anything is written.
func TestEditRefusesRecordsThatDisagree(t *testing.T) {
	writer := filestest.New()
	one := Editable{
		InstanceInputs: InstanceInputs{Inputs: provisioningrules.Inputs{Instance: testdata(t, "staging.json"),
			Release: testdata(t, "r41.json"), App: testdata(t, "app.json"), Profile: testdata(t, "profile.json")},
			InstancePath: "v2-records/demo-orders/staging/instance.json"},
		Change: "replicas", Apply: applyFor(kernel.WithReplicas, 3)}
	// r41 is another release of the same app, so the pair agrees; a release of another app disagrees.
	other := one
	other.Inputs.Release = []byte(strings.Replace(string(testdata(t, "r42.json")), `"application": "demo-orders"`,
		`"application": "demo-shop"`, 1))
	if _, err := Edit(other, t.TempDir(), writer); err == nil {
		t.Fatal("a release for another app was accepted")
	}
	if writer.Writes != 0 {
		t.Error("a refused edit wrote something")
	}
}

// A write failure is returned with the planned change, and no prune runs after a failed write.
func TestEditReturnsWriteFailure(t *testing.T) {
	writer := filestest.New()
	failed := errors.New("write failed")
	writer.Fail = failed
	result, err := Edit(editable(t, kernel.WithReplicas, 3), t.TempDir(), writer)
	if !errors.Is(err, failed) || result.After.Configuration.Replicas != 3 {
		t.Fatalf("edit returned %+v, %v", result, err)
	}
	if writer.Writes != 1 || writer.Prunes != 0 || len(writer.Contents) != 0 {
		t.Fatalf("failed edit: writes=%d prunes=%d files=%d", writer.Writes, writer.Prunes, len(writer.Contents))
	}
}

func TestSetTeamRefusesWithoutInstances(t *testing.T) {
	writer := filestest.New()
	_, err := SetTeam(TeamInputs{App: testdata(t, "app.json"), Team: "payments"}, t.TempDir(), writer)
	var refusal *Refusal
	if !errors.As(err, &refusal) || refusal.Subject != "team" || refusal.Reason != "the_app_has_no_instance" {
		t.Fatalf("an app without instances returned %v", err)
	}
	if writer.Writes != 0 || writer.Prunes != 0 {
		t.Fatalf("a refused team change wrote %d times and pruned %d times", writer.Writes, writer.Prunes)
	}
}

// A failed first environment stops a team change before attempting another environment or pruning.
func TestSetTeamStopsOnWriteFailure(t *testing.T) {
	writer := filestest.New()
	failed := errors.New("write failed")
	writer.Fail = failed
	inputs := TeamInputs{App: testdata(t, "app.json"), AppPath: "v2-records/demo-orders/app.json", Team: "payments"}
	for _, pair := range []struct{ instance, release string }{{"staging.json", "r42.json"}, {"prod.json", "r41.json"}} {
		inputs.Instances = append(inputs.Instances, InstanceInputs{Inputs: instanceInputs(t, pair.instance, pair.release)})
	}
	result, err := SetTeam(inputs, t.TempDir(), writer)
	if !errors.Is(err, failed) || len(result.Instances) != 1 || result.After.Team != "payments" {
		t.Fatalf("team change returned %+v, %v", result, err)
	}
	if writer.Writes != 1 || writer.Prunes != 0 || len(writer.Contents) != 0 {
		t.Fatalf("failed team change: writes=%d prunes=%d files=%d", writer.Writes, writer.Prunes, len(writer.Contents))
	}
}
