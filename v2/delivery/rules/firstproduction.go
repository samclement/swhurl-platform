package rules

import (
	"slices"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// StartProduction copies staging's reviewed facts into its first production instance.
// Production owns its claim and broker identity: the caller supplies a fresh public key
// and encrypts its seed. A migrated claim without a size needs the caller's volumeSize for its new volume.
// The result owns its lists; a refusal returns the zero value.
func StartProduction(staging kernel.InstanceSpec, key string, volumeSize int32) (kernel.InstanceSpec, error) {
	if _, err := staging.Revision(); err != nil {
		return kernel.InstanceSpec{}, err
	}
	if staging.Environment != "staging" {
		return kernel.InstanceSpec{}, refuse(Invalid, "environment", "a first promotion takes staging's instance")
	}
	var err error
	if staging.Storage, err = firstProductionStorage(staging.Storage, volumeSize); err != nil {
		return kernel.InstanceSpec{}, err
	}
	if key == "" || key == staging.Events.Key {
		return kernel.InstanceSpec{}, refuse(Invalid, "events.key", "production needs a fresh broker public key")
	}
	staging.Environment, staging.Events.Key = "prod", key
	if _, err := staging.Revision(); err != nil {
		return kernel.InstanceSpec{}, err
	}
	staging.Calls, staging.Allows = slices.Clone(staging.Calls), slices.Clone(staging.Allows)
	staging.Grants.Egress = slices.Clone(staging.Grants.Egress)
	staging.Events.Subscriptions = slices.Clone(staging.Events.Subscriptions)
	return staging, nil
}

// FirstProductionNeedsVolumeSize reports whether staging has a claim but no stated size for production's new volume.
// The storage facts must come from a valid staging instance.
func FirstProductionNeedsVolumeSize(storage kernel.Storage) bool {
	return storage.ClaimName != "" && storage.SizeMiB == 0
}

func firstProductionStorage(storage kernel.Storage, volumeSize int32) (kernel.Storage, error) {
	if volumeSize < 0 {
		return kernel.Storage{}, refuse(Invalid, "storage.sizeMiB", "--volume-size must be positive")
	}
	if volumeSize != 0 {
		if storage.SizeMiB != 0 {
			return kernel.Storage{}, refuse(Invalid, "storage.sizeMiB", "staging already states a size; --volume-size cannot override it")
		}
		if storage.ClaimName == "" {
			return kernel.Storage{}, refuse(Invalid, "storage.sizeMiB", "--volume-size cannot add a volume: staging has no volume; omit --volume-size")
		}
	}
	if FirstProductionNeedsVolumeSize(storage) {
		if volumeSize == 0 {
			return kernel.Storage{}, refuse(Unsupported, "storage.sizeMiB", "a new production volume needs a stated size: use --volume-size MIB; a staging claim cannot be shared")
		}
		storage.SizeMiB = volumeSize
	}
	storage.ClaimName = ""
	return storage, nil
}
