package delivery

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/adapters/sops/sopstest"
	"github.com/samclement/swhurl-platform/v2/delivery/rules"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// promoteInputs is the fixture pair: staging selects r42, production r41, both of demo-orders.
func promoteInputs(t *testing.T) PromoteInputs {
	t.Helper()
	prod, err := kernel.DecodeInstance(fixture(t, "prod.json"))
	if err != nil {
		t.Fatal(err)
	}
	revision, err := prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	return PromoteInputs{StagingInstance: fixture(t, "staging.json"), StagingRelease: fixture(t, "r42.json"),
		Instance: fixture(t, "prod.json"), Release: fixture(t, "r41.json"), App: fixture(t, "app.json"),
		Profile: fixture(t, "profile.json"), Expected: revision}
}

func TestPromoteSelectsStagingsReleaseForProduction(t *testing.T) {
	inputs := promoteInputs(t)
	writer := filestest.New()
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := kernel.DecodeRelease(inputs.StagingRelease)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || result.Release.ReleaseID != candidate.ReleaseID {
		t.Fatalf("changed %v, release %s, want %s", result.Changed, result.Release.ReleaseID, candidate.ReleaseID)
	}
	before, err := kernel.DecodeInstance(inputs.Instance)
	if err != nil {
		t.Fatal(err)
	}
	if result.Instance.Configuration != before.Configuration || result.Instance.Storage != before.Storage ||
		!reflect.DeepEqual(result.Instance.Grants, before.Grants) || len(result.Instance.Calls) != len(before.Calls) {
		t.Fatalf("production changed beyond its release: %+v", result.Instance)
	}
	release, err := kernel.DecodeRelease(writer.Contents["v2-records/demo-orders/prod/release.json"])
	if err != nil {
		t.Fatal(err)
	}
	if release.ReleaseID != candidate.ReleaseID || release.Artifact.Digest != candidate.Artifact.Digest {
		t.Fatalf("production's record states %s", release.ReleaseID)
	}
	instance, err := kernel.DecodeInstance(writer.Contents["v2-records/demo-orders/prod/instance.json"])
	if err != nil {
		t.Fatal(err)
	}
	if instance.Release != candidate.ReleaseID || instance.Configuration != before.Configuration {
		t.Fatalf("production's instance: %+v", instance)
	}
	helms := string(writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"])
	if !strings.Contains(helms, candidate.Artifact.Digest) {
		t.Error("the compiled production HelmRelease does not name the promoted digest")
	}
}

func TestPromoteIsANoOpForTheReleaseProductionAlreadySelects(t *testing.T) {
	inputs := promoteInputs(t)
	first := filestest.New()
	if _, err := Promote(inputs, t.TempDir(), first); err != nil {
		t.Fatal(err)
	}
	again := inputs
	again.Instance = first.Contents["v2-records/demo-orders/prod/instance.json"]
	again.Release = first.Contents["v2-records/demo-orders/prod/release.json"]
	prod, err := kernel.DecodeInstance(again.Instance)
	if err != nil {
		t.Fatal(err)
	}
	if again.Expected, err = prod.Revision(); err != nil {
		t.Fatal(err)
	}
	writer := filestest.New()
	result, err := Promote(again, t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed || writer.Writes != 0 || writer.Prunes != 0 || writer.Removals != 0 {
		t.Fatalf("a second promotion changed %v and wrote %d times", result.Changed, writer.Writes)
	}
}

func TestPromoteRefusesAReleaseTheVolumeCannotCarry(t *testing.T) {
	inputs := promoteInputs(t)
	staging, err := kernel.DecodeInstance(inputs.StagingInstance)
	if err != nil {
		t.Fatal(err)
	}
	database, err := kernel.DecodeRelease(fixture(t, "r43.json"))
	if err != nil {
		t.Fatal(err)
	}
	staging.Release = database.ReleaseID
	if inputs.StagingInstance, err = kernel.EncodeInstance(staging); err != nil {
		t.Fatal(err)
	}
	inputs.StagingRelease = fixture(t, "r43.json")
	writer := filestest.New()
	_, err = Promote(inputs, t.TempDir(), writer)
	if err == nil || !strings.Contains(err.Error(), "storage") {
		t.Fatalf("a database without production's volume was not refused: %v", err)
	}
	if writer.Writes != 0 {
		t.Fatalf("a refusal wrote %d times", writer.Writes)
	}
}

func TestPromoteRefusesACandidateStagingDoesNotSelect(t *testing.T) {
	inputs := promoteInputs(t)
	inputs.StagingRelease = fixture(t, "r41.json") // production's own release, not staging's
	_, err := Promote(inputs, t.TempDir(), filestest.New())
	if err == nil || !strings.Contains(err.Error(), "not the release staging selects") {
		t.Fatalf("a candidate staging does not select was not refused: %v", err)
	}
}

func TestPromoteRefusesAStaleRevision(t *testing.T) {
	inputs := promoteInputs(t)
	inputs.Expected = kernel.InstanceRevision("inst-sha256:" + strings.Repeat("0", 64))
	_, err := Promote(inputs, t.TempDir(), filestest.New())
	if err == nil || !strings.Contains(err.Error(), "instance changed") {
		t.Fatalf("a stale revision was not refused: %v", err)
	}
}

var _ files.Writer = filestest.New()

func TestPromoteFirstCreatesProductionAndKeepsStaging(t *testing.T) {
	checkout := promotionCheckout(t)
	stagingPath := filepath.Join(checkout.Records, "demo-orders", "staging", "instance.json")
	before, err := os.ReadFile(stagingPath)
	if err != nil {
		t.Fatal(err)
	}
	writer, encrypter := files.New(), sopstest.New()
	seed := [32]byte{2}
	result, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", seed, 0, writer, encrypter)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || !reflect.DeepEqual(result.Before, kernel.ReleaseBundle{}) {
		t.Fatal("first production must be changed with no prior release")
	}
	staging, err := kernel.DecodeInstance(before)
	if err != nil {
		t.Fatal(err)
	}
	want := staging
	want.Environment, want.Events.Key, want.Storage.ClaimName = "prod", kernel.NewUserKey(seed).Public, ""
	if !reflect.DeepEqual(result.Instance, want) {
		t.Fatalf("first production facts differ: %+v", result.Instance)
	}
	read := func(path string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(checkout.Root, path))
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	release, err := kernel.DecodeRelease(read("v2-records/demo-orders/prod/release.json"))
	if err != nil || release.ReleaseID != result.Staging.ReleaseID {
		t.Fatalf("production release: %v", err)
	}
	instance, err := kernel.DecodeInstance(read("v2-records/demo-orders/prod/instance.json"))
	if err != nil || !reflect.DeepEqual(instance, want) {
		t.Fatalf("production record: %v", err)
	}
	if !bytes.Contains(read("v2-apps/instances/demo-orders/prod/helmrelease.json"), []byte(release.Artifact.Digest)) {
		t.Fatal("compiled production does not select staging's digest")
	}
	for _, path := range []string{"v2-records/demo-orders/prod/events.sops.yaml", "v2-apps/instances/demo-orders/prod/events.sops.yaml"} {
		if !bytes.Equal(read(path), encrypter.Output) {
			t.Errorf("missing encrypted seed at %s", path)
		}
	}
	for _, path := range []string{"v2-records/demo-orders/prod/offers/openapi.json", "v2-apps/instances/demo-orders/prod/offers/openapi.json"} {
		if string(read(path)) != "{}" {
			t.Errorf("staging's offered document was not inherited at %s", path)
		}
	}
	if len(encrypter.Calls) != 1 || !bytes.Contains(encrypter.Calls[0].Document, []byte(kernel.NewUserKey(seed).Seed)) {
		t.Fatal("production's own seed was not encrypted")
	}
	if !strings.HasSuffix(result.Written[0].Path, "/events.sops.yaml") {
		t.Fatal("seed must be written before production's record")
	}
	for _, outcome := range result.Written {
		if strings.Contains(outcome.Path, "/staging/") {
			t.Fatalf("wrote staging: %s", outcome.Path)
		}
	}
	after, err := os.ReadFile(stagingPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("staging changed")
	}

	revision, err := result.Instance.Revision()
	if err != nil {
		t.Fatal(err)
	}
	second, unused := filestest.New(), sopstest.New()
	repeated, err := PromoteFirstIn(checkout, "demo-orders", "prod", revision, [32]byte{3}, 0, second, unused)
	if err != nil || repeated.Changed || second.Writes != 0 || len(unused.Calls) != 0 {
		t.Fatalf("repeat: changed %v, writes %d, error %v", repeated.Changed, second.Writes, err)
	}
	if !strings.Contains(result.Summary(), "created") {
		t.Fatalf("first production summary: %s", result.Summary())
	}
}

func TestPromoteFirstRefusesBeforeWriting(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*PromoteInputs, *sopstest.Fake)
		want   string
	}{
		{"partial instance", func(i *PromoteInputs, _ *sopstest.Fake) { i.Instance = fixture(t, "prod.json") }, "invalid: document"},
		{"partial release", func(i *PromoteInputs, _ *sopstest.Fake) { i.Release = fixture(t, "r41.json") }, "invalid: document"},
		{"wrong candidate", func(i *PromoteInputs, _ *sopstest.Fake) { i.StagingRelease = fixture(t, "r41.json") }, "not the release staging selects"},
		{"prior revision", func(i *PromoteInputs, _ *sopstest.Fake) {
			i.Expected = kernel.InstanceRevision("inst-sha256:" + strings.Repeat("0", 64))
		}, "production"},
		{"bad calls", func(i *PromoteInputs, _ *sopstest.Fake) { i.Calls = []byte("broken") }, "calls"},
		{"encryption", func(_ *PromoteInputs, e *sopstest.Fake) { e.Err = errors.New("encryption failed") }, "encryption failed"},
		{"unchecked ciphertext", func(_ *PromoteInputs, e *sopstest.Fake) { e.Output = []byte("plaintext") }, "ciphertext holds no encrypted value"},
	} {
		t.Run(test.name, func(t *testing.T) {
			inputs := promoteInputs(t)
			inputs.Instance, inputs.Release, inputs.Expected = nil, nil, ""
			writer, encrypter := filestest.New(), sopstest.New()
			test.change(&inputs, encrypter)
			_, err := promote(inputs, t.TempDir(), kernel.NewUserKey([32]byte{2}), writer, encrypter)
			if err == nil || !strings.Contains(err.Error(), test.want) || writer.Writes != 0 {
				t.Fatalf("writes %d, error %v; want %s", writer.Writes, err, test.want)
			}
		})
	}
}

func TestPromoteFirstInRefusesBrokenExistingProduction(t *testing.T) {
	for _, test := range []struct {
		name              string
		instance, release []byte
	}{
		{"malformed instance", []byte("broken"), fixture(t, "r41.json")},
		{"missing release", fixture(t, "prod.json"), nil},
		{"release alone", nil, fixture(t, "r41.json")},
		{"malformed release", fixture(t, "prod.json"), []byte("broken")},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkout := promotionCheckout(t)
			folder := filepath.Join(checkout.Records, "demo-orders", "prod")
			if err := os.MkdirAll(folder, 0755); err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string][]byte{"instance.json": test.instance, "release.json": test.release} {
				if body != nil {
					if err := os.WriteFile(filepath.Join(folder, name), body, 0644); err != nil {
						t.Fatal(err)
					}
				}
			}
			writer, encrypter := filestest.New(), sopstest.New()
			_, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, writer, encrypter)
			if err == nil || writer.Writes != 0 || len(encrypter.Calls) != 0 {
				t.Fatalf("broken production: writes %d, encryptions %d, error %v", writer.Writes, len(encrypter.Calls), err)
			}
		})
	}
}

func TestPromoteFirstStartsItsOwnSizedVolume(t *testing.T) {
	inputs := promoteInputs(t)
	inputs.Instance, inputs.Release, inputs.Expected = nil, nil, ""
	staging, err := kernel.DecodeInstance(inputs.StagingInstance)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := kernel.DecodeRelease(fixture(t, "r43.json"))
	if err != nil {
		t.Fatal(err)
	}
	staging.Release, staging.Storage = candidate.ReleaseID, kernel.Storage{SizeMiB: 1024, ClaimName: "staging-data"}
	staging.Configuration.Replicas = 1
	staging.Events.Key = kernel.NewUserKey([32]byte{1}).Public
	if inputs.StagingInstance, err = kernel.EncodeInstance(staging); err != nil {
		t.Fatal(err)
	}
	inputs.StagingRelease = fixture(t, "r43.json")
	inputs.Egress = nil
	writer, encrypter := filestest.New(), sopstest.New()
	result, err := promote(inputs, t.TempDir(), kernel.NewUserKey([32]byte{2}), writer, encrypter)
	if err != nil {
		t.Fatal(err)
	}
	if result.Instance.Storage.SizeMiB != 1024 || result.Instance.Storage.ClaimName != "" || result.Instance.Events.Key == staging.Events.Key {
		t.Fatal("production reused staging's volume or broker identity")
	}
	helm := writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"]
	if !bytes.Contains(helm, []byte("1024Mi")) || bytes.Contains(helm, []byte("staging-data")) {
		t.Fatal("production's own volume was not compiled")
	}
	profile, err := kernel.DecodeProfile(inputs.Profile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(helm, []byte(profile.Backup.Host())) || !bytes.Contains(helm, []byte("HTTP_PROXY")) {
		t.Fatal("first database compilation omitted its profile-derived backup allocation")
	}
	staging.Storage.SizeMiB = 0
	if inputs.StagingInstance, err = kernel.EncodeInstance(staging); err != nil {
		t.Fatal(err)
	}
	refused, unused := filestest.New(), sopstest.New()
	_, err = promote(inputs, t.TempDir(), kernel.NewUserKey([32]byte{2}), refused, unused)
	if err == nil || !strings.Contains(err.Error(), "stated size") || refused.Writes != 0 || len(unused.Calls) != 0 {
		t.Fatalf("unsized staging claim: writes %d, error %v", refused.Writes, err)
	}
}

func TestPromoteFirstInKeepsExistingRefusals(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*PromoteInputs)
	}{
		{"stale revision", func(i *PromoteInputs) { i.Expected = kernel.InstanceRevision("inst-sha256:" + strings.Repeat("0", 64)) }},
		{"candidate not selected", func(i *PromoteInputs) { i.StagingRelease = fixture(t, "r41.json") }},
		{"volume cannot carry release", func(i *PromoteInputs) {
			staging, err := kernel.DecodeInstance(i.StagingInstance)
			if err != nil {
				t.Fatal(err)
			}
			candidate, err := kernel.DecodeRelease(fixture(t, "r43.json"))
			if err != nil {
				t.Fatal(err)
			}
			staging.Release = candidate.ReleaseID
			if i.StagingInstance, err = kernel.EncodeInstance(staging); err != nil {
				t.Fatal(err)
			}
			i.StagingRelease = fixture(t, "r43.json")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			inputs := promoteInputs(t)
			test.change(&inputs)
			checkout := promotionCheckout(t)
			folder := filepath.Join(checkout.Records, "demo-orders", "prod")
			if err := os.MkdirAll(folder, 0755); err != nil {
				t.Fatal(err)
			}
			for path, body := range map[string][]byte{
				filepath.Join(folder, "instance.json"):                                     inputs.Instance,
				filepath.Join(folder, "release.json"):                                      inputs.Release,
				filepath.Join(checkout.Records, "demo-orders", "staging", "instance.json"): inputs.StagingInstance,
				filepath.Join(checkout.Records, "demo-orders", "staging", "release.json"):  inputs.StagingRelease,
			} {
				if err := os.WriteFile(path, body, 0644); err != nil {
					t.Fatal(err)
				}
			}
			oldWriter, newWriter, encrypter := filestest.New(), filestest.New(), sopstest.New()
			_, before := PromoteIn(checkout, "demo-orders", "prod", inputs.Expected, oldWriter)
			_, after := PromoteFirstIn(checkout, "demo-orders", "prod", inputs.Expected, [32]byte{2}, 0, newWriter, encrypter)
			if before == nil || after == nil || before.Error() != after.Error() || oldWriter.Writes != 0 || newWriter.Writes != 0 || len(encrypter.Calls) != 0 {
				t.Fatalf("existing refusal changed: before %v, after %v", before, after)
			}
		})
	}
}

func TestPromoteFirstInDoesNotReplaceAnUnreadableRecord(t *testing.T) {
	checkout := promotionCheckout(t)
	// A directory where the release belongs fails even when there is no instance record.
	release := filepath.Join(checkout.Records, "demo-orders", "prod", "release.json")
	if err := os.MkdirAll(release, 0755); err != nil {
		t.Fatal(err)
	}
	writer, encrypter := filestest.New(), sopstest.New()
	_, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, writer, encrypter)
	var failure *files.Error
	if !errors.As(err, &failure) || failure.Code != files.IO || writer.Writes != 0 || len(encrypter.Calls) != 0 {
		t.Fatalf("unreadable production: %v", err)
	}
}

func TestPromoteFirstInReportsWriteFailure(t *testing.T) {
	checkout := promotionCheckout(t)
	writer := filestest.New()
	writer.Fail = errors.New("write failed")
	result, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, writer, sopstest.New())
	if !errors.Is(err, writer.Fail) || !result.Changed || writer.Writes != 1 {
		t.Fatalf("write failure: changed %v, writes %d, error %v", result.Changed, writer.Writes, err)
	}
}

func TestPromoteFirstDerivesEgressBeforeCompiling(t *testing.T) {
	inputs := promoteInputs(t)
	inputs.Instance, inputs.Release, inputs.Expected = nil, nil, ""
	staging, err := kernel.DecodeInstance(inputs.StagingInstance)
	if err != nil {
		t.Fatal(err)
	}
	staging.Grants.Egress = []string{"api.example.com:443"}
	inputs.StagingInstance, err = kernel.EncodeInstance(staging)
	if err != nil {
		t.Fatal(err)
	}
	writer := filestest.New()
	_, err = promote(inputs, t.TempDir(), kernel.NewUserKey([32]byte{2}), writer, sopstest.New())
	if err != nil {
		t.Fatal(err)
	}
	helm := writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"]
	if !bytes.Contains(helm, []byte("HTTP_PROXY")) || !bytes.Contains(helm, []byte("api.example.com:443")) {
		t.Fatalf("production compiled without its declared egress: %s", helm)
	}
}

func TestPromoteExistingMissingAllocation(t *testing.T) {
	for _, grants := range []bool{false, true} {
		t.Run(fmt.Sprint(grants), func(t *testing.T) {
			inputs := promoteInputs(t)
			prod, err := kernel.DecodeInstance(inputs.Instance)
			if err != nil {
				t.Fatal(err)
			}
			if grants {
				prod.Grants.Egress = []string{"api.example.com:443"}
			}
			inputs.Instance, err = kernel.EncodeInstance(prod)
			if err != nil {
				t.Fatal(err)
			}
			inputs.Expected, err = prod.Revision()
			if err != nil {
				t.Fatal(err)
			}
			writer := filestest.New()
			_, err = Promote(inputs, t.TempDir(), writer)
			if grants {
				if err == nil || !strings.Contains(err.Error(), "records render") || writer.Writes != 0 {
					t.Fatalf("missing allocation: writes=%d error=%v", writer.Writes, err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPromoteFirstInAllocatesAgainstTheWholeTree(t *testing.T) {
	checkout := promotionCheckout(t)
	staging, err := kernel.DecodeInstance(fixture(t, "staging.json"))
	if err != nil {
		t.Fatal(err)
	}
	staging.Grants.Egress = []string{"api.example.com:443"}
	body, err := kernel.EncodeInstance(staging)
	if err != nil {
		t.Fatal(err)
	}
	writePromotionFile(t, checkout, "v2-records/demo-orders/staging/instance.json", body)
	release, err := kernel.DecodeRelease(fixture(t, "r42.json"))
	if err != nil {
		t.Fatal(err)
	}
	release.Application, release.ReleaseID = "aaa", ""
	releaseBytes, err := kernel.EncodeRelease(release)
	if err != nil {
		t.Fatal(err)
	}
	release, err = kernel.DecodeRelease(releaseBytes)
	if err != nil {
		t.Fatal(err)
	}
	staging.Application, staging.Environment, staging.Release = "aaa", "prod", release.ReleaseID
	other, err := kernel.EncodeInstance(staging)
	if err != nil {
		t.Fatal(err)
	}
	app, err := kernel.DecodeApp(fixture(t, "app.json"))
	if err != nil {
		t.Fatal(err)
	}
	app.Application, app.AppID = "aaa", ""
	appBytes, err := kernel.EncodeApp(app)
	if err != nil {
		t.Fatal(err)
	}
	writePromotionFile(t, checkout, "v2-records/aaa/app.json", appBytes)
	writePromotionFile(t, checkout, "v2-records/aaa/prod/instance.json", other)
	writePromotionFile(t, checkout, "v2-records/aaa/prod/release.json", releaseBytes)
	allocation := []byte(`{"kind":"v2-egress","version":1,"revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","instances":[{"application":"demo-orders","environment":"staging","port":30101,"grants":["api.example.com:443"]}]}`)
	writePromotionFile(t, checkout, "platform/egress/allocation.json", allocation)
	writer := filestest.New()
	_, err = PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, writer, sopstest.New())
	if err != nil {
		t.Fatal(err)
	}
	// staging keeps 30101, aaa/prod takes 30102, and the new production takes 30103, as a whole-tree render would.
	if !bytes.Contains(writer.Contents["v2-apps/instances/demo-orders/prod/helmrelease.json"], []byte(":30103")) {
		t.Fatal("production did not reserve the previous port and the other instance's new port")
	}
	for path := range writer.Contents {
		if strings.Contains(path, "/staging/") || strings.Contains(path, "/aaa/") || path == "platform/egress/allocation.json" {
			t.Fatalf("promotion overwrote another instance or the shared allocation: %s", path)
		}
	}
}

func TestPromoteFirstInAllocationFailuresHaveNoEffects(t *testing.T) {
	for _, test := range []struct {
		name, document string
		directory      bool
	}{
		{"malformed", `{`, false},
		{"unsupported", `{"kind":"v2-egress","version":2}`, false},
		{"unreadable", "", true},
		{"duplicate ports", `{"kind":"v2-egress","version":1,"revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","instances":[{"application":"other","environment":"staging","port":30101,"grants":["api.example.com:443"]},{"application":"another","environment":"staging","port":30101,"grants":["api.example.com:443"]}]}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkout := promotionCheckout(t)
			path := "platform/egress/allocation.json"
			if test.directory {
				if err := os.MkdirAll(filepath.Join(checkout.Root, path), 0755); err != nil {
					t.Fatal(err)
				}
			} else {
				writePromotionFile(t, checkout, path, []byte(test.document))
			}
			writer, encrypter := filestest.New(), sopstest.New()
			_, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, writer, encrypter)
			if err == nil || writer.Writes != 0 || len(encrypter.Calls) != 0 {
				t.Fatalf("allocation failure: error=%v writes=%d encryptions=%d", err, writer.Writes, len(encrypter.Calls))
			}
		})
	}
}

func TestPromoteExistingDatabaseNeedsAnAllocationEvenForANoOp(t *testing.T) {
	inputs := promoteInputs(t)
	prod, err := kernel.DecodeInstance(inputs.Instance)
	if err != nil {
		t.Fatal(err)
	}
	release, err := kernel.DecodeRelease(fixture(t, "r43.json"))
	if err != nil {
		t.Fatal(err)
	}
	prod.Release, prod.Storage, prod.Configuration.Replicas = release.ReleaseID, kernel.Storage{SizeMiB: 1024}, 1
	inputs.Instance, err = kernel.EncodeInstance(prod)
	if err != nil {
		t.Fatal(err)
	}
	prod.Environment = "staging"
	inputs.StagingInstance, err = kernel.EncodeInstance(prod)
	if err != nil {
		t.Fatal(err)
	}
	inputs.Release, inputs.StagingRelease = fixture(t, "r43.json"), fixture(t, "r43.json")
	prod.Environment = "prod"
	inputs.Expected, err = prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	writer := filestest.New()
	_, err = Promote(inputs, t.TempDir(), writer)
	if err == nil || !strings.Contains(err.Error(), "records render") || writer.Writes != 0 {
		t.Fatalf("missing database allocation: %v; writes=%d", err, writer.Writes)
	}
	inputs.Egress = []byte(`{"kind":"v2-egress","version":1,"revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","instances":[{"application":"demo-orders","environment":"prod","port":30111,"grants":["backup.example.com:443"]}]}`)
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil || result.Changed || writer.Writes != 0 {
		t.Fatalf("allocated database no-op: %v changed=%v writes=%d", err, result.Changed, writer.Writes)
	}
}

func TestPromoteRefusesImageRepositoryChangesBeforeWrites(t *testing.T) {
	for _, image := range []string{"registry.example/samclement/demo-orders", "ghcr.io/samclement/other"} {
		for _, sameDigest := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/same-digest=%t", image, sameDigest), func(t *testing.T) {
				inputs := promoteInputs(t)
				candidate, err := kernel.DecodeRelease(inputs.StagingRelease)
				if err != nil {
					t.Fatal(err)
				}
				current, err := kernel.DecodeRelease(inputs.Release)
				if err != nil {
					t.Fatal(err)
				}
				candidate.Artifact.Image, candidate.ReleaseID = image, ""
				if sameDigest {
					candidate.Artifact.Digest = current.Artifact.Digest
				}
				if inputs.StagingRelease, err = kernel.EncodeRelease(candidate); err != nil {
					t.Fatal(err)
				}
				staging, err := kernel.DecodeInstance(inputs.StagingInstance)
				if err != nil {
					t.Fatal(err)
				}
				if staging.Release, err = candidate.ID(); err != nil {
					t.Fatal(err)
				}
				if inputs.StagingInstance, err = kernel.EncodeInstance(staging); err != nil {
					t.Fatal(err)
				}
				writer := filestest.New()
				result, err := Promote(inputs, t.TempDir(), writer)
				var refusal *rules.Error
				if !errors.As(err, &refusal) || refusal.Code != rules.Unsupported || refusal.Field != "artifact.image" {
					t.Fatalf("expected image-repository refusal, got %v", err)
				}
				if result.Changed || len(result.Written) != 0 || writer.Writes != 0 {
					t.Fatalf("refusal changed production or wrote files: %+v, %d writes", result, writer.Writes)
				}
				// With no existing production, the same staged repository is a valid first release.
				inputs.Instance, inputs.Release, inputs.Expected = nil, nil, ""
				result, err = promote(inputs, t.TempDir(), kernel.NewUserKey([32]byte{2}), writer, sopstest.New())
				if err != nil || !result.Changed || result.Release.Artifact.Image != image || writer.Writes == 0 {
					t.Fatalf("first production did not take staging's repository: %+v, %v", result, err)
				}
			})
		}
	}
}

func TestPromoteUpdatesOffersEvenWhenTheReleaseIsAlreadySelected(t *testing.T) {
	inputs := selectedPromotion(t)
	inputs.Offers = []kernel.File{{Path: "openapi.json", Document: []byte(`{"changed":true}`)}}
	writer := filestest.New()
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || writer.Writes != 1 || !bytes.Equal(writer.Contents["v2-records/demo-orders/prod/offers/openapi.json"], inputs.Offers[0].Document) {
		t.Fatalf("offer-only promotion: changed %v, writes %d", result.Changed, writer.Writes)
	}
}

func TestPlanPromotionEmptyKeepsProductionAndNeverCallsTheWriter(t *testing.T) {
	inputs := selectedPromotion(t)
	inputs.Offers = []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}
	inputs.ProductionOffers = inputs.Offers
	plan, err := PlanPromotion(inputs, "not a replacement key")
	if err != nil {
		t.Fatal(err)
	}
	prod, err := kernel.DecodeInstance(inputs.Instance)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Changed || len(plan.Files) != 0 || len(plan.Removed) != 0 || !reflect.DeepEqual(plan.Instance, prod) {
		t.Fatalf("empty production plan: %+v", plan)
	}
	writer := filestest.New()
	writer.Fail = errors.New("no writer method may be called")
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil || result.Changed || writer.Writes != 0 || writer.Prunes != 0 || writer.Removals != 0 {
		t.Fatalf("empty execution: %+v, writer %+v, error %v", result, writer, err)
	}
}

func TestPlanPromotionDetectsAPIPathWithTheSameImageAndCommit(t *testing.T) {
	inputs := selectedPromotion(t)
	candidate, err := kernel.DecodeRelease(inputs.StagingRelease)
	if err != nil {
		t.Fatal(err)
	}
	candidate.APIPath = "/api/spec.json"
	stagePromotionRelease(t, &inputs, candidate)
	plan, err := PlanPromotion(inputs, "")
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Changed || plan.Release.Artifact != plan.Before.Artifact || plan.Release.Source != plan.Before.Source {
		t.Fatalf("API-path-only promotion: %+v", plan)
	}
	if !slices.ContainsFunc(plan.Files, func(file kernel.File) bool {
		return file.Path == "v2-records/demo-orders/prod/release.json" && bytes.Contains(file.Document, []byte(candidate.APIPath))
	}) {
		t.Fatal("plan does not carry the API path")
	}
	writer := filestest.New()
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil || !result.Changed || !reflect.DeepEqual(writer.Files, plan.Files) {
		t.Fatalf("execution differs from preview: %v", err)
	}
}

func TestPlanPromotionRemovesOffersAndRenderedFiles(t *testing.T) {
	inputs := selectedPromotion(t)
	// Production publishes an event that staging's next release no longer declares.
	prod, err := kernel.DecodeInstance(inputs.Instance)
	if err != nil {
		t.Fatal(err)
	}
	current, err := kernel.DecodeRelease(inputs.Release)
	if err != nil {
		t.Fatal(err)
	}
	current.Publishes, current.ReleaseID = []string{"created"}, ""
	current.Documents = append(current.Documents, "events")
	inputs.Release, err = kernel.EncodeRelease(current)
	if err != nil {
		t.Fatal(err)
	}
	prod.Release, err = current.ID()
	if err != nil {
		t.Fatal(err)
	}
	prod.Events.Key = kernel.NewUserKey([32]byte{2}).Public
	inputs.Instance, err = kernel.EncodeInstance(prod)
	if err != nil {
		t.Fatal(err)
	}
	inputs.Expected, err = prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := kernel.DecodeRelease(inputs.StagingRelease)
	if err != nil {
		t.Fatal(err)
	}
	stagePromotionRelease(t, &inputs, candidate)
	inputs.ProductionOffers = []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}
	plan, err := PlanPromotion(inputs, "")
	if err != nil {
		t.Fatal(err)
	}
	wantRemoved := []string{
		"v2-apps/instances/demo-orders/prod/offers/openapi.json",
		"v2-apps/instances/demo-orders/prod/stream.json",
		"v2-records/demo-orders/prod/offers/openapi.json",
	}
	if !plan.Changed || !reflect.DeepEqual(plan.Removed, wantRemoved) {
		t.Fatalf("removals: %v", plan.Removed)
	}
	writer := filestest.New()
	for _, path := range wantRemoved {
		writer.Contents[path] = []byte(`old`)
	}
	writer.Contents["unrelated/file.json"] = []byte(`keep`)
	writer.Contents["v2-apps/instances/demo-orders/prod/image-policy.json"] = []byte(`incidental drift`)
	result, err := Promote(inputs, t.TempDir(), writer)
	if err != nil || !result.Changed || !reflect.DeepEqual(writer.Files, plan.Files) || writer.Removals != len(wantRemoved) || writer.Prunes != 0 {
		t.Fatalf("execution does not match plan: %+v, %v", writer, err)
	}
	for _, path := range wantRemoved {
		if _, found := writer.Contents[path]; found {
			t.Errorf("kept %s", path)
		}
	}
	if string(writer.Contents["unrelated/file.json"]) != "keep" || string(writer.Contents["v2-apps/instances/demo-orders/prod/image-policy.json"]) != "incidental drift" {
		t.Fatal("promotion repaired unrelated drift")
	}
}

func TestPlanPromotionFirstProductionIsOffline(t *testing.T) {
	inputs := promoteInputs(t)
	inputs.Instance, inputs.Release, inputs.Expected = nil, nil, ""
	pair := kernel.NewUserKey([32]byte{2})
	plan, err := PlanPromotion(inputs, pair.Public)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Changed || plan.Before.ReleaseID != "" || plan.Instance.Events.Key != pair.Public || len(plan.Files) == 0 {
		t.Fatalf("first production: %+v", plan)
	}
	for _, file := range plan.Files {
		if strings.HasSuffix(file.Path, kernel.EventsSecretFile) {
			t.Fatal("offline plan encrypted a seed")
		}
	}
	writer, encrypter := filestest.New(), sopstest.New()
	result, err := promote(inputs, t.TempDir(), pair, writer, encrypter)
	if err != nil || !reflect.DeepEqual(result.Instance, plan.Instance) || len(encrypter.Calls) != 1 {
		t.Fatalf("first execution: %+v, %v", result, err)
	}
	for _, file := range plan.Files {
		if !bytes.Equal(writer.Contents[file.Path], file.Document) {
			t.Errorf("execution changed planned %s", file.Path)
		}
	}
}

type promotionRemoveFailure struct{ *filestest.Fake }

func (w promotionRemoveFailure) Remove(dir, path string) ([]files.Outcome, error) {
	return nil, errors.New("remove failed")
}

func TestPromoteReportsRemovalFailureAfterWriting(t *testing.T) {
	inputs := selectedPromotion(t)
	inputs.Offers = []kernel.File{{Path: "openapi.json", Document: []byte(`new`)}}
	inputs.ProductionOffers = []kernel.File{{Path: "old.json", Document: []byte(`old`)}}
	writer := promotionRemoveFailure{filestest.New()}
	result, err := Promote(inputs, t.TempDir(), writer)
	if err == nil || err.Error() != "remove failed" || !result.Changed || len(result.Written) != len(writer.Files) || writer.Writes != 1 {
		t.Fatalf("partial execution: %+v, %v", result, err)
	}
}

func TestPromoteFirstInReadsBothOfferSetsAndRemovesObsoleteCopies(t *testing.T) {
	checkout := promotionCheckout(t)
	first, err := PromoteFirstIn(checkout, "demo-orders", "prod", "", [32]byte{2}, 0, files.New(), sopstest.New())
	if err != nil {
		t.Fatal(err)
	}
	revision, err := first.Instance.Revision()
	if err != nil {
		t.Fatal(err)
	}
	writePromotionFile(t, checkout, "v2-records/demo-orders/staging/offers/openapi.json", []byte(`{"changed":true}`))
	for _, path := range []string{"v2-records/demo-orders/prod/offers/old.json", "v2-apps/instances/demo-orders/prod/offers/old.json"} {
		writePromotionFile(t, checkout, path, []byte(`old`))
	}
	unused := sopstest.New()
	result, err := PromoteFirstIn(checkout, "demo-orders", "prod", revision, [32]byte{3}, 0, files.New(), unused)
	if err != nil || !result.Changed || len(unused.Calls) != 0 {
		t.Fatalf("offer-only checkout promotion: %+v, %v", result, err)
	}
	for _, folder := range []string{"v2-records/demo-orders/prod/offers", "v2-apps/instances/demo-orders/prod/offers"} {
		body, err := os.ReadFile(filepath.Join(checkout.Root, folder, "openapi.json"))
		if err != nil || string(body) != `{"changed":true}` {
			t.Fatalf("offered bytes in %s: %s, %v", folder, body, err)
		}
		if _, err := os.Stat(filepath.Join(checkout.Root, folder, "old.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("old offer in %s: %v", folder, err)
		}
	}
	writer := filestest.New()
	writer.Fail = errors.New("no file effects on an empty plan")
	again, err := PromoteFirstIn(checkout, "demo-orders", "prod", revision, [32]byte{3}, 0, writer, unused)
	if err != nil || again.Changed || writer.Writes != 0 || writer.Prunes != 0 || writer.Removals != 0 {
		t.Fatalf("repeat checkout promotion: %+v, writer %+v, %v", again, writer, err)
	}
}

func TestPlanPromotionOfferDifferences(t *testing.T) {
	for _, test := range []struct {
		name          string
		before, after []kernel.File
		changed       bool
		removed       int
	}{
		{"identical", []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}, []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}, false, 0},
		{"changed bytes", []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}, []kernel.File{{Path: "openapi.json", Document: []byte(`{"new":true}`)}}, true, 0},
		{"only removal", []kernel.File{{Path: "openapi.json", Document: []byte(`{}`)}}, nil, true, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			inputs := selectedPromotion(t)
			inputs.ProductionOffers, inputs.Offers = test.before, test.after
			plan, err := PlanPromotion(inputs, "")
			if err != nil || plan.Changed != test.changed || len(plan.Removed) != test.removed {
				t.Fatalf("offer difference: changed %v, removed %v, error %v", plan.Changed, plan.Removed, err)
			}
		})
	}
}
