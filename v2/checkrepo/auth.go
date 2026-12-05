package checkrepo

import "fmt"

// authMountsMatch keeps signing keys with the HelmRelease that mounts them, in folders that create Namespaces.
func authMountsMatch(path Path, documents []Document, namespaces []string) error {
	if len(namespaces) == 0 {
		return nil
	}
	maps, mounts := map[string]bool{}, map[string]bool{}
	for _, document := range documents {
		metadata, _ := document.Value["metadata"].(map[string]any)
		namespace, _ := metadata["namespace"].(string)
		if document.Kind == "ConfigMap" && document.Value["apiVersion"] == "v1" && document.Name == "swhurl-auth" {
			maps[namespace] = true
		}
		if mountsAuth(document) {
			mounts[namespace] = true
		}
	}
	for _, namespace := range namespaces {
		if maps[namespace] != mounts[namespace] {
			return &Finding{fmt.Sprintf("%s: ConfigMap %s/swhurl-auth must be present iff a HelmRelease in that namespace mounts it", path.Path, namespace)}
		}
	}
	return nil
}

// mountsAuth reads the app-template chart's ConfigMap persistence references.
func mountsAuth(document Document) bool {
	if document.Kind != "HelmRelease" || document.Value["apiVersion"] != "helm.toolkit.fluxcd.io/v2" {
		return false
	}
	spec, _ := document.Value["spec"].(map[string]any)
	values, _ := spec["values"].(map[string]any)
	persistence, _ := values["persistence"].(map[string]any)
	for _, value := range persistence {
		volume, _ := value.(map[string]any)
		if volume["type"] == "configMap" && volume["name"] == "swhurl-auth" {
			return true
		}
	}
	return false
}
