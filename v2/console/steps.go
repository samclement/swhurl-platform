package console

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/apps"
	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/orchestration"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// A change's steps, typed: each one is an operation with what it is given, run as one call to the capability that
// owns it, and quoted in the pull request as the line a person could type in a checkout instead. The line is derived
// from the step, so the two cannot drift: it names the records and the profile as a checkout does, and the base commit
// as @base — the commit the console filled in, which nobody can type before it exists.

// Step is one operation of a change, with what it is given.
type Step interface {
	// Operation is the planned operation the step runs.
	Operation() Operation
	// Quote is the line a person could type in a checkout to run the same step.
	Quote() string
}

// profilePath is where a checkout keeps the platform profile.
const profilePath = "v2/testdata/profile.json"

// WorkingCopy is the checkout a change's steps run in: dir is its root, and the records and documents are where every
// checkout keeps them, the paths each step's line names relative to it.
func WorkingCopy(dir string) files.Checkout {
	return files.Checkout{Root: dir, Records: filepath.Join(dir, pages.ConsoleRecordsRoot),
		Profile: filepath.Join(dir, profilePath), Calls: filepath.Join(dir, pages.ConsoleCallsFile),
		Egress: filepath.Join(dir, pages.ConsoleEgressFile)}
}

// CreateStep states a new app's staging records from the image its repository published.
type CreateStep struct{ App, Team, Image, Exposure string }

func (CreateStep) Operation() Operation { return Create }

func (s CreateStep) Quote() string {
	line := "swhurl-v2 create --records " + pages.ConsoleRecordsRoot + " --app " + s.App + " --team " + s.Team +
		" --image " + s.Image + " --profile " + profilePath + " --out ."
	if s.Exposure != "" {
		line += " --exposure " + s.Exposure
	}
	return line
}

// TeamStep is one change to the team registry. Its line quotes the values its action takes and nothing else: a
// channel's address is not a value the console holds at all, and reaches v2 on its standard input.
type TeamStep struct{ Change kernel.TeamChange }

func (TeamStep) Operation() Operation { return Team }

func (s TeamStep) Quote() string {
	line := "swhurl-v2 team --records " + pages.ConsoleRecordsRoot + " --team " + s.Change.Team + " --action " +
		string(s.Change.Action)
	switch s.Change.Action {
	case kernel.AddTeam, kernel.DescribeTeam:
		line += " --description=" + s.Change.Description
	case kernel.RenameTeam:
		line += " --rename=" + s.Change.Rename
	case kernel.GiveChannel:
		line += " --transport=" + s.Change.Transport
	}
	return line + " --profile " + profilePath + " --out ."
}

// SettingStep sets one of an instance's settings whole — its replicas, its memory, its exposure — or the app's team,
// which is its own fact and names no environment. The line states the same value under the command that makes it; the
// step runs the setting.
type SettingStep struct {
	App, Env string
	Setting  apps.Setting
	Value    string
}

func (SettingStep) Operation() Operation { return Configure }

func (s SettingStep) Quote() string { return settingCommand(s.App, s.Env, s.Setting.Name, s.Value) }

// settingCommand is the line that states one setting's value: the command whose fact that setting is, and the flag the
// record's value is read as.
func settingCommand(app, env, setting, value string) string {
	switch setting {
	case "replicas":
		return appLine("app scale", "--replicas", app, env, []string{value})
	case "memoryMiB":
		return appLine("app memory", "--limit", app, env, []string{value})
	case "exposure":
		return appLine("app expose", "--exposure", app, env, []string{value})
	case "team":
		return appLine("app move", "--team", app, "", []string{value})
	case "egress":
		// A console change states no egress but a new app's starting hosts: the whole list is what it grants.
		return appLine("app egress", "--grant", app, env, listOf(value))
	}
	return ""
}

// CallsStep adds the apps an instance calls and ends calls to others: the delta the request stated, which app connect
// and app disconnect state one side each. The step runs the declaration change the two make together.
type CallsStep struct {
	App, Env  string
	Add, Drop []string
}

func (CallsStep) Operation() Operation { return Connect }

func (s CallsStep) Quote() string {
	return sides(appLine("app disconnect", "--call", s.App, s.Env, s.Drop),
		appLine("app connect", "--call", s.App, s.Env, s.Add))
}

// SubscriptionsStep adds the events an instance receives and ends subscriptions to others.
type SubscriptionsStep struct {
	App, Env  string
	Add, Drop []string
}

func (SubscriptionsStep) Operation() Operation { return Subscribe }

func (s SubscriptionsStep) Quote() string {
	return sides(appLine("app unsubscribe", "--event", s.App, s.Env, s.Drop),
		appLine("app subscribe", "--event", s.App, s.Env, s.Add))
}

// AllowsStep grants the apps and teams whose calls an instance accepts and revokes others.
type AllowsStep struct {
	App, Env  string
	Add, Drop []string
}

func (AllowsStep) Operation() Operation { return Allow }

func (s AllowsStep) Quote() string {
	return sides(appLine("app disallow", "--name", s.App, s.Env, s.Drop),
		appLine("app allow", "--name", s.App, s.Env, s.Add))
}

// sides is a declaration change's line: the command that drops first and the one that adds after it, as the change
// applies them, because an addition wins an overlap. Half a change — the side that moves nothing — is empty.
func sides(drops, adds string) string {
	switch {
	case drops == "":
		return adds
	case adds == "":
		return drops
	}
	return drops + " && " + adds
}

// appLine is one app operation's line in a checkout: the values it states under the one flag that takes them.
func appLine(command, flag, app, env string, values []string) string {
	if len(values) == 0 {
		return ""
	}
	line := "swhurl-v2 " + command + " --records " + pages.ConsoleRecordsRoot + " --app " + app
	if env != "" {
		line += " --env=" + env
	}
	for _, value := range values {
		line += " " + flag + " " + value
	}
	return line + " --profile " + profilePath + " --out . --calls " + pages.ConsoleCallsFile +
		" --egress " + pages.ConsoleEgressFile
}

// declared is a list's difference from the one the record states: the names the change adds and the ones it drops, in
// the order the resulting and the current list state them. A step carries its own delta, so the line a person could
// type states the same change as the step wherever the record already is.
func declared(current, values []string) (add, drop []string) {
	for _, name := range values {
		if !slices.Contains(current, name) {
			add = append(add, name)
		}
	}
	for _, name := range current {
		if !slices.Contains(values, name) {
			drop = append(drop, name)
		}
	}
	return add, drop
}

// listOf is a declaration list as the names it states.
func listOf(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

// EgressStep applies a host delta, including removal of the last declared host.
type EgressStep struct {
	App, Env  string
	Add, Drop []string
}

func (EgressStep) Operation() Operation { return Egress }

func (s EgressStep) Quote() string {
	if len(s.Add) == 0 {
		return appLine("app egress", "--drop-grant", s.App, s.Env, s.Drop)
	}
	line := appLine("app egress", "--grant", s.App, s.Env, s.Add)
	for _, host := range s.Drop {
		line += " --drop-grant " + host
	}
	return line
}

// RemoveStep deletes one instance and everything v2 rendered for it.
type RemoveStep struct{ App, Env string }

func (RemoveStep) Operation() Operation { return Remove }

func (s RemoveStep) Quote() string {
	return "swhurl-v2 remove --records " + pages.ConsoleRecordsRoot + " --app " + s.App + " --env=" + s.Env +
		" --profile " + profilePath + " --calls " + pages.ConsoleCallsFile + " --out ."
}

// PromoteStep selects staging's release: an empty Expected creates production; otherwise its record must match.
type PromoteStep struct{ App, Env, Expected, VolumeSize string }

func (PromoteStep) Operation() Operation { return Promote }

func (s PromoteStep) Quote() string {
	line := "swhurl-v2 promote --records " + pages.ConsoleRecordsRoot + " --app " + s.App + " --env=" + s.Env +
		" --profile " + profilePath
	if s.Expected != "" {
		line += " --expect=" + s.Expected
	}
	if s.VolumeSize != "" {
		line += " --volume-size=" + s.VolumeSize
	}
	return line + " --out . --calls " + pages.ConsoleCallsFile + " --egress " + pages.ConsoleEgressFile
}

// RenderStep writes what the whole tree of records derives, recording the change's base commit.
type RenderStep struct{}

func (RenderStep) Operation() Operation { return Render }

func (RenderStep) Quote() string {
	return "swhurl-v2 records render --records " + pages.ConsoleRecordsRoot + " --profile " + profilePath +
		" --out . --revision @base"
}

// SettingChange is one setting a request states: the typed setting the step runs, and the value its line presents.
type SettingChange struct {
	Setting apps.Setting
	Value   string
}

// Request is what a change asks for beyond its kind, typed: the app and environment or the team it is to, and the
// values its kind takes. The kind's CheckFlags has refused any value the kind does not take.
type Request struct {
	App, Env, Team                                     string
	Settings                                           []SettingChange
	Calls, Subscriptions, DropCalls, DropSubscriptions []string
	Allows, Disallows                                  []string
	Grants, DropGrants                                 []string
	Description, Rename, Transport, Image              string
	VolumeSize                                         string
	StagingRelease, OffersRevision                     string
	// TargetRevision is nil without a target review; an empty value reviews absence.
	TargetRevision *string
	// RegistryAction selects a single CLI action; the console keeps its combined edit.
	RegistryAction kernel.TeamAction
}

// Name is the app or the team the change is to.
func (r Request) Name() string {
	if r.Team != "" {
		return r.Team
	}
	return r.App
}

// Refusal is a change asked for with nothing its kind can run: no file was written.
type Refusal struct{ Subject, Reason string }

func (r *Refusal) Error() string { return "refused: " + r.Subject + ": " + r.Reason }

// stepsOf is how one kind turns a request into its steps, reading what it needs from the working copy the steps run
// in: the tree the change is applied to, never the cluster.
type stepsOf func(request Request, tree files.Checkout) ([]Step, error)

// newSteps is a new app: create states the records from the image its repository published, the setting steps state
// the choices an image cannot make, a declaration step adds each list the form asked for, and the render writes
// everything v2 derives from them. A create writes records only, so the render that allocates the proxy port has to
// be part of the same change.
func newSteps(request Request, _ files.Checkout) ([]Step, error) {
	create, rest := CreateStep{App: request.App, Image: request.Image}, make([]SettingChange, 0, len(request.Settings))
	for _, change := range request.Settings {
		switch change.Setting.Name {
		case "team":
			create.Team = change.Setting.Team
		case "exposure":
			create.Exposure = change.Value
		default:
			rest = append(rest, change)
		}
	}
	if create.Team == "" {
		return nil, &Refusal{Subject: "change", Reason: "nothing_requested: a new app needs a team"}
	}
	steps := append([]Step{create}, settingsOf(request.App, kernel.StagingEnvironment, rest)...)
	// The connections a new app starts with are additions on a record that has none.
	if len(request.Calls) > 0 {
		steps = append(steps, CallsStep{App: request.App, Env: kernel.StagingEnvironment, Add: request.Calls})
	}
	if len(request.Subscriptions) > 0 {
		steps = append(steps, SubscriptionsStep{App: request.App, Env: kernel.StagingEnvironment,
			Add: request.Subscriptions})
	}
	if len(request.Allows) > 0 {
		steps = append(steps, AllowsStep{App: request.App, Env: kernel.StagingEnvironment, Add: request.Allows})
	}
	return append(steps, RenderStep{}), nil
}

// instanceSettingSteps is a change of the instance's settings, each stated whole: one SettingStep per setting, then
// the render that writes what the records derive.
func instanceSettingSteps(request Request, _ files.Checkout) ([]Step, error) {
	return settingSteps(request.App, request.Env, request.Settings)
}

// appSettingSteps is a change to the app's own setting, its team: the step names no environment and rewrites both,
// whichever page asked for it.
func appSettingSteps(request Request, _ files.Checkout) ([]Step, error) {
	return settingSteps(request.App, "", request.Settings)
}

// settingSteps is one SettingStep per setting, then the render.
func settingSteps(app, env string, settings []SettingChange) ([]Step, error) {
	if len(settings) == 0 {
		return nil, &Refusal{Subject: "change", Reason: "nothing_requested: give at least one setting"}
	}
	return append(settingsOf(app, env, settings), RenderStep{}), nil
}

// connectionSteps is a connect or a disconnect, which asks for a delta on the record's own declarations rather than
// for a whole list: the editor shows what the cluster holds, and a change merged but not yet applied is not in it. A
// list the change leaves as it is is left out, so no step writes it.
func connectionSteps(request Request, tree files.Checkout) ([]Step, error) {
	current, err := instanceRecord(tree, request.App, request.Env)
	if err != nil {
		return nil, err
	}
	change, err := rules.Connect(current, request.Calls, request.Subscriptions, request.DropCalls,
		request.DropSubscriptions)
	if err != nil {
		return nil, err
	}
	steps := make([]Step, 0, 2)
	if change.Calls.Changed {
		add, drop := declared(current.Calls, change.Calls.Values)
		steps = append(steps, CallsStep{App: request.App, Env: request.Env, Add: add, Drop: drop})
	}
	if change.Subscriptions.Changed {
		add, drop := declared(current.Events.Subscriptions, change.Subscriptions.Values)
		steps = append(steps, SubscriptionsStep{App: request.App, Env: request.Env, Add: add, Drop: drop})
	}
	return append(steps, RenderStep{}), nil
}

// allowSteps is a change to who may call the instance, asked for as grants and revocations.
func allowSteps(request Request, tree files.Checkout) ([]Step, error) {
	current, err := instanceRecord(tree, request.App, request.Env)
	if err != nil {
		return nil, err
	}
	change, err := rules.Allow(current, request.Allows, request.Disallows)
	if err != nil {
		return nil, err
	}
	add, drop := declared(current.Allows, change.Values)
	return []Step{AllowsStep{App: request.App, Env: request.Env, Add: add, Drop: drop}, RenderStep{}}, nil
}

// egressSteps applies the requested delta to the pinned tree, including removal of its last declared host.
func egressSteps(request Request, tree files.Checkout) ([]Step, error) {
	current, err := instanceRecord(tree, request.App, request.Env)
	if err != nil {
		return nil, err
	}
	change, err := rules.Egress(current.Grants.Egress, request.Grants, request.DropGrants)
	if err != nil {
		return nil, err
	}
	add, drop := declared(current.Grants.Egress, change.Values)
	return []Step{EgressStep{App: request.App, Env: request.Env, Add: add, Drop: drop}, RenderStep{}}, nil
}

// removeSteps deletes the instance, then renders what the records left derive.
func removeSteps(request Request, _ files.Checkout) ([]Step, error) {
	return []Step{RemoveStep{App: request.App, Env: request.Env}, RenderStep{}}, nil
}

// promoteSteps checks the console's reviewed release, offer bytes and target before planning. CLI requests without
// those pins keep the command's image-only expectation. An absent production record plans creation.
func promoteSteps(request Request, tree files.Checkout) ([]Step, error) {
	if request.Image != "" || request.StagingRelease != "" || request.OffersRevision != "" {
		if err := checkReviewedStaging(request, tree); err != nil {
			return nil, err
		}
	}
	records := files.Checkout{Root: tree.Records}
	data, err := records.Present(filepath.Join(request.App, "prod", kernel.InstanceRecordName), "instance")
	if err != nil {
		return nil, err
	}
	expected, err := productionRevision(data)
	if err != nil {
		return nil, err
	}
	if err := staleTarget(expected, request.TargetRevision); err != nil {
		return nil, err
	}
	step := PromoteStep{App: request.App, Env: "prod", Expected: expected, VolumeSize: request.VolumeSize}
	return []Step{step, RenderStep{}}, nil
}

// checkReviewedStaging reads the checkout before any steps can be planned.
func checkReviewedStaging(request Request, tree files.Checkout) error {
	data, err := files.Read(kernel.ReleaseRecordPath(tree.Records, request.App, "staging"), "release")
	if err != nil {
		return err
	}
	if request.StagingRelease != "" || request.OffersRevision != "" {
		staging, err := files.ReadOffers(filepath.Join(tree.Records, request.App, "staging", "offers"))
		if err != nil {
			return err
		}
		production, err := files.ReadOffers(filepath.Join(tree.Records, request.App, "prod", "offers"))
		if err != nil {
			return err
		}
		if err := stalePromotion(data, staging, production, request.StagingRelease, request.OffersRevision); err != nil {
			return err
		}
	} else {
		staging, err := kernel.DecodeRelease(data)
		if err != nil {
			return err
		}
		if err := staleReview(staging.Artifact.Image+"@"+staging.Artifact.Digest, request.Image); err != nil {
			return err
		}
	}
	return nil
}

// stalePromotion compares the selected release identity and actual offer bytes, not just the image or document names.
func stalePromotion(data []byte, staging, production []kernel.File, release, offers string) error {
	selected, err := kernel.DecodeRelease(data)
	if err != nil {
		return err
	}
	if string(selected.ReleaseID) != release || promotionOffersRevision(staging, production) != offers {
		return &Refusal{Subject: "promotion", Reason: "stale_review: staging's release or offered documents changed since review; refresh the staging app page and review production before promotion"}
	}
	return nil
}

// productionRevision distinguishes a reviewed absence from the identity of an existing record.
func productionRevision(data []byte) (string, error) {
	if data == nil {
		return "", nil
	}
	current, err := kernel.DecodeInstance(data)
	if err != nil {
		return "", err
	}
	revision, err := current.Revision()
	return string(revision), err
}

func staleTarget(current string, reviewed *string) error {
	if reviewed == nil || current == *reviewed {
		return nil
	}
	return &Refusal{Subject: "production", Reason: "stale_review: production changed since review; refresh the staging app page and review production before promotion"}
}

// staleReview refuses a promotion whose staging selects another image than the one a person reviewed (image@digest):
// staging moved after the review, so promoting would carry an image nobody saw.
func staleReview(selected, reviewed string) error {
	if selected == reviewed {
		return nil
	}
	return &Refusal{Subject: "image", Reason: "stale_review: staging selects " + selected + ", not the reviewed " +
		reviewed + ": refresh the staging app page and review the image before promotion"}
}

// instanceRecord is one instance's record as the working copy states it.
func instanceRecord(tree files.Checkout, app, env string) (kernel.InstanceSpec, error) {
	data, err := tree.Instance(app, env)
	if err != nil {
		return kernel.InstanceSpec{}, err
	}
	return kernel.DecodeInstance(data)
}

// settingsOf is one SettingStep per setting, in order.
func settingsOf(app, env string, settings []SettingChange) []Step {
	steps := make([]Step, 0, len(settings))
	for _, setting := range settings {
		steps = append(steps, SettingStep{App: app, Env: env, Setting: setting.Setting, Value: setting.Value})
	}
	return steps
}

// teamSteps is one change to the team registry: v2 judges the name, the description and the channel.
func teamSteps(action kernel.TeamAction) stepsOf {
	return func(request Request, _ files.Checkout) ([]Step, error) {
		return []Step{teamStep(request, action)}, nil
	}
}

// editTeamSteps is a team's new description and, when it names another, its new name; a team the platform still
// names is not renamed, which v2 judges.
func editTeamSteps(request Request, _ files.Checkout) ([]Step, error) {
	if request.RegistryAction == kernel.RenameTeam {
		return []Step{teamStep(request, kernel.RenameTeam)}, nil
	}
	steps := []Step{teamStep(request, kernel.DescribeTeam)}
	if request.Rename != "" && request.Rename != request.Team {
		steps = append(steps, teamStep(request, kernel.RenameTeam))
	}
	return steps, nil
}

// teamStep is one action on the registry, carrying only the value that action takes; a channel states its transport,
// the one the change names or the one v2 would use.
func teamStep(request Request, action kernel.TeamAction) TeamStep {
	change := kernel.TeamChange{Action: action, Team: request.Team}
	switch action {
	case kernel.AddTeam, kernel.DescribeTeam:
		change.Description = request.Description
	case kernel.RenameTeam:
		change.Rename = request.Rename
	case kernel.GiveChannel:
		change.Transport = request.Transport
		if change.Transport == "" {
			change.Transport = orchestration.DefaultTransport
		}
	}
	return TeamStep{Change: change}
}

// DeployStep discovers an image for one staging instance, guarding the record read from the Git base.
type DeployStep struct{ App, Expected string }

func (DeployStep) Operation() Operation { return Deploy }
func (s DeployStep) Quote() string {
	folder := pages.ConsoleRecordsRoot + "/" + s.App + "/staging/"
	return "swhurl-v2 app deploy --instance " + folder + "instance.json --current-release " + folder +
		"release.json --app " + pages.ConsoleRecordsRoot + "/" + s.App + "/app.json --profile " + profilePath +
		" --calls " + pages.ConsoleCallsFile + " --egress " + pages.ConsoleEgressFile + " --expect " + s.Expected + " --out ."
}
func deploySteps(request Request, tree files.Checkout) ([]Step, error) {
	current, err := instanceRecord(tree, request.App, "staging")
	if err != nil {
		return nil, err
	}
	expected, err := current.Revision()
	if err != nil {
		return nil, err
	}
	return []Step{DeployStep{App: request.App, Expected: string(expected)}, RenderStep{}}, nil
}
