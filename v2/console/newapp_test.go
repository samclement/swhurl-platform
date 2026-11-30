package console

import (
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// A new app's choices reach the staging change as typed settings: the create states the team and exposure, each
// connection is its own edit, and nothing is turned back into flag text on the way.
func TestNewAppChangeCarriesTheFormAsTypedSteps(t *testing.T) {
	chosen := pages.NewAppChoices{Name: "shop-web", Stack: "typescript", Type: "web-app", Team: "shop",
		Exposure: "authenticated-web", Calls: []string{"demo-api"}, Subscriptions: []string{"demo-api.order"}}
	change, known := ChangeNamed("new")
	if !known {
		t.Fatal("the console has no new-app kind")
	}
	steps, err := change.Steps(NewAppChange(chosen, "ghcr.io/owner/shop-web:1-abc1234"),
		WorkingCopy(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{
		CreateStep{App: "shop-web", Team: "shop", Image: "ghcr.io/owner/shop-web:1-abc1234",
			Exposure: "authenticated-web"},
		SettingStep{App: "shop-web", Env: "staging", Setting: apps.Calls([]string{"demo-api"}), Value: "demo-api"},
		SettingStep{App: "shop-web", Env: "staging", Setting: apps.Subscriptions([]string{"demo-api.order"}),
			Value: "demo-api.order"},
		RenderStep{},
	}
	if len(steps) != len(want) {
		t.Fatalf("steps = %+v, want %+v", steps, want)
	}
	for index := range steps {
		if !sameStep(steps[index], want[index]) {
			t.Errorf("step %d is %+v, want %+v", index, steps[index], want[index])
		}
	}
	for _, quoted := range []string{"--team shop --image ghcr.io/owner/shop-web:1-abc1234 ",
		"--set calls=demo-api ", "--set subscriptions=demo-api.order "} {
		if !strings.Contains(steps[0].Quote()+steps[1].Quote()+steps[2].Quote(), quoted) {
			t.Errorf("no quoted line holds %q", quoted)
		}
	}
}

// A worker has no exposure, so its create states the team alone and the change adds no exposure edit.
func TestNewAppChangeGivesAWorkerNoExposure(t *testing.T) {
	request := NewAppChange(pages.NewAppChoices{Name: "shop-job", Stack: "python", Type: "worker", Team: "shop"},
		"ghcr.io/owner/shop-job:1-abc1234")
	if len(request.Settings) != 1 || request.Settings[0].Setting.Name != "team" ||
		request.Settings[0].Setting.Team != "shop" {
		t.Fatalf("settings = %+v, want the team alone", request.Settings)
	}
}
