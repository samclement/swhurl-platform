package delivery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
)

// fixture reads one document from the kernel's own fixtures. (Copied from orchestration/deploy_test.go.)
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", name))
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
