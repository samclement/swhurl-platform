package apps

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// Setting is one named change: the setting's name, and the kernel rule bound to the value a command, the console or
// the `name=value` parser read. Team is the one app-level setting: it names the app's new team and reaches every
// environment, so it has no rule of its own.
type Setting struct {
	Name  string
	Team  string
	Apply func(kernel.InstanceSpec, kernel.ReleaseBundle) (kernel.InstanceSpec, error)
}

// AppLevel is whether the setting is the app's rather than one instance's.
func (s Setting) AppLevel() bool { return s.Team != "" }

// settings is every setting an edit names, with the parser that reads its value into the typed binding that changes
// it (operations.go). A setting v2 does not model is named too, so it is refused by name instead of being mistaken for
// another fact: an alert is a platform document it does not render yet.
var settings = map[string]func(string) (Setting, error){
	"replicas":      counted("replicas", Replicas),
	"memoryMiB":     counted("memoryMiB", Memory),
	"exposure":      wordSetting(Exposure),
	"calls":         listSetting(Calls),
	"allows":        listSetting(Allows),
	"subscriptions": listSetting(Subscriptions),
	"team":          teamSetting,
	"egress":        listSetting(Egress),
	"alerts":        notModelled("alerts"),
}

// ParseSetting reads `name=value` as the typed binding it names.
func ParseSetting(setting string) (Setting, error) {
	name, value, found := strings.Cut(setting, "=")
	if !found {
		return Setting{}, fmt.Errorf("invalid: set: expected name=value")
	}
	build, known := settings[name]
	if !known {
		return Setting{}, fmt.Errorf("invalid: set: unknown setting %q", name)
	}
	return build(value)
}

// counted reads an integer setting's text; the binding's kernel rule owns the range and the record.
func counted(name string, bind func(int32) Setting) func(string) (Setting, error) {
	return func(value string) (Setting, error) {
		count, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return Setting{}, fmt.Errorf("invalid: %s: expected an integer", name)
		}
		return bind(int32(count)), nil
	}
}

// wordSetting reads a setting whose value is its word; the binding's kernel rule refuses one the record or release
// does not permit.
func wordSetting(bind func(string) Setting) func(string) (Setting, error) {
	return func(value string) (Setting, error) { return bind(value), nil }
}

// listSetting reads a declaration list: names separated by commas, and an empty value clears the list.
func listSetting(bind func([]string) Setting) func(string) (Setting, error) {
	return func(value string) (Setting, error) { return bind(settingList(value)), nil }
}

// teamSetting is the one app-level change: it names no environment and reaches every one of the app's.
func teamSetting(value string) (Setting, error) {
	if value == "" {
		return Setting{}, fmt.Errorf("invalid: team: expected a team name")
	}
	return Setting{Name: "team", Team: value}, nil
}

// notModelled refuses a named setting v2 has no record field or document for.
func notModelled(name string) func(string) (Setting, error) {
	return func(string) (Setting, error) {
		return Setting{}, &Refusal{Subject: name, Reason: "not_modelled"}
	}
}

// settingList is a declaration list: names separated by commas, and an empty value clears the list.
func settingList(value string) []string {
	if value == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}
