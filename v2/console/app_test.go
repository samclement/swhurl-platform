package console_test

import (
	deliveryrules "github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"os"
	"slices"
	"testing"

	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/pages"
)

// The app page shows a HelmRelease's environment as the document states it: the map a rendered release holds and the
// list Kubernetes accepts, a plain value as itself and a reference by where it comes from.
func TestDesiredVariablesReadsBothForms(t *testing.T) {
	cases := []struct {
		name string
		env  string
		want []pages.NamedValue
	}{
		{"map", `{"PLAIN":"a","FROM_POD":{"valueFrom":{"fieldRef":{"fieldPath":"status.hostIP"}}},"FROM_SECRET":{"valueFrom":{"secretKeyRef":{"name":"s","key":"k"}}}}`,
			[]pages.NamedValue{{Name: "PLAIN", Value: "a"}, {Name: "FROM_POD", Value: "from the pod (status.hostIP)"},
				{Name: "FROM_SECRET", Value: "from a reference"}}},
		{"list", `[{"name":"PLAIN","value":"a"},{"name":"FROM_POD","valueFrom":{"fieldRef":{"fieldPath":"metadata.name"}}}]`,
			[]pages.NamedValue{{Name: "PLAIN", Value: "a"}, {Name: "FROM_POD", Value: "from the pod (metadata.name)"}}},
		{"empty", `{}`, []pages.NamedValue{}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			tree := map[string][]byte{pages.ConsoleAppsRoot + "/web/staging/helmrelease.json": []byte(
				`{"spec":{"values":{"controllers":{"main":{"containers":{"main":{"env":` + test.env + `}}}}}}}`)}
			found, known := console.DesiredVariables(tree, "web", "staging")
			if !known || len(found) != len(test.want) {
				t.Fatalf("found %v (known %v)", found, known)
			}
			for i := range test.want {
				if found[i] != test.want[i] {
					t.Fatalf("row %d = %+v, want %+v", i, found[i], test.want[i])
				}
			}
		})
	}
}

// The Scale form starts from the configuration the record states, and a record that is not there states nothing.
func TestSettings(t *testing.T) {
	tree := map[string][]byte{"v2-records/web/prod/instance.json": []byte(
		`{"schemaVersion":1,"application":"web","environment":"prod","configuration":{"replicas":3,"memoryMiB":256}}`)}
	settings := console.Settings(tree, "web", "prod")
	if settings["replicas"] != "3" || settings["memoryMiB"] != "256" {
		t.Fatalf("settings = %v", settings)
	}
	if none := console.Settings(tree, "web", "staging"); len(none) != 0 {
		t.Fatalf("an absent record states %v", none)
	}
}

// A promotion needs staging records; absent production is a creation, not a refusal.
func TestPromotionReviewNeedsStagingRecords(t *testing.T) {
	declared := &pages.Inventory{Artifact: pages.Artifact{Image: "ghcr.io/o/web", Digest: "sha256:a"}}
	row := func(env string, inventory *pages.Inventory, removed string) pages.AppRow {
		return pages.AppRow{Instance: pages.Instance{App: "web", Env: env}, Inventory: inventory, Removed: removed}
	}
	cases := []struct {
		name    string
		rows    []pages.AppRow
		problem string
	}{
		{"no staging records", []pages.AppRow{row("staging", nil, ""), row("prod", declared, "")},
			"its records are not in Git, so what it declares is unknown"},
		{"staging being removed", []pages.AppRow{row("staging", declared, "gone"), row("prod", declared, "")},
			"its records are not in Git, so what it declares is unknown"},
		{"no production", []pages.AppRow{row("staging", declared, "")},
			""},
		{"another app's production", []pages.AppRow{row("staging", declared, ""),
			{Instance: pages.Instance{App: "api", Env: "prod"}, Inventory: declared}},
			""},
		{"production being removed", []pages.AppRow{row("staging", declared, ""), row("prod", declared, "gone")}, ""},
		{"production without records", []pages.AppRow{row("staging", declared, ""), row("prod", nil, "")}, ""},
		{"both", []pages.AppRow{row("staging", declared, ""), row("prod", declared, "")}, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			review, problem := console.PromotionReview("web", test.rows, nil)
			if problem != test.problem {
				t.Fatalf("problem = %q, want %q", problem, test.problem)
			}
			if test.problem == "" && (review.App != "web" || review.Image != "ghcr.io/o/web@sha256:a") {
				t.Fatalf("review = %+v", review)
			}
			if test.problem == "" {
				if test.name == "both" {
					if review.Outcome != "same" || review.Previous != review.Image {
						t.Fatalf("same-image review = %+v", review)
					}
				} else if review.Outcome != "create" || review.Previous != "" {
					t.Fatalf("first production review = %+v", review)
				}
			}
		})
	}
}

func TestPromotionReviewCarriesProductionIdentityAndDeclaration(t *testing.T) {
	body, err := os.ReadFile("../testdata/prod.json")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := kernel.DecodeInstance(body)
	if err != nil {
		t.Fatal(err)
	}
	revision, err := instance.Revision()
	if err != nil {
		t.Fatal(err)
	}
	rows := []pages.AppRow{{Instance: pages.Instance{App: "demo-orders", Env: "staging"}, Inventory: &pages.Inventory{}},
		{Instance: pages.Instance{App: "demo-orders", Env: "prod"}, Inventory: &pages.Inventory{}}}
	tree := map[string][]byte{"v2-records/demo-orders/prod/instance.json": body}
	review, problem := console.PromotionReview("demo-orders", rows, tree)
	if problem != "" || review.TargetRevision != string(revision) {
		t.Fatalf("review=%+v problem=%s", review, problem)
	}
	if !slices.Contains(deliveryrules.PromoteDeclaration().Preconditions, review.VolumeSizeHelp) || review.VolumeSizeHelp == "" {
		t.Fatalf("volume size help is not the declaration: %q", review.VolumeSizeHelp)
	}
	tree["v2-records/demo-orders/prod/instance.json"] = []byte("broken")
	if _, problem := console.PromotionReview("demo-orders", rows, tree); problem == "" {
		t.Fatal("malformed production treated as absence")
	}
}
