package apps

import (
	"reflect"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
)

// editWith runs one setting as a command does: the change it names, applied to the staging fixture through Edit.
func editWith(t *testing.T, setting Setting) (Edition, *filestest.Fake, error) {
	t.Helper()
	writer := filestest.New()
	result, err := Edit(editable(t, setting), t.TempDir(), writer)
	return result, writer, err
}

// Every binding refuses what its kernel rule refuses, in the rule's words and without a write.
func TestTypedSettingsRefuseThroughTheKernel(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting Setting
	}{
		{"replicas=-1", Replicas(-1)},
		{"exposure=public", Exposure("public")},
		{"calls=", Calls(nil)},
		{"calls=demo-orders", Calls([]string{"demo-orders"})},
		{"subscriptions=demo-shop.order", Subscriptions([]string{"demo-shop.order"})},
		{"egress=", Egress(nil)},
		{"egress=not a host", Egress([]string{"not a host"})},
	} {
		_, writer, err := editWith(t, test.setting)
		if err == nil {
			t.Fatalf("%s: the binding accepted it", test.name)
		}
		if writer.Writes != 0 || len(writer.Contents) != 0 {
			t.Errorf("%s: a refused edit wrote something", test.name)
		}
	}
}

// A whole-list binding reads the caller's list and leaves it as it was, and the record owns its own copy: a caller
// that reuses or changes its list cannot change what the setting said.
func TestTypedListsAreNotTheCallers(t *testing.T) {
	calls := []string{"demo-shop", "demo-shopper"}
	result, _, err := editWith(t, Calls(calls))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"demo-shop", "demo-shopper"}) {
		t.Fatalf("the binding changed the caller's list: %v", calls)
	}
	result.After.Calls[0] = "changed"
	if calls[0] != "demo-shop" {
		t.Errorf("the record shares the caller's list: %v", calls)
	}
}
