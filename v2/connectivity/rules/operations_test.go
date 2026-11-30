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
		{rules.ConnectDeclaration(), "connect", []string{"call", "subscribe"}},
		{rules.DisconnectDeclaration(), "disconnect", []string{"drop-call", "drop-subscription"}},
		{rules.AllowDeclaration(), "allow", []string{"allow", "disallow"}},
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

// Egress has review steps without adding a console form.
func TestEgressDeclaration(t *testing.T) {
	d := rules.EgressDeclaration()
	if err := d.Check(); err != nil {
		t.Fatal(err)
	}
	if d.ID != "egress" || !slices.Equal(d.Takes, []string{"grant", "drop-grant"}) ||
		!slices.Equal(d.Any, d.Takes) || !slices.Equal(d.Envs, []string{"staging", "prod"}) ||
		!slices.Equal(d.Effects, []string{"review"}) || !slices.Equal(d.Surfaces, []string{"cli"}) {
		t.Fatalf("egress declares %+v", d)
	}
}

// Every call answers its own value: changing one caller's slices changes no other caller's.
func TestDeclarationsAreFresh(t *testing.T) {
	for _, declare := range []func() operations.Declaration{rules.ConnectDeclaration, rules.DisconnectDeclaration,
		rules.AllowDeclaration, rules.EgressDeclaration} {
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
		refuse   func() error
	}{
		{rules.ConnectDeclaration(), func() error {
			_, err := rules.Connect(current, []string{"orders"}, nil, nil, nil)
			return err
		}},
		{rules.DisconnectDeclaration(), func() error {
			_, err := rules.Connect(current, nil, nil, []string{"payments"}, nil)
			return err
		}},
		{rules.EgressDeclaration(), func() error {
			_, err := rules.Egress(nil, nil, []string{"missing.example.test"})
			return err
		}},
		{rules.AllowDeclaration(), func() error {
			_, err := rules.Allow(current, []string{"team:demo"}, nil)
			return err
		}},
	} {
		err := test.refuse()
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
