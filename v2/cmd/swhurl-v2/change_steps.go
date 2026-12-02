package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/orchestration"
	"github.com/samclement/swhurl-platform/v2/provisioning"
)

// The steps a kind's change runs in its working copy: console's table turns the change's flags into typed steps, and
// each one runs here as one call to the capability that owns it, with the effects only the command holds.

// input is this change as the flags state it: its kind, the typed request its values name, and what publishing it
// says. Each flag is a value the command that makes the same change takes; nothing is decoded from text on the way to
// a step.
func (s *changeSpec) input() (changeAsked, error) {
	change, found := console.ChangeNamed(s.kind)
	if !found {
		return changeAsked{}, fmt.Errorf("invalid: kind: %q is not a change the console opens", s.kind)
	}
	if err := change.CheckFlags(s.given(change)); err != nil {
		return changeAsked{}, err
	}
	request, err := s.request(change)
	if err != nil {
		return changeAsked{}, err
	}
	return changeAsked{change: change, request: request, repository: s.repository, identity: s.requestedBy,
		preface: s.preface, revision: s.revision, dryRun: s.dryRun}, nil
}

// request is what the change's flags ask for, as console's steps read it: the target, and an app's settings as the
// typed changes the same commands would make.
func (s *changeSpec) request(change console.Change) (console.Request, error) {
	request := console.Request{App: s.app, Env: s.env, Calls: s.calls,
		Subscriptions: s.subscriptions, DropCalls: s.dropCalls, DropSubscriptions: s.dropSubscriptions,
		Allows: s.allows, Disallows: s.disallows, Grants: s.grants, DropGrants: s.dropGrants, Description: s.description, Rename: s.rename,
		Transport: s.transport, Image: s.image, VolumeSize: s.volumeSize, RegistryAction: s.registryAction}
	if s.volumeSize != "" {
		size, err := strconv.ParseInt(s.volumeSize, 10, 32)
		if err != nil || size <= 0 {
			return console.Request{}, fmt.Errorf("invalid: volume-size: expected a positive signed-32-bit MiB size")
		}
	}
	if change.Team() {
		request.Team = s.team
		return request, nil
	}
	if change.ID == "egress" {
		return request, nil // Egress is a delta, not a whole-list setting.
	}
	settings, err := s.settings()
	request.Settings = settings
	return request, err
}

// settings are an app's settings as the flags state them, in the order the change applies them: its team and exposure,
// its size, and the hosts it may reach.
func (s *changeSpec) settings() ([]console.SettingChange, error) {
	settings := make([]console.SettingChange, 0, 5)
	if s.team != "" {
		settings = append(settings, console.SettingChange{Setting: apps.Setting{Name: "team", Team: s.team}, Value: s.team})
	}
	if s.exposure != "" {
		settings = append(settings, console.SettingChange{Setting: apps.Exposure(s.exposure), Value: s.exposure})
	}
	if s.replicas != "" {
		count, err := whole("replicas", s.replicas)
		if err != nil {
			return nil, err
		}
		settings = append(settings, console.SettingChange{Setting: apps.Replicas(count), Value: s.replicas})
	}
	if s.limit != "" {
		limit, err := whole("memoryMiB", s.limit)
		if err != nil {
			return nil, err
		}
		settings = append(settings, console.SettingChange{Setting: apps.Memory(limit), Value: s.limit})
	}
	if len(s.grants) > 0 {
		settings = append(settings, console.SettingChange{Setting: apps.Egress(s.grants),
			Value: strings.Join(s.grants, ",")})
	}
	return settings, nil
}

// typedChange carries the resolved operation and request, as the console's forms state them: nothing
// is decoded from flag text on the way to a step.
type typedChange struct {
	operation                     console.Change
	request                       console.Request
	repository, identity, preface string
}

func (t typedChange) input() (changeAsked, error) {
	return changeAsked{change: t.operation, request: t.request, repository: t.repository, identity: t.identity,
		preface: t.preface}, nil
}

// runChangeStep runs one step on the working copy and prints its one line. A refusal is v2's own words, on the
// diagnostic, not a paraphrase.
func (c cli) runChangeStep(step console.Step, tree files.Checkout, revision string) int {
	summary, err := c.runStep(step, tree, revision)
	if err != nil {
		return c.failure(err)
	}
	fmt.Fprintln(c.out, summary)
	return 0
}

// runStep is one step as the call its capability owns, and the line it reports.
func (c cli) runStep(step console.Step, tree files.Checkout, revision string) (string, error) {
	if summary, err, done := c.runRecordStep(step, tree); done {
		return summary, err
	}
	switch step := step.(type) {
	case console.DeployStep:
		result, err := delivery.DeployIn(context.Background(), tree, step.App, kernel.InstanceRevision(step.Expected), c.registries, c.writer)
		if err != nil {
			return "", err
		}
		if !result.Changed {
			return "", &console.Refusal{Subject: "change", Reason: "the change left no files changed; nothing to propose"}
		}
		return deploySummary(result), nil
	case console.PromoteStep:
		result, err := c.promoteIn(tree, step.App, step.Env, step.Expected, step.VolumeSize)
		return result.Summary(), err
	case console.RenderStep:
		result, err := provisioning.Render(tree, revision, c.writer)
		return result.Summary(), err
	case console.TeamStep:
		return c.runTeam(step, tree)
	}
	return "", fmt.Errorf("invalid: step: %s has no call", step.Operation())
}

// runRecordStep runs the steps that write an app's records, and says whether the step was one of them: a create, a
// setting, a declaration, or a removal.
func (c cli) runRecordStep(step console.Step, tree files.Checkout) (string, error, bool) {
	switch step := step.(type) {
	case console.CreateStep:
		summary, err := c.runCreate(step, tree)
		return summary, err, true
	case console.SettingStep:
		if step.Setting.AppLevel() {
			result, err := apps.SetTeamIn(tree, step.App, step.Setting.Team, c.writer)
			return result.Summary(), err, true
		}
		result, err := apps.EditIn(tree, step.App, step.Env, step.Setting, c.writer)
		return result.Summary(), err, true
	case console.CallsStep:
		summary, err := c.runCalls(step, tree)
		return summary, err, true
	case console.SubscriptionsStep:
		summary, err := c.runSubscriptions(step, tree)
		return summary, err, true
	case console.AllowsStep:
		summary, err := c.runAllows(step, tree)
		return summary, err, true
	case console.EgressStep:
		summary, err := c.runEgress(step, tree)
		return summary, err, true
	case console.RemoveStep:
		result, err := apps.RemoveIn(tree, step.App, step.Env, c.writer)
		return result.Summary(), err, true
	}
	return "", nil, false
}

// runCalls applies a calls delta in the working copy, as app connect and app disconnect state it.
func (c cli) runCalls(step console.CallsStep, tree files.Checkout) (string, error) {
	current, err := c.instanceIn(tree, step.App, step.Env)
	if err != nil {
		return "", err
	}
	change, err := rules.Connect(current, step.Add, nil, step.Drop, nil)
	if err != nil {
		return "", err
	}
	result, err := apps.EditIn(tree, step.App, step.Env, apps.Calls(change.Calls.Values), c.writer)
	return result.Summary(), err
}

// runSubscriptions applies a subscriptions delta in the working copy, as app subscribe and app unsubscribe state it.
func (c cli) runSubscriptions(step console.SubscriptionsStep, tree files.Checkout) (string, error) {
	current, err := c.instanceIn(tree, step.App, step.Env)
	if err != nil {
		return "", err
	}
	change, err := rules.Connect(current, nil, step.Add, nil, step.Drop)
	if err != nil {
		return "", err
	}
	result, err := apps.EditIn(tree, step.App, step.Env, apps.Subscriptions(change.Subscriptions.Values), c.writer)
	return result.Summary(), err
}

// runAllows applies a grant and revocation delta in the working copy, as app allow and app disallow state it.
func (c cli) runAllows(step console.AllowsStep, tree files.Checkout) (string, error) {
	current, err := c.instanceIn(tree, step.App, step.Env)
	if err != nil {
		return "", err
	}
	change, err := rules.Allow(current, step.Add, step.Drop)
	if err != nil {
		return "", err
	}
	result, err := apps.EditIn(tree, step.App, step.Env, apps.Allows(change.Values), c.writer)
	return result.Summary(), err
}

// runCreate states a new app's records with a seed drawn for its broker identity.
func (c cli) runCreate(step console.CreateStep, tree files.Checkout) (string, error) {
	seed, err := c.seed()
	if err != nil {
		return "", &files.Error{Code: files.IO, Path: "randomness", Reason: "cannot read a seed"}
	}
	result, err := apps.CreateIn(context.Background(), tree, apps.CreateRequest{Application: step.App,
		Team: step.Team, Image: step.Image, Exposure: step.Exposure, Seed: seed}, c.registries, c.writer, c.encrypter)
	return result.Summary(), err
}

// runTeam changes the registry; a channel's address comes from standard input, as the team command reads it.
func (c cli) runTeam(step console.TeamStep, tree files.Checkout) (string, error) {
	address := ""
	if step.Change.Action == kernel.GiveChannel {
		var err error
		if address, err = readAddress(c.stdin); err != nil {
			return "", err
		}
	}
	result, err := orchestration.ChangeRegistryIn(tree, step.Change, address, c.writer, c.encrypter)
	return result.Summary(), err
}

// runEgress applies the same host delta as app egress, against the review's pinned tree.
func (c cli) runEgress(step console.EgressStep, tree files.Checkout) (string, error) {
	current, err := c.instanceIn(tree, step.App, step.Env)
	if err != nil {
		return "", err
	}
	change, err := rules.Egress(current.Grants.Egress, step.Add, step.Drop)
	if err != nil {
		return "", err
	}
	result, err := apps.EditIn(tree, step.App, step.Env, apps.Egress(change.Values), c.writer)
	return result.Summary(), err
}
