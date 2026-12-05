package checkrepo

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func namespaceDocument(version, kind, name, namespace string) Document {
	return Document{Kind: kind, Name: name, Value: map[string]any{
		"apiVersion": version, "kind": kind, "metadata": map[string]any{"name": name, "namespace": namespace},
	}}
}

func TestCompleteKeepsDocumentsWithTheirFoldersNamespaces(t *testing.T) {
	ns := namespaceDocument("v1", "Namespace", "app-staging", "")
	other := namespaceDocument("v1", "Namespace", "app-prod", "")
	local := namespaceDocument("v1", "ConfigMap", "settings", "app-staging")
	foreign := namespaceDocument("v1", "ConfigMap", "settings", "flux-system")
	for _, c := range []struct {
		name      string
		documents []Document
		problem   bool
	}{
		{"empty folder", nil, false},
		{"no namespace created", []Document{foreign}, false},
		{"namespace first as kustomize renders", []Document{ns, local}, false},
		{"namespace last", []Document{local, ns}, false},
		{"missing namespace", []Document{ns, namespaceDocument("v1", "ConfigMap", "settings", "")}, false},
		{"cluster scoped", []Document{ns, namespaceDocument("rbac.authorization.k8s.io/v1", "ClusterRole", "role", "")}, false},
		{"multiple namespaces", []Document{ns, other, namespaceDocument("v1", "ConfigMap", "settings", "app-prod")}, false},
		{"foreign namespace after namespace", []Document{ns, foreign}, true},
		{"foreign namespace before namespace", []Document{foreign, ns}, true},
		{"another instance namespace", []Document{ns, namespaceDocument("v1", "Secret", "secret", "app-prod")}, true},
		{"image repository", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io/v1", "ImageRepository", "app", "flux-system")}, false},
		{"image policy", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io/v1beta2", "ImagePolicy", "app", "flux-system")}, false},
		{"image object local", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io/v1", "ImagePolicy", "app", "app-staging")}, false},
		{"image object wrong namespace", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io/v1", "ImagePolicy", "app", "other")}, true},
		{"image object wrong group", []Document{ns, namespaceDocument("example.com/v1", "ImagePolicy", "app", "flux-system")}, true},
		{"image object group prefix", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io.example.com/v1", "ImagePolicy", "app", "flux-system")}, true},
		{"other image kind", []Document{ns, namespaceDocument("image.toolkit.fluxcd.io/v1", "ImageUpdateAutomation", "app", "flux-system")}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := append([]Document(nil), c.documents...)
			err := Complete(Path{Path: "instances/app/staging"}, c.documents)
			if c.problem {
				var finding *Finding
				if !errors.As(err, &finding) || !strings.Contains(err.Error(), "instances/app/staging:") || !strings.Contains(err.Error(), "outside the folder's Namespaces") {
					t.Fatalf("Complete = %v, want a namespace finding with path", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(c.documents, before) {
				t.Fatal("Complete changed document order or values")
			}
		})
	}
}
