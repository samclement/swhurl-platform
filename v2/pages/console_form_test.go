package pages_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/pages"
)

// count is a whole number a form stated, which nil in ConsoleFormFlags tells apart from one it left empty.
func count(value int32) *int32 { return &value }

// form is a posted form: one value per field, unless a field holds a list.
func form(values map[string]string) map[string][]string {
	found := make(map[string][]string, len(values))
	for name, value := range values {
		found[name] = strings.Split(value, "\u0000")
		if value == "" {
			found[name] = []string{""}
		}
	}
	return found
}

// TestConsoleFormChange keeps each app form's flags and its refusals: the console decides these before a job starts, so
// the words are its own, and a value v2 would refuse is never reached.
func TestConsoleFormChange(t *testing.T) {
	declared := &pages.Inventory{Team: "shop", Allows: []string{"demo-api", "team:shop"}}
	teams := map[string]pages.TeamInfo{"shop": {}, "ops": {}}
	cases := []struct {
		name, operation string
		fields          map[string][]string
		want            pages.ConsoleFormFlags
		problem         string
	}{
		{name: "replicas and memory", operation: "scale", fields: form(map[string]string{"replicas": "3", "memory": "256Mi"}),
			want: pages.ConsoleFormFlags{Settings: []string{"replicas=3", "memoryMiB=256"}, Replicas: count(3), MemoryMiB: count(256)}},
		{name: "memory without Mi", operation: "scale", fields: form(map[string]string{"memory": "512"}),
			want: pages.ConsoleFormFlags{Settings: []string{"memoryMiB=512"}, MemoryMiB: count(512)}},
		{name: "a stated zero is not an omitted field", operation: "scale", fields: form(map[string]string{"replicas": "0"}),
			want: pages.ConsoleFormFlags{Settings: []string{"replicas=0"}, Replicas: count(0)}},
		{name: "an omitted field states nothing", operation: "scale", fields: form(map[string]string{"replicas": "2", "memory": ""}),
			want: pages.ConsoleFormFlags{Settings: []string{"replicas=2"}, Replicas: count(2)}},
		{name: "replicas not a number", operation: "scale", fields: form(map[string]string{"replicas": "3x"}),
			problem: "Replicas '3x' is not a whole number"},
		{name: "memory not a number", operation: "scale", fields: form(map[string]string{"memory": "lots"}),
			problem: "Memory 'lots' is not a whole number of MiB, such as 256 or 256Mi"},
		{name: "cpu is not modelled", operation: "scale", fields: form(map[string]string{"replicas": "1", "cpu": "100m"}),
			problem: "v2 does not model CPU requests or memory limits: change replicas and memory only"},
		{name: "versioned selector is not a form operation", operation: "v2-scale", fields: form(map[string]string{"replicas": "3"}), problem: "no such change"},
		{name: "unknown selector", operation: "missing", fields: form(map[string]string{}), problem: "no such change"},
		{name: "an empty scale", operation: "scale", fields: form(map[string]string{}), problem: "change replicas or memory"},
		{name: "signed out", operation: "expose", fields: form(map[string]string{"exposure": "private"}),
			want: pages.ConsoleFormFlags{Settings: []string{"exposure=private"}, Exposure: "private"}},
		{name: "no such exposure", operation: "expose", fields: form(map[string]string{"exposure": "wide-open"}),
			problem: "exposure must be one of private, authenticated-web, public"},
		{name: "a host is derived", operation: "expose", fields: form(map[string]string{"exposure": "private", "host": "x.example.com"}),
			problem: "v2 derives the address from the app name and the exposure: it does not model a host"},
		{name: "connections", operation: "connect", fields: form(map[string]string{"calls": "demo-api,other", "subscribe": "demo-api.order"}),
			want: pages.ConsoleFormFlags{Calls: []string{"demo-api", "other"}, Subscriptions: []string{"demo-api.order"}}},
		{name: "a bad call", operation: "connect", fields: form(map[string]string{"calls": "Demo"}),
			problem: "Demo: a call names an app, a subscription <app>.<event>"},
		{name: "nothing to connect", operation: "connect", fields: form(map[string]string{}),
			problem: "choose an app to call or an event to receive"},
		{name: "drop a call", operation: "disconnect", fields: form(map[string]string{"role": "calls", "app": "demo-api"}),
			want: pages.ConsoleFormFlags{DropCalls: []string{"demo-api"}}},
		{name: "drop a subscription", operation: "disconnect", fields: form(map[string]string{"role": "subscribes", "app": "demo-api", "event": "order"}),
			want: pages.ConsoleFormFlags{DropSubscriptions: []string{"demo-api.order"}}},
		{name: "a publication is not a connection", operation: "disconnect", fields: form(map[string]string{"role": "publishes"}),
			problem: "publications come from the release: v2 does not remove one on the platform"},
		{name: "nor is an egress grant", operation: "disconnect", fields: form(map[string]string{"role": "reaches"}),
			problem: "an egress grant is added and dropped with swhurl-v2 app egress, so this cannot be removed here"},
		{name: "allow and disallow", operation: "allow", fields: form(map[string]string{"add": "other", "remove": "team:shop"}),
			want: pages.ConsoleFormFlags{Allows: []string{"other"}, Disallows: []string{"team:shop"}}},
		{name: "nothing allowed", operation: "allow", fields: form(map[string]string{}),
			problem: "name an app or team:<team> to allow or stop allowing"},
		{name: "stopping a caller that is not allowed", operation: "allow", fields: form(map[string]string{"remove": "other"}),
			problem: "that changes nothing: name an app or team:<team> to allow or stop allowing"},
		{name: "a registered team", operation: "team", fields: form(map[string]string{"team": "ops"}),
			want: pages.ConsoleFormFlags{Settings: []string{"team=ops"}, Team: "ops"}},
		{name: "an unregistered team", operation: "team", fields: form(map[string]string{"team": "nobody"}),
			problem: "choose a registered team: one of ops, shop"},
		{name: "the team it has", operation: "team", fields: form(map[string]string{"team": "shop"}),
			problem: "demo already belongs to shop: that changes nothing"},
		{name: "a team name that is not one", operation: "team", fields: form(map[string]string{"team": "Sh op"}),
			problem: "choose the team that owns the app"},
		{name: "removal needs nothing", operation: "remove", fields: form(map[string]string{})},
		{name: "a promotion needs the image reviewed", operation: "promote", fields: form(map[string]string{}),
			problem: "refresh the staging app page and review the image before promotion"},
		{name: "a promotion", operation: "promote", fields: form(map[string]string{"image": "ghcr.io/x/y:1-abcdefg@sha256:abc", "target-revision": ""}), want: pages.ConsoleFormFlags{TargetRevision: new(string)}},
		{name: "a new team", operation: "team-add", fields: form(map[string]string{"description": "  The   shop  team "}),
			want: pages.ConsoleFormFlags{Description: "The shop team"}},
		{name: "a renamed team", operation: "team-edit", fields: form(map[string]string{"rename": "store"}),
			want: pages.ConsoleFormFlags{Rename: "store"}},
		{name: "the same name is no rename", operation: "team-edit", fields: form(map[string]string{"rename": "demo"}),
			want: pages.ConsoleFormFlags{}},
		{name: "a new name that is not one", operation: "team-edit", fields: form(map[string]string{"rename": "St ore"}),
			problem: "new name: lowercase letters, digits and hyphens, at most 40 characters"},
		{name: "a channel", operation: "team-channel-set", fields: form(map[string]string{"transport": "", "address": " https://ntfy.sh/x "}),
			want: pages.ConsoleFormFlags{Transport: "ntfy", Address: "https://ntfy.sh/x"}},
		{name: "a channel removed", operation: "team-channel-remove", fields: form(map[string]string{})},
		{name: "a team removed", operation: "team-remove", fields: form(map[string]string{})},
	}
	for _, one := range cases {
		t.Run(one.name, func(t *testing.T) {
			found, err := pages.ConsoleFormChange(one.operation, "demo", one.fields, declared, teams)
			if one.problem != "" {
				if err == nil || err.Error() != one.problem {
					t.Fatalf("refusal = %v, want %q", err, one.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(found, one.want) {
				t.Fatalf("flags = %+v, want %+v", found, one.want)
			}
		})
	}
}

func TestPromotionFormCarriesReviewedTargetAndVolumeSize(t *testing.T) {
	for _, size := range []string{"", "1", "2048", "2147483647", "0", "-1", "2147483648", "bad"} {
		t.Run("size="+size, func(t *testing.T) {
			fields := form(map[string]string{"image": "reviewed", "target-revision": "revision", "volume-size": size})
			got, err := pages.ConsoleFormChange("promote", "web", fields, nil, nil)
			valid := size == "" || size == "1" || size == "2048" || size == "2147483647"
			if !valid {
				if err == nil || !strings.Contains(err.Error(), "volume-size") {
					t.Fatalf("got %+v, %v", got, err)
				}
				return
			}
			if err != nil || got.VolumeSize != size || got.TargetRevision == nil || *got.TargetRevision != "revision" {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
	for _, target := range [][]string{nil, {}, {"one", "two"}} {
		fields := form(map[string]string{"image": "reviewed"})
		if target != nil {
			fields["target-revision"] = target
		}
		if _, err := pages.ConsoleFormChange("promote", "web", fields, nil, nil); err == nil {
			t.Fatalf("accepted target %v", target)
		}
	}
}
