package orchestration

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/git"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	"github.com/samclement/swhurl-platform/v2/adapters/registry"
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// A new app's repository: render one stack template into a folder of our own, create the public repository with the
// rendered tree as its first commit, add the image webhook, and wait for the first image the repository publishes.
// The publication that adds the app to staging is the ordinary `change` after this, which the command composes.
//
// Apps rules select and render the template. This use case prepares its first commit before creating anything,
// checks that the name is free (or, resuming, taken), and finds the app's first image.

const (
	// appImageHost is where an app repository's workflow publishes: GHCR, as the cluster pulls anonymously.
	appImageHost = "ghcr.io"
	// firstImageTimeout and imagePoll bound the wait for the first image: a build is about two minutes.
	firstImageTimeout = 10 * time.Minute
	imagePoll         = 5 * time.Second
	// headAttempts and headPoll bound the wait for the initial commit GitHub makes for a new repository.
	headAttempts = 10
	headPoll     = time.Second
)

// AppRepoInputs is one new app repository: what to make, where, with which credentials, and the effects it uses.
// Team is the one setting creating the repository needs; the rest of the app's settings are the change that follows.
// Work is a scratch directory the command creates and removes; nothing outside it is written.
type AppRepoInputs struct {
	Name, Type, Stack, Description, Team string
	Owner, Identity                      string
	Resume, DryRun                       bool
	Contract                             []byte
	Work                                 string
	ReposToken, HookToken, HookHost      string
	Templates                            git.TemplateSource
	Repos                                github.RepositoryWriter
	Images                               func(image string) (registry.Reader, error)
	Now                                  func() time.Time
	Sleep                                func(time.Duration)
	Note                                 func(string)
}

// AppRepository is what a new app's repository published: the image the publication starts from, and the repository
// it came from.
type AppRepository struct {
	Name, Image, Digest, Repository, Commit, URL string
	Stack, Template                              string // the stack it was rendered from
	Created                                      bool
}

// AppRepo renders and creates one app repository, or (--resume) finds the one an earlier job created, and returns
// the image its first run published. A dry run decides and reports, and writes nothing to GitHub.
func AppRepo(ctx context.Context, inputs AppRepoInputs) (AppRepository, error) {
	selected, err := appsrules.SelectTemplate(inputs.Contract, inputs.Type, inputs.Stack, inputs.Name, inputs.Description)
	if err != nil {
		return AppRepository{}, err
	}
	if strings.TrimSpace(inputs.Team) == "" {
		return AppRepository{}, &Refusal{"app-repo", "a new app needs its team: --team <team>"}
	}
	inputs.Name = selected.AppName()
	repository := inputs.Owner + "/" + inputs.Name
	created, err := repositoryState(ctx, inputs, repository)
	if err != nil {
		return AppRepository{}, err
	}
	found := AppRepository{Name: inputs.Name, Repository: repository, Image: appImage(inputs.Owner, inputs.Name), URL: "https://github.com/" + repository,
		Stack: selected.Stack, Template: selected.Repository, Created: created}
	if inputs.DryRun {
		inputs.Note("Plan (app-repo " + repository + "):")
		inputs.Note("  - render " + selected.Repository + " (" + selected.Stack + ") with " + selected.AnswersLine())
		inputs.Note("  - create the public repository " + repository + " with the rendered tree as its first commit")
		inputs.Note("  - add the image webhook, wait for its first image, then open the staging pull request")
		return found, nil
	}
	if found.Commit, err = publishRepository(ctx, inputs, selected, created); err != nil {
		return AppRepository{}, err
	}
	tag, digest, err := waitForImage(ctx, inputs, found.Image, found.Commit)
	if err != nil {
		return AppRepository{}, err
	}
	found.Image, found.Digest = found.Image+":"+tag, digest
	return found, nil
}

// repositoryState refuses a taken name, or (resuming) a repository an earlier job never created.
func repositoryState(ctx context.Context, inputs AppRepoInputs, repository string) (bool, error) {
	exists, err := inputs.Repos.Exists(ctx, repository, inputs.ReposToken)
	if err != nil {
		return false, err
	}
	if exists && !inputs.Resume {
		return false, &Refusal{"app-repo", "Repository " + repository + " already exists on GitHub. Setup stopped before creating a new " +
			"repository. Choose another name and retry"}
	}
	if !exists && inputs.Resume {
		return false, &Refusal{"app-repo", repository + " does not exist on GitHub: the earlier job stopped before creating it. " +
			"Start again from New app (nothing was created)"}
	}
	return exists, nil
}

// publishRepository renders, creates and pushes the first commit, and adds the image webhook.
func publishRepository(ctx context.Context, inputs AppRepoInputs, selected appsrules.TemplateSelection, existing bool) (string, error) {
	if existing {
		commit, err := waitForHead(ctx, inputs, inputs.Owner+"/"+inputs.Name)
		if err != nil {
			return "", err
		}
		inputs.Note(inputs.Owner + "/" + inputs.Name + " exists; its newest commit is " + firstSeven(commit) +
			". Waiting for its first image")
		return commit, nil
	}
	tree, err := PrepareAppTemplate(ctx, selected, inputs.Templates, inputs.Work, filepath.Join(inputs.Work, "rendered"), inputs.Note)
	if err != nil {
		return "", err
	}
	url, err := inputs.Repos.Create(ctx, inputs.ReposToken, inputs.Owner, inputs.Name, appDescription(inputs.Description, selected.Stack))
	if err != nil {
		return "", err
	}
	inputs.Note("Created " + url)
	repository := inputs.Owner + "/" + inputs.Name
	head, err := waitForHead(ctx, inputs, repository)
	if err != nil {
		return "", err
	}
	commit, err := inputs.Repos.FirstCommit(ctx, repository, inputs.ReposToken, head, appCommitMessage(inputs, selected.Repository), tree)
	if err != nil {
		return "", err
	}
	inputs.Note("Pushed " + firstSeven(commit) + "; waiting for its first image")
	addImageHook(ctx, inputs, repository)
	return commit, nil
}

// appDescription is a repository's description: the form's, or one from the stack.
func appDescription(description, stack string) string {
	if found := strings.TrimSpace(description); found != "" {
		return found
	}
	return "A swhurl app (" + stack + ")"
}

// appCommitMessage is the first commit's message: what was rendered and who asked for it.
func appCommitMessage(inputs AppRepoInputs, repository string) string {
	return "Start " + inputs.Name + " from " + repository + "\n\nRequested-by: " + inputs.Identity + "\n"
}

// waitForHead waits for the initial commit GitHub makes when it creates a repository.
func waitForHead(ctx context.Context, inputs AppRepoInputs, repository string) (string, error) {
	for attempt := 0; attempt < headAttempts; attempt++ {
		head, err := inputs.Repos.Head(ctx, repository, inputs.ReposToken)
		if err == nil {
			return head, nil
		}
		if !errors.Is(err, github.ErrNoMainBranch) {
			return "", err
		}
		if attempt < headAttempts-1 {
			inputs.Sleep(headPoll)
		}
	}
	return "", &Refusal{"app-repo", repository + " has no main branch yet; its first commit did not appear"}
}

// addImageHook adds the webhook that tells Flux when an image is published. A failure is a warning: the hourly scan
// still finds the image, and make app-hooks adds the webhook later.
func addImageHook(ctx context.Context, inputs AppRepoInputs, repository string) {
	if inputs.HookToken == "" || inputs.HookHost == "" {
		inputs.Note("Warning: no image webhook (IMAGE_WEBHOOK_TOKEN is not set); new images are found within the hour. " +
			"Add it with make app-hooks")
		return
	}
	hook := github.RepositoryHook{URL: kernel.ImageHookURL(inputs.HookToken, inputs.HookHost), Secret: inputs.HookToken,
		Events: kernel.ImageHookEvents(), Active: true}
	if err := inputs.Repos.CreateHook(ctx, repository, inputs.ReposToken, hook); err != nil {
		inputs.Note("Warning: no image webhook (" + err.Error() + "); new images are found within the hour. Add it with make app-hooks")
		return
	}
	inputs.Note("Added the image webhook: Flux scans as soon as an image is published")
}

// appImage is the image repository an app's workflow publishes to.
func appImage(owner, name string) string {
	return appImageHost + "/" + strings.ToLower(owner) + "/" + name
}

// waitForImage waits for the app's own first image the repository publishes and names the tag and digest it found.
// The template's seed (`0-<commit>`) is a copied build whose label states the template's commit, not this app's,
// so it is no release the platform can create from.
func waitForImage(ctx context.Context, inputs AppRepoInputs, image, commit string) (string, string, error) {
	reader, err := inputs.Images(image)
	if err != nil {
		return "", "", err
	}
	deadline, short := inputs.Now().Add(firstImageTimeout), firstSeven(commit)
	for {
		if tag, found := imageTag(ctx, reader, short); found {
			if described, err := reader.Describe(ctx, tag); err == nil && described.Digest != "" {
				inputs.Note("Published " + image + ":" + tag + "@" + described.Digest)
				return tag, described.Digest, nil
			}
		}
		if inputs.Now().After(deadline) {
			return "", "", &Refusal{"app-repo", fmt.Sprintf("no image after %d minutes: see https://github.com/%s/actions; "+
				"fix the app and push, then start the app again from New app", int(firstImageTimeout.Minutes()),
				inputs.Owner+"/"+inputs.Name)}
		}
		inputs.Sleep(imagePoll)
	}
}

// imageTag is the tag the repository publishes for this commit: the highest run's. Run 0 is the template's seed,
// a copied image, so no release states it.
func imageTag(ctx context.Context, reader registry.Reader, commit string) (string, bool) {
	tags, err := reader.Tags(ctx)
	if err != nil {
		return "", false
	}
	best, bestRun, found := "", int64(0), false
	for _, tag := range tags {
		run, sha, ok := strings.Cut(tag, "-")
		if !ok || sha != commit {
			continue
		}
		number, err := strconv.ParseInt(run, 10, 64)
		if err != nil || number < 1 {
			continue
		}
		if !found || number > bestRun {
			best, bestRun, found = tag, number, true
		}
	}
	return best, found
}

// firstSeven is the seven characters a branch and a tag name a commit by.
func firstSeven(revision string) string {
	if len(revision) > 7 {
		return revision[:7]
	}
	return revision
}
