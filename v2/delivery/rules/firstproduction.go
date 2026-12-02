package rules

import (
	"slices"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// StartProduction copies staging's reviewed facts into its first production instance.
// Production owns its claim and broker identity: the caller supplies a fresh public key
// and encrypts its seed. A migrated claim without a size cannot specify a new volume.
// The result owns its lists; a refusal returns the zero value.
func StartProduction(staging kernel.InstanceSpec, key string) (kernel.InstanceSpec, error) {
	if _, err := staging.Revision(); err != nil {
		return kernel.InstanceSpec{}, err
	}
	if staging.Environment != "staging" {
		return kernel.InstanceSpec{}, refuse(Invalid, "environment", "a first promotion takes staging's instance")
	}
	if staging.Storage.ClaimName != "" && staging.Storage.SizeMiB == 0 {
		return kernel.InstanceSpec{}, refuse(Unsupported, "storage.sizeMiB", "a new production volume needs a stated size; a staging claim cannot be shared")
	}
	if key == "" || key == staging.Events.Key {
		return kernel.InstanceSpec{}, refuse(Invalid, "events.key", "production needs a fresh broker public key")
	}
	staging.Environment, staging.Events.Key, staging.Storage.ClaimName = "prod", key, ""
	if _, err := staging.Revision(); err != nil {
		return kernel.InstanceSpec{}, err
	}
	staging.Calls, staging.Allows = slices.Clone(staging.Calls), slices.Clone(staging.Allows)
	staging.Grants.Egress = slices.Clone(staging.Grants.Egress)
	staging.Events.Subscriptions = slices.Clone(staging.Events.Subscriptions)
	return staging, nil
}
