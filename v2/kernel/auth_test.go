package kernel

import (
	"slices"
	"testing"
)

func TestInstanceAuthMatchesItsMount(t *testing.T) {
	for _, role := range []string{"unconnected", "caller", "callee", "both"} {
		t.Run(role, func(t *testing.T) {
			instance, workload := previewFacts()
			if role == "caller" || role == "both" {
				instance.Calls = []Call{{Callee: "billing", Port: 8080}}
			}
			callee := role == "callee" || role == "both"
			if callee {
				instance.Callers = []string{"billing"}
			}
			p := profile(t)
			rendered, err := RenderInstance(instance, workload, p)
			if err != nil {
				t.Fatal(err)
			}
			folder := InstanceFolder(instance.Application, instance.Environment, p)
			found := false
			for _, file := range rendered.Files {
				if file.Path == folder+"/auth.json" {
					found = true
				}
			}
			values := documentOf(t, rendered, "helmrelease.json")["spec"].(map[string]any)["values"].(map[string]any)
			_, mounted := values["persistence"].(map[string]any)["auth"]
			claim := Claim{Object{"", "ConfigMap", namespaceName(instance), "swhurl-auth"}, owner(instance)}
			if found != callee || mounted != callee || slices.Contains(rendered.Inventory, claim) != callee {
				t.Fatalf("callee=%v file=%v mounted=%v inventory=%v", callee, found, mounted, rendered.Inventory)
			}
			if !callee {
				return
			}
			document := documentOf(t, rendered, "auth.json")
			meta := document["metadata"].(map[string]any)
			data := document["data"].(map[string]any)
			if document["kind"] != "ConfigMap" || meta["name"] != "swhurl-auth" || meta["namespace"] != namespaceName(instance) ||
				data["SWHURL_AUTH_ISSUER"] != p.Auth.Issuer || data["SWHURL_AUTH_KEYS"] != p.Auth.Keys {
				t.Fatalf("auth ConfigMap: %v", document)
			}
			listed := documentOf(t, rendered, "kustomization.yaml")["resources"].([]any)
			if !slices.Contains(listed, any("auth.json")) {
				t.Fatalf("auth.json is not listed: %v", listed)
			}
		})
	}
}
