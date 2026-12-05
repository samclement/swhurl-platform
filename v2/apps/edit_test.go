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
	path := "../testdata/" + name
	if name == "profile.json" {
		path = "../profile.json"
	}
	data, err := os.ReadFile(path)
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

// editable is one setting's change as a command runs it: the fixture instance, and the setting's name and rule.
func editable(t *testing.T, setting Setting) Editable {
	t.Helper()
	return Editable{
		InstanceInputs: InstanceInputs{Inputs: instanceInputs(t, "staging.json", "r42.json"),
			InstancePath: "v2-records/demo-orders/staging/instance.json"},
		Change: setting.Name, Apply: setting.Apply}
}

// One change writes the record it changed and the files it renders, in one write, and prunes the folder.
func TestEditWritesTheRecordAndItsFiles(t *testing.T) {
	writer := filestest.New()
	result, err := Edit(editable(t, Replicas(3)), t.TempDir(), writer)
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
	result, err := Edit(editable(t, Replicas(4)), t.TempDir(), writer)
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
	_, err := Edit(editable(t, Replicas(2)), t.TempDir(), writer)
	if err == nil || !strings.Contains(err.Error(), "already_set") {
		t.Fatalf("the repeated change was not refused: %v", err)
	}
	if writer.Writes != 0 {
		t.Error("a refused change wrote something")
	}
}

// A relationship change leaves the committed resolution older than the record, and an egress change the allocation;
// the report says which, keeps the record it read as Before, and leaves the caller's documents as they were.
func TestEditSaysWhatIsStale(t *testing.T) {
	for _, test := range []struct {
		setting                Setting
		resolution, allocation bool
	}{
		{setting: Memory(256)},
		{setting: Calls([]string{"demo-shop"}), resolution: true},
		{setting: Allows([]string{"team:payments"}), resolution: true},
		{setting: Egress([]string{"api.example.com"}), allocation: true},
	} {
		edit := editable(t, test.setting)
		document := string(edit.Instance)
		result, err := Edit(edit, t.TempDir(), filestest.New())
		if err != nil {
			t.Fatalf("%s: %v", edit.Change, err)
		}
		if result.Change != edit.Change || result.ResolutionStale != test.resolution ||
			result.AllocationStale != test.allocation {
			t.Errorf("%s reports change %q, resolution stale %v, allocation stale %v", edit.Change, result.Change,
				result.ResolutionStale, result.AllocationStale)
		}
		if before, err := kernel.DecodeInstance(edit.Instance); err != nil || !reflect.DeepEqual(result.Before, before) {
			t.Errorf("%s reports Before %+v, not the record it read (%v)", edit.Change, result.Before, err)
		}
		if string(edit.Instance) != document {
			t.Errorf("%s rewrote the caller's document", edit.Change)
		}
	}
}

// A change its rule refuses returns the rule's refusal, naming the setting, and writes and prunes nothing.
func TestEditRefusesWhatTheRuleRefuses(t *testing.T) {
	for _, setting := range []Setting{Calls([]string{"demo-orders"}), Subscriptions([]string{"demo-shop.order"}),
		Egress([]string{"not a host"})} {
		writer := filestest.New()
		if _, err := Edit(editable(t, setting), t.TempDir(), writer); err == nil || !strings.Contains(err.Error(), setting.Name) {
			t.Errorf("%s gave %v, want a refusal naming %s", setting.Name, err, setting.Name)
		}
		if writer.Writes != 0 || writer.Prunes != 0 {
			t.Errorf("a refused %s wrote %d times and pruned %d times", setting.Name, writer.Writes, writer.Prunes)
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
	one := editable(t, Replicas(3))
	one.Inputs.Release = testdata(t, "r41.json")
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
	result, err := Edit(editable(t, Replicas(3)), t.TempDir(), writer)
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
