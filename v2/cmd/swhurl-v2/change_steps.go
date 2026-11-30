package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/orchestration"
	"github.com/samclement/swhurl-platform/v2/provisioning"
)

// The steps a kind's change runs in its working copy: console's table turns the change's flags into typed steps, and
// each one runs here as one call to the capability that owns it, with the effects only the command holds.

// input is this change as the flags state it: its kind, the typed request its values name, and what publishing it
// says. The --set text is decoded here, once, at the flag boundary; every step below runs the setting it named.
func (s *changeSpec) input() (changeAsked, error) {
	change, found := console.ChangeNamed(s.kind)
	if !found {
		return changeAsked{}, fmt.Errorf("invalid: kind: %q is not a change the console opens", s.kind)
	}
	if err := change.CheckFlags(s.given()); err != nil {
		return changeAsked{}, err
	}
	request, err := s.request()
	if err != nil {
		return changeAsked{}, err
	}
	return changeAsked{change: change, request: request, repository: s.repository, identity: s.requestedBy,
		preface: s.preface, revision: s.revision, dryRun: s.dryRun}, nil
}

// request is what the change's flags ask for, as console's steps read it: each --set becomes the typed setting it names.
func (s *changeSpec) request() (console.Request, error) {
	request := console.Request{App: s.app, Env: s.env, Team: s.team, Calls: s.calls,
		Subscriptions: s.subscriptions, DropCalls: s.dropCalls, DropSubscriptions: s.dropSubscriptions,
		Allows: s.allows, Disallows: s.disallows, Description: s.description, Rename: s.rename,
		Transport: s.transport, Image: s.image}
	for _, text := range s.settings {
		setting, err := apps.ParseSetting(text)
		if err != nil {
			return console.Request{}, err
		}
		_, value, _ := strings.Cut(text, "=")
		request.Settings = append(request.Settings, console.SettingChange{Setting: setting, Value: value})
	}
	return request, nil
}

// typedChange is one change whose kind and request are already decided, as the console's forms state them: nothing
// is decoded from flag text on the way to a step.
type typedChange struct {
	kind                          string
	request                       console.Request
	repository, identity, preface string
}

func (t typedChange) input() (changeAsked, error) {
	change, found := console.ChangeNamed(t.kind)
	if !found {
		return changeAsked{}, fmt.Errorf("invalid: kind: %q is not a change the console opens", t.kind)
	}
	return changeAsked{change: change, request: t.request, repository: t.repository, identity: t.identity,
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
	switch step := step.(type) {
	case console.CreateStep:
		return c.runCreate(step, tree)
	case console.SettingStep:
		if step.Setting.AppLevel() {
			result, err := apps.SetTeamIn(tree, step.App, step.Setting.Team, c.writer)
			return result.Summary(), err
		}
		result, err := apps.EditIn(tree, step.App, step.Env, step.Setting, c.writer)
		return result.Summary(), err
	case console.RemoveStep:
		result, err := apps.RemoveIn(tree, step.App, step.Env, c.writer)
		return result.Summary(), err
	case console.PromoteStep:
		result, err := delivery.PromoteIn(tree, step.App, step.Env, kernel.InstanceRevision(step.Expected), c.writer)
		return result.Summary(), err
	case console.RenderStep:
		result, err := provisioning.Render(tree, revision, c.writer)
		return result.Summary(), err
	case console.TeamStep:
		return c.runTeam(step, tree)
	}
	return "", fmt.Errorf("invalid: step: %s has no call", step.Operation())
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
