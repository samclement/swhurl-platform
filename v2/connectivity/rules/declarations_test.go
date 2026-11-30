package rules_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// A declaration change is a delta on the record's own list: what the record keeps, then what was asked for. A list the
// change leaves as it is is absent from the result, and a change that alters no list is refused whole.
func TestConnectIsADelta(t *testing.T) {
	current := kernel.InstanceSpec{Calls: []string{"orders"}, Events: kernel.Events{Subscriptions: []string{"orders.shipped"}}}
	for _, scenario := range []struct {
		name                                               string
		calls, subscriptions, dropCalls, dropSubscriptions []string
		want                                               rules.Connections
		refused                                            string
	}{
		{name: "add a call", calls: []string{"billing"},
			want: rules.Connections{
				Calls:         rules.Declaration{Values: []string{"orders", "billing"}, Changed: true},
				Subscriptions: rules.Declaration{Values: []string{"orders.shipped"}},
			}},
		{name: "add a subscription", subscriptions: []string{"billing.charged"},
			want: rules.Connections{
				Calls:         rules.Declaration{Values: []string{"orders"}},
				Subscriptions: rules.Declaration{Values: []string{"orders.shipped", "billing.charged"}, Changed: true},
			}},
		{name: "drop a call and add one", calls: []string{"billing"}, dropCalls: []string{"orders"},
			want: rules.Connections{
				Calls:         rules.Declaration{Values: []string{"billing"}, Changed: true},
				Subscriptions: rules.Declaration{Values: []string{"orders.shipped"}},
			}},
		{name: "drop everything", dropCalls: []string{"orders"}, dropSubscriptions: []string{"orders.shipped"},
			want: rules.Connections{Calls: rules.Declaration{Changed: true}, Subscriptions: rules.Declaration{Changed: true}}},
		{name: "an unchanged call beside a changed subscription", calls: []string{"orders"},
			subscriptions: []string{"billing.charged"},
			want: rules.Connections{
				Calls:         rules.Declaration{Values: []string{"orders"}},
				Subscriptions: rules.Declaration{Values: []string{"orders.shipped", "billing.charged"}, Changed: true},
			}},
		{name: "an unchanged subscription beside a changed call", calls: []string{"billing"},
			subscriptions: []string{"orders.shipped"},
			want: rules.Connections{
				Calls:         rules.Declaration{Values: []string{"orders", "billing"}, Changed: true},
				Subscriptions: rules.Declaration{Values: []string{"orders.shipped"}},
			}},
		{name: "a call that is already stated", calls: []string{"orders"},
			refused: "nothing_changed: calls already states exactly that"},
		{name: "a subscription that is already stated", subscriptions: []string{"orders.shipped"},
			refused: "nothing_changed: subscriptions already states exactly that"},
		{name: "both lists already stated", calls: []string{"orders"}, subscriptions: []string{"orders.shipped"},
			refused: "nothing_changed: calls already states exactly that"},
		{name: "nothing asked for", refused: "nothing_changed: nothing to change"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			got, err := rules.Connect(current, scenario.calls, scenario.subscriptions, scenario.dropCalls,
				scenario.dropSubscriptions)
			if scenario.refused != "" {
				if err == nil || err.Error() != "refused: change: "+scenario.refused {
					t.Fatalf("err = %v, want %s", err, scenario.refused)
				}
				if !reflect.DeepEqual(got, rules.Connections{}) {
					t.Errorf("a refused change states %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, scenario.want) {
				t.Errorf("change = %+v, want %+v", got, scenario.want)
			}
		})
	}
}

// A connect with nothing to remove or add is refused before a command runs, and so is an empty change.
func TestConnectRefusesNoChange(t *testing.T) {
	current := kernel.InstanceSpec{Calls: []string{"orders"}}
	if _, err := rules.Connect(current, []string{"orders"}, nil, nil, nil); err == nil {
		t.Error("a change that alters no list was not refused")
	}
}

// Who may call an instance keeps the grants the record already states, and a change that alters none is refused.
func TestAllowIsADelta(t *testing.T) {
	current := kernel.InstanceSpec{Allows: []string{"web", "team:payments"}}
	for _, scenario := range []struct {
		name              string
		allows, disallows []string
		want              rules.Declaration
		refused           string
	}{
		{name: "add and remove", allows: []string{"billing"}, disallows: []string{"web"},
			want: rules.Declaration{Values: []string{"team:payments", "billing"}, Changed: true}},
		{name: "remove every grant", disallows: []string{"web", "team:payments"},
			want: rules.Declaration{Changed: true}},
		{name: "an addition beside its own removal", allows: []string{"billing"}, disallows: []string{"billing"},
			want: rules.Declaration{Values: []string{"web", "team:payments", "billing"}, Changed: true}},
		{name: "an addition beside an absent removal", allows: []string{"billing"}, disallows: []string{"absent"},
			want: rules.Declaration{Values: []string{"web", "team:payments", "billing"}, Changed: true}},
		{name: "a duplicate addition beside a real one", allows: []string{"web", "billing", "web"},
			want: rules.Declaration{Values: []string{"web", "team:payments", "billing"}, Changed: true}},
		{name: "a removal the record does not state", disallows: []string{"billing"},
			refused: "nothing_changed: allows already states exactly that"},
		{name: "an addition already present", allows: []string{"web"},
			refused: "nothing_changed: allows already states exactly that"},
		{name: "nothing asked for", refused: "nothing_changed: nothing to change"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			got, err := rules.Allow(current, scenario.allows, scenario.disallows)
			if scenario.refused != "" {
				if err == nil || err.Error() != "refused: change: "+scenario.refused {
					t.Fatalf("err = %v, want %s", err, scenario.refused)
				}
				if !reflect.DeepEqual(got, rules.Declaration{}) {
					t.Errorf("a refused change states %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, scenario.want) {
				t.Errorf("change = %+v, want %+v", got, scenario.want)
			}
		})
	}
}

// Declaration deltas preserve the record's order, deduplicate additions, apply removals before additions, and leave
// the caller's lists as they were.
func TestDeclarationChangesMerge(t *testing.T) {
	for _, scenario := range []struct {
		name                 string
		current, adds, drops []string
		want                 []string
		refused              bool
	}{
		{name: "keep order and existing additions", current: []string{"b", "a", "c"}, adds: []string{"d", "a", "d"}, drops: []string{"c"}, want: []string{"b", "a", "d"}},
		{name: "first declaration", adds: []string{"a", "a"}, want: []string{"a"}},
		{name: "remove every declaration", current: []string{"a", "b"}, drops: []string{"a", "b"}},
		{name: "remove absent declaration", current: []string{"a"}, drops: []string{"b"}, refused: true},
		{name: "remove from empty list", drops: []string{"a"}, refused: true},
		{name: "remove absent beside an addition", current: []string{"a"}, adds: []string{"b"}, drops: []string{"c"}, want: []string{"a", "b"}},
		{name: "existing addition changes nothing", current: []string{"b", "a"}, adds: []string{"a"}, refused: true},
		{name: "addition wins over removal", current: []string{"a", "b"}, adds: []string{"a"}, drops: []string{"a"}, want: []string{"b", "a"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			beforeCurrent := append([]string(nil), scenario.current...)
			beforeAdds := append([]string(nil), scenario.adds...)
			beforeDrops := append([]string(nil), scenario.drops...)
			got, err := rules.Connect(kernel.InstanceSpec{Calls: scenario.current}, scenario.adds, nil, scenario.drops, nil)
			if (err != nil) != scenario.refused {
				t.Fatalf("change = %+v, error = %v, want refused = %v", got, err, scenario.refused)
			}
			if !reflect.DeepEqual(got.Calls.Values, scenario.want) {
				t.Errorf("values = %v, want %v", got.Calls.Values, scenario.want)
			}
			if !reflect.DeepEqual(scenario.current, beforeCurrent) || !reflect.DeepEqual(scenario.adds, beforeAdds) ||
				!reflect.DeepEqual(scenario.drops, beforeDrops) {
				t.Errorf("the change altered its caller's lists: %v %v %v", scenario.current, scenario.adds, scenario.drops)
			}
		})
	}
}

// A change of one list leaves the other list as the record states it, so a compound request omits the list that would
// not move.
func TestAnUnchangedListStaysOutOfADelta(t *testing.T) {
	current := kernel.InstanceSpec{Calls: []string{"b", "a"}}
	got, err := rules.Connect(current, nil, []string{"orders.shipped"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Calls.Changed || !reflect.DeepEqual(got.Calls.Values, []string{"b", "a"}) {
		t.Errorf("an untouched calls list = %+v", got.Calls)
	}
	if !got.Subscriptions.Changed || !reflect.DeepEqual(got.Subscriptions.Values, []string{"orders.shipped"}) {
		t.Errorf("the subscriptions list = %+v", got.Subscriptions)
	}
}

// The result owns its own list: a caller or a later change cannot alter the record through it.
func TestADeclarationDoesNotShareTheCallersList(t *testing.T) {
	calls := []string{"a", "b"}
	got, err := rules.Connect(kernel.InstanceSpec{}, calls, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got.Calls.Values[0] = "changed"
	if !reflect.DeepEqual(calls, []string{"a", "b"}) {
		t.Errorf("the change shares its caller's list: %v", calls)
	}
	if joined := strings.Join(got.Calls.Values, ","); joined != "changed,b" {
		t.Errorf("the result is %q", joined)
	}
}
