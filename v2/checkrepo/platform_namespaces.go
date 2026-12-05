package checkrepo

import (
	"encoding/json"
	"fmt"
	"slices"
)

// platformNamespaceProblems keeps platform units from owning documents in an instance's namespace.
func platformNamespaceProblems(r Repository, units []unit) []string {
	namespaces, problems := instanceNamespaces(r)
	files := slices.Clone(r.Present)
	slices.Sort(files)
	for _, u := range units {
		path, problem := renderPath(u)
		if problem != "" || !under(path, "platform") {
			continue
		}
		for _, file := range files {
			if !under(file, path) {
				continue
			}
			for _, document := range r.Manifests[file].Documents {
				metadata, _ := document.Value["metadata"].(map[string]any)
				namespace, _ := metadata["namespace"].(string)
				if namespaces[namespace] {
					problems = append(problems, fmt.Sprintf("%s: platform unit %s document %s %s names instance namespace %q",
						file, u.name, document.Kind, document.Name, namespace))
				}
			}
		}
	}
	return problems
}

func instanceNamespaces(r Repository) (map[string]bool, []string) {
	var problems []string
	namespaces := map[string]bool{}
	for _, file := range sortedText(r, func(file string) bool { return under(file, compiled) && baseName(file) == "namespace.json" }) {
		var document struct {
			APIVersion string                `json:"apiVersion"`
			Kind       string                `json:"kind"`
			Metadata   struct{ Name string } `json:"metadata"`
		}
		if err := json.Unmarshal([]byte(r.Text[file]), &document); err != nil || document.APIVersion != "v1" || document.Kind != "Namespace" || document.Metadata.Name == "" {
			problems = append(problems, file+": expected a v1 Namespace with metadata.name")
			continue
		}
		namespaces[document.Metadata.Name] = true
	}
	return namespaces, problems
}
