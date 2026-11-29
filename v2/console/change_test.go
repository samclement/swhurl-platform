package console

import (
	"slices"
	"testing"

	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
)

// Every kind plans what it runs, each operation once, and needs only flags it takes.
func TestChangesAreWhole(t *testing.T) {
	for _, one := range Changes() {
		if len(one.Operations) == 0 {
			t.Errorf("%s plans no operation", one.Name)
		}
		for i, operation := range one.Operations {
			if slices.Contains(one.Operations[:i], operation) {
				t.Errorf("%s plans %s twice", one.Name, operation)
			}
		}
		for _, flag := range slices.Concat(one.Needs, one.Any) {
			if !slices.Contains(one.Takes, flag) {
				t.Errorf("%s needs --%s, which it does not take", one.Name, flag)
			}
		}
		if (one.Team() && one.Operations[0] != Team) || (!one.Team() && slices.Contains(one.Operations, Team)) {
			t.Errorf("%s plans %v for a change to %s", one.Name, one.Operations, one.Target("x", "staging"))
		}
	}
}

func TestChangeNamed(t *testing.T) {
	if one, found := ChangeNamed("v2-promote"); !found || one.TargetEnv != "prod" ||
		!slices.Equal(one.Operations, []Operation{Promote, Render}) {
		t.Errorf("v2-promote reads as %+v, %v", one, found)
	}
	if one, found := ChangeNamed("v2-nowhere"); found || one.Name != "" {
		t.Errorf("a kind the console does not open reads as %+v", one)
	}
}

// A kind refuses a flag it does not take before one it needs, names the first such flag by name, and refuses a group
// it needs one of only when none is given.
func TestCheckFlags(t *testing.T) {
	for _, test := range []struct {
		kind   string
		stated map[string]bool
		want   string
	}{
		{"v2-scale", map[string]bool{"set": true}, ""},
		{"v2-scale", map[string]bool{"set": false}, "invalid: --set: v2-scale needs it"},
		{"v2-scale", map[string]bool{"set": true, "image": true}, "invalid: --image: v2-scale does not take it"},
		{"v2-remove", map[string]bool{"set": true, "allow": true}, "invalid: --allow: v2-remove does not take it"},
		{"v2-remove", map[string]bool{"set": false, "allow": false}, ""},
		{"new", map[string]bool{"set": true}, "invalid: --image: new needs it"},
		{"new", map[string]bool{"set": true, "image": true, "preface": true}, ""},
		{"v2-connect", map[string]bool{}, "invalid: v2-connect needs one of --call, --subscribe"},
		{"v2-connect", map[string]bool{"subscribe": true}, ""},
		{"v2-connect", map[string]bool{"call": true, "subscribe": false, "image": false}, ""},
		{"v2-connect", map[string]bool{"call": false, "subscribe": false}, "invalid: v2-connect needs one of --call, --subscribe"},
		{"v2-connect", map[string]bool{"set": true}, "invalid: --set: v2-connect does not take it"},
		{"v2-connect", map[string]bool{"set": true, "call": true, "drop-call": true}, "invalid: --drop-call: v2-connect does not take it"},
		{"v2-allow", map[string]bool{"disallow": true}, ""},
		{"team-edit", map[string]bool{"rename": true}, ""},
		{"team-remove", map[string]bool{"description": true}, "invalid: --description: team-remove does not take it"},
	} {
		one, found := ChangeNamed(test.kind)
		if !found {
			t.Fatalf("%s is not a kind", test.kind)
		}
		for range 20 { // a map's order is random, so the first refusal is checked more than once
			got := ""
			if err := one.CheckFlags(test.stated); err != nil {
				got = err.Error()
			}
			if got != test.want {
				t.Errorf("%s %v: got %q, want %q", test.kind, test.stated, got, test.want)
				break
			}
		}
	}
}

// v2-connect's name and flag grammar are connectivity's declaration, and its environments agree with the declared
// ones; every other kind states the grammar it stated before.
func TestChangeGrammar(t *testing.T) {
	declared := connectivityrules.ConnectDeclaration()
	connect, found := ChangeNamed(declared.ID)
	if !found || !slices.Equal(connect.Takes, declared.Takes) || !slices.Equal(connect.Needs, declared.Needs) ||
		!slices.Equal(connect.Any, declared.Any) || !slices.Equal(connect.Envs, declared.Envs) {
		t.Errorf("v2-connect reads as %+v, declared %+v", connect, declared)
	}
	others := map[string][3][]string{
		"new":                 {{"set", "image", "preface"}, {"set", "image"}, nil},
		"team-add":            {{"description"}, nil, nil},
		"team-edit":           {{"description", "rename"}, nil, nil},
		"team-remove":         {nil, nil, nil},
		"team-channel-set":    {{"transport"}, nil, nil},
		"team-channel-remove": {nil, nil, nil},
		"v2-scale":            {{"set"}, {"set"}, nil},
		"v2-expose":           {{"set"}, {"set"}, nil},
		"v2-disconnect":       {{"drop-call", "drop-subscription"}, nil, {"drop-call", "drop-subscription"}},
		"v2-allow":            {{"allow", "disallow"}, nil, {"allow", "disallow"}},
		"v2-team":             {{"set"}, {"set"}, nil},
		"v2-remove":           {nil, nil, nil},
		"v2-promote":          {{"image"}, nil, nil},
	}
	for _, one := range Changes() {
		if one.Name == declared.ID {
			continue
		}
		want, pinned := others[one.Name]
		if !pinned || !slices.Equal(one.Takes, want[0]) || !slices.Equal(one.Needs, want[1]) || !slices.Equal(one.Any, want[2]) {
			t.Errorf("%s states Takes %v, Needs %v, Any %v; want %v", one.Name, one.Takes, one.Needs, one.Any, want)
		}
		delete(others, one.Name)
	}
	if len(others) != 0 {
		t.Errorf("kinds no longer in the table: %v", others)
	}
}
