package console

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
	deliveryrules "github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/operations"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

// Every kind plans what it runs, each operation once, and needs only flags it takes.
func TestChangesAreWhole(t *testing.T) {
	for _, one := range Changes() {
		if len(one.Operations) == 0 {
			t.Errorf("%s plans no operation", one.ID)
		}
		for i, operation := range one.Operations {
			if slices.Contains(one.Operations[:i], operation) {
				t.Errorf("%s plans %s twice", one.ID, operation)
			}
		}
		for _, flag := range slices.Concat(one.Needs, one.Any) {
			if !slices.Contains(one.Takes, flag) {
				t.Errorf("%s needs --%s, which it does not take", one.ID, flag)
			}
		}
		if (one.Team() && one.Operations[0] != Team) || (!one.Team() && slices.Contains(one.Operations, Team)) {
			t.Errorf("%s plans %v for a change to %s", one.ID, one.Operations, one.Target("x", "staging"))
		}
	}
}

func TestChangeNamed(t *testing.T) {
	if one, found := ChangeNamed("promote"); !found || one.TargetEnv != "prod" ||
		!slices.Equal(one.Operations, []Operation{Promote, Render}) {
		t.Errorf("promote reads as %+v, %v", one, found)
	}
	if one, found := ChangeNamed("v2-nowhere"); found || one.ID != "" {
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
		{"scale", map[string]bool{"replicas": true}, ""},
		{"scale", map[string]bool{"limit": true}, ""},
		{"scale", map[string]bool{"replicas": false}, "invalid: scale needs one of --replicas, --limit"},
		{"scale", map[string]bool{"replicas": true, "image": true}, "invalid: --image: scale does not take it"},
		{"remove", map[string]bool{"set": true, "allow": true}, "invalid: --allow: remove does not take it"},
		{"remove", map[string]bool{"set": false, "allow": false}, ""},
		{"new", map[string]bool{"team": true}, "invalid: --image: new needs it"},
		{"new", map[string]bool{"team": true, "image": true, "preface": true}, ""},
		{"new", map[string]bool{"team": false, "image": true}, "invalid: --team: new needs it"},
		{"connect", map[string]bool{}, "invalid: connect needs one of --call, --subscribe"},
		{"connect", map[string]bool{"subscribe": true}, ""},
		{"connect", map[string]bool{"call": true, "subscribe": false, "image": false}, ""},
		{"connect", map[string]bool{"call": false, "subscribe": false}, "invalid: connect needs one of --call, --subscribe"},
		{"connect", map[string]bool{"set": true}, "invalid: --set: connect does not take it"},
		{"connect", map[string]bool{"set": true, "call": true, "drop-call": true}, "invalid: --drop-call: connect does not take it"},
		{"allow", map[string]bool{"disallow": true}, ""},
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

// Every kind takes its name, flag grammar and scope from the capability that owns it, each declared once; the owners'
// own tests pin the grammar each kind has always had.
func TestChangeGrammar(t *testing.T) {
	declared := []operations.Declaration{appsrules.NewDeclaration(), orchestration.TeamAddDeclaration(),
		orchestration.TeamEditDeclaration(), orchestration.TeamRemoveDeclaration(), orchestration.ChannelSetDeclaration(),
		orchestration.ChannelRemoveDeclaration(), appsrules.ScaleDeclaration(), appsrules.ExposeDeclaration(),
		connectivityrules.ConnectDeclaration(), connectivityrules.DisconnectDeclaration(),
		connectivityrules.AllowDeclaration(), connectivityrules.EgressDeclaration(), appsrules.TeamDeclaration(), appsrules.RemoveDeclaration(),
		deliveryrules.PromoteDeclaration(), deliveryrules.DeployDeclaration()}
	names := []string{}
	for _, one := range Changes() {
		names = append(names, one.ID)
	}
	if len(declared) != len(names) {
		t.Errorf("%d declarations for the %d kinds %v", len(declared), len(names), names)
	}
	seen := map[string]bool{}
	for _, one := range declared {
		if seen[one.ID] {
			t.Errorf("%s is declared twice", one.ID)
		}
		seen[one.ID] = true
		change, found := ChangeNamed(one.ID)
		if !found || !reflect.DeepEqual(change.Declaration, one) {
			t.Errorf("%s reads as %+v, declared %+v", one.ID, change, one)
		}
	}
}

// What the console's own steps refuse a kind for is a code its declaration names.
func TestDeclaredRefusalsName(t *testing.T) {
	steps := func(declared operations.Declaration, request Request) error {
		change, _ := ChangeNamed(declared.ID)
		_, err := change.Steps(request, files.Checkout{})
		return err
	}
	for _, test := range []struct {
		declared operations.Declaration
		err      error
	}{
		{appsrules.NewDeclaration(), steps(appsrules.NewDeclaration(), Request{App: "example", Env: "staging", Image: "i:1"})},
		{appsrules.ScaleDeclaration(), steps(appsrules.ScaleDeclaration(), Request{App: "example", Env: "staging"})},
		{appsrules.ExposeDeclaration(), steps(appsrules.ExposeDeclaration(), Request{App: "example", Env: "prod"})},
		{appsrules.TeamDeclaration(), steps(appsrules.TeamDeclaration(), Request{App: "example", Env: "staging"})},
		{deliveryrules.PromoteDeclaration(), staleReview("example:2@sha256:b", "example:1@sha256:a")},
	} {
		var refusal *Refusal
		if !errors.As(test.err, &refusal) {
			t.Fatalf("%s: the request is not refused: %v", test.declared.ID, test.err)
		}
		code, _, _ := strings.Cut(refusal.Reason, ":")
		if !slices.ContainsFunc(test.declared.Refusals, func(one string) bool { return strings.HasPrefix(one, code+":") }) {
			t.Errorf("%s refuses with %q, which its declaration does not name: %q", test.declared.ID, code, test.declared.Refusals)
		}
	}
}

// Renamed kinds have one spelling for lookup and new branches; stored jobs are not lookup aliases.
func TestChangeIDsAreUnversioned(t *testing.T) {
	for _, id := range []string{"scale", "expose", "connect", "disconnect", "allow", "team", "remove", "promote"} {
		if change, ok := ChangeNamed(id); !ok || change.ID != id {
			t.Fatalf("%s is not declared: %+v", id, change)
		}
		if _, ok := ChangeNamed("v2-" + id); ok {
			t.Errorf("v2-%s is still a lookup alias", id)
		}
		if _, _, _, ok := ParseConsoleBranch("console/v2-" + id + "-web-staging-0123456"); ok {
			t.Errorf("v2-%s still parses as a new branch", id)
		}
	}
}

// Resolution returns the complete owning declaration, never an alias or shared mutable grammar.
func TestOperationNamed(t *testing.T) {
	for _, change := range Changes() {
		t.Run(change.ID, func(t *testing.T) {
			declared, ok := OperationNamed(change.ID)
			if !ok || !reflect.DeepEqual(declared, change.Declaration) {
				t.Fatalf("resolved %+v, %v; review carries %+v", declared, ok, change.Declaration)
			}
			if err := declared.Check(); err != nil {
				t.Fatal(err)
			}
			for _, values := range [][]string{declared.Takes, declared.Needs, declared.Any, declared.Envs,
				declared.Preconditions, declared.Refusals, declared.Effects, declared.Surfaces} {
				if len(values) > 0 {
					values[0] = "mutated"
				}
			}
			again, ok := OperationNamed(change.ID)
			if !ok || !reflect.DeepEqual(again, change.Declaration) {
				t.Fatalf("resolution shares mutable grammar: %+v", again)
			}
		})
	}
	for _, id := range []string{"", "unknown", "v2-scale", "v2-connect", "v2-promote", "team add", "create"} {
		if declared, ok := OperationNamed(id); ok || !reflect.DeepEqual(declared, operations.Declaration{}) {
			t.Errorf("%q resolved as %+v, %v", id, declared, ok)
		}
	}
}
