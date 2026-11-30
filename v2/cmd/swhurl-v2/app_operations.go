package main

import (
	"fmt"
	"strconv"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// An app operation states one fact of one v2-owned instance's record, through the typed binding the capability owns,
// and writes the record with the files it renders. A setting stated whole — replicas, memory, exposure, the app's
// team — is the value the command gives. A declaration — what the instance calls, admits and subscribes to, the hosts
// it reaches — is a delta on the record the tree holds, as the console's own forms are: a change that was merged but
// not applied yet is not undone by the next one. The report is an edit's, unchanged: kind v2-edit, version 1, the
// change's name, the identities before and after, whether the resolution or the allocation predates it, and the files
// the change wrote.

// appScale states how many pods the instance runs.
func (c cli) appScale(r request) int {
	count, status := c.integer("replicas", r.replicas)
	if status != 0 {
		return status
	}
	return c.applySetting(r, apps.Replicas(count))
}

// appMemory states the memory one pod is given.
func (c cli) appMemory(r request) int {
	limit, status := c.integer("memoryMiB", r.limit)
	if status != 0 {
		return status
	}
	return c.applySetting(r, apps.Memory(limit))
}

// appExpose states how the instance is reached.
func (c cli) appExpose(r request) int { return c.applySetting(r, apps.Exposure(r.exposure)) }

// appMove states the team the app belongs to: the app's own fact, so both environments are rewritten.
func (c cli) appMove(r request) int {
	return c.applySetting(r, apps.Setting{Name: "team", Team: r.team})
}

// appConnect adds the apps the instance calls.
func (c cli) appConnect(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Connect(current, r.add, nil, nil, nil)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Calls(change.Calls.Values))
}

// appDisconnect stops the instance calling the apps it names.
func (c cli) appDisconnect(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Connect(current, nil, nil, r.drop, nil)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Calls(change.Calls.Values))
}

// appSubscribe adds the events the instance receives.
func (c cli) appSubscribe(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Connect(current, nil, r.add, nil, nil)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Subscriptions(change.Subscriptions.Values))
}

// appUnsubscribe ends the instance's subscriptions to the events it names.
func (c cli) appUnsubscribe(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Connect(current, nil, nil, nil, r.drop)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Subscriptions(change.Subscriptions.Values))
}

// appAllow admits the apps and teams whose calls the instance accepts.
func (c cli) appAllow(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Allow(current, r.add, nil)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Allows(change.Values))
}

// appDisallow revokes the grants the instance names.
func (c cli) appDisallow(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Allow(current, nil, r.drop)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Allows(change.Values))
}

// appEgress grants the outside hosts the instance may reach and drops those it may no longer. Dropping the last
// declared grant leaves the empty list: the host the profile grants every instance is not the record's to drop.
func (c cli) appEgress(r request) int {
	current, status := c.record(r)
	if status != 0 {
		return status
	}
	change, err := rules.Egress(current.Grants.Egress, r.add, r.drop)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return c.applySetting(r, apps.Egress(change.Values))
}

// integer is one flag's text as the whole number the record states.
func (c cli) integer(name, text string) (int32, int) {
	count, err := whole(name, text)
	if err != nil {
		return 0, fail(c.diagnostic, err)
	}
	return count, 0
}

// whole is a flag's text as the whole number a record states; a value out of range is the record's own refusal.
func whole(name, text string) (int32, error) {
	count, err := strconv.ParseInt(text, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid: %s: expected an integer", name)
	}
	return int32(count), nil
}

// record is one instance's record as the checkout states it: a declaration's change is a delta on it.
func (c cli) record(r request) (kernel.InstanceSpec, int) {
	spec, err := c.instanceIn(r.checkout(), r.app, r.env)
	if err != nil {
		return kernel.InstanceSpec{}, fail(c.diagnostic, err)
	}
	return spec, 0
}

// instanceIn is one instance's record as a tree states it.
func (c cli) instanceIn(tree files.Checkout, app, env string) (kernel.InstanceSpec, error) {
	data, err := tree.Instance(app, env)
	if err != nil {
		return kernel.InstanceSpec{}, err
	}
	return kernel.DecodeInstance(data)
}

// applySetting applies one setting the command states whole and reports it: the instance's, or the app's own team,
// which names no environment and re-renders every environment of the app.
func (c cli) applySetting(r request, setting apps.Setting) int {
	if c.appTreeRefused(r.out) {
		return 2
	}
	if setting.AppLevel() {
		return c.applyTeam(r, setting.Team)
	}
	result, err := apps.EditIn(r.checkout(), r.app, r.env, setting, c.writer)
	if err != nil {
		return c.wrote(result.Written, err)
	}
	document, err := encodeEdit(result)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	fmt.Fprintln(c.diagnostic, result.Summary())
	if result.ResolutionStale {
		fmt.Fprintln(c.diagnostic, resolutionStaleNote)
	}
	if result.AllocationStale {
		fmt.Fprintln(c.diagnostic, allocationStaleNote)
	}
	return emit(c.out, c.diagnostic, document)
}

// applyTeam applies the app-level change: the app record's team, and every environment's files with the label it
// renders.
func (c cli) applyTeam(r request, team string) int {
	result, err := apps.SetTeamIn(r.checkout(), r.app, team, c.writer)
	if err != nil {
		return c.wrote(result.Written, err)
	}
	document, err := encodeTeam(result)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	fmt.Fprintln(c.diagnostic, result.Summary())
	return emit(c.out, c.diagnostic, document)
}
