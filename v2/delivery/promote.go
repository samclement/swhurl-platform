package delivery

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/sops"
	connectivityrules "github.com/samclement/swhurl-platform/v2/connectivity/rules"
	"github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/provisioning"
	provisioningrules "github.com/samclement/swhurl-platform/v2/provisioning/rules"
)

// PromoteInputs is one promotion's documents: the two instances v2 owns — staging, whose release moves, and
// production, whose own facts stay — the app record, the platform profile, the two optional documents, the documents
// staging and production offer (production inherits staging's documents with the release), and the revision of
// production the caller reviewed.
// A first promotion supplies neither production record and no expected revision. VolumeSize states a new volume
// size only for staging with an unsized claim. OtherEgress holds every other instance's allocation facts, excluding
// this app's staging and production; their facts come from the pair being promoted.
type PromoteInputs struct {
	StagingInstance, StagingRelease []byte
	Instance, Release, App, Profile []byte
	Calls, Egress                   []byte
	Offers, ProductionOffers        []kernel.File
	Expected                        kernel.InstanceRevision
	VolumeSize                      int32
	OtherEgress                     []kernel.EgressFacts
}

// Promotion is what one promotion produced: both releases, the selected instance, the compilation and the files.
// Compilation is the proposed production compilation, including for an empty plan.
type Promotion struct {
	Staging     kernel.ReleaseBundle
	Before      kernel.ReleaseBundle
	Release     kernel.ReleaseBundle
	Instance    kernel.InstanceSpec
	Compilation kernel.Compilation
	Changed     bool
	Written     []files.Outcome
}

// promotionRequest is one promotion's decoded inputs: the two instances, the release staging selects, production's
// current release, the app record, the profile and the two documents reduced to production's own facts.
type promotionRequest struct {
	staging, spec      kernel.InstanceSpec
	candidate, current kernel.ReleaseBundle
	app                kernel.AppSpec
	profile            kernel.PlatformProfile
	connections        kernel.Connections
	egress             *kernel.Egress
}

func newPromotionRequest(inputs PromoteInputs) (promotionRequest, error) {
	request := promotionRequest{}
	var err error
	if request.staging, err = kernel.DecodeInstance(inputs.StagingInstance); err != nil {
		return promotionRequest{}, err
	}
	if request.candidate, err = kernel.DecodeRelease(inputs.StagingRelease); err != nil {
		return promotionRequest{}, err
	}
	if inputs.Instance != nil || inputs.Release != nil {
		if request.spec, err = kernel.DecodeInstance(inputs.Instance); err != nil {
			return promotionRequest{}, err
		}
		if request.current, err = kernel.DecodeRelease(inputs.Release); err != nil {
			return promotionRequest{}, err
		}
	}
	if request.app, err = kernel.DecodeApp(inputs.App); err != nil {
		return promotionRequest{}, err
	}
	if request.profile, err = kernel.DecodeProfile(inputs.Profile); err != nil {
		return promotionRequest{}, err
	}
	application, environment := request.spec.Application, request.spec.Environment
	if request.spec.Application == "" {
		application, environment = request.staging.Application, "prod"
	}
	request.connections, request.egress, err = provisioningrules.Documents(inputs.Calls, inputs.Egress, application, environment)
	return request, err
}

// PromotionPlan compares production's current and proposed records, compiled files and offers. A nonempty plan
// holds the complete proposed documents in Files and the paths no longer proposed in Removed. An empty plan has
// neither. Changed excludes incidental on-disk drift and shared tree rendering. First production's encrypted seed
// is added only at execution. The embedded Promotion describes the selection, not completed writes.
type PromotionPlan struct {
	Promotion
	Files   []kernel.File
	Removed []string
}

// PlanPromotion validates and compiles the production staging proposes, without reading or writing a tree or
// encrypting a seed. key is the fresh public broker identity for a first production; existing production keeps its
// own. Both sides use production-owned settings and the same profile, so unrelated rendering repair is not a change.
func PlanPromotion(inputs PromoteInputs, key string) (PromotionPlan, error) {
	request, err := newPromotionRequest(inputs)
	if err != nil {
		return PromotionPlan{}, err
	}
	plan := PromotionPlan{Promotion: Promotion{Staging: request.candidate, Before: request.current,
		Release: request.candidate}}
	selected, err := request.selectProduction(inputs.Expected, key, inputs.VolumeSize)
	if err != nil {
		return plan, err
	}
	plan.Instance = selected
	if request.egress, err = request.productionEgress(selected, inputs); err != nil {
		return plan, err
	}
	compiled, err := kernel.CompileWith(selected, request.candidate, request.app, request.profile,
		request.connections, request.egress)
	if err != nil {
		return plan, err
	}
	proposed, err := provisioning.InstanceDocuments(selected, request.candidate, compiled, inputs.Offers)
	if err != nil {
		return plan, err
	}
	var before []kernel.File
	if request.spec.Application != "" {
		previous, err := kernel.CompileWith(request.spec, request.current, request.app, request.profile,
			request.connections, request.egress)
		if err != nil {
			return plan, err
		}
		before, err = provisioning.InstanceDocuments(request.spec, request.current, previous, inputs.ProductionOffers)
		if err != nil {
			return plan, err
		}
	}
	plan.Compilation = compiled
	changed, removed := promotionDifference(before, proposed)
	plan.Changed = changed
	if plan.Changed {
		plan.Files, plan.Removed = proposed, removed
	}
	return plan, nil
}

func promotionDifference(before, proposed []kernel.File) (bool, []string) {
	previous := make(map[string][]byte, len(before))
	for _, file := range before {
		previous[file.Path] = file.Document
	}
	changed := false
	for _, file := range proposed {
		body, found := previous[file.Path]
		if !found || !bytes.Equal(body, file.Document) {
			changed = true
		}
		delete(previous, file.Path)
	}
	var removed []string
	for path := range previous {
		removed = append(removed, path)
	}
	slices.Sort(removed)
	return changed || len(removed) > 0, removed
}

// Promote executes the same production plan available to offline preview. An empty plan performs no writer,
// pruner or removal calls. Production's configuration, grants, calls, storage and broker identity stay its own.
func Promote(inputs PromoteInputs, destination string, writer files.Writer) (Promotion, error) {
	return promote(inputs, destination, kernel.UserKey{}, writer, nil)
}

func promote(inputs PromoteInputs, destination string, pair kernel.UserKey, writer files.Writer,
	encrypter sops.Encrypter) (Promotion, error) {
	plan, err := PlanPromotion(inputs, pair.Public)
	result := plan.Promotion
	if err != nil || !plan.Changed {
		return result, err
	}
	documents := plan.Files
	if result.Before.ReleaseID == "" {
		profile, err := kernel.DecodeProfile(inputs.Profile)
		if err != nil {
			return result, err
		}
		documents, err = productionSeed(documents, result.Instance, profile, pair, encrypter)
		if err != nil {
			return result, err
		}
	}
	if len(documents) > 0 {
		result.Written, err = writer.Write(destination, documents)
		if err != nil {
			return result, err
		}
	}
	for _, path := range plan.Removed {
		removed, err := writer.Remove(destination, path)
		result.Written = append(result.Written, removed...)
		if err != nil {
			return result, err
		}
	}
	return result, nil
}

func (r promotionRequest) selectProduction(expected kernel.InstanceRevision, key string, volumeSize int32) (kernel.InstanceSpec, error) {
	target, current := r.spec, r.current
	if target.Application != "" && volumeSize != 0 {
		return kernel.InstanceSpec{}, &Refusal{"volume-size", "only_an_unsized_first_production_volume_needs_a_size"}
	}
	if target.Application == "" {
		if expected != "" {
			return kernel.InstanceSpec{}, &Refusal{"expected", "production_no_longer_exists"}
		}
		var err error
		if target, err = rules.StartProduction(r.staging, key, volumeSize); err != nil {
			return kernel.InstanceSpec{}, err
		}
		if expected, err = target.Revision(); err != nil {
			return kernel.InstanceSpec{}, err
		}
		current = r.candidate
	}
	return rules.SelectPromotion(r.staging, target, current, r.candidate, expected)
}

// productionEgress keeps existing production's allocation, or allocates the prospective tree before compilation.
func (r promotionRequest) productionEgress(selected kernel.InstanceSpec, inputs PromoteInputs) (*kernel.Egress, error) {
	previous := kernel.EgressDocument{}
	var err error
	if inputs.Egress != nil {
		if previous, err = connectivityrules.DecodeEgressDocument(inputs.Egress); err != nil {
			return nil, err
		}
	}
	if r.spec.Application != "" {
		if len(selected.Grants.Egress) > 0 || r.current.Database != "" {
			if _, err := previous.EgressOf(selected.Application, selected.Environment); err != nil {
				return nil, &Refusal{"egress", "production needs an allocation; run records render; if it still omits this instance, that is a render bug"}
			}
		}
		return r.egress, nil
	}
	facts := append(slices.Clone(inputs.OtherEgress),
		kernel.EgressFacts{Application: r.staging.Application, Environment: r.staging.Environment,
			Grants: r.staging.Grants.Egress, Database: r.candidate.Database != ""},
		kernel.EgressFacts{Application: selected.Application, Environment: selected.Environment,
			Grants: selected.Grants.Egress, Database: r.candidate.Database != ""})
	allocations, err := kernel.Allocate(facts, previous.Instances, r.profile.Backup.Host())
	if err != nil {
		return nil, err
	}
	allocated, err := (kernel.EgressDocument{Instances: allocations}).EgressOf(selected.Application, selected.Environment)
	if err != nil || len(allocated.Grants) == 0 {
		return nil, nil
	}
	return allocated, nil
}

func productionSeed(documents []kernel.File, selected kernel.InstanceSpec, profile kernel.PlatformProfile,
	pair kernel.UserKey, encrypter sops.Encrypter) ([]kernel.File, error) {
	if encrypter == nil {
		return nil, &Refusal{"sops", "no_encrypter"}
	}
	secret, err := provisioning.EncryptedSeed(selected, pair, profile, encrypter)
	if err != nil {
		return nil, err
	}
	// The seed precedes the record naming its key, and is also the compiled folder's declared input.
	documents = append([]kernel.File{{Path: kernel.RecordFolder(kernel.RecordsRoot, selected.Application, selected.Environment) + "/" + kernel.EventsSecretFile,
		Document: secret}}, documents...)
	return append(documents, kernel.File{Path: kernel.InstanceFolder(selected.Application, selected.Environment, profile) + "/" + kernel.EventsSecretFile,
		Document: secret}), nil
}

// PromoteIn promotes one app's instance in the checkout to the release its staging selects, if the instance's record
// is still the expected revision: the two instances' records, the staging documents production inherits, and the
// documents the checkout names.
func PromoteIn(checkout files.Checkout, application, environment string, expected kernel.InstanceRevision,
	writer files.Writer) (Promotion, error) {
	inputs, err := promotionIn(checkout, application, environment, promoted)
	if err != nil {
		return Promotion{}, err
	}
	inputs.Expected = expected
	return Promote(inputs, checkout.Root, writer)
}

// PromoteFirstIn reads a promotion from a checkout and can start production when no target pair exists.
// It keeps the same folder checks as PromoteIn, and never treats broken or unreadable records as absence.
func PromoteFirstIn(checkout files.Checkout, application, environment string, expected kernel.InstanceRevision,
	seed [32]byte, volumeSize int32, writer files.Writer, encrypter sops.Encrypter) (Promotion, error) {
	inputs, err := promotionIn(checkout, application, environment,
		func(records []files.InstanceRecords, app, env string) (files.InstanceRecords, error) {
			return productionIn(checkout, records, app, env)
		})
	if err != nil {
		return Promotion{}, err
	}
	inputs.Expected, inputs.VolumeSize = expected, volumeSize
	return promote(inputs, checkout.Root, kernel.NewUserKey(seed), writer, encrypter)
}

// promotionIn reads one promotion's documents from the checkout, each instance checked to be the one its folder names.
func promotionIn(checkout files.Checkout, application, environment string,
	targetIn func([]files.InstanceRecords, string, string) (files.InstanceRecords, error)) (PromoteInputs, error) {
	inputs := PromoteInputs{}
	var err error
	if inputs.Profile, err = files.Read(checkout.Profile, "profile"); err != nil {
		return PromoteInputs{}, err
	}
	if inputs.Calls, err = files.Optional(checkout.Calls, "calls"); err != nil {
		return PromoteInputs{}, err
	}
	if inputs.Egress, err = promotionAllocation(checkout); err != nil {
		return PromoteInputs{}, err
	}
	records, err := checkout.Instances()
	if err != nil {
		return PromoteInputs{}, err
	}
	staging, err := promoted(records, application, deployEnvironment)
	if err != nil {
		return PromoteInputs{}, err
	}
	target, err := targetIn(records, application, environment)
	if err != nil {
		return PromoteInputs{}, err
	}
	inputs.StagingInstance, inputs.StagingRelease = staging.Instance, staging.Release
	inputs.Instance, inputs.Release, inputs.App = target.Instance, target.Release, staging.App
	if target.Instance == nil {
		if inputs.OtherEgress, err = otherPromotionEgress(records, application, environment); err != nil {
			return PromoteInputs{}, err
		}
	}
	inputs.Offers, err = files.ReadOffers(filepath.Join(checkout.Records, application, deployEnvironment,
		files.OffersFolder))
	if err != nil {
		return PromoteInputs{}, err
	}
	inputs.ProductionOffers, err = files.ReadOffers(filepath.Join(checkout.Records, application, environment,
		files.OffersFolder))
	return inputs, err
}

// promotionAllocation reads the named allocation, or the one the tree holds; absence is not a read failure.
func promotionAllocation(checkout files.Checkout) ([]byte, error) {
	if checkout.Egress != "" {
		return files.Read(checkout.Egress, "egress")
	}
	return checkout.Present(provisioningrules.AllocationPath, "egress")
}

func otherPromotionEgress(records []files.InstanceRecords, application, environment string) ([]kernel.EgressFacts, error) {
	var facts []kernel.EgressFacts
	for _, record := range records {
		if record.Application == application && (record.Environment == deployEnvironment || record.Environment == environment) {
			continue
		}
		spec, release, err := provisioningrules.FolderHolds(record.Application, record.Environment, record.Instance, record.Release)
		if err != nil {
			return nil, err
		}
		facts = append(facts, kernel.EgressFacts{Application: spec.Application, Environment: spec.Environment,
			Grants: spec.Grants.Egress, Database: release.Database != ""})
	}
	return facts, nil
}

// productionIn distinguishes an absent production pair from a broken or unreadable one.
func productionIn(checkout files.Checkout, records []files.InstanceRecords, application, environment string) (files.InstanceRecords, error) {
	target, found := files.FindOptional(records, application, environment)
	if found {
		_, _, err := provisioningrules.FolderHolds(application, environment, target.Instance, target.Release)
		return target, err
	}
	if environment != "prod" {
		return files.InstanceRecords{}, &Refusal{"environment", "a_promotion_moves_into_production"}
	}
	// A release without its instance is a broken pair, not a first production.
	recordsTree := files.Checkout{Root: checkout.Records}
	var err error
	target.Release, err = recordsTree.Present(filepath.Join(application, environment, kernel.ReleaseRecordName), "release")
	return target, err
}

// promoted is one of a promotion's two instances, checked to hold what its folder names.
func promoted(records []files.InstanceRecords, application, environment string) (files.InstanceRecords, error) {
	record, err := files.Find(records, application, environment)
	if err != nil {
		return files.InstanceRecords{}, err
	}
	_, _, err = provisioningrules.FolderHolds(application, environment, record.Instance, record.Release)
	return record, err
}

// Summary is the promotion's one line: what production selects now, and what changed.
func (p Promotion) Summary() string {
	commit := p.Staging.Source.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	if p.Before.ReleaseID == "" && p.Changed {
		return fmt.Sprintf("%s/%s: created production selecting %s at %s", p.Instance.Application,
			p.Instance.Environment, p.Staging.Artifact.Digest, commit)
	}
	if !p.Changed {
		return fmt.Sprintf("%s/%s: production already selects %s at %s", p.Instance.Application,
			p.Instance.Environment, p.Staging.Artifact.Digest, commit)
	}
	return fmt.Sprintf("%s/%s: %s -> %s at %s", p.Instance.Application, p.Instance.Environment,
		p.Before.Artifact.Digest, p.Staging.Artifact.Digest, commit)
}
