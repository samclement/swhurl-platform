package rules

import (
	"slices"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// A declaration change is a change to what an instance connects to, asked for as a delta — what to connect and what
// to disconnect, applied to the list the pinned record states. The console's reader shows what the cluster holds now,
// and a change that was merged but not yet applied is not in it; asking for additions and removals instead of a whole
// list is what keeps that change from being silently undone by the next one, whichever way round the two arrive.

// Refusal is a declaration change that would change nothing: it is refused before any file is written.
type Refusal struct{ Subject, Reason string }

func (r *Refusal) Error() string { return "refused: " + r.Subject + ": " + r.Reason }

// Declaration is one list whole after a change, and whether the change alters it. A list the change leaves as the
// record states it is unchanged, and a change that alters none is refused before any file is written.
type Declaration struct {
	Values  []string
	Changed bool
}

// Connections is the calls and the subscriptions a connect or a disconnect states, each list whole.
type Connections struct{ Calls, Subscriptions Declaration }

// Connect is the calls and subscriptions a connect or a disconnect sets from the lists the record states. Every list
// it alters is stated whole; a list the change leaves as it is stays out of it, and a change that alters neither is
// refused in the words the operator's form can show.
func Connect(current kernel.InstanceSpec, calls, subscriptions, dropCalls, dropSubscriptions []string) (Connections, error) {
	change := Connections{
		Calls:         declarationChange(current.Calls, calls, dropCalls),
		Subscriptions: declarationChange(current.Events.Subscriptions, subscriptions, dropSubscriptions),
	}
	if change.Calls.Changed || change.Subscriptions.Changed {
		return change, nil
	}
	requested := make([]string, 0, 2)
	if len(calls)+len(dropCalls) > 0 {
		requested = append(requested, "calls")
	}
	if len(subscriptions)+len(dropSubscriptions) > 0 {
		requested = append(requested, "subscriptions")
	}
	return Connections{}, unchanged(requested)
}

// Allow is the grants a change to who may call the instance states, from the grants the record holds.
func Allow(current kernel.InstanceSpec, allows, disallows []string) (Declaration, error) {
	change := declarationChange(current.Allows, allows, disallows)
	if change.Changed {
		return change, nil
	}
	requested := make([]string, 0, 1)
	if len(allows)+len(disallows) > 0 {
		requested = append(requested, "allows")
	}
	return Declaration{}, unchanged(requested)
}

// Egress is the hosts an instance may reach outside the cluster after a change that grants and drops them. Both
// sides are read by the record's own parser, so a port, a trailing dot or a letter's case names the same authority
// however it is written, and an invalid host or a wildcard that already covers a host is refused in the record's
// words. Removals go first and an addition wins an overlap with one; dropping the last grant leaves the empty list,
// and the host the profile grants every instance is not the record's to drop.
func Egress(current, grants, drops []string) (Declaration, error) {
	added, err := kernel.EgressGrants(grants)
	if err != nil {
		return Declaration{}, err
	}
	removed, err := egressDrops(drops)
	if err != nil {
		return Declaration{}, err
	}
	merged := make([]string, 0, len(current)+len(added))
	for _, host := range current {
		if !slices.Contains(removed, host) {
			merged = append(merged, host)
		}
	}
	for _, host := range added {
		if !slices.Contains(merged, host) {
			merged = append(merged, host)
		}
	}
	declared, err := kernel.EgressGrants(merged)
	if err != nil {
		return Declaration{}, err
	}
	if equalDeclaration(declared, current) {
		requested := make([]string, 0, 1)
		if len(grants)+len(drops) > 0 {
			requested = append(requested, "egress")
		}
		return Declaration{}, unchanged(requested)
	}
	return Declaration{Values: declared, Changed: true}, nil
}

// egressDrops is the hosts a change drops, each read by the record's own parser so it names the same authority
// however it is written.
func egressDrops(drops []string) ([]string, error) {
	removed := make([]string, 0, len(drops))
	for _, drop := range drops {
		normalised, err := kernel.EgressGrants([]string{drop})
		if err != nil {
			return nil, err
		}
		removed = append(removed, normalised...)
	}
	return removed, nil
}

// declarationChange is one list after additions and removals: the list's own order is kept, an addition already
// present is not repeated, and removing something absent is nothing. A console change asks for a delta and never for a
// whole list, so a change that was merged but is not yet applied is not undone by the next one.
func declarationChange(current, adds, drops []string) Declaration {
	merged := make([]string, 0, len(current)+len(adds))
	for _, name := range current {
		if !slices.Contains(drops, name) {
			merged = append(merged, name)
		}
	}
	for _, name := range adds {
		if !slices.Contains(merged, name) {
			merged = append(merged, name)
		}
	}
	if len(merged) == 0 {
		merged = nil
	}
	return Declaration{Values: merged, Changed: !equalDeclaration(merged, current)}
}

// unchanged refuses a change that would leave every list as the record states it. requested names the lists the
// change stated, in the order the change states them, so the refusal names the fact that did not move.
func unchanged(requested []string) error {
	if len(requested) == 0 {
		return &Refusal{Subject: "change", Reason: "nothing_changed: nothing to change"}
	}
	return &Refusal{Subject: "change", Reason: "nothing_changed: " + requested[0] + " already states exactly that"}
}

// equalDeclaration is whether two declaration lists state the same names in the same order.
func equalDeclaration(made, current []string) bool {
	if len(made) != len(current) {
		return false
	}
	for index := range made {
		if made[index] != current[index] {
			return false
		}
	}
	return true
}
