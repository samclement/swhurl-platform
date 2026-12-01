package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/kube"
	"github.com/samclement/swhurl-platform/v2/console"
	healthrules "github.com/samclement/swhurl-platform/v2/health/rules"
	"github.com/samclement/swhurl-platform/v2/observe"
)

// These are browser spellings and stored job labels, not a projection of the declarations.
func TestConsoleOperationsRoutesStartTheirJobs(t *testing.T) {
	cases := []struct{ path, form, action, target string }{
		{"/new/repo", "name=shop-web&type=web-app&stack=typescript&team=demo&exposure=private", "new app and repository", "shop-web/staging"},
		{"/apps/demo-notifier/staging/scale", "replicas=2&memory=256", "scale", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/expose", "exposure=private", "expose", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/connect", "calls=demo-orders", "connect", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/disconnect", "role=calls&app=demo-orders", "disconnect", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/allow", "add=demo-orders", "allow", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/team", "team=insights", "team", "demo-notifier/staging"},
		{"/apps/demo-notifier/staging/remove", "", "remove", "demo-notifier/staging"},
		{"/teams/add", "name=payments&description=Payments", "team add", "team:payments"},
		{"/teams/edit", "name=payments&description=Payments", "team edit", "team:payments"},
		{"/teams/remove", "name=payments", "team remove", "team:payments"},
		{"/team-channel/set", "name=payments&transport=ntfy&address=https%3A%2F%2Fexample.test%2Ftopic", "channel set", "team:payments"},
		{"/team-channel/remove", "name=payments", "channel remove", "team:payments"},
	}
	files := map[string]string{}
	for _, path := range []string{"v2/testdata/profile.json", "v2-records/calls.json", "v2-records/teams.json", "platform/egress/allocation.json", "v2/contract/stacks.json"} {
		files[path] = repositoryFile(t, path)
	}
	for _, app := range []string{"demo-orders", "demo-notifier"} {
		for _, path := range []string{"app.json", "staging/instance.json", "staging/release.json"} {
			name := "v2-records/" + app + "/" + path
			files[name] = repositoryFile(t, name)
		}
	}
	for _, one := range cases {
		t.Run(one.path, func(t *testing.T) {
			fake := jobsFake(nil)
			fake.Collections = map[observe.Ref][][]byte{healthrules.PlatformUnits: {}}
			server, err := newConsoleServer(consoleConfig{Dev: true, Data: fake, Reader: emptyCluster{fake}, Writer: fake, Collector: fake,
				Owner: "console-new", Snapshots: &checkoutSnapshots{head: mainCommit, archives: map[string][]byte{mainCommit: tarOf(files, "")}},
				Now: func() time.Time { return activityNow }})
			if err != nil {
				t.Fatal(err)
			}
			if one.action == "new app and repository" {
				response := post(server.identityMiddleware(server.routes()), one.path, nil)
				if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "Both GitHub tokens must be configured") {
					t.Fatalf("new app without tokens: %d %s", response.Code, response.Body.String())
				}
				if jobs := server.jobs.Recent(t.Context()); len(jobs) != 0 {
					t.Fatalf("refused route started jobs: %+v", jobs)
				}
			}
			server.hasGitHub, server.appRepos = true, true
			request := httptest.NewRequest(http.MethodPost, one.path, strings.NewReader(one.form))
			request.Host = "console.example.com"
			request.Header.Set("Origin", "https://console.example.com")
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			server.identityMiddleware(server.routes()).ServeHTTP(response, request)
			if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/jobs/1" {
				t.Fatalf("POST %s: %d %s", one.path, response.Code, response.Body.String())
			}
			// No repository/token is configured: execution must stop locally, after the route starts its job.
			deadline := time.Now().Add(5 * time.Second)
			for {
				job, ok := server.jobs.Get(t.Context(), 1)
				if ok && !job.Running() {
					if job.Action != one.action || job.Unit != one.target || job.State != "failed" {
						t.Fatalf("job = %+v, want %s on %s", job, one.action, one.target)
					}
					restored := console.NewJobs(t.Context(), console.JobsInputs{Store: kube.JobRecords{Data: fake, Pods: fake, Name: "console-jobs-dev"}, Owner: "replacement", Now: func() time.Time { return activityNow }}).Recent(t.Context())
					if len(restored) != 1 || restored[0].Action != one.action || restored[0].Unit != one.target {
						t.Fatalf("stored history = %+v", restored)
					}
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("job did not stop")
				}
				time.Sleep(time.Millisecond)
			}
		})
	}
}

// Resolution must keep every current operation ID, including the two CLI-only kinds.
func TestConsoleOperationsResolveIDs(t *testing.T) {
	for _, id := range []string{"new", "team-add", "team-edit", "team-remove", "team-channel-set", "team-channel-remove", "scale", "expose", "connect", "disconnect", "allow", "egress", "team", "remove", "deploy", "promote"} {
		t.Run(id, func(t *testing.T) {
			operation, found := console.ChangeNamed(id)
			if !found {
				t.Fatal("operation is not declared")
			}
			asked, err := proposalSpec(console.ChangeProposal{Operation: operation, Identity: "operator@example.test", Repository: "owner/repo", Request: console.Request{App: "web", Env: "staging"}}).input()
			if err != nil {
				t.Fatal(err)
			}
			if asked.change.ID != id || asked.identity != "operator@example.test" || asked.repository != "owner/repo" || asked.request.App != "web" || asked.request.Env != "staging" {
				t.Fatalf("resolved = %+v", asked)
			}
		})
	}
	for _, id := range []string{"", "schedule", "v2-scale", "unknown"} {
		if _, found := console.ChangeNamed(id); found {
			t.Errorf("resolved unsupported ID %q", id)
		}
	}
}

func TestConsoleOperationsRouteRefusals(t *testing.T) {
	server := actionConsole(t, nil)
	handler := server.identityMiddleware(server.routes())
	for _, one := range []struct {
		path    string
		status  int
		problem string
	}{
		{"/apps/demo/staging/promote", http.StatusConflict, "No GitHub token is configured"},
		{"/apps/demo/staging/deploy", http.StatusNotFound, "No such app instance or change"},
		{"/apps/demo/staging/v2-scale", http.StatusNotFound, "No such app instance or change"},
		{"/apps/demo/staging/unknown", http.StatusNotFound, "No such app instance or change"},
		{"/apps/demo/nope/scale", http.StatusNotFound, "No such app instance or change"},
	} {
		t.Run(one.path, func(t *testing.T) {
			response := post(handler, one.path, nil)
			if response.Code != one.status || !strings.Contains(response.Body.String(), one.problem) {
				t.Fatalf("POST %s: %d %s", one.path, response.Code, response.Body.String())
			}
			if jobs := server.jobs.Recent(t.Context()); len(jobs) != 0 {
				t.Fatalf("refused route started jobs: %+v", jobs)
			}
		})
	}
}
