package rules

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

func TestStartProductionCopiesStagingFacts(t *testing.T) {
	staging := instance(t, "staging.json")
	staging.Configuration = kernel.Configuration{Replicas: 2, MemoryMiB: 256}
	staging.Storage = kernel.Storage{SizeMiB: 1024, ClaimName: "staging-data"}
	staging.Grants.Egress = []string{"example.com"}
	staging.Calls, staging.Allows = []string{"orders"}, []string{"team:demo"}
	staging.Events = kernel.Events{Key: kernel.NewUserKey([32]byte{1}).Public, Subscriptions: []string{"orders.created"}}
	key := kernel.NewUserKey([32]byte{2}).Public
	before := staging
	got, err := StartProduction(staging, key, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := staging
	want.Environment, want.Events.Key, want.Storage.ClaimName = "prod", key, ""
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	got.Grants.Egress[0], got.Calls[0], got.Allows[0], got.Events.Subscriptions[0] = "changed", "changed", "changed", "changed"
	if !reflect.DeepEqual(staging, before) || staging.Grants.Egress[0] != "example.com" || staging.Calls[0] != "orders" || staging.Allows[0] != "team:demo" || staging.Events.Subscriptions[0] != "orders.created" {
		t.Fatal("result aliases staging")
	}
}

func TestStartProductionKeepsAbsence(t *testing.T) {
	staging := instance(t, "staging.json")
	staging.Storage, staging.Events = kernel.Storage{}, kernel.Events{}
	staging.Calls, staging.Allows, staging.Grants.Egress = nil, nil, nil
	got, err := StartProduction(staging, kernel.NewUserKey([32]byte{2}).Public, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Storage != (kernel.Storage{}) || got.Calls != nil || got.Allows != nil || got.Grants.Egress != nil || got.Events.Subscriptions != nil {
		t.Fatalf("invented facts: %+v", got)
	}
}

func TestStartProductionRefusals(t *testing.T) {
	key := kernel.NewUserKey([32]byte{2}).Public
	for _, test := range []struct {
		name        string
		change      func(*kernel.InstanceSpec, *string)
		code, field string
	}{
		{"not staging", func(s *kernel.InstanceSpec, _ *string) { s.Environment = "prod" }, "invalid", "environment"},
		{"invalid staging", func(s *kernel.InstanceSpec, _ *string) { s.Configuration.MemoryMiB = 0 }, "invalid", "configuration.memoryMiB"},
		{"claim without size", func(s *kernel.InstanceSpec, _ *string) { s.Storage = kernel.Storage{ClaimName: "data"} }, "unsupported", "storage.sizeMiB"},
		{"missing key", func(_ *kernel.InstanceSpec, k *string) { *k = "" }, "invalid", "events.key"},
		{"reused key", func(s *kernel.InstanceSpec, k *string) { s.Events.Key = *k }, "invalid", "events.key"},
		{"invalid key", func(_ *kernel.InstanceSpec, k *string) { *k = "not-a-key" }, "invalid", "events.key"},
	} {
		t.Run(test.name, func(t *testing.T) {
			staging, supplied := instance(t, "staging.json"), key
			test.change(&staging, &supplied)
			got, err := StartProduction(staging, supplied, 0)
			var own *Error
			var model *kernel.Error
			code, field := "", ""
			switch {
			case errors.As(err, &own):
				code, field = string(own.Code), own.Field
			case errors.As(err, &model):
				code, field = string(model.Code), model.Field
			}
			if code != test.code || field != test.field || !reflect.DeepEqual(got, kernel.InstanceSpec{}) {
				t.Fatalf("got %+v, %v; want %s %s and zero result", got, err, test.code, test.field)
			}
		})
	}
}

func TestFirstProductionVolumeSize(t *testing.T) {
	for _, test := range []struct {
		name      string
		storage   kernel.Storage
		size      int32
		want      int32
		needsSize bool
		reason    string
	}{
		{"claim with stated size", kernel.Storage{ClaimName: "staging-data"}, 2048, 2048, true, ""},
		{"keep staging size", kernel.Storage{ClaimName: "staging-data", SizeMiB: 1024}, 0, 1024, false, ""},
		{"keep size without claim", kernel.Storage{SizeMiB: 1024}, 0, 1024, false, ""},
		{"no storage", kernel.Storage{}, 0, 0, false, ""},
		{"missing size", kernel.Storage{ClaimName: "staging-data"}, 0, 0, true, "--volume-size MIB"},
		{"negative size", kernel.Storage{ClaimName: "staging-data"}, -1, 0, true, "must be positive"},
		{"not a resize", kernel.Storage{ClaimName: "staging-data", SizeMiB: 1024}, 2048, 0, false, "already states a size"},
		{"not an override without claim", kernel.Storage{SizeMiB: 1024}, 1024, 0, false, "already states a size"},
		{"not new storage", kernel.Storage{}, 2048, 0, false, "--volume-size cannot add a volume: staging has no volume; omit --volume-size"},
	} {
		t.Run(test.name, func(t *testing.T) {
			staging := instance(t, "staging.json")
			staging.Storage = test.storage
			if got := FirstProductionNeedsVolumeSize(test.storage); got != test.needsSize {
				t.Fatalf("needs size = %v, want %v", got, test.needsSize)
			}
			got, err := StartProduction(staging, kernel.NewUserKey([32]byte{2}).Public, test.size)
			if test.reason != "" {
				var refused *Error
				if !errors.As(err, &refused) || refused.Field != "storage.sizeMiB" || !strings.Contains(err.Error(), test.reason) || !reflect.DeepEqual(got, kernel.InstanceSpec{}) {
					t.Fatalf("got %+v, %v; want refusal", got, err)
				}
				return
			}
			if err != nil || got.Storage.SizeMiB != test.want || got.Storage.ClaimName != "" || staging.Storage != test.storage {
				t.Fatalf("production storage %+v; staging storage %+v; error %v", got.Storage, staging.Storage, err)
			}
		})
	}
}
