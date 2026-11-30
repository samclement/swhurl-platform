package pages

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// NewAppChoices is what the New app form asks v2 to create, typed: the repository to make, the answers its template
// renders with, and the team, access and connections its staging instance starts with. Record is the versioned
// document the job keeps to finish the work later (newAppRecordDocument); no choice is stored as flag text.
type NewAppChoices struct {
	Name, Stack, Description, Type string
	Answers                        []NamedValue
	Team, Exposure                 string
	Calls, Subscriptions           []string
	Record                         map[string]any
}

// NewAppRecordKind is the record's kind: the New app form's choices.
const NewAppRecordKind = "new-app"

// NewAppRecordVersion is the record's shape: a job reads back only this version, so a record of another shape is
// refused rather than finished with fields it does not understand.
const NewAppRecordVersion = 1

// NewAppChoose reads the New app form. The type sets every template answer and the exposure staging starts with,
// unless the form chose one; the team must be a registered one; a worker has no exposure at all. When the lists the
// form offered are given (nil is a list that could not be read), a call or a subscription outside them is refused.
// The template's own questions are not read here: `swhurl-v2 app-repo` refuses an answer the template no longer
// offers.
func NewAppChoose(fields map[string][]string, catalogue StackCatalogue, teams map[string]TeamInfo,
	callable, offered map[string]bool) (NewAppChoices, error) {
	name, err := newAppName(fields)
	if err != nil {
		return NewAppChoices{}, err
	}
	stack := strings.TrimSpace(field(fields, "stack"))
	appType, err := newAppType(fields, stack, catalogue)
	if err != nil {
		return NewAppChoices{}, err
	}
	team, err := newAppTeam(fields, teams)
	if err != nil {
		return NewAppChoices{}, err
	}
	exposure, err := newAppExposure(fields, appType)
	if err != nil {
		return NewAppChoices{}, err
	}
	calls, subscriptions, err := newAppConnections(fields, callable, offered)
	if err != nil {
		return NewAppChoices{}, err
	}
	description := strings.Join(strings.Fields(field(fields, "description")), " ")
	if len(description) > 200 {
		description = description[:200]
	}
	chosen := NewAppChoices{Name: name, Stack: stack, Description: description, Type: appType.Key,
		Answers: appType.Answers, Team: team, Exposure: exposure, Calls: calls, Subscriptions: subscriptions}
	chosen.Record = newAppRecordOf(chosen)
	return chosen, nil
}

// newAppName is the repository's name: a DNS label, and not the platform's own notification service.
func newAppName(fields map[string][]string) (string, error) {
	name := strings.TrimSpace(field(fields, "name"))
	if !consoleName.MatchString(name) {
		return "", fmt.Errorf("name must be a DNS label: lowercase letters, digits and hyphens, at most 40 characters")
	}
	if name == "notify" {
		return "", fmt.Errorf("notify is reserved for the platform notification service")
	}
	return name, nil
}

// newAppType is the type the form chose, and the stack it is built with: the type sets every template answer.
func newAppType(fields map[string][]string, stack string, catalogue StackCatalogue) (AppType, error) {
	appType, known := catalogue.Type(strings.TrimSpace(field(fields, "type")))
	if !known {
		return AppType{}, fmt.Errorf("type must be one of %s", strings.Join(catalogue.Keys(), ", "))
	}
	if !oneOf(stack, appType.Stacks) {
		return AppType{}, fmt.Errorf("a %s is built with %s, not %s", appType.Title,
			strings.Join(appType.Stacks, " or "), stack)
	}
	return appType, nil
}

// newAppTeam is the team that owns the app: one a person registered, because every app belongs to a team.
func newAppTeam(fields map[string][]string, teams map[string]TeamInfo) (string, error) {
	team := strings.TrimSpace(field(fields, "team"))
	if len(teams) == 0 {
		return "", fmt.Errorf("no team is registered (%s): add one on the Teams page first; every app belongs to "+
			"a team", ConsoleTeamsFile)
	}
	if _, registered := teams[team]; !registered {
		return "", fmt.Errorf("choose the team that owns the app: one of %s (%s)",
			strings.Join(sortedKeys(teams), ", "), ConsoleTeamsFile)
	}
	return team, nil
}

// newAppExposure is the exposure staging starts with: the type's unless the form chose one, and none for an app that
// is not web, because its own swhurl.yaml makes it private.
func newAppExposure(fields map[string][]string, appType AppType) (string, error) {
	exposure, host := strings.TrimSpace(field(fields, "exposure")), strings.TrimSpace(field(fields, "host"))
	if exposure == "" {
		exposure = appType.Exposure
	}
	if host != "" {
		return "", fmt.Errorf("v2 derives the address from the app name and the exposure: it does not model a host")
	}
	if exposure == "public" {
		return "", fmt.Errorf("v2 does not model public exposure yet: choose signed-in, or private for an API, " +
			"worker or job")
	}
	if exposure == "" || appType.Kind != "web" {
		return "", nil
	}
	if !oneOf(exposure, consoleExposures) {
		return "", fmt.Errorf("exposure must be one of %s", strings.Join(consoleExposures, ", "))
	}
	return exposure, nil
}

// newAppConnections are the app's connections: its record starts with neither list, so these are the whole of what it
// calls and receives. A form that chose nothing is no refusal of the form itself.
func newAppConnections(fields map[string][]string, callable, offered map[string]bool) ([]string, []string, error) {
	if len(fields["calls"]) == 0 && len(fields["subscribe"]) == 0 {
		return nil, nil, nil
	}
	connections, err := connectFlags(fields)
	if err != nil {
		return nil, nil, err
	}
	if callable != nil && offered != nil {
		if problem := Unoffered(connections.Calls, connections.Subscriptions, callable, offered); problem != "" {
			return nil, nil, fmt.Errorf("%s", problem)
		}
	}
	return connections.Calls, connections.Subscriptions, nil
}

// NewAppFromRecord reads the choices a job kept. The document is versioned: a record that states no version, another
// version, a field this version does not state, an unreadable value or choices that disagree with it is refused rather
// than finished, because the pull request it would open is not the one the operator asked for.
func NewAppFromRecord(record map[string]any, catalogue StackCatalogue) (NewAppChoices, error) {
	raw, err := json.Marshal(record)
	if err != nil {
		return NewAppChoices{}, errUnusableRecord
	}
	var stated struct {
		SchemaVersion *int32 `json:"schemaVersion"`
	}
	if json.Unmarshal(raw, &stated) != nil {
		return NewAppChoices{}, errUnusableRecord
	}
	if stated.SchemaVersion == nil {
		return NewAppChoices{}, fmt.Errorf("the record of that job states no version, and only version %d can be "+
			"finished; create the app again from New app", NewAppRecordVersion)
	}
	if *stated.SchemaVersion != NewAppRecordVersion {
		return NewAppChoices{}, fmt.Errorf("the record of that job states version %d, and only version %d can be "+
			"finished; create the app again from New app", *stated.SchemaVersion, NewAppRecordVersion)
	}
	kept := newAppRecordDocument{}
	for _, name := range sortedKeys(record) {
		if !kept.states(name) {
			return NewAppChoices{}, fmt.Errorf("the record of that job states the field %q, which version %d does "+
				"not; create the app again from New app", name, NewAppRecordVersion)
		}
	}
	if err := json.Unmarshal(raw, &kept); err != nil {
		return NewAppChoices{}, fmt.Errorf("the record of that job holds a value v2 cannot read; create the app again " +
			"from New app")
	}
	return kept.choices(catalogue, record)
}

// newAppRecordDocument is a new-app job's document: the versioned shape its choices are stored in, and no field it
// does not state, so an older shape is refused rather than read for the fields that happen to match.
type newAppRecordDocument struct {
	Kind          string            `json:"kind"`
	SchemaVersion int32             `json:"schemaVersion"`
	Name          string            `json:"name"`
	Stack         string            `json:"stack"`
	Description   string            `json:"description"`
	Type          string            `json:"type"`
	Answers       map[string]string `json:"answers"`
	Team          string            `json:"team"`
	Exposure      string            `json:"exposure,omitempty"`
	Calls         []string          `json:"calls,omitempty"`
	Subscriptions []string          `json:"subscriptions,omitempty"`
}

// states is whether the document has a field of that name: the record may hold nothing else.
func (d newAppRecordDocument) states(name string) bool {
	switch name {
	case "kind", "schemaVersion", "name", "stack", "description", "type", "answers", "team", "exposure",
		"calls", "subscriptions":
		return true
	}
	return false
}

// choices checks a versioned document against the catalogue, which is the one thing the job did not store.
func (d newAppRecordDocument) choices(catalogue StackCatalogue, record map[string]any) (NewAppChoices, error) {
	appType, err := d.appType(catalogue)
	if err != nil {
		return NewAppChoices{}, err
	}
	if d.Team == "" {
		return NewAppChoices{}, fmt.Errorf("the record of that job states no team, and every app belongs to one; " +
			"create the app again from New app")
	}
	if d.Exposure != "" && (appType.Kind != "web" || !oneOf(d.Exposure, []string{"private", "authenticated-web"})) {
		return NewAppChoices{}, fmt.Errorf("the record of that job states the exposure %q, which v2 does not model "+
			"for a %s; create the app again from New app", d.Exposure, appType.Title)
	}
	return NewAppChoices{Name: d.Name, Stack: d.Stack, Description: d.Description, Type: d.Type,
		Answers: appType.Answers, Team: d.Team, Exposure: d.Exposure, Calls: d.Calls, Subscriptions: d.Subscriptions,
		Record: record}, nil
}

// appType is the type the record states: one of the catalogue's, built with the stack it states, and setting exactly
// the answers the record holds, because the type sets every template answer.
func (d newAppRecordDocument) appType(catalogue StackCatalogue) (AppType, error) {
	if d.Kind != NewAppRecordKind || !consoleName.MatchString(d.Name) || d.Name == "notify" {
		return AppType{}, errUnusableRecord
	}
	appType, known := catalogue.Type(d.Type)
	if !known || !oneOf(d.Stack, appType.Stacks) {
		return AppType{}, errUnusableRecord
	}
	if !sameAnswers(appType.Answers, d.Answers) {
		return AppType{}, fmt.Errorf("the record of that job's answers are not its type's; create the app again " +
			"from New app")
	}
	return appType, nil
}

// sameAnswers is whether the answers are exactly the type's: the type sets every template answer, so a record that
// wants others would render a different app than the type it states.
func sameAnswers(want []NamedValue, kept map[string]string) bool {
	if len(want) != len(kept) {
		return false
	}
	for _, answer := range want {
		if kept[answer.Name] != answer.Value {
			return false
		}
	}
	return true
}

// Type is one app type by key.
func (c StackCatalogue) Type(key string) (AppType, bool) {
	for _, one := range c.Types {
		if one.Key == key {
			return one, true
		}
	}
	return AppType{}, false
}

// Keys are the app types' keys, in the catalogue's order.
func (c StackCatalogue) Keys() []string {
	keys := make([]string, 0, len(c.Types))
	for _, one := range c.Types {
		keys = append(keys, one.Key)
	}
	return keys
}

// Names are the stacks' names, in the catalogue's order.
func (c StackCatalogue) Names() []string {
	names := make([]string, 0, len(c.Stacks))
	for _, one := range c.Stacks {
		names = append(names, one.Name)
	}
	return names
}

// Unoffered refuses a choice outside the lists a form offered: a call to an app that is not a web app there, or an
// event nothing there publishes, before a repository is created for an app that could not then be added.
func Unoffered(calls, subscriptions []string, callable, offered map[string]bool) string {
	var missing []string
	for _, name := range calls {
		if !callable[name] {
			missing = append(missing, name)
		}
	}
	for _, name := range subscriptions {
		if !offered[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return strings.Join(missing, ", ") + ": not a web app, or an event, that staging has now; reload the form"
	}
	return ""
}

// oneOf is whether the list holds the value.
func oneOf(value string, list []string) bool {
	for _, found := range list {
		if found == value {
			return true
		}
	}
	return false
}

// sortedKeys is an object's keys, sorted.
func sortedKeys[V any](object map[string]V) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// newAppRecordOf is the choices as the versioned document a job keeps: its fields typed, and only the lists it
// states, so a record read back is exactly what the form chose.
func newAppRecordOf(chosen NewAppChoices) map[string]any {
	document := map[string]any{"kind": NewAppRecordKind, "schemaVersion": NewAppRecordVersion,
		"name": chosen.Name, "stack": chosen.Stack, "description": chosen.Description, "type": chosen.Type,
		"answers": answersMap(chosen.Answers), "team": chosen.Team}
	if chosen.Exposure != "" {
		document["exposure"] = chosen.Exposure
	}
	if len(chosen.Calls) > 0 {
		document["calls"] = chosen.Calls
	}
	if len(chosen.Subscriptions) > 0 {
		document["subscriptions"] = chosen.Subscriptions
	}
	return document
}

// errUnusableRecord is what a kept record says when it is not the document v2 needs to finish the app it describes.
var errUnusableRecord = fmt.Errorf("the record of that job cannot be used to finish it; create the app again from New app")

// answersMap is a type's answers as the document keeps them: an object, whose keys the document sorts.
func answersMap(answers []NamedValue) map[string]any {
	found := make(map[string]any, len(answers))
	for _, answer := range answers {
		found[answer.Name] = answer.Value
	}
	return found
}
