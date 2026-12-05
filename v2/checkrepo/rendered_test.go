package checkrepo_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/git"
	"github.com/samclement/swhurl-platform/v2/adapters/git/gittest"
	"github.com/samclement/swhurl-platform/v2/adapters/manifests"
	"github.com/samclement/swhurl-platform/v2/checkrepo"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

func TestRenderPathChecksNamespacesWithoutReorderingOutput(t *testing.T) {
	reader := gittest.New("/repo", git.Checkout{Present: []string{
		"clusters/home/flux-system/kustomizations.yaml", "clusters/home/flux-system/kustomization.yaml",
		"clusters/home/flux-system/sources/kustomization.yaml", "instances/app/staging/kustomization.yaml",
	}})
	read := func(path string) ([]byte, error) {
		if path != "clusters/home/flux-system/kustomizations.yaml" {
			return nil, fs.ErrNotExist
		}
		return []byte("apiVersion: kustomize.toolkit.fluxcd.io/v1\nkind: Kustomization\nmetadata: {name: app-staging}\nspec: {path: ./instances/app/staging}\n"), nil
	}
	rendered := "apiVersion: v1\nkind: Namespace\nmetadata: {name: app-staging}\n---\napiVersion: v1\nkind: ConfigMap\nmetadata: {name: settings, namespace: app-staging}\n"
	got, err := orchestration.RenderPath("/repo", reader, manifests.YAML{}, read, "instances/app/staging", []byte(rendered))
	if err != nil || got != rendered {
		t.Fatalf("RenderPath = %q, %v; want unchanged kustomize output", got, err)
	}
	foreign := strings.Replace(rendered, "namespace: app-staging", "namespace: flux-system", 1)
	got, err = orchestration.RenderPath("/repo", reader, manifests.YAML{}, read, "instances/app/staging", []byte(foreign))
	var finding *checkrepo.Finding
	if got != "" || !errors.As(err, &finding) || !strings.Contains(err.Error(), "ConfigMap settings") || !strings.Contains(err.Error(), "flux-system") {
		t.Fatalf("foreign namespace: %q, %v; want a namespace finding and no output", got, err)
	}
	mount := "apiVersion: helm.toolkit.fluxcd.io/v2\nkind: HelmRelease\nmetadata: {name: app, namespace: app-staging}\nspec:\n  values:\n    persistence:\n      auth: {type: configMap, name: swhurl-auth}\n"
	callee := rendered + "---\n" + mount
	got, err = orchestration.RenderPath("/repo", reader, manifests.YAML{}, read, "instances/app/staging", []byte(callee))
	if got != "" || !errors.As(err, &finding) || !strings.Contains(err.Error(), "swhurl-auth") {
		t.Fatalf("missing auth: %q, %v; want an auth finding and no output", got, err)
	}
	callee += "---\napiVersion: v1\nkind: ConfigMap\nmetadata: {name: swhurl-auth, namespace: app-staging}\n"
	got, err = orchestration.RenderPath("/repo", reader, manifests.YAML{}, read, "instances/app/staging", []byte(callee))
	if got != callee || err != nil {
		t.Fatalf("callee: %q, %v; want unchanged kustomize output", got, err)
	}

}
