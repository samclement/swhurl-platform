package rules_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/operations"
)

// Each declaration is whole, and states the grammar and environments its console kind has always had.
func TestDeclarationsAreWhole(t *testing.T) {
	for _, test := range []struct {
		declared operations.Declaration
		id       string
		flags    []string
	}{
		{rules.ConnectDeclaration(), "v2-connect", []string{"call", "subscribe"}},
		{rules.DisconnectDeclaration(), "v2-disconnect", []string{"drop-call", "drop-subscription"}},
		{rules.AllowDeclaration(), "v2-allow", []string{"allow", "disallow"}},
	} {
		declared := test.declared
		if err := declared.Check(); err != nil {
			t.Error(err)
		}
		if declared.ID != test.id || !slices.Equal(declared.Takes, test.flags) || !slices.Equal(declared.Any, test.flags) ||
			len(declared.Needs) != 0 || !slices.Equal(declared.Envs, []string{"staging", "prod"}) ||
			declared.TargetEnv != "" || declared.BothEnvs || !slices.Equal(declared.Effects, []string{"review"}) ||
			!slices.Equal(declared.Surfaces, []string{"cli", "console"}) {
			t.Errorf("%s declares %+v", test.id, declared)
		}
	}
}

// Every call answers its own value: changing one caller's slices changes no other caller's.
func TestDeclarationsAreFresh(t *testing.T) {
	for _, declare := range []func() operations.Declaration{rules.ConnectDeclaration, rules.DisconnectDeclaration,
		rules.AllowDeclaration} {
		first := declare()
		for _, list := range [][]string{first.Takes, first.Any, first.Envs, first.Preconditions, first.Refusals, first.Effects, first.Surfaces} {
			list[0] = "changed"
		}
		second := declare()
		for _, list := range [][]string{second.Takes, second.Any, second.Envs, second.Preconditions, second.Refusals, second.Effects, second.Surfaces} {
			if list[0] == "changed" {
				t.Fatalf("a caller's change reached the next declaration: %+v", second)
			}
		}
	}
}

// Each declared refusal names the code its settings refuse an unchanged request with, and no refusal repeats a
// producer's sentence.
func TestDeclarationsNameTheirRefusals(t *testing.T) {
	current := kernel.InstanceSpec{Calls: []string{"orders"}, Allows: []string{"team:demo"}}
	for _, test := range []struct {
		declared operations.Declaration
		settings func() ([]string, error)
	}{
		{rules.ConnectDeclaration(), func() ([]string, error) {
			return rules.ConnectionSettings(current, []string{"orders"}, nil, nil, nil)
		}},
		{rules.DisconnectDeclaration(), func() ([]string, error) {
			return rules.ConnectionSettings(current, nil, nil, []string{"payments"}, nil)
		}},
		{rules.AllowDeclaration(), func() ([]string, error) {
			return rules.AllowSettings(current, []string{"team:demo"}, nil)
		}},
	} {
		_, err := test.settings()
		var refusal *rules.Refusal
		if !errors.As(err, &refusal) {
			t.Fatalf("%s: an unchanged request is not refused: %v", test.declared.ID, err)
		}
		code, _, _ := strings.Cut(refusal.Reason, ":")
		if !slices.ContainsFunc(test.declared.Refusals, func(one string) bool { return strings.HasPrefix(one, code+":") }) {
			t.Errorf("%s refuses with %q, which it does not declare: %q", test.declared.ID, code, test.declared.Refusals)
		}
		for _, one := range test.declared.Refusals {
			if strings.HasPrefix(one, "invalid:") || strings.HasPrefix(one, "refused:") {
				t.Errorf("%s repeats a producer's sentence: %q", test.declared.ID, one)
			}
		}
	}
}
