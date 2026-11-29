// Package operations is the shape every capability declares its top-level requests in
// (docs/api-surface-review.md#5-the-top-level-api-this-exercise-defines). It holds data and one completeness check:
// no registry, no lookup and no execution. Each capability owns its declarations and answers a fresh value per call.
package operations

import (
	"errors"
	"fmt"
	"slices"
)

// Declaration is one declared request: its grammar, what it is to, and what it may do.
type Declaration struct {
	// ID is the operation's one name, as the console's kind and branch name it today.
	ID string
	// Takes are the flags the request may state, Needs the ones it must, and Any a group it needs one of.
	Takes, Needs, Any []string
	// Envs are the environments the request may name, one at a time, and none for a request to no instance.
	Envs []string
	// TargetEnv is the instance a request changes when that is not the named one: a promotion changes production.
	TargetEnv string
	// BothEnvs is whether the request rewrites both of an app's environments.
	BothEnvs bool
	// Preconditions are what the caller must supply before the request is read at all.
	Preconditions []string
	// Refusals are what the request is refused for, each naming the code or check that words it; the sentence stays
	// its producer's.
	Refusals []string
	// Result is what an accepted request leaves behind.
	Result string
	// Effects are the effect classes it offers, and Surfaces the adapters that run it.
	Effects, Surfaces []string
}

// Check refuses a declaration that leaves part of itself empty, or needs a flag it does not take.
func (d Declaration) Check() error {
	if d.ID == "" {
		return errors.New("a declaration has no id")
	}
	for _, flag := range slices.Concat(d.Needs, d.Any) {
		if !slices.Contains(d.Takes, flag) {
			return fmt.Errorf("%s needs --%s, which it does not take", d.ID, flag)
		}
	}
	if len(d.Preconditions) == 0 || len(d.Refusals) == 0 || d.Result == "" || len(d.Effects) == 0 || len(d.Surfaces) == 0 {
		return fmt.Errorf("%s leaves its preconditions, refusals, result, effects or surfaces empty", d.ID)
	}
	return nil
}
