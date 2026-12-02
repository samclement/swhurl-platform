package rules

import (
	"errors"
	"reflect"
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
	got, err := StartProduction(staging, key)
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
	got, err := StartProduction(staging, kernel.NewUserKey([32]byte{2}).Public)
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
			got, err := StartProduction(staging, supplied)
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
