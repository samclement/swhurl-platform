package rules

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// The declaration is whole, and states the grammar and scope the console's promote has always had.
func TestPromoteDeclarationIsWhole(t *testing.T) {
	declared := PromoteDeclaration()
	if err := declared.Check(); err != nil {
		t.Error(err)
	}
	if declared.ID != "promote" || !slices.Equal(declared.Takes, []string{"image", "volume-size"}) || len(declared.Needs) != 0 ||
		len(declared.Any) != 0 || !slices.Equal(declared.Envs, []string{"staging"}) || declared.TargetEnv != "prod" ||
		!declared.BothEnvs || !slices.Equal(declared.Effects, []string{"review"}) ||
		!slices.Equal(declared.Surfaces, []string{"cli", "console"}) {
		t.Errorf("promote declares %+v", declared)
	}
	for _, one := range declared.Refusals {
		if strings.HasPrefix(one, "refused:") || (strings.HasPrefix(one, "invalid:") && !strings.Contains(one, "(StartProduction)")) {
			t.Errorf("promote repeats a producer's sentence: %q", one)
		}
	}
}

// Every call answers its own value: changing one caller's slices changes no other caller's.
func TestPromoteDeclarationIsFresh(t *testing.T) {
	first := PromoteDeclaration()
	for _, list := range [][]string{first.Takes, first.Envs, first.Preconditions, first.Refusals, first.Effects, first.Surfaces} {
		list[0] = "changed"
	}
	second := PromoteDeclaration()
	for _, list := range [][]string{second.Takes, second.Envs, second.Preconditions, second.Refusals, second.Effects, second.Surfaces} {
		if list[0] == "changed" {
			t.Fatalf("a caller's change reached the next declaration: %+v", second)
		}
	}
}

// What a promotion is refused for, by its own rule and by selection's staleness check, is a code it declares.
func TestPromoteDeclarationNamesItsRefusals(t *testing.T) {
	staging, prod, current, candidate := promoteFixture(t)
	revision, err := prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	stale, err := staging.Revision()
	if err != nil {
		t.Fatal(err)
	}
	other := staging
	other.Release = current.ReleaseID
	declared := PromoteDeclaration()
	for _, test := range []struct {
		name string
		err  error
	}{
		{"a candidate staging does not select", second(SelectPromotion(other, prod, current, candidate, revision))},
		{"a production changed since it was read", second(SelectPromotion(staging, prod, current, candidate, stale))},
	} {
		var own *Error
		var selection *kernel.Error
		code := ""
		switch {
		case errors.As(test.err, &own):
			code = string(own.Code)
		case errors.As(test.err, &selection):
			code = string(selection.Code)
		default:
			t.Fatalf("%s is not refused: %v", test.name, test.err)
		}
		if !slices.ContainsFunc(declared.Refusals, func(one string) bool {
			codes, _, _ := strings.Cut(one, ":")
			return slices.Contains(strings.Split(codes, " or "), code)
		}) {
			t.Errorf("%s is refused with %s, which promote does not declare: %q", test.name, code, declared.Refusals)
		}
	}
}

// second is a call's error alone.
func second(_ kernel.InstanceSpec, err error) error { return err }

// Image discovery review is deliberately single-app, staging-only and CLI-only in this slice.
func TestDeployDeclarationIsWhole(t *testing.T) {
	declared := DeployDeclaration()
	if err := declared.Check(); err != nil {
		t.Fatal(err)
	}
	if declared.ID != "deploy" || len(declared.Takes)+len(declared.Needs)+len(declared.Any) != 0 ||
		!slices.Equal(declared.Envs, []string{"staging"}) || declared.TargetEnv != "" || declared.BothEnvs ||
		!slices.Equal(declared.Effects, []string{"review"}) || !slices.Equal(declared.Surfaces, []string{"cli"}) {
		t.Fatalf("deploy declares %+v", declared)
	}
	declared.Envs[0] = "prod"
	if DeployDeclaration().Envs[0] != "staging" {
		t.Fatal("declarations share mutable state")
	}
}

func TestPromoteDeclarationNamesFirstProductionRefusals(t *testing.T) {
	staging := instance(t, "staging.json")
	key := kernel.NewUserKey([32]byte{2}).Public
	claim := staging
	claim.Storage = kernel.Storage{ClaimName: "data"}
	for _, err := range []error{second(StartProduction(staging, "", 0)), second(StartProduction(claim, key, 0))} {
		var refused *Error
		if !errors.As(err, &refused) {
			t.Fatalf("expected delivery refusal: %v", err)
		}
		if !slices.ContainsFunc(PromoteDeclaration().Refusals, func(one string) bool {
			return strings.HasPrefix(one, string(refused.Code)+":") && strings.Contains(one, "StartProduction")
		}) {
			t.Fatalf("undeclared refusal: %v", err)
		}
	}
}
