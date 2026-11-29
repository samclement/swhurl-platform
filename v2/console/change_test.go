package console

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/operations"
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

// The six declared kinds take their name, flag grammar and scope from the capability that owns them; every other kind
// states the grammar it stated before.
func TestChangeGrammar(t *testing.T) {
	declared := []operations.Declaration{appsrules.NewDeclaration(), appsrules.ScaleDeclaration(),
		appsrules.ExposeDeclaration(), connectivityrules.ConnectDeclaration(), appsrules.TeamDeclaration(),
		appsrules.RemoveDeclaration()}
	for _, one := range declared {
		change, found := ChangeNamed(one.ID)
		if !found || !slices.Equal(change.Takes, one.Takes) || !slices.Equal(change.Needs, one.Needs) ||
			!slices.Equal(change.Any, one.Any) || !slices.Equal(change.Envs, one.Envs) ||
			change.TargetEnv != one.TargetEnv || change.BothEnvs != one.BothEnvs {
			t.Errorf("%s reads as %+v, declared %+v", one.ID, change, one)
		}
	}
	others := map[string][3][]string{
		"team-add":            {{"description"}, nil, nil},
		"team-edit":           {{"description", "rename"}, nil, nil},
		"team-remove":         {nil, nil, nil},
		"team-channel-set":    {{"transport"}, nil, nil},
		"team-channel-remove": {nil, nil, nil},
		"v2-disconnect":       {{"drop-call", "drop-subscription"}, nil, {"drop-call", "drop-subscription"}},
		"v2-allow":            {{"allow", "disallow"}, nil, {"allow", "disallow"}},
		"v2-promote":          {{"image"}, nil, nil},
	}
	for _, one := range Changes() {
		if slices.ContainsFunc(declared, func(d operations.Declaration) bool { return d.ID == one.Name }) {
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

// What the console's own steps refuse an apps kind for is a code its declaration names.
func TestDeclaredRefusalsName(t *testing.T) {
	for _, test := range []struct {
		declared operations.Declaration
		request  Request
	}{
		{appsrules.NewDeclaration(), Request{App: "example", Env: "staging", Image: "i:1"}},
		{appsrules.ScaleDeclaration(), Request{App: "example", Env: "staging"}},
		{appsrules.ExposeDeclaration(), Request{App: "example", Env: "prod"}},
		{appsrules.TeamDeclaration(), Request{App: "example", Env: "staging"}},
	} {
		change, _ := ChangeNamed(test.declared.ID)
		_, err := change.Steps(test.request, files.Checkout{})
		var refusal *Refusal
		if !errors.As(err, &refusal) {
			t.Fatalf("%s: an empty request is not refused: %v", test.declared.ID, err)
		}
		code, _, _ := strings.Cut(refusal.Reason, ":")
		if !slices.ContainsFunc(test.declared.Refusals, func(one string) bool { return strings.HasPrefix(one, code+":") }) {
			t.Errorf("%s refuses with %q, which its declaration does not name: %q", test.declared.ID, code, test.declared.Refusals)
		}
	}
}
