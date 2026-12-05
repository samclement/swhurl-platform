package rules

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

func TestProductionFactsCoverage(t *testing.T) {
	want := map[string]bool{}
	var leaves func(string, reflect.Type)
	leaves = func(path string, typ reflect.Type) {
		if typ.Kind() != reflect.Struct || typ.NumField() == 0 {
			want[path] = true
			return
		}
		for field := range typ.Fields() {
			name := strings.Split(field.Tag.Get("json"), ",")[0]
			if name == "" || name == "-" {
				t.Fatalf("record field %s needs an explicit JSON name", field.Name)
			}
			leaves(path+"."+name, field.Type)
		}
	}
	leaves("instance", reflect.TypeFor[kernel.InstanceSpec]())
	leaves("release", reflect.TypeFor[kernel.ReleaseBundle]())
	seen := map[string]bool{}
	for _, row := range ProductionFacts {
		path := row.Record + "." + row.Field
		if !want[path] || seen[path] || row.First == "" || row.Existing == "" {
			t.Errorf("unknown, duplicate or incomplete row: %+v", row)
		}
		seen[path] = true
	}
	for path := range want {
		if !seen[path] {
			t.Errorf("unclassified JSON leaf: %s", path)
		}
	}

}

// factValue follows JSON names so adding a leaf requires a table row and a behavioural specimen.
func factValue(t *testing.T, record any, path string) reflect.Value {
	t.Helper()
	value := reflect.ValueOf(record).Elem()
	for _, name := range strings.Split(path, ".") {
		found := false
		for field := range value.Type().Fields() {
			if strings.Split(field.Tag.Get("json"), ",")[0] == name {
				value, found = value.FieldByIndex(field.Index), true
				break
			}
		}
		if !found {
			t.Fatalf("no JSON field %s in %s", name, path)
		}
	}
	return value
}

func TestProductionFactsInstanceBehavior(t *testing.T) {
	for _, row := range ProductionFacts {
		if row.Record != "instance" {
			continue
		}
		t.Run(row.Field, func(t *testing.T) {
			staging, prod, current, candidate := promoteFixture(t)
			// schemaVersion has only version 1; application must match on both sides.
			// Bindings has no supported members, so its only constructible value is empty.
			specimens := map[string][2]any{
				"schemaVersion":           {int32(1), int32(1)},
				"application":             {"demo-orders", "demo-orders"},
				"environment":             {"staging", "prod"},
				"release":                 {staging.Release, prod.Release},
				"configuration.replicas":  {int32(2), int32(1)},
				"configuration.memoryMiB": {int32(128), int32(512)},
				"grants.exposure":         {"authenticated-web", "private"},
				"grants.egress":           {[]string{"staging.example.com"}, []string{"prod.example.com"}},
				"bindings":                {kernel.Bindings{}, kernel.Bindings{}},
				"storage.sizeMiB":         {int32(1024), int32(2048)},
				"storage.claimName":       {"staging-data", "prod-data"},
				"calls":                   {[]string{"orders"}, []string{"billing"}},
				"allows":                  {[]string{"team:staging"}, []string{"team:prod"}},
				"events.key":              {kernel.NewUserKey([32]byte{1}).Public, kernel.NewUserKey([32]byte{2}).Public},
				"events.subscriptions":    {[]string{"orders.created"}, []string{"billing.paid"}},
			}
			for path, values := range specimens {
				factValue(t, &staging, path).Set(reflect.ValueOf(values[0]))
				factValue(t, &prod, path).Set(reflect.ValueOf(values[1]))
			}
			if _, ok := specimens[row.Field]; !ok {
				t.Fatal("new instance fact needs a behavioural specimen")
			}
			key := kernel.NewUserKey([32]byte{3}).Public
			first, err := StartProduction(staging, key, 0)
			if err != nil {
				t.Fatal(err)
			}
			var want any
			switch row.First {
			case "copied", "copied; size required for unsized claim", "empty only":
				want = factValue(t, &staging, row.Field).Interface()
			case "prod":
				want = "prod"
			case "cleared for new volume":
				want = ""
			case "fresh":
				want = key
			default:
				t.Fatalf("untested first treatment %q", row.First)
			}
			if got := factValue(t, &first, row.Field).Interface(); !reflect.DeepEqual(got, want) {
				t.Fatalf("first %s: got %v, want %v", row.First, got, want)
			}
			revision, err := prod.Revision()
			if err != nil {
				t.Fatal(err)
			}
			selected, err := SelectPromotion(staging, prod, current, candidate, revision)
			if err != nil {
				t.Fatal(err)
			}
			switch row.Existing {
			case "kept", "empty only":
				want = factValue(t, &prod, row.Field).Interface()
			case "replaced":
				want = staging.Release
			default:
				t.Fatalf("untested existing treatment %q", row.Existing)
			}
			if got := factValue(t, &selected, row.Field).Interface(); !reflect.DeepEqual(got, want) {
				t.Fatalf("existing %s: got %v, want %v", row.Existing, got, want)
			}
		})
	}
}

func TestProductionFactsReleaseBehavior(t *testing.T) {
	for _, row := range ProductionFacts {
		if row.Record != "release" {
			continue
		}
		t.Run(row.Field, func(t *testing.T) {
			staging, prod, current, candidate := promoteFixture(t)
			changes := map[string]any{
				"source.repository": "example/other", "source.commit": strings.Repeat("c", 40),
				"artifact.image": "ghcr.io/example/other", "artifact.digest": "sha256:" + strings.Repeat("c", 64),
				"runtime.kind": "worker", "runtime.port": int32(9090), "runtime.healthPath": "/ready", "runtime.uid": int32(1000),
				"database": "sqlite", "telemetry": false, "publishes": []string{"created"},
				"description": "A new release", "apiPath": "/api.json", "documents": []string{"events"},
			}
			// These leaves have only one supported value; distinct valid specimens cannot be constructed.
			fixed := []string{"schemaVersion", "artifact.mediaType", "artifact.platform"}
			before, err := candidate.ID()
			if err != nil {
				t.Fatal(err)
			}
			if value, ok := changes[row.Field]; ok {
				factValue(t, &candidate, row.Field).Set(reflect.ValueOf(value))
			} else if row.Field != "application" && row.Field != "releaseId" && !slices.Contains(fixed, row.Field) {
				t.Fatal("new release fact needs a behavioural specimen")
			}
			if row.Field == "runtime.kind" {
				candidate.Runtime.Port, candidate.Runtime.HealthPath, candidate.APIPath = 0, "", ""
				candidate.Documents = nil
			}
			if row.Field == "publishes" {
				candidate.Documents = []string{"api", "events"}
			}
			if row.Field == "documents" {
				candidate.APIPath = ""
			}
			candidate.ReleaseID = ""
			id, err := candidate.ID()
			if err != nil {
				t.Fatal(err)
			}
			if _, changed := changes[row.Field]; changed && id == before {
				t.Fatal("changed release fact did not change the selected release identity")
			}
			candidate.ReleaseID, staging.Release = id, id
			// ReleaseID is a derived assertion, not an independently editable release fact.
			first, err := StartProduction(staging, kernel.NewUserKey([32]byte{3}).Public, 0)
			if err != nil || first.Release != id {
				t.Fatalf("first does not carry the staged release: %+v, %v", first, err)
			}
			treatment := "replaced"
			if row.Field == "application" {
				// StartProduction sees only the instance; SelectPromotion checks the bundle's app.
				foreign := candidate
				foreign.Application, foreign.ReleaseID = "other-app", ""
				foreignID, err := foreign.ID()
				if err != nil {
					t.Fatal(err)
				}
				staged := staging
				staged.Release = foreignID
				revision, err := prod.Revision()
				if err != nil {
					t.Fatal(err)
				}
				got, err := SelectPromotion(staged, prod, current, foreign, revision)
				factRefusal(t, got, err, "wrong_application", "application")
				treatment = "same app"
			}
			if row.First != treatment {
				t.Fatalf("table says %q; first behaviour is %q", row.First, treatment)
			}
			revision, err := prod.Revision()
			if err != nil {
				t.Fatal(err)
			}
			selected, err := SelectPromotion(staging, prod, current, candidate, revision)
			if row.Field == "artifact.image" {
				factRefusal(t, selected, err, "unsupported", "artifact.image")
				if row.Existing != "same repository" {
					t.Fatalf("%q does not state the observed repository refusal", row.Existing)
				}
				return
			}
			if err != nil || selected.Release != id || selected.Release == current.ReleaseID {
				t.Fatalf("existing does not select the staged release: %+v, %v", selected, err)
			}
			for _, storage := range []kernel.Storage{{SizeMiB: 1024}, {ClaimName: "prod-data"}} {
				prod.Storage = storage
				revision, err = prod.Revision()
				if err != nil {
					t.Fatal(err)
				}
				got, err := SelectPromotion(staging, prod, current, candidate, revision)
				volumeTreatment := treatment
				if err != nil {
					var refusal *Error
					if !errors.As(err, &refusal) || refusal.Code != Unsupported || refusal.Field != "runtime.uid" || !reflect.DeepEqual(got, kernel.InstanceSpec{}) {
						t.Fatalf("unexpected volume refusal: %+v, %v", got, err)
					}
					volumeTreatment = "replaced; UID change refused with volume"
				} else if got.Release != id {
					t.Fatal("volume promotion did not select the staged release")
				}
				if row.Existing != volumeTreatment {
					t.Fatalf("table says %q; volume behaviour is %q", row.Existing, volumeTreatment)
				}
			}
		})
	}
}

func factRefusal(t *testing.T, got kernel.InstanceSpec, err error, code, field string) {
	t.Helper()
	var own *Error
	var model *kernel.Error
	gotCode, gotField := "", ""
	switch {
	case errors.As(err, &own):
		gotCode, gotField = string(own.Code), own.Field
	case errors.As(err, &model):
		gotCode, gotField = string(model.Code), model.Field
	}
	if gotCode != code || gotField != field || !reflect.DeepEqual(got, kernel.InstanceSpec{}) {
		t.Fatalf("got %+v, %v; want %s %s and zero result", got, err, code, field)
	}
}

func TestProductionFactsFirstExceptions(t *testing.T) {
	for _, row := range ProductionFacts {
		if row.Record != "instance" || (row.Field != "storage.sizeMiB" && row.Field != "events.key") {
			continue
		}
		t.Run(row.Field, func(t *testing.T) {
			staging := instance(t, "staging.json")
			key := kernel.NewUserKey([32]byte{3}).Public
			switch row.Field {
			case "storage.sizeMiB":
				staging.Storage = kernel.Storage{ClaimName: "staging-data"}
				got, err := StartProduction(staging, key, 0)
				factRefusal(t, got, err, "unsupported", "storage.sizeMiB")
				if row.First != "copied; size required for unsized claim" {
					t.Fatalf("%q does not state the observed size refusal", row.First)
				}
				got, err = StartProduction(staging, key, 4096)
				if err != nil || got.Storage != (kernel.Storage{SizeMiB: 4096}) {
					t.Fatalf("new sized volume: %+v, %v", got.Storage, err)
				}
				staging.Storage.SizeMiB = 1024
				got, err = StartProduction(staging, key, 4096)
				factRefusal(t, got, err, "invalid", "storage.sizeMiB")
			case "events.key":
				staging.Events.Key = key
				for _, supplied := range []string{key, "", "not-a-key"} {
					got, err := StartProduction(staging, supplied, 0)
					factRefusal(t, got, err, "invalid", "events.key")
				}
			}
		})
	}
}

func TestProductionFactsFixedReleaseLeaves(t *testing.T) {
	// Invalid alternatives prove the fixed-value exceptions in ReleaseBehavior; first creation
	// cannot validate bundle contents because StartProduction receives only its opaque release ID.
	for _, row := range ProductionFacts {
		if row.Record != "release" {
			continue
		}
		invalid := map[string]any{
			"schemaVersion": int32(2), "artifact.mediaType": "other/type", "artifact.platform": "linux/arm64",
			"releaseId": kernel.ReleaseID("rel-sha256:" + strings.Repeat("0", 64)),
		}
		value, ok := invalid[row.Field]
		if !ok {
			continue
		}
		t.Run(row.Field, func(t *testing.T) {
			staging, prod, current, candidate := promoteFixture(t)
			candidate.ReleaseID = ""
			factValue(t, &candidate, row.Field).Set(reflect.ValueOf(value))
			revision, err := prod.Revision()
			if err != nil {
				t.Fatal(err)
			}
			got, err := SelectPromotion(staging, prod, current, candidate, revision)
			code := "unsupported"
			if row.Field == "releaseId" {
				code = "identity_mismatch"
			}
			factRefusal(t, got, err, code, row.Field)
		})
	}
}
