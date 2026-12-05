package checkrepo

import (
	"strings"
	"testing"
)

type listedNames struct{}

func (listedNames) Unlisted([]byte) []string { return nil }

func TestCheckKeepsPlatformDocumentsOutOfInstanceNamespaces(t *testing.T) {
	const namespaceFile = "v2-apps/instances/web/staging/namespace.json"
	const source = `{"apiVersion":"v1","kind":"Namespace","metadata":{"name":"web-staging"}}`
	for _, c := range []struct {
		name, file, namespace, source, problem string
	}{
		{"instance namespace", "platform/shared/object.json", "web-staging", source, "ConfigMap settings names instance namespace"},
		{"platform namespace", "platform/shared/object.json", "observability", source, ""},
		{"cluster scoped", "platform/shared/object.json", "", source, ""},
		{"instance document", "v2-apps/instances/web/staging/settings.json", "web-staging", source, ""},
		{"unrelated platform folder", "platform/shared-extra/object.json", "web-staging", source, ""},
		{"invalid namespace JSON", "platform/shared/object.json", "web-staging", `{`, namespaceFile},
		{"wrong namespace kind", "platform/shared/object.json", "web-staging", `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"web-staging"}}`, namespaceFile},
		{"missing namespace name", "platform/shared/object.json", "web-staging", `{"apiVersion":"v1","kind":"Namespace","metadata":{}}`, namespaceFile},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := Repository{
				Present: []string{namespaceFile, "clusters/home/platform.yaml", c.file,
					"clusters/home/flux-system/kustomization.yaml", "clusters/home/flux-system/sources/kustomization.yaml",
					"platform/shared/kustomization.yaml"},
				Text: map[string]string{namespaceFile: c.source},
				Manifests: map[string]Decoded{
					"clusters/home/flux-system/kustomizations.yaml": {},
					"clusters/home/platform.yaml": {Documents: []Document{{Kind: "Kustomization", Name: "platform-shared", Value: map[string]any{
						"apiVersion": "kustomize.toolkit.fluxcd.io/v1", "spec": map[string]any{"path": "./platform/shared"},
					}}}},
					c.file: {Documents: []Document{namespaceDocument("v1", "ConfigMap", "settings", c.namespace)}},
				},
			}
			var result *Result
			for _, item := range Check(r, listedNames{}).Results {
				if item.Check == renderPaths {
					result = &item
				}
			}
			if result == nil {
				t.Fatal("Check did not run the platform namespace law")
			}
			if c.problem == "" {
				if len(result.Problems) != 0 || result.Okay == "" {
					t.Fatalf("check = %+v", result)
				}
			} else if len(result.Problems) != 1 || !strings.Contains(result.Problems[0], c.problem) {
				t.Fatalf("check = %+v, want %q", result, c.problem)
			}
		})
	}
}
