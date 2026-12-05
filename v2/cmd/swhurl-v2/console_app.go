package main

import (
	"context"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"slices"
	"strings"

	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"

	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// The app page, the page an app that is not deployed yet shows, a promotion's review, and the New app form.

// appData is one instance's page: its facts, its flags and the changes that made it.
type appData struct {
	shell
	pages.AppPage
	Changes []console.ChangeView
}

// pendingData is what an instance not deployed yet shows.
type pendingData struct {
	shell
	pages.Pending
}

// promotionData is a promotion's review.
type promotionData struct {
	shell
	pages.PromotionPage
}

// newAppData is the New app form.
type newAppData struct {
	shell
	pages.NewAppPage
}

// exposuresView is a form's exposure choices with the one marked as chosen.
type exposuresView struct {
	Choices      []pages.Choice
	Marked, Mark string
}

// connectionsTableView is an instance's connections as its page lists them.
type connectionsTableView struct {
	Rows           []pages.ConnectionRow
	App, Env       string
	Remove, Github bool
}

// connectionChoicesView is what a form offers for connecting to other apps.
type connectionChoicesView struct {
	Apps         []pages.ConnectableApp
	Events       []pages.ConnectableEvent
	ChosenCalls  map[string]bool
	ChosenEvents map[string]bool
	Env, Who     string
	Problem      string
}

// app serves one instance's page, or the page that waits for it while it is not deployed yet.
func (s *consoleServer) app(w http.ResponseWriter, r *http.Request) {
	if !readable(w, r) {
		return
	}
	instance, known := pages.Named(r.PathValue("app"), r.PathValue("env"))
	if !known {
		s.failure(w, r, http.StatusNotFound, "No such app instance.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	tree, rows, row, err := s.reads().AppRow(ctx, instance)
	if err != nil {
		s.failure(w, r, http.StatusBadGateway, err.Error())
		return
	}
	jobs := s.jobsOf(ctx)
	if row == nil || row.Report == nil {
		s.pending(w, r, instance, row != nil, false, jobs)
		return
	}
	if row.Report.Live.Unit.Status == "absent" {
		page := pendingData{shell: s.pageWith(r, false, jobs),
			Pending: pages.PendingOf(instance, false, true, nil, nil, "")}
		s.render(w, r, http.StatusOK, "pending.html", page)
		return
	}
	data, err := s.readApp(ctx, instance, tree, rows, jobs)
	if err != nil {
		s.failure(w, r, http.StatusBadGateway, err.Error())
		return
	}
	data.shell = s.pageWith(r, false, jobs)
	s.render(w, r, http.StatusOK, "app.html", data)
}

// pending shows why an instance is not deployed: its job and pull request, or that Flux has not applied it.
func (s *consoleServer) pending(w http.ResponseWriter, r *http.Request, instance pages.Instance, removing, inGit bool,
	jobs []pages.Job) {
	pulls, prsError := s.consolePulls(r.Context())
	prs := console.PullsFor(pulls, instance)
	pending := pages.PendingOf(instance, removing, inGit, jobs, prs, prsError)
	if !removing && len(pending.Jobs) == 0 && len(pending.PRs) == 0 {
		s.failure(w, r, http.StatusNotFound, "No such app instance.")
		return
	}
	page := pendingData{shell: s.pageWith(r, false, jobs), Pending: pending}
	s.render(w, r, http.StatusOK, "pending.html", page)
}

// readApp is one instance's page and the changes that made it.
func (s *consoleServer) readApp(ctx context.Context, instance pages.Instance, tree map[string][]byte,
	rows []pages.AppRow, jobs []pages.Job) (appData, error) {
	page, err := s.reads().AppPage(ctx, instance, tree, rows, jobs)
	if err != nil {
		return appData{}, err
	}
	reads := s.changeReads()
	own := []pages.Job{}
	for _, job := range jobs {
		if job.Unit == instance.Unit() || job.Unit == instance.Name() {
			own = append(own, job)
		}
	}
	rows_, _ := console.ConsoleChanges(ctx, own, reads, false)
	changes := make([]console.ChangeView, 0, len(rows_))
	for _, change := range rows_ {
		changes = append(changes, console.ChangeViewOf(change, reads.Now))
	}
	return appData{AppPage: page, Changes: changes}, nil
}

// promotion reviews delivery's production-output plan, or the promotion pull request already open.
func (s *consoleServer) promotion(w http.ResponseWriter, r *http.Request) {
	if !readable(w, r) {
		return
	}
	app := r.PathValue("app")
	if !s.hasGitHub {
		s.failure(w, r, http.StatusConflict, "Staging and a GitHub token are required.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	pulls, prsError := s.consolePulls(ctx)
	if prsError != "" {
		s.failure(w, r, http.StatusConflict, prsError)
		return
	}
	existing := console.PullsFor(pulls, pages.Instance{App: app, Env: "prod"})
	if len(existing) > 0 {
		page := promotionData{shell: s.page(r, false), PromotionPage: pages.PromotionPage{App: app, PRs: existing}}
		s.render(w, r, http.StatusOK, "promotion.html", page)
		return
	}
	tree, rows, err := s.readRows(ctx)
	if err != nil {
		s.failure(w, r, http.StatusBadGateway, err.Error())
		return
	}
	review, problem := console.PromotionReview(app, rows, tree)
	if problem != "" {
		s.failure(w, r, http.StatusConflict, problem)
		return
	}
	// First production needs a fresh identity (and possibly an operator-chosen size), not invented preview inputs.
	if review.Outcome != "create" {
		inputs := promotionInputs(app, tree, review.TargetRevision)
		plan, err := delivery.PlanPromotion(inputs, "")
		if err != nil {
			s.failure(w, r, http.StatusConflict, err.Error())
			return
		}
		review.APIPath, review.PreviousAPIPath = plan.Release.APIPath, plan.Before.APIPath
		if !plan.Changed {
			review.Outcome = "same"
		} else {
			review.Changes = pages.PromotionChanges(tree, plan.Files, plan.Removed)
		}
	}
	page := promotionData{shell: s.page(r, false), PromotionPage: pages.PromotionPage{App: app, Review: &review}}
	s.render(w, r, http.StatusOK, "promotion.html", page)
}

// promotionInputs binds the pinned bundle's documents to the existing delivery operation.
func promotionInputs(app string, tree map[string][]byte, revision string) delivery.PromoteInputs {
	inputs := delivery.PromoteInputs{
		StagingInstance: tree[kernel.InstanceRecordPath(kernel.RecordsRoot, app, "staging")],
		StagingRelease:  tree[kernel.ReleaseRecordPath(kernel.RecordsRoot, app, "staging")],
		Instance:        tree[kernel.InstanceRecordPath(kernel.RecordsRoot, app, "prod")],
		Release:         tree[kernel.ReleaseRecordPath(kernel.RecordsRoot, app, "prod")],
		App:             tree[kernel.AppRecordPath(kernel.RecordsRoot, app)],
		Profile:         tree["v2/testdata/profile.json"], Calls: tree[pages.ConsoleCallsFile],
		Egress: tree[pages.ConsoleEgressFile], Expected: kernel.InstanceRevision(revision),
	}
	inputs.Offers = promotionOffers(app, "staging", tree)
	inputs.ProductionOffers = promotionOffers(app, "prod", tree)
	return inputs
}

func promotionOffers(app, env string, tree map[string][]byte) []kernel.File {
	prefix := kernel.RecordFolder(kernel.RecordsRoot, app, env) + "/offers/"
	var offers []kernel.File
	for path, body := range tree {
		if name, ok := strings.CutPrefix(path, prefix); ok {
			offers = append(offers, kernel.File{Path: name, Document: body})
		}
	}
	slices.SortFunc(offers, func(a, b kernel.File) int { return strings.Compare(a.Path, b.Path) })
	return offers
}

// newApp shows the form that creates an app's repository and opens the pull request that adds it to staging.
func (s *consoleServer) newApp(w http.ResponseWriter, r *http.Request) {
	if !readable(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	read, err := s.reads().NewApp(ctx)
	if err != nil {
		s.failure(w, r, http.StatusBadGateway, err.Error())
		return
	}
	s.renderNewApp(w, r, read, pages.NewAppForm{}, nil, nil, "", http.StatusOK)
}

// replicas is a report's ready replica count, "unknown" when the cluster did not state one.
func replicas(value *int32) string {
	if value == nil {
		return "unknown"
	}
	return fmt.Sprintf("%d", *value)
}

// spaced is a report's underscored reason in words.
func spaced(text string) string { return strings.ReplaceAll(text, "_", " ") }

// routeReason is why a desired route is not observed, with the console's words for no reason given.
func routeReason(reason string) string {
	if reason == "" {
		return "no address observed"
	}
	return spaced(reason)
}

// exposuresOf is a form's exposure choices with the chosen one marked.
func exposuresOf(choices []pages.Choice, marked, mark string) exposuresView {
	return exposuresView{Choices: choices, Marked: marked, Mark: mark}
}

// printPlaceholder is a text field's example: a team grant naming the app's own team, or the first one.
func printPlaceholder(prefix, team string) string {
	if team == "" {
		team = "demo"
	}
	return prefix + team
}

// allowHint is what the Allow callers field says it takes.
func allowHint(env, app, team string) string {
	return "An app name, or team:<team> for every app of that team (its own team too: nothing is implicit); several " +
		"comma-separated. Allowed in " + env + " only. An app that calls " + app + " is connected once it is allowed."
}

// choicesOf is what an existing instance's Connect form offers.
func choicesOf(connectable pages.Connectable, calls, events []string, env, who string) connectionChoicesView {
	return connectionChoicesView{Apps: connectable.Apps, Events: connectable.Events, ChosenCalls: chosen(calls),
		ChosenEvents: chosen(events), Env: env, Who: who, Problem: connectable.Problem}
}

// newAppChoices is what the New app form offers to connect to in staging.
func newAppChoices(page pages.NewAppPage) connectionChoicesView {
	return connectionChoicesView{Apps: page.CallableApps, Events: page.OfferedEvents,
		ChosenCalls: chosen(page.ChosenCalls), ChosenEvents: chosen(page.ChosenEvents), Env: "staging",
		Who: "The new app", Problem: page.ConnectionsError}
}

// chosen is a list of names as the set a checkbox reads.
func chosen(names []string) map[string]bool {
	found := map[string]bool{}
	for _, name := range names {
		found[name] = true
	}
	return found
}

// connectionTableOf is an instance's connections as its page lists them.
func connectionTableOf(connections pages.Connections, app, env string, remove, github bool) connectionsTableView {
	return connectionsTableView{Rows: connections.Rows, App: app, Env: env, Remove: remove, Github: github}
}

// bools are the two values a boolean flag's form offers.
func bools() []string { return []string{"true", "false"} }

// prose is a contract's own prose escaped for HTML as Jinja escapes it: html/template would also write "+" as
// "&#43;", so the New app form would not say "Vite+" as the page it replaces did.
func prose(text string) template.HTML { return template.HTML(html.EscapeString(text)) }

// jsString is a value as JavaScript's own JSON text, which Jinja's tojson writes too.
func jsString(value string) template.JS { return template.JS(pages.JinjaJSON(value)) }
