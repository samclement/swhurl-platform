package delivery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/files/filestest"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// fixture reads one document from the kernel's own fixtures. (Copied from orchestration/deploy_test.go.)
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "testdata", name)
	if name == "profile.json" {
		path = filepath.Join("..", "profile.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// promotionCheckout holds only staging, so the first promotion must create production.
func promotionCheckout(t *testing.T) files.Checkout {
	t.Helper()
	root := t.TempDir()
	for path, name := range map[string]string{
		"v2-records/demo-orders/app.json":              "app.json",
		"v2-records/demo-orders/staging/instance.json": "staging.json",
		"v2-records/demo-orders/staging/release.json":  "r42.json",
		"profile.json": "profile.json",
	} {
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, fixture(t, name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	offers := filepath.Join(root, "v2-records/demo-orders/staging/offers")
	if err := os.MkdirAll(offers, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(offers, "openapi.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	return files.Checkout{Root: root, Records: filepath.Join(root, "v2-records"), Profile: filepath.Join(root, "profile.json")}
}

func writePromotionFile(t *testing.T, checkout files.Checkout, path string, body []byte) {
	t.Helper()
	target := filepath.Join(checkout.Root, path)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, body, 0644); err != nil {
		t.Fatal(err)
	}
}

// selectedPromotion keeps staging's release already selected in production, but production's own settings.
func selectedPromotion(t *testing.T) PromoteInputs {
	t.Helper()
	inputs := promoteInputs(t)
	writer := filestest.New()
	if _, err := Promote(inputs, t.TempDir(), writer); err != nil {
		t.Fatal(err)
	}
	inputs.Instance = writer.Contents["v2-records/demo-orders/prod/instance.json"]
	inputs.Release = writer.Contents["v2-records/demo-orders/prod/release.json"]
	prod, err := kernel.DecodeInstance(inputs.Instance)
	if err != nil {
		t.Fatal(err)
	}
	inputs.Expected, err = prod.Revision()
	if err != nil {
		t.Fatal(err)
	}
	return inputs
}

func stagePromotionRelease(t *testing.T, inputs *PromoteInputs, release kernel.ReleaseBundle) {
	t.Helper()
	var err error
	release.ReleaseID = ""
	inputs.StagingRelease, err = kernel.EncodeRelease(release)
	if err != nil {
		t.Fatal(err)
	}
	staging, err := kernel.DecodeInstance(inputs.StagingInstance)
	if err != nil {
		t.Fatal(err)
	}
	staging.Release, err = release.ID()
	if err != nil {
		t.Fatal(err)
	}
	inputs.StagingInstance, err = kernel.EncodeInstance(staging)
	if err != nil {
		t.Fatal(err)
	}
}
