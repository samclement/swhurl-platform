package checkrepo

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompleteRequiresAuthMountAndConfigMapTogether(t *testing.T) {
	ns := namespaceDocument("v1", "Namespace", "app-staging", "")
	cm := namespaceDocument("v1", "ConfigMap", "swhurl-auth", "app-staging")
	hr := func(namespace, kind, name string) Document {
		doc := namespaceDocument("helm.toolkit.fluxcd.io/v2", "HelmRelease", "app", namespace)
		doc.Value["spec"] = map[string]any{"values": map[string]any{"persistence": map[string]any{
			"keys": map[string]any{"type": kind, "name": name},
		}}}
		return doc
	}
	mount := hr("app-staging", "configMap", "swhurl-auth")
	for _, c := range []struct {
		name      string
		documents []Document
		problem   bool
	}{
		{"neither", []Document{ns}, false},
		{"both", []Document{ns, cm, mount}, false},
		{"namespace last", []Document{mount, cm, ns}, false},
		{"missing ConfigMap", []Document{ns, mount}, true},
		{"unmounted ConfigMap", []Document{ns, cm}, true},
		{"wrong namespace", []Document{ns, cm, namespaceDocument("v1", "Namespace", "app-prod", ""), hr("app-prod", "configMap", "swhurl-auth")}, true},
		{"wrong type", []Document{ns, cm, hr("app-staging", "secret", "swhurl-auth")}, true},
		{"other ConfigMap", []Document{ns, hr("app-staging", "configMap", "settings")}, false},
		{"legacy platform folder", []Document{cm}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := append([]Document(nil), c.documents...)
			err := Complete(Path{Path: "instances/app/staging"}, c.documents)
			if c.problem {
				if err == nil || !strings.Contains(err.Error(), "instances/app/staging:") || !strings.Contains(err.Error(), "swhurl-auth") {
					t.Fatalf("Complete = %v, want an auth finding with path", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, c.documents) {
				t.Fatal("Complete changed document order or values")
			}
		})
	}
}
