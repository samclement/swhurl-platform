package rules

// ProductionFact states how promotion treats one JSON leaf of an instance or release record.
// First is the first production; Existing is a later promotion. Replaced release facts travel
// together through the selected release ID, not as edits to the production instance.
type ProductionFact struct {
	Record, Field   string
	First, Existing string
}

// ProductionFacts describes StartProduction and SelectPromotion; it does not execute policy.
// Empty objects and lists count as leaves. Files (including the encrypted broker seed and
// volume data), profile settings and derived allocation are not record facts.
var ProductionFacts = []ProductionFact{
	{"instance", "schemaVersion", "copied", "kept"},
	{"instance", "application", "copied", "kept"},
	{"instance", "environment", "prod", "kept"},
	{"instance", "release", "copied", "replaced"},
	{"instance", "configuration.replicas", "copied", "kept"},
	{"instance", "configuration.memoryMiB", "copied", "kept"},
	{"instance", "grants.exposure", "copied", "kept"},
	{"instance", "grants.egress", "copied", "kept"},
	{"instance", "bindings", "empty only", "empty only"},
	{"instance", "storage.sizeMiB", "copied; size required for unsized claim", "kept"},
	{"instance", "storage.claimName", "cleared for new volume", "kept"},
	{"instance", "calls", "copied", "kept"},
	{"instance", "allows", "copied", "kept"},
	{"instance", "events.key", "fresh", "kept"},
	{"instance", "events.subscriptions", "copied", "kept"},
	{"release", "schemaVersion", "replaced", "replaced"},
	{"release", "application", "same app", "same app"},
	{"release", "source.repository", "replaced", "replaced"},
	{"release", "source.commit", "replaced", "replaced"},
	{"release", "artifact.image", "replaced", "same repository"},
	{"release", "artifact.digest", "replaced", "replaced"},
	{"release", "artifact.mediaType", "replaced", "replaced"},
	{"release", "artifact.platform", "replaced", "replaced"},
	{"release", "runtime.kind", "replaced", "replaced"},
	{"release", "runtime.port", "replaced", "replaced"},
	{"release", "runtime.healthPath", "replaced", "replaced"},
	{"release", "runtime.uid", "replaced", "replaced; UID change refused with volume"},
	{"release", "database", "replaced", "replaced"},
	{"release", "telemetry", "replaced", "replaced"},
	{"release", "publishes", "replaced", "replaced"},
	{"release", "description", "replaced", "replaced"},
	{"release", "apiPath", "replaced", "replaced"},
	{"release", "documents", "replaced", "replaced"},
	{"release", "releaseId", "replaced", "replaced"},
}
