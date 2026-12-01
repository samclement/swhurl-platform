package main

import (
	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
	deliveryrules "github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/operations"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

// The allocation is where every command the dispatcher runs, api apart, and every address the console answers goes
// in the top-level API (docs/api-surface-review.md#6-the-proposed-api): the step it is bound to today, the noun-first
// spelling that replaces it, or why it is not the API. Nothing reads it at run time; allocation_test.go proves it
// against the registrations themselves, so a new, removed or rebound command or route fails there.

// allocated is one registration: a command, or a route as its pattern.
type allocated struct {
	// binding is the command's name or the route's pattern; step is what the registration binds it to, as written,
	// or the call a function literal returns.
	binding, step string
	// spelling is the noun-first operation that replaces it; excluded is the group of what is not the API, which may
	// still have a spelling.
	spelling, excluded string
	// commands are, for a route, the commands that run the same operations.
	commands []string
	// selectors are the values the step dispatches on, in place of one spelling.
	selectors []dispatched
}

// dispatched is one value a step dispatches on: a console kind, whose operation kindOperations names, an operation, or
// why the step refuses the value.
type dispatched struct {
	value, kind, spelling, refused string
}

// The groups of what is not the API: the four of docs/api-surface-review.md#deliberately-not-the-api, and the
// console's own pages, job bookkeeping, moved addresses and serving.
const (
	excludedCheck      = "check"
	excludedTestDriver = "test driver"
	excludedServer     = "server"
	excludedBuildTime  = "build-time"
	excludedPage       = "page"
	excludedJobs       = "job bookkeeping"
	excludedMoved      = "moved address"
	excludedServing    = "serving"
)

// kindOperation is the capability that declares one console kind, and the operation the kind becomes.
type kindOperation struct {
	declare  func() operations.Declaration
	spelling string
}

// kindOperations are the review runner's 16 kinds (egress and deploy are CLI-only). scale, connect, disconnect and allow each state two of T4's
// operations in one request.
var kindOperations = map[string]kindOperation{
	"new":                 {appsrules.NewDeclaration, "app create"},
	"team-add":            {orchestration.TeamAddDeclaration, "team add"},
	"team-edit":           {orchestration.TeamEditDeclaration, "team edit"},
	"team-remove":         {orchestration.TeamRemoveDeclaration, "team remove"},
	"team-channel-set":    {orchestration.ChannelSetDeclaration, "team channel set"},
	"team-channel-remove": {orchestration.ChannelRemoveDeclaration, "team channel remove"},
	"scale":               {appsrules.ScaleDeclaration, "app scale, app memory"},
	"expose":              {appsrules.ExposeDeclaration, "app expose"},
	"connect":             {connectivityrules.ConnectDeclaration, "app connect, app subscribe"},
	"disconnect":          {connectivityrules.DisconnectDeclaration, "app disconnect, app unsubscribe"},
	"allow":               {connectivityrules.AllowDeclaration, "app allow, app disallow"},
	"egress":              {connectivityrules.EgressDeclaration, "app egress"},
	"team":                {appsrules.TeamDeclaration, "app move"},
	"remove":              {appsrules.RemoveDeclaration, "app remove"},
	"promote":             {deliveryrules.PromoteDeclaration, "app promote"},
	"deploy":              {deliveryrules.DeployDeclaration, "app deploy"},
}

// byKind selects every console kind by its own name, as change --kind does.
func byKind(names ...string) []dispatched {
	found := make([]dispatched, 0, len(names))
	for _, name := range names {
		found = append(found, dispatched{value: name, kind: name})
	}
	return found
}

// commandAllocation is every command the dispatcher runs except api, which only describes them.
var commandAllocation = []allocated{
	{binding: "release id", step: "c.releaseID", spelling: "release id"},
	{binding: "instance id", step: "c.instanceRevision", spelling: "instance id"},
	{binding: "app deploy", step: "cli.deploy", spelling: "app deploy"},
	{binding: "promote", step: "cli.promote", spelling: "app promote"},
	{binding: "records compile", step: "cli.compile", spelling: "records compile"},
	{binding: "status", step: "cli.status", spelling: "app status"},
	{binding: "records render", step: "cli.render", spelling: "records render"},
	{binding: "records policy", step: "cli.policy", spelling: "records policy"},
	{binding: "records chart", step: "cli.acquireChart", spelling: "records chart"},
	{binding: "records proxy", step: "cli.proxy", spelling: "records proxy"},
	{binding: "mint", step: "cli.mint", spelling: "instance mint"},
	{binding: "create", step: "cli.create", spelling: "app create"},
	{binding: "declaration", step: "cli.declaration", spelling: "build declaration", excluded: excludedBuildTime},
	{binding: "names", step: "cli.names", spelling: "build names", excluded: excludedBuildTime},
	{binding: "image-declaration", step: "cli.imageDeclaration", spelling: "build image", excluded: excludedBuildTime},
	{binding: "app scale", step: "cli.appScale", spelling: "app scale"},
	{binding: "app memory", step: "cli.appMemory", spelling: "app memory"},
	{binding: "app expose", step: "cli.appExpose", spelling: "app expose"},
	{binding: "app connect", step: "cli.appConnect", spelling: "app connect"},
	{binding: "app disconnect", step: "cli.appDisconnect", spelling: "app disconnect"},
	{binding: "app subscribe", step: "cli.appSubscribe", spelling: "app subscribe"},
	{binding: "app unsubscribe", step: "cli.appUnsubscribe", spelling: "app unsubscribe"},
	{binding: "app allow", step: "cli.appAllow", spelling: "app allow"},
	{binding: "app disallow", step: "cli.appDisallow", spelling: "app disallow"},
	{binding: "app egress", step: "cli.appEgress", spelling: "app egress"},
	{binding: "app move", step: "cli.appMove", spelling: "app move"},
	{binding: "remove", step: "cli.remove", spelling: "app remove"},
	{binding: "restore", step: "cli.restore", spelling: "app restore"},
	{binding: "team", step: "cli.team", selectors: []dispatched{{value: "add", spelling: "team add"},
		{value: "describe", spelling: "team edit"}, {value: "rename", spelling: "team edit"},
		{value: "remove", spelling: "team remove"}, {value: "channel", spelling: "team channel set"},
		{value: "drop-channel", spelling: "team channel remove"}}},
	{binding: "workstreams", step: "cli.workstreams", spelling: "check docs", excluded: excludedCheck},
	{binding: "check-repo", step: "cli.checkRepo", spelling: "check repo", excluded: excludedCheck},
	{binding: "check-secrets", step: "cli.checkSecrets", spelling: "check secrets", excluded: excludedCheck},
	{binding: "platform-certs", step: "cli.platformCerts", spelling: "platform certs"},
	{binding: "destroy-data", step: "cli.destroyData", spelling: "data destroy"},
	{binding: "team-scenario", step: "cli.teamScenario", spelling: "test scenario", excluded: excludedTestDriver},
	{binding: "lifecycle-test", step: "cli.lifecycleTest", spelling: "test lifecycle", excluded: excludedTestDriver},
	{binding: "app-template-test", step: "cli.appTemplateTest", spelling: "test template", excluded: excludedTestDriver},
	{binding: "verify", step: "cli.verify", spelling: "platform verify"},
	{binding: "notify-serve", step: "cli.notifyServe", spelling: "serve notify", excluded: excludedServer},
	{binding: "notifications-check", step: "cli.notificationsCheck", spelling: "platform notifications check"},
	{binding: "notifications-heartbeat", step: "cli.notificationsHeartbeat",
		spelling: "platform notifications heartbeat"},
	{binding: "clickstack-dashboards", step: "cli.clickstackDashboards", spelling: "platform dashboards"},
	{binding: "clickstack-bootstrap", step: "cli.clickstackBootstrap", spelling: "platform bootstrap"},
	{binding: "app flag set", step: "cli.flags", spelling: "app flag set"},
	{binding: "app flag clear", step: "cli.flags", spelling: "app flag clear"},
	{binding: "console", step: "cli.console", spelling: "serve console", excluded: excludedServer},
	// change becomes --open-pr on its kind's operation.
	{binding: "change", step: "cli.change", selectors: byKind("new", "team-add", "team-edit", "team-remove",
		"team-channel-set", "team-channel-remove", "scale", "expose", "connect", "disconnect", "allow", "egress",
		"team", "remove", "deploy", "promote")},
	{binding: "app-repo", step: "cli.appRepo", spelling: "repo create"},
	{binding: "app-hooks", step: "cli.appHooks", spelling: "repo hooks"},
	{binding: "unit", step: "cli.unit", selectors: unitSelectors},
	{binding: "flux-wait", step: "cli.fluxWait", spelling: "unit wait"},
}

// unitSelectors are the unit actions, one name on the command line and in the console's paths.
var unitSelectors = []dispatched{{value: "reconcile", spelling: "unit reconcile"},
	{value: "suspend", spelling: "unit suspend"}, {value: "resume", spelling: "unit resume"}}

// routeAllocation is every address the console answers: 24 routes, and the two that serve the console itself.
var routeAllocation = []allocated{
	{binding: "GET /healthz", step: "func literal", excluded: excludedServing},
	{binding: "GET /static/", step: `http.StripPrefix("/static/", staticHandler(s.static))`, excluded: excludedServing},
	{binding: "GET /platform", step: "s.platform", spelling: "platform verify", commands: []string{"verify"}},
	{binding: "GET /apps", step: "s.apps", spelling: "app status --all", commands: []string{"status"}},
	{binding: "GET /catalogue", step: "s.catalogue", excluded: excludedPage},
	{binding: "GET /egress", step: "s.egress", excluded: excludedPage},
	{binding: "GET /units/{unit}", step: "s.unit", excluded: excludedPage},
	{binding: "POST /units/{unit}/{action}", step: "s.startUnit", commands: []string{"unit"}, selectors: unitSelectors},
	{binding: "GET /teams", step: "s.teams", excluded: excludedPage},
	{binding: "POST /teams/{operation}", step: "s.changeTeam", commands: []string{"change"}, selectors: []dispatched{
		{value: "add", kind: "team-add"}, {value: "edit", kind: "team-edit"}, {value: "remove", kind: "team-remove"}}},
	{binding: "POST /team-channel/{operation}", step: "s.changeChannel", commands: []string{"change"}, selectors: []dispatched{
		{value: "set", kind: "team-channel-set"}, {value: "remove", kind: "team-channel-remove"}}},
	{binding: "GET /activity", step: "s.activity", excluded: excludedJobs},
	{binding: "GET /new", step: "s.newApp", excluded: excludedPage},
	{binding: "GET /apps/{app}/{env}", step: "s.app", spelling: "app status", commands: []string{"status"}},
	{binding: "POST /apps/{app}/{env}/{operation}", step: "s.changeApp", commands: []string{"change"}, selectors: []dispatched{
		{value: "scale", kind: "scale"}, {value: "expose", kind: "expose"},
		{value: "connect", kind: "connect"}, {value: "disconnect", kind: "disconnect"},
		{value: "allow", kind: "allow"}, {value: "team", kind: "team"}, {value: "promote", kind: "promote"},
		{value: "remove", kind: "remove"},
		{value: "egress", refused: "the console offers no egress form"},
		{value: "schedule", refused: "v2 does not model a schedule"}}},
	{binding: "POST /apps/{app}/{env}/flags/{flag}", step: "s.changeFlag", spelling: "app flag set, app flag clear",
		commands: []string{"app flag set", "app flag clear"}},
	{binding: "POST /catalogue/{env}/use", step: "s.useOffer", commands: []string{"change"},
		selectors: []dispatched{{value: "connect", kind: "connect"}}},
	{binding: "POST /new/repo", step: "s.newRepo", spelling: "repo create", commands: []string{"app-repo"}},
	{binding: "POST /jobs/{id}/resume", step: "s.resumeJob", excluded: excludedJobs},
	{binding: "GET /apps/{app}/staging/promotion", step: "s.promotion", excluded: excludedPage},
	{binding: "GET /jobs/{id}", step: "s.job", excluded: excludedJobs},
	{binding: "GET /jobs/{id}/events", step: "s.jobEvents", excluded: excludedJobs},
	{binding: "GET /services", step: `redirect("/apps?view=map")`, excluded: excludedMoved},
	{binding: "GET /units", step: `redirect("/platform#units")`, excluded: excludedMoved},
	{binding: "GET /jobs", step: `redirect("/activity")`, excluded: excludedMoved},
	{binding: "GET /", step: "s.overview", excluded: excludedPage},
}
