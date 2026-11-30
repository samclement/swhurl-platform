package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// A change is the console's one way to open a pull request. It downloads main at one commit, applies its kind's
// steps to that copy, and publishes only the files its kind derives, so a pull request can carry nothing the
// console did not ask for and nothing it cannot explain. What a kind takes and runs is console's table, what it may
// carry is pages', and what the operator is told is orchestration's; this file is the command's own: its flags, its
// working copy, and the order.
//
// Every line of progress goes to standard output, ending with the pull request it opened, and only a refusal goes to
// standard error; the console reads the lines as the job's log and takes the address openChange answers.

const (
	// consoleTokenEnv and consoleRepositoryEnv are where a change reads its credential and its repository. Never an
	// argument: a process's arguments are visible to every process on the host.
	consoleTokenEnv      = "CONSOLE_TOKEN"
	consoleRepositoryEnv = "CONSOLE_REPO"
	// consoleBaseBranch is what a change is applied to, and what its pull request asks to be merged into.
	consoleBaseBranch = "main"
	// consoleTokenMaxLength is the longest credential GitHub issues: anything longer is a mistake, not a token.
	consoleTokenMaxLength = 255
)

// changeSpec is what a change's flags state: which kind of pull request, whom it is for, and the values its kind
// takes. It is a pointer in the request because only a change reads it, and its kind's CheckFlags keeps a kind from
// reaching a command with a value that would mean something else there.
type changeSpec struct {
	kind, app, env, team                               string
	replicas, limit, exposure                          string
	grants, dropGrants                                 []string
	calls, subscriptions, dropCalls, dropSubscriptions []string
	allows, disallows                                  []string
	description, rename, transport                     string
	image, preface                                     string
	requestedBy, repository, revision                  string
	dryRun                                             bool
	registryAction                                     kernel.TeamAction
}

// given is the optional flags this change states, by the names it was given them under. A team is a registry
// change's target rather than a value, so only an app's new team is a stated flag.
func (s *changeSpec) given(change console.Change) map[string]bool {
	stated := map[string]bool{
		"replicas": s.replicas != "", "limit": s.limit != "", "exposure": s.exposure != "",
		"grant": len(s.grants) > 0, "drop-grant": len(s.dropGrants) > 0, "call": len(s.calls) > 0, "subscribe": len(s.subscriptions) > 0,
		"drop-call": len(s.dropCalls) > 0, "drop-subscription": len(s.dropSubscriptions) > 0,
		"allow": len(s.allows) > 0, "disallow": len(s.disallows) > 0,
		"description": s.description != "", "rename": s.rename != "", "transport": s.transport != "",
		"image": s.image != "", "preface": s.preface != "",
	}
	if !change.Team() && s.team != "" {
		stated["team"] = true
	}
	return stated
}

// repeated is a flag the operator may give more than once, in order.
type repeated struct{ values *[]string }

func (r repeated) String() string { return "" }

func (r repeated) Set(value string) error {
	*r.values = append(*r.values, value)
	return nil
}

// registerChangeCommand adds what a change alone takes.
func (r *request) registerChangeCommand(flags *flag.FlagSet) {
	spec := &changeSpec{}
	r.spec = spec
	flags.Var(&once{value: &spec.kind}, "kind", "the kind of change, as the console names it")
	flags.Var(&once{value: &spec.app}, "app", "the application it changes")
	flags.Var(&once{value: &spec.env}, "env", "its environment")
	flags.Var(&once{value: &spec.team}, "team", "the team registry's team, or a new or moved app's team")
	flags.Var(&once{value: &spec.replicas}, "replicas", "how many pods the instance runs")
	flags.Var(&once{value: &spec.limit}, "limit", "the memory one pod is given, in MiB")
	flags.Var(&once{value: &spec.exposure}, "exposure", "private, authenticated-web or public")
	flags.Var(repeated{&spec.grants}, "grant", "a host the instance may reach outside the cluster")
	flags.Var(repeated{&spec.dropGrants}, "drop-grant", "a host the instance may no longer reach")
	flags.Var(repeated{&spec.calls}, "call", "an app to call, beside the ones the record already states")
	flags.Var(repeated{&spec.subscriptions}, "subscribe", "an event to receive, <app>.<event>")
	flags.Var(repeated{&spec.dropCalls}, "drop-call", "an app to stop calling")
	flags.Var(repeated{&spec.dropSubscriptions}, "drop-subscription", "an event to stop receiving")
	flags.Var(repeated{&spec.allows}, "allow", "an app or team:<team> whose calls to accept")
	flags.Var(repeated{&spec.disallows}, "disallow", "an app or team:<team> whose calls to refuse")
	flags.Var(&once{value: &spec.description}, "description", "a team's description")
	flags.Var(&once{value: &spec.rename}, "rename", "a team's new name")
	flags.Var(&once{value: &spec.transport}, "transport", "a channel's transport (default: ntfy)")
	flags.Var(&once{value: &spec.image}, "image", "a new app's first image, REPO:<run>-<commit>")
	flags.Var(&once{value: &spec.preface}, "preface", "what a new app's pull request says before its commands")
	flags.Var(&once{value: &spec.requestedBy}, "requested-by", "who asked for it, as the commit states them")
	flags.Var(&once{value: &spec.repository}, "repository", "owner/repository (default: $CONSOLE_REPO)")
	flags.Var(&once{value: &spec.revision}, "revision", "the commit to build on (default: main's head)")
	flags.Var(&onceBool{value: &spec.dryRun}, "dry-run", "apply the change and report it; write nothing to GitHub")
}

// changeNamed is what a change must state: its kind, who asked, and the target its kind decides.
func (r *request) changeNamed() []string {
	spec := r.spec
	if spec == nil || spec.kind == "" || spec.requestedBy == "" {
		return []string{""}
	}
	change, found := console.ChangeNamed(spec.kind)
	if !found {
		// The kind sentence is the change's own refusal; nothing about its target is decided here.
		return []string{spec.kind, spec.requestedBy}
	}
	target := spec.target(change)
	if target == "" {
		return []string{""}
	}
	return []string{spec.kind, target, spec.requestedBy}
}

// target is the name a kind's change is to: a registry change's team, or an app change's app. The kind decides which,
// so a registry change's --team is read as its target and an app change's as the app's new team; a request that states
// the other kind's target states none.
func (s *changeSpec) target(change console.Change) string {
	if change.Team() {
		if s.team == "" || s.app != "" || s.env != "" {
			return ""
		}
		return s.team
	}
	if s.app == "" || s.env == "" {
		return ""
	}
	return s.app
}

// change opens the pull request one kind of change asks for.
func (c cli) change(r request) int {
	_, status := c.openChange(r.spec)
	return status
}

// changeInput is one change as it was asked for: the CLI states its flags, and the console the typed request its
// form validated. Each decodes here into the same typed request, which is the only thing a step runs.
type changeInput interface {
	// input is the typed change and the facts publishing it states.
	input() (changeAsked, error)
}

// changeAsked is one change to run: its kind, the typed request its steps read, and what publishing it says.
type changeAsked struct {
	change     console.Change
	request    console.Request
	repository string
	identity   string
	preface    string
	revision   string
	dryRun     bool
}

// openChange opens the pull request one kind of change asks for, and answers its address: empty for a dry run, which
// opens none.
func (c cli) openChange(input changeInput) (string, int) {
	asked, err := input.input()
	if err != nil {
		return "", fail(c.diagnostic, err)
	}
	if asked.change.Team() != (asked.request.Team != "") ||
		(!asked.change.Team() && !asked.change.Allows(asked.request.Env)) {
		return "", fail(c.diagnostic,
			fmt.Errorf("invalid: env: %s does not name %q", asked.change.Name, asked.request.Env))
	}
	repository, status := c.repositoryTo(asked.repository)
	if status != 0 {
		return "", status
	}
	token := c.environment(consoleTokenEnv)
	if token == "" || len(token) > consoleTokenMaxLength {
		return "", fail(c.diagnostic, errors.New("invalid: token: "+consoleTokenEnv+" is not set"))
	}
	revision, dir, status := c.changeCopy(repository, token, asked.revision)
	if status != 0 {
		return "", status
	}
	defer os.RemoveAll(dir)
	return c.changeApplied(asked, dir, revision, repository, token)
}

// changeRepository is the repository an app-repo change's pull request goes to: the flag, or the console's own
// environment.
func (c cli) changeRepository(spec *changeSpec) (string, int) { return c.repositoryTo(spec.repository) }

// repositoryTo is a repository a change names, or the console's own environment.
func (c cli) repositoryTo(repository string) (string, int) {
	if repository == "" {
		repository = c.environment(consoleRepositoryEnv)
	}
	if repository == "" {
		return "", fail(c.diagnostic, errors.New("invalid: repository: give --repository or set "+consoleRepositoryEnv))
	}
	return repository, 0
}

// changeCopy is the repository at one commit, unpacked into a folder of its own, and that folder.
func (c cli) changeCopy(repository, token, revision string) (string, string, int) {
	ctx := context.Background()
	source, err := c.changeSource()
	if err != nil {
		return "", "", fail(c.diagnostic, err)
	}
	if revision == "" {
		if revision, err = source.Revision(ctx, repository, token); err != nil {
			return "", "", fail(c.diagnostic, err)
		}
	}
	fmt.Fprintf(c.out, "Downloading %s %s (%s)\n", repository, consoleBaseBranch, firstSeven(revision))
	archive, err := source.Tarball(ctx, repository, token, revision)
	if err != nil {
		return "", "", fail(c.diagnostic, err)
	}
	// The working copy is the whole tree: a change's commands may read any file of it.
	tree, err := files.ReadArchive(archive, true, func(string) bool { return true })
	if err != nil {
		return "", "", fail(c.diagnostic, err)
	}
	dir, err := os.MkdirTemp("", "swhurl-change-")
	if err != nil {
		return "", "", fail(c.diagnostic, errors.New("io: working copy: cannot create a folder"))
	}
	if err := files.Unpack(dir, tree); err != nil {
		os.RemoveAll(dir)
		return "", "", fail(c.diagnostic, err)
	}
	return revision, dir, 0
}

// changeApplied runs the kind's steps in the working copy and publishes what they wrote, in the order the operator
// reads them: what each step did, what the change carries, and the pull request it opened.
func (c cli) changeApplied(asked changeAsked, dir, revision, repository, token string) (string, int) {
	before, err := files.Snapshot(dir)
	if err != nil {
		return "", fail(c.diagnostic, err)
	}
	tree := console.WorkingCopy(dir)
	steps, err := asked.change.Steps(asked.request, tree)
	if err != nil {
		return "", fail(c.diagnostic, err)
	}
	for _, step := range steps {
		if status := c.runChangeStep(step, tree, revision); status != 0 {
			return "", status
		}
	}
	after, err := files.Snapshot(dir)
	if err != nil {
		return "", fail(c.diagnostic, err)
	}
	publisher := c.publisher
	if publisher == nil {
		publisher = github.NewPublisher(&http.Client{Timeout: 60 * time.Second})
	}
	commands := make([]string, 0, len(steps))
	for _, step := range steps {
		commands = append(commands, step.Quote())
	}
	published, err := console.Publish(context.Background(), console.PublishInputs{
		Change: asked.change, Name: asked.request.Name(), Env: asked.request.Env, Identity: asked.identity,
		Revision: revision, Before: before, After: after, Commands: commands, Preface: asked.preface,
		Repository: repository, Token: token, DryRun: asked.dryRun,
	}, publisher, func(line string) { fmt.Fprintln(c.out, line) })
	if err != nil {
		return "", fail(c.diagnostic, err)
	}
	return published.URL, 0
}

// changeSource is the GitHub reader a change downloads through: the console's own, unless a test supplied one.
func (c cli) changeSource() (github.Console, error) {
	if c.consoleSource != nil {
		return c.consoleSource, nil
	}
	return github.NewConsole(&http.Client{Timeout: 120 * time.Second}), nil
}

// firstSeven is the seven characters a branch and a line name a commit by.
func firstSeven(revision string) string {
	if len(revision) > 7 {
		return revision[:7]
	}
	return revision
}
