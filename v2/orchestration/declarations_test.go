package orchestration

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/operations"
)

// Each registry declaration is whole, names a team and no environment, and states the flags its console kind has
// always taken.
func TestRegistryDeclarationsAreWhole(t *testing.T) {
	for _, test := range []struct {
		declared operations.Declaration
		id       string
		takes    []string
	}{
		{TeamAddDeclaration(), "team-add", []string{"description"}},
		{TeamEditDeclaration(), "team-edit", []string{"description", "rename"}},
		{TeamRemoveDeclaration(), "team-remove", nil},
		{ChannelSetDeclaration(), "team-channel-set", []string{"transport"}},
		{ChannelRemoveDeclaration(), "team-channel-remove", nil},
	} {
		declared := test.declared
		if err := declared.Check(); err != nil {
			t.Error(err)
		}
		if declared.ID != test.id || !slices.Equal(declared.Takes, test.takes) || len(declared.Needs) != 0 ||
			len(declared.Any) != 0 || len(declared.Envs) != 0 || declared.TargetEnv != "" || declared.BothEnvs ||
			!slices.Equal(declared.Effects, []string{"review"}) || !slices.Equal(declared.Surfaces, []string{"cli", "console"}) {
			t.Errorf("%s declares %+v", test.id, declared)
		}
		for _, one := range declared.Refusals {
			if strings.HasPrefix(one, "invalid:") || strings.HasPrefix(one, "refused:") {
				t.Errorf("%s repeats a producer's sentence: %q", test.id, one)
			}
		}
	}
}

// Every call answers its own value: changing one caller's slices changes no other caller's.
func TestRegistryDeclarationsAreFresh(t *testing.T) {
	for _, declare := range []func() operations.Declaration{TeamAddDeclaration, TeamEditDeclaration,
		TeamRemoveDeclaration, ChannelSetDeclaration, ChannelRemoveDeclaration} {
		first := declare()
		for _, list := range [][]string{first.Takes, first.Preconditions, first.Refusals, first.Effects, first.Surfaces} {
			if len(list) > 0 {
				list[0] = "changed"
			}
		}
		second := declare()
		for _, list := range [][]string{second.Takes, second.Preconditions, second.Refusals, second.Effects, second.Surfaces} {
			if len(list) > 0 && list[0] == "changed" {
				t.Fatalf("a caller's change reached the next declaration: %+v", second)
			}
		}
	}
}

// What the registry refuses each request for is a code its declaration names.
func TestRegistryDeclarationsNameTheirRefusals(t *testing.T) {
	registry := kernel.TeamRegistry{SchemaVersion: 1, Teams: map[string]kernel.Team{
		"used":  {},
		"paged": {Channel: &kernel.Channel{Name: "spare", Transport: "ntfy"}},
		"spare": {},
	}}
	apps := []kernel.AppSpec{{Team: "used"}}
	for _, test := range []struct {
		declared operations.Declaration
		change   kernel.TeamChange
		code     kernel.Code
	}{
		{TeamAddDeclaration(), kernel.TeamChange{Action: kernel.AddTeam, Team: "used"}, kernel.TeamExists},
		{TeamEditDeclaration(), kernel.TeamChange{Action: kernel.DescribeTeam, Team: "absent"}, kernel.NoTeam},
		{TeamEditDeclaration(), kernel.TeamChange{Action: kernel.RenameTeam, Team: "spare", Rename: "used"}, kernel.TeamExists},
		{TeamEditDeclaration(), kernel.TeamChange{Action: kernel.RenameTeam, Team: "used", Rename: "other"}, kernel.TeamInUse},
		{TeamRemoveDeclaration(), kernel.TeamChange{Action: kernel.RemoveTeam, Team: "absent"}, kernel.NoTeam},
		{TeamRemoveDeclaration(), kernel.TeamChange{Action: kernel.RemoveTeam, Team: "paged"}, kernel.TeamInUse},
		{ChannelSetDeclaration(), kernel.TeamChange{Action: kernel.GiveChannel, Team: "absent", Transport: "ntfy"}, kernel.NoTeam},
		{ChannelSetDeclaration(), kernel.TeamChange{Action: kernel.GiveChannel, Team: "spare", Transport: "ntfy"}, kernel.ChannelTaken},
		{ChannelRemoveDeclaration(), kernel.TeamChange{Action: kernel.DropChannel, Team: "absent"}, kernel.NoTeam},
	} {
		_, err := kernel.ChangeTeams(registry, test.change, apps, nil)
		var refused *kernel.Error
		if !errors.As(err, &refused) || refused.Code != test.code {
			t.Fatalf("%s %+v is refused with %v, not %s", test.declared.ID, test.change, err, test.code)
		}
		if !slices.ContainsFunc(test.declared.Refusals, func(one string) bool {
			codes, _, _ := strings.Cut(one, ":")
			return slices.Contains(strings.Split(codes, " or "), string(test.code))
		}) {
			t.Errorf("%s is refused with %s, which it does not declare: %q", test.declared.ID, test.code, test.declared.Refusals)
		}
	}
}
