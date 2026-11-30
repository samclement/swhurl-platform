package apps

import "github.com/samclement/swhurl-platform/v2/kernel"

// The typed bindings of the settings an edit changes: one function per setting, each naming the change a report
// states and binding the caller's already-typed value to the kernel rule that decides it. A command's flags, the
// console's steps and the `name=value` parser (ParseSetting) reach these, so a records change has one implementation
// whichever surface asked for it. The team is not here: it is the app's fact, shared by every environment, so
// SetTeam is a use case of its own.

// Replicas is how many pods the instance runs.
func Replicas(count int32) Setting {
	return Setting{Name: "replicas", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithReplicas(spec, count)
	}}
}

// Memory is the memory one pod is given, in MiB.
func Memory(memoryMiB int32) Setting {
	return Setting{Name: "memoryMiB", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithMemory(spec, memoryMiB)
	}}
}

// Exposure is how the instance is reached; the release decides whether it may be reached at all.
func Exposure(exposure string) Setting {
	return Setting{Name: "exposure", Apply: func(spec kernel.InstanceSpec, release kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithExposure(spec, release, exposure)
	}}
}

// Calls is the apps the instance calls, stated whole: which entries to add or drop is the caller's decision.
func Calls(calls []string) Setting {
	return Setting{Name: "calls", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithCalls(spec, calls)
	}}
}

// Allows is the apps and team grants whose calls the instance accepts, stated whole.
func Allows(allows []string) Setting {
	return Setting{Name: "allows", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithAllows(spec, allows)
	}}
}

// Subscriptions is the events the instance receives, stated whole.
func Subscriptions(subscriptions []string) Setting {
	return Setting{Name: "subscriptions", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithSubscriptions(spec, subscriptions)
	}}
}

// Egress is the hosts the instance may reach outside the cluster, stated whole.
func Egress(hosts []string) Setting {
	return Setting{Name: "egress", Apply: func(spec kernel.InstanceSpec, _ kernel.ReleaseBundle) (kernel.InstanceSpec, error) {
		return kernel.WithEgress(spec, hosts)
	}}
}
