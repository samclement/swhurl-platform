package rules_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/apps/rules"
	"github.com/samclement/swhurl-platform/v2/operations"
)

// Each declaration is whole, and states the grammar and scope its console kind has always had.
func TestDeclarationsAreWhole(t *testing.T) {
	both := []string{"staging", "prod"}
	for _, test := range []struct {
		declared                operations.Declaration
		id                      string
		takes, needs, any, envs []string
		bothEnvs                bool
	}{
		{rules.NewDeclaration(), "new", []string{"team", "exposure", "call", "subscribe", "allow", "grant", "replicas", "limit", "image", "preface"},
			[]string{"team", "image"}, nil, []string{"staging"}, false},
		{rules.ScaleDeclaration(), "v2-scale", []string{"replicas", "limit"}, nil, []string{"replicas", "limit"}, both, false},
		{rules.ExposeDeclaration(), "v2-expose", []string{"exposure"}, []string{"exposure"}, nil, both, false},
		{rules.TeamDeclaration(), "v2-team", []string{"team"}, []string{"team"}, nil, both, true},
		{rules.RemoveDeclaration(), "v2-remove", nil, nil, nil, both, false},
	} {
		declared := test.declared
		if err := declared.Check(); err != nil {
			t.Error(err)
		}
		if declared.ID != test.id || !slices.Equal(declared.Takes, test.takes) || !slices.Equal(declared.Needs, test.needs) ||
			!slices.Equal(declared.Any, test.any) || !slices.Equal(declared.Envs, test.envs) || declared.TargetEnv != "" ||
			declared.BothEnvs != test.bothEnvs || !slices.Equal(declared.Effects, []string{"review"}) ||
			!slices.Equal(declared.Surfaces, []string{"cli", "console"}) {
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
func TestDeclarationsAreFresh(t *testing.T) {
	for _, declare := range []func() operations.Declaration{rules.NewDeclaration, rules.ScaleDeclaration,
		rules.ExposeDeclaration, rules.TeamDeclaration, rules.RemoveDeclaration} {
		first := declare()
		for _, list := range [][]string{first.Takes, first.Envs, first.Preconditions, first.Refusals, first.Effects, first.Surfaces} {
			if len(list) > 0 {
				list[0] = "changed"
			}
		}
		second := declare()
		for _, list := range [][]string{second.Takes, second.Envs, second.Preconditions, second.Refusals, second.Effects, second.Surfaces} {
			if len(list) > 0 && list[0] == "changed" {
				t.Fatalf("a caller's change reached the next declaration: %+v", second)
			}
		}
	}
}
