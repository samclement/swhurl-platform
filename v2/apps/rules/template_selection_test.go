package rules

import (
	"os"
	"strings"
	"testing"
)

func TestTemplateSelectionUsesTheCatalogueForRenderAndProvenance(t *testing.T) {
	document, err := os.ReadFile("../../contract/stacks.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct{ kind, stack, chosen, values string }{
		{"web-app", "typescript", "typescript", "web sqlite openapi vite"},
		{"api", "", "typescript", "web sqlite openapi none"},
		{"worker", "typescript", "typescript", "worker none none none"},
		{"api", "kotlin", "kotlin", "web sqlite openapi none"},
		{"worker", "kotlin", "kotlin", "worker none none none"},
	} {
		t.Run(row.chosen+"/"+row.kind, func(t *testing.T) {
			selected, err := SelectTemplate(document, row.kind, row.stack, " notes ", "")
			if err != nil || selected.Stack != row.chosen || selected.AppName() != "notes" {
				t.Fatalf("unexpected selection: %+v, %v", selected, err)
			}
			source := []TemplateFile{{Path: "options.tmpl", Data: []byte("[[ .Kind ]] [[ .Database ]] [[ .API ]] [[ .Frontend ]]")}}
			rendered, err := selected.Render(source)
			if err != nil || len(rendered) != 1 || string(rendered[0].Data) != row.values {
				t.Fatalf("unexpected render: %+v, %v", rendered, err)
			}
			file, err := selected.ProvenanceFile(selected.Revision)
			values := strings.Fields(row.values)
			want := "_commit: " + selected.Revision + "\nkind: " + values[0] + "\ndatabase: " + values[1] +
				"\napi: " + values[2] + "\nfrontend: " + values[3] + "\n"
			if err != nil || file.Path != ".copier-answers.yml" || file.Executable || string(file.Data) != want {
				t.Fatalf("unexpected provenance: %q, %+v, %v", file.Data, file, err)
			}
		})
	}
}
