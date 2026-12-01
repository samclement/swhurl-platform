package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/kube"
	"github.com/samclement/swhurl-platform/v2/adapters/kube/kubetest"
	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/observe"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// jobsFake is a cluster whose console namespace holds the record a console started from a checkout keeps — not the
// pod's `console-jobs` — and no pods: every job it holds was run by a pod that is gone, so the server that starts
// afterwards settles it.
func jobsFake(records map[string]string) *kubetest.Fake {
	return &kubetest.Fake{
		ConfigMapData: map[string][]kube.ConfigMap{"console": {{Name: "console-jobs-dev", Data: records}}},
		Objects:       map[observe.Ref][]byte{},
	}
}

// TestConsoleJobsComeFromItsRecord keeps the record the console's page shows: the registry the server builds reads the
// ConfigMap its pod keeps, and calls a job whose pod is gone interrupted rather than leaving it running for ever.
func TestConsoleJobsComeFromItsRecord(t *testing.T) {
	fake := jobsFake(map[string]string{
		"job-7": `{"id":7,"action":"v2-scale","unit":"demo/staging","identity":"sam@swhurl.com",` +
			`"started":"2026-11-09T10:00:00Z","finished":"2026-11-09T10:00:20Z","state":"succeeded",` +
			`"link":"https://github.com/samclement/swhurl-platform/pull/1","owner":"console-old","resume":null,` +
			`"reached":"","lines":["Opened https://github.com/samclement/swhurl-platform/pull/1"]}`,
		"job-8": `{"id":8,"action":"new app and repository","unit":"new-app/demo","identity":"sam@swhurl.com",` +
			`"started":"2026-11-09T10:01:00Z","finished":null,"state":"running","link":"","owner":"console-gone",` +
			`"resume":{"kind":"new-app","name":"demo"},"reached":"","lines":["Rendering the template"]}`,
	})
	server, err := newConsoleServer(consoleConfig{Dev: true, Data: fake, Reader: fake, Owner: "console-new",
		Now: func() time.Time { return time.Date(2026, 11, 9, 10, 2, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	if server.jobs == nil {
		t.Fatal("a server with a record runs jobs")
	}
	jobs := server.jobsOf(context.Background())
	if len(jobs) != 2 || jobs[0].ID != 8 || jobs[1].ID != 7 {
		t.Fatalf("jobs = %+v, want 8 then 7", jobs)
	}
	if jobs[0].State != "interrupted" || jobs[1].State != "succeeded" {
		t.Fatalf("states = %s, %s; want interrupted then succeeded", jobs[0].State, jobs[1].State)
	}
	if jobs[0].Resume["name"] != "demo" {
		t.Fatalf("the interrupted job's resume record was lost: %v", jobs[0].Resume)
	}
}

// TestConsoleWithoutARecordRunsNoJob keeps --dev honest: with no cluster record the server reads no jobs and has no
// stream to offer, so a page shows what Git holds and nothing else.
func TestConsoleWithoutARecordRunsNoJob(t *testing.T) {
	server, err := newConsoleServer(consoleConfig{Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	if server.jobs != nil || server.live != nil {
		t.Fatal("a server without a record must run no job")
	}
	if jobs := server.jobsOf(context.Background()); jobs != nil {
		t.Fatalf("jobs = %+v, want none", jobs)
	}
}

// A stored new-app job's choices are the versioned record: the console reads them back as typed choices, and a job
// stored before the version keeps its metadata while its choices are refused in the console's own words.
func TestAStoredNewAppJobResumesOnlyItsVersionedRecord(t *testing.T) {
	fake := &kubetest.Fake{Objects: map[observe.Ref][]byte{},
		ConfigMapData: map[string][]kube.ConfigMap{"console": {{Name: "console-jobs", Data: map[string]string{
			"job-9": `{"id":9,"action":"new app and repository","unit":"shop-web/staging",` +
				`"identity":"sam@swhurl.com","started":"2026-11-09T10:00:00Z","finished":null,"state":"failed",` +
				`"link":"","owner":"console-gone","resume":{"kind":"new-app","schemaVersion":1,"name":"shop-web",` +
				`"stack":"typescript","description":"","type":"web-app","answers":{"kind":"web"},"team":"shop",` +
				`"exposure":"authenticated-web"},"reached":"","lines":["Rendering the template"]}`,
			"job-8": `{"id":8,"action":"new app and repository","unit":"demo/staging",` +
				`"identity":"sam@swhurl.com","started":"2026-11-09T09:00:00Z","finished":null,"state":"failed",` +
				`"link":"","owner":"console-gone","resume":{"kind":"new-app","name":"demo",` +
				`"extra":["team=shop"]},"reached":"","lines":["Rendering"]}`,
		}}}}}
	jobs := console.ConsoleJobs(context.Background(), fake, fake, time.Date(2026, 11, 9, 10, 2, 0, 0, time.UTC))
	if len(jobs) != 2 {
		t.Fatalf("jobs = %+v", jobs)
	}
	catalogue := pages.StackCatalogue{Stacks: []pages.StackInfo{{Name: "typescript"}},
		Types: []pages.AppType{{Key: "web-app", Title: "Web app", Stacks: []string{"typescript"},
			Exposure: "authenticated-web", Kind: "web",
			Answers: []pages.NamedValue{{Name: "kind", Value: "web"}}}}}
	chosen, err := pages.NewAppFromRecord(jobs[0].Resume, catalogue)
	if err != nil {
		t.Fatalf("the versioned record does not resume: %v", err)
	}
	if chosen.Name != "shop-web" || chosen.Team != "shop" || chosen.Exposure != "authenticated-web" {
		t.Fatalf("choices = %+v", chosen)
	}
	if jobs[1].Resume["name"] != "demo" || jobs[1].Unit != "demo/staging" {
		t.Fatalf("the legacy job's metadata was not kept: %+v", jobs[1])
	}
	if _, err := pages.NewAppFromRecord(jobs[1].Resume, catalogue); err == nil ||
		!strings.Contains(err.Error(), "states no version") {
		t.Fatalf("a legacy record resumed: %v", err)
	}
}

// Persisted actions are history, not requests to execute a renamed kind. Reading their pages must not
// rewrite them, infer a rollout, or backfill targets from Git or the cluster.
func TestConsoleJobStoredActionsKeepTheirPages(t *testing.T) {
	for _, action := range []string{
		"new app and repository", "finish new app", "team add", "team edit", "team remove", "channel set", "channel remove",
		"scale", "expose", "connect", "disconnect", "allow", "egress", "team", "remove", "deploy", "promote",
		"v2-scale", "v2-expose", "v2-connect", "v2-disconnect", "v2-allow", "v2-team", "v2-remove", "v2-promote",
	} {
		t.Run(action, func(t *testing.T) {
			fake := jobsFake(map[string]string{"job-7": `{"id":7,"action":"` + action + `","unit":"web/staging",` +
				`"identity":"operator@example.test","started":"2026-11-09T10:00:00Z",` +
				`"finished":"2026-11-09T10:00:20Z","state":"succeeded",` +
				`"link":"https://github.com/owner/repo/pull/7","owner":"console-old","lines":["Original job output"]}`})
			jobs := console.NewJobs(t.Context(), console.JobsInputs{
				Store: kube.JobRecords{Data: fake, Pods: fake, Name: "console-jobs-dev"},
				Owner: "console-new", Now: func() time.Time { return activityNow },
			}).Recent(t.Context())
			if len(jobs) != 1 || jobs[0].Action != action || jobs[0].Identity != "operator@example.test" ||
				jobs[0].Lines[0] != "Original job output" || jobs[0].Outcomes || jobs[0].Target != nil {
				t.Fatalf("stored job was lost or rewritten: %+v", jobs)
			}
			server, reads := activityServer(t)
			reads.OpenPulls = func(context.Context) ([]pages.OpenPull, string) { return nil, "" }
			reads.Pull = func(context.Context, int) (pages.Pull, error) {
				return pages.Pull{State: "merged", Commit: mergedCommit}, nil
			}
			reads.Target = func(context.Context, string, string) (pages.Render, error) {
				t.Fatal("historical target must not be backfilled")
				return pages.Render{}, nil
			}
			reads.Main = func(context.Context) (map[string]pages.Render, error) {
				t.Fatal("historical job must not be compared with main")
				return nil, nil
			}
			reads.Rows = func(context.Context) (map[string]*pages.AppRow, error) {
				t.Fatal("historical job must not be compared with the cluster")
				return nil, nil
			}
			activity := server.readActivity(t.Context(), jobs, reads)
			if len(activity.Moving) != 0 || len(activity.Ended) != 1 || activity.Ended[0].Track.Label() != "Merged (historical)" {
				t.Fatalf("historical activity lost: %+v", activity)
			}
			data, found := server.readJob(t.Context(), jobs, 7, reads)
			if !found || data.Track.Label() != "Merged (historical)" || data.CanResume {
				t.Fatalf("historical job page lost or resumable: %+v", data)
			}
			data.shell = activityShell("/jobs/7", false, jobs)
			var rendered strings.Builder
			if err := server.templates["job.html"].ExecuteTemplate(&rendered, "base", data); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{strings.ToUpper(action[:1]) + action[1:], "operator@example.test", "Original job output", "Merged (historical)", "https://github.com/owner/repo/pull/7"} {
				if !strings.Contains(rendered.String(), want) {
					t.Errorf("job page lost %q", want)
				}
			}
		})
	}
}

func TestConsoleJobProposalKeepsResolvedOperation(t *testing.T) {
	operation, ok := console.ChangeNamed("scale")
	if !ok {
		t.Fatal("scale is not declared")
	}
	// A second lookup would discard the resolved review metadata.
	operation.Title = "the resolved review"
	proposal := console.ChangeProposal{Operation: operation, Identity: "operator@example.test", Repository: "owner/repo",
		Request: console.Request{App: "web", Env: "staging"}}
	asked, err := proposalSpec(proposal).input()
	if err != nil || asked.change.Title != operation.Title || asked.change.ID != operation.ID ||
		asked.identity != proposal.Identity || asked.repository != proposal.Repository ||
		asked.request.App != "web" || asked.request.Env != "staging" {
		t.Fatalf("resolved operation changed: %+v, %v", asked, err)
	}
}
