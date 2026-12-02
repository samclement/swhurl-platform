package pages

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A console form's change: typed fields for the operation resolved by the console before a job starts.
// Pages keeps string IDs, not capability declarations; execution and branch ownership belong to the console.
// Refusals here keep the form's words; a value the use case then refuses is the job's own line.

// ConsoleFormFlags is one app form's change as v2 states it: a scale's replicas and memory and an access form's
// exposure, calls and drops for a connection change, allows for an access change, the team an app belongs to, and the
// image a promotion was reviewed at. Each list is what the form asked to add or remove, never the whole list, so a
// pull request merged but not yet applied is not undone. A nil Replicas or MemoryMiB is a field the form left empty;
// zero is the value it stated. Settings is the name=value spelling of the settings the form states, which the
// allocation review reads (docs/api.md#command-classification); no change executes it, and the typed values
// beside it are what the console carries.
type ConsoleFormFlags struct {
	Settings                     []string
	Replicas, MemoryMiB          *int32
	Exposure, Team               string
	Calls, Subscriptions         []string
	DropCalls, DropSubscriptions []string
	Allows, Disallows            []string
	Image                        string
	VolumeSize                   string
	TargetRevision               *string
	Description, Rename          string
	Transport, Address           string // a channel's transport and the address the command reads on its standard input
}

// consoleSubscription is an event a subscription names: <app>.<event>, both DNS labels.
var consoleSubscription = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,38}[a-z0-9])?\.[a-z]([a-z0-9-]{0,38}[a-z0-9])?$`)

// consoleAllow is a caller an instance's allows name: an app, or team:<team>.
var consoleAllow = regexp.MustCompile(`^(team:)?[a-z]([a-z0-9-]{0,38}[a-z0-9])?$`)

// consoleExposures are what a form may offer to set, with the word the refusal lists: v2 models two of the three, and
// the sentence names all three as v2's records do.
var consoleExposures = []string{"private", "authenticated-web", "public"}

// ConsoleFormChange reads one app form's fields as the change its operation names: "scale", "expose", "connect",
// "disconnect", "allow", "team", "remove" or "promote". declared is the instance's own inventory from the records
// (nil when it has none), and teams the registered teams; both are only read by the form that names them.
func ConsoleFormChange(operation, name string, fields map[string][]string, declared *Inventory,
	teams map[string]TeamInfo) (ConsoleFormFlags, error) {
	if strings.HasPrefix(operation, "team-") {
		return ConsoleTeamChange(operation, name, fields)
	}
	return appChange(operation, name, fields, declared, teams)
}

// appChange reads one app instance's own form.
func appChange(operation, name string, fields map[string][]string, declared *Inventory,
	teams map[string]TeamInfo) (ConsoleFormFlags, error) {
	switch operation {
	case "scale":
		return scaleFlags(fields)
	case "expose":
		return exposureFlags(fields)
	case "connect":
		return connectFlags(fields)
	case "disconnect":
		return disconnectFlags(fields)
	case "allow":
		return allowFlags(fields, declared)
	case "team":
		return teamFlags(name, fields, declared, teams)
	case "remove":
		return ConsoleFormFlags{}, nil
	case "promote":
		return promoteFlags(fields)
	}
	return ConsoleFormFlags{}, fmt.Errorf("no such change")
}

// promoteFlags carries the page's explicit target review and any stated volume size.
func promoteFlags(fields map[string][]string) (ConsoleFormFlags, error) {
	if strings.TrimSpace(field(fields, "image")) == "" {
		return ConsoleFormFlags{}, fmt.Errorf("refresh the staging app page and review the image before promotion")
	}
	target, present := fields["target-revision"]
	if !present || len(target) != 1 {
		return ConsoleFormFlags{}, fmt.Errorf("refresh the staging app page and review production before promotion")
	}
	size := strings.TrimSpace(field(fields, "volume-size"))
	if size != "" {
		value, err := strconv.ParseInt(size, 10, 32)
		if err != nil || value <= 0 {
			return ConsoleFormFlags{}, fmt.Errorf("invalid: volume-size: expected a positive signed-32-bit MiB size")
		}
	}
	reviewed := target[0]
	return ConsoleFormFlags{TargetRevision: &reviewed, VolumeSize: size}, nil
}

// scaleFlags is a replicas and memory change. CPU requests and limits are not modelled, and one of the two values
// must be given: an empty form changes nothing and says so. A field the form left empty is absent, not zero.
func scaleFlags(fields map[string][]string) (ConsoleFormFlags, error) {
	var found ConsoleFormFlags
	if replicas := strings.TrimSpace(field(fields, "replicas")); replicas != "" {
		value, ok := count(replicas)
		if !ok {
			return ConsoleFormFlags{}, fmt.Errorf("Replicas '%s' is not a whole number", replicas)
		}
		found.Replicas = &value
		found.Settings = append(found.Settings, "replicas="+strconv.FormatInt(int64(value), 10))
	}
	if memory := strings.TrimSpace(field(fields, "memory")); memory != "" {
		digits, _ := strings.CutSuffix(memory, "Mi")
		value, ok := count(digits)
		if !ok {
			return ConsoleFormFlags{}, fmt.Errorf("Memory '%s' is not a whole number of MiB, such as 256 or 256Mi", memory)
		}
		found.MemoryMiB = &value
		found.Settings = append(found.Settings, "memoryMiB="+strconv.FormatInt(int64(value), 10))
	}
	if strings.TrimSpace(field(fields, "cpu")) != "" || strings.TrimSpace(field(fields, "memory_limit")) != "" {
		return ConsoleFormFlags{}, fmt.Errorf("v2 does not model CPU requests or memory limits: change replicas and memory only")
	}
	if found.Replicas == nil && found.MemoryMiB == nil {
		return ConsoleFormFlags{}, fmt.Errorf("change replicas or memory")
	}
	return found, nil
}

// count is a whole number the record can state, a nonnegative signed-32-bit value, and false for anything else.
func count(text string) (int32, bool) {
	value, err := strconv.ParseInt(text, 10, 32)
	if err != nil || value < 0 {
		return 0, false
	}
	return int32(value), true
}

// exposureFlags is the one name change a form may make: who can reach the app. A host is derived, not stored.
func exposureFlags(fields map[string][]string) (ConsoleFormFlags, error) {
	exposure := strings.TrimSpace(field(fields, "exposure"))
	if !slices.Contains(consoleExposures, exposure) {
		return ConsoleFormFlags{}, fmt.Errorf("exposure must be one of %s", strings.Join(consoleExposures, ", "))
	}
	if strings.TrimSpace(field(fields, "host")) != "" {
		return ConsoleFormFlags{}, fmt.Errorf("v2 derives the address from the app name and the exposure: it does not model a host")
	}
	return ConsoleFormFlags{Settings: []string{"exposure=" + exposure}, Exposure: exposure}, nil
}

// connectFlags is what an app's connection form adds: apps it calls and events it receives.
func connectFlags(fields map[string][]string) (ConsoleFormFlags, error) {
	calls := names(fields, "calls")
	subscriptions := names(fields, "subscribe")
	if bad := append(invalid(calls, consoleName), invalid(subscriptions, consoleSubscription)...); len(bad) > 0 {
		return ConsoleFormFlags{}, fmt.Errorf("%s: a call names an app, a subscription <app>.<event>", strings.Join(bad, ", "))
	}
	if len(calls) == 0 && len(subscriptions) == 0 {
		return ConsoleFormFlags{}, fmt.Errorf("choose an app to call or an event to receive")
	}
	return ConsoleFormFlags{Calls: calls, Subscriptions: subscriptions}, nil
}

// disconnectFlags is the connection a row's Remove names: one call, one subscription, or a refusal to remove a
// publication or an egress grant that is not a connection.
func disconnectFlags(fields map[string][]string) (ConsoleFormFlags, error) {
	role, other, event := strings.TrimSpace(field(fields, "role")), strings.TrimSpace(field(fields, "app")),
		strings.TrimSpace(field(fields, "event"))
	switch {
	case role == "calls" && consoleName.MatchString(other):
		return ConsoleFormFlags{DropCalls: []string{other}}, nil
	case role == "subscribes" && consoleSubscription.MatchString(other+"."+event):
		return ConsoleFormFlags{DropSubscriptions: []string{other + "." + event}}, nil
	case role == "publishes":
		return ConsoleFormFlags{}, fmt.Errorf("publications come from the release: v2 does not remove one on the platform")
	case role == "reaches":
		return ConsoleFormFlags{}, fmt.Errorf("an egress grant is added and dropped with swhurl-v2 app egress, so this cannot be removed here")
	}
	return ConsoleFormFlags{}, fmt.Errorf("no such connection to remove")
}

// allowFlags is who may call this instance: added and removed by name, and a form that would change nothing says so.
func allowFlags(fields map[string][]string, declared *Inventory) (ConsoleFormFlags, error) {
	add, remove := names(fields, "add"), names(fields, "remove")
	if bad := append(invalid(add, consoleAllow), invalid(remove, consoleAllow)...); len(bad) > 0 {
		return ConsoleFormFlags{}, fmt.Errorf("%s: an allowed caller is an app name or team:<team>", strings.Join(bad, ", "))
	}
	if len(add) == 0 && len(remove) == 0 {
		return ConsoleFormFlags{}, fmt.Errorf("name an app or team:<team> to allow or stop allowing")
	}
	if declared != nil {
		kept := make([]string, 0, len(declared.Allows))
		for _, allow := range declared.Allows {
			if !slices.Contains(remove, allow) {
				kept = append(kept, allow)
			}
		}
		if merged := append(kept, unique(add)...); slices.Equal(merged, declared.Allows) {
			return ConsoleFormFlags{}, fmt.Errorf("that changes nothing: name an app or team:<team> to allow or stop allowing")
		}
	}
	return ConsoleFormFlags{Allows: add, Disallows: remove}, nil
}

// teamFlags is the team an app belongs to: a registered one, and not the team it already has.
func teamFlags(name string, fields map[string][]string, declared *Inventory, teams map[string]TeamInfo) (ConsoleFormFlags, error) {
	team := strings.TrimSpace(field(fields, "team"))
	if !consoleName.MatchString(team) {
		return ConsoleFormFlags{}, fmt.Errorf("choose the team that owns the app")
	}
	if teams != nil {
		registered := make([]string, 0, len(teams))
		for key := range teams {
			registered = append(registered, key)
		}
		slices.Sort(registered)
		if _, known := teams[team]; !known {
			listed := strings.Join(registered, ", ")
			if listed == "" {
				listed = "none"
			}
			return ConsoleFormFlags{}, fmt.Errorf("choose a registered team: one of %s", listed)
		}
	}
	if declared != nil && declared.Team == team {
		return ConsoleFormFlags{}, fmt.Errorf("%s already belongs to %s: that changes nothing", name, team)
	}
	return ConsoleFormFlags{Settings: []string{"team=" + team}, Team: team}, nil
}

// ConsoleTeamChange reads one team form: the name a change is to, and what it changes. A team's name and its new name are
// DNS labels, because the branch and the registry both carry them; a channel's address stays private job input,
// never a command-line argument, a page's text or a log line.
func ConsoleTeamChange(operation, name string, fields map[string][]string) (ConsoleFormFlags, error) {
	if !consoleName.MatchString(name) {
		return ConsoleFormFlags{}, fmt.Errorf("team name: lowercase letters, digits and hyphens, at most 40 characters")
	}
	switch operation {
	case "team-channel-set":
		transport := strings.TrimSpace(field(fields, "transport"))
		if transport == "" {
			transport = "ntfy"
		}
		return ConsoleFormFlags{Transport: transport, Address: strings.TrimSpace(field(fields, "address"))}, nil
	case "team-channel-remove", "team-remove":
		return ConsoleFormFlags{}, nil
	}
	found := ConsoleFormFlags{Description: strings.Join(strings.Fields(field(fields, "description")), " ")}
	if operation == "team-add" {
		return found, nil
	}
	rename := strings.TrimSpace(field(fields, "rename"))
	if rename == "" || rename == name {
		return found, nil
	}
	if !consoleName.MatchString(rename) {
		return ConsoleFormFlags{}, fmt.Errorf("new name: lowercase letters, digits and hyphens, at most 40 characters")
	}
	found.Rename = rename
	return found, nil
}

// field is one form field's first value.
func field(fields map[string][]string, name string) string {
	if values := fields[name]; len(values) > 0 {
		return values[0]
	}
	return ""
}

// names is a form's chosen names: every value of the field, each split on commas, trimmed, without the empty ones.
func names(fields map[string][]string, name string) []string {
	var found []string
	for _, value := range fields[name] {
		for _, part := range strings.Split(value, ",") {
			if part = strings.TrimSpace(part); part != "" {
				found = append(found, part)
			}
		}
	}
	return found
}

// invalid is the names that do not match the shape the form's label states.
func invalid(names []string, pattern *regexp.Regexp) []string {
	var bad []string
	for _, name := range names {
		if !pattern.MatchString(name) {
			bad = append(bad, name)
		}
	}
	return bad
}

// unique is the names without a repeat, in the order given.
func unique(names []string) []string {
	found := make([]string, 0, len(names))
	for _, name := range names {
		if !slices.Contains(found, name) {
			found = append(found, name)
		}
	}
	return found
}

// consoleName is the DNS-label spelling accepted by app and team forms.
var consoleName = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,38}[a-z0-9])?$`)
