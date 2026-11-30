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

// A typed binding and the `name=value` text that names it change the record the same way: one implementation, two
// readers, so the typed operation cannot say something the parser's spelling does not.
func TestTypedSettingsMatchTheParsedOnes(t *testing.T) {
	for _, test := range []struct {
		text  string
		typed Setting
	}{
		{"replicas=3", Replicas(3)},
		{"memoryMiB=512", Memory(512)},
		{"exposure=authenticated-web", Exposure("authenticated-web")},
		{"calls=demo-shop,demo-shopper", Calls([]string{"demo-shop", "demo-shopper"})},
		{"allows=team:demo,demo-shop", Allows([]string{"team:demo", "demo-shop"})},
		{"egress=api.example.com,*.github.com", Egress([]string{"api.example.com", "*.github.com"})},
	} {
		parsed, err := ParseSetting(test.text)
		if err != nil {
			t.Fatalf("%s: %v", test.text, err)
		}
		want, wantFiles, err := editWith(t, test.typed)
		if err != nil {
			t.Fatalf("%s typed: %v", test.text, err)
		}
		got, gotFiles, err := editWith(t, parsed)
		if err != nil {
			t.Fatalf("%s parsed: %v", test.text, err)
		}
		if got.Change != want.Change || !reflect.DeepEqual(got.After, want.After) ||
			!reflect.DeepEqual(got.Compilation, want.Compilation) {
			t.Errorf("%s: parsed and typed edit differently: after %+v / %+v", test.text, got.After, want.After)
		}
		if !reflect.DeepEqual(gotFiles.Contents, wantFiles.Contents) {
			t.Errorf("%s: parsed and typed wrote different files", test.text)
		}
	}
}

// A typed binding refuses exactly what its `name=value` text refuses, in the same words and without a write: the
// kernel rule is the only decision either of them makes.
func TestTypedSettingsRefuseAsTheParsedOnesDo(t *testing.T) {
	for _, test := range []struct {
		text  string
		typed Setting
	}{
		{"replicas=-1", Replicas(-1)},
		{"exposure=public", Exposure("public")},
		{"calls=", Calls(nil)},
		{"calls=demo-orders", Calls([]string{"demo-orders"})},
		{"subscriptions=demo-shop.order", Subscriptions([]string{"demo-shop.order"})},
		{"egress=", Egress(nil)},
		{"egress=not a host", Egress([]string{"not a host"})},
	} {
		parsed, err := ParseSetting(test.text)
		if err != nil {
			t.Fatalf("%s: %v", test.text, err)
		}
		_, typedFiles, typedErr := editWith(t, test.typed)
		_, parsedFiles, parsedErr := editWith(t, parsed)
		switch {
		case typedErr == nil || parsedErr == nil:
			t.Fatalf("%s: typed refused %v, parsed refused %v", test.text, typedErr, parsedErr)
		case typedErr.Error() != parsedErr.Error():
			t.Errorf("%s: typed refuses %q, parsed %q", test.text, typedErr, parsedErr)
		}
		if typedFiles.Writes != 0 || parsedFiles.Writes != 0 ||
			len(typedFiles.Contents) != 0 || len(parsedFiles.Contents) != 0 {
			t.Errorf("%s: a refused edit wrote something", test.text)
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
