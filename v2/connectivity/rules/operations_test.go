package rules_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// The declaration is whole: it needs only flags it takes, names where it runs and what it offers, and refuses something.
func TestConnectDeclarationIsWhole(t *testing.T) {
	declared := rules.ConnectDeclaration()
	if declared.ID != "v2-connect" || !slices.Equal(declared.Any, []string{"call", "subscribe"}) ||
		len(declared.Needs) != 0 || !slices.Equal(declared.Envs, []string{"staging", "prod"}) {
		t.Errorf("v2-connect declares %+v", declared)
	}
	for _, flag := range slices.Concat(declared.Needs, declared.Any) {
		if !slices.Contains(declared.Takes, flag) {
			t.Errorf("v2-connect needs --%s, which it does not take", flag)
		}
	}
	if len(declared.Preconditions) == 0 || len(declared.Refusals) == 0 || declared.Result == "" ||
		!slices.Equal(declared.Effects, []string{"review"}) || !slices.Equal(declared.Surfaces, []string{"cli", "console"}) {
		t.Errorf("v2-connect leaves part of its declaration empty: %+v", declared)
	}
}

// Every call answers its own value: changing one caller's slices changes no other caller's.
func TestConnectDeclarationIsFresh(t *testing.T) {
	first := rules.ConnectDeclaration()
	for _, list := range [][]string{first.Takes, first.Any, first.Envs, first.Preconditions, first.Refusals, first.Effects, first.Surfaces} {
		list[0] = "changed"
	}
	second := rules.ConnectDeclaration()
	for _, list := range [][]string{second.Takes, second.Any, second.Envs, second.Preconditions, second.Refusals, second.Effects, second.Surfaces} {
		if list[0] == "changed" {
			t.Fatalf("a caller's change reached the next declaration: %+v", second)
		}
	}
}

// The declared refusal names the code ConnectionSettings refuses with, and no refusal repeats a producer's sentence.
func TestConnectDeclarationNamesItsRefusals(t *testing.T) {
	current := kernel.InstanceSpec{Calls: []string{"orders"}}
	_, err := rules.ConnectionSettings(current, []string{"orders"}, nil, nil, nil)
	var refusal *rules.Refusal
	if !errors.As(err, &refusal) {
		t.Fatalf("an unchanged connect is not refused: %v", err)
	}
	code, _, _ := strings.Cut(refusal.Reason, ":")
	declared := rules.ConnectDeclaration()
	if !slices.ContainsFunc(declared.Refusals, func(one string) bool { return strings.HasPrefix(one, code+":") }) {
		t.Errorf("ConnectionSettings refuses with %q, which v2-connect does not declare: %q", code, declared.Refusals)
	}
	for _, one := range declared.Refusals {
		if strings.HasPrefix(one, "invalid:") || strings.HasPrefix(one, "refused:") {
			t.Errorf("v2-connect repeats a producer's sentence: %q", one)
		}
	}
}
