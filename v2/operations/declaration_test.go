package operations_test

import (
	"testing"

	"github.com/samclement/swhurl-platform/v2/operations"
)

func TestCheck(t *testing.T) {
	whole := func(change func(*operations.Declaration)) operations.Declaration {
		declared := operations.Declaration{ID: "scale", Takes: []string{"set"}, Needs: []string{"set"},
			Preconditions: []string{"who asked"}, Refusals: []string{"nothing_requested"}, Result: "a pull request",
			Effects: []string{"review"}, Surfaces: []string{"cli"}}
		change(&declared)
		return declared
	}
	for _, test := range []struct {
		name     string
		declared operations.Declaration
		want     string
	}{
		{"whole", whole(func(*operations.Declaration) {}), ""},
		{"no id", whole(func(d *operations.Declaration) { d.ID = "" }), "a declaration has no id"},
		{"needs one it does not take", whole(func(d *operations.Declaration) { d.Needs = []string{"image"} }),
			"scale needs --image, which it does not take"},
		{"any one it does not take", whole(func(d *operations.Declaration) { d.Any = []string{"set", "call"} }),
			"scale needs --call, which it does not take"},
		{"no refusal", whole(func(d *operations.Declaration) { d.Refusals = nil }),
			"scale leaves its preconditions, refusals, result, effects or surfaces empty"},
		{"no precondition", whole(func(d *operations.Declaration) { d.Preconditions = nil }),
			"scale leaves its preconditions, refusals, result, effects or surfaces empty"},
		{"no result", whole(func(d *operations.Declaration) { d.Result = "" }),
			"scale leaves its preconditions, refusals, result, effects or surfaces empty"},
		{"no effect", whole(func(d *operations.Declaration) { d.Effects = nil }),
			"scale leaves its preconditions, refusals, result, effects or surfaces empty"},
		{"no surface", whole(func(d *operations.Declaration) { d.Surfaces = nil }),
			"scale leaves its preconditions, refusals, result, effects or surfaces empty"},
	} {
		got := ""
		if err := test.declared.Check(); err != nil {
			got = err.Error()
		}
		if got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}
