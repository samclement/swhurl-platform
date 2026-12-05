package delivery_test

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/samclement/swhurl-platform/v2/console"
	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

func TestFirstProductionPreviewKeepsCalleeAuth(t *testing.T) {
	fixture := func(name string) []byte {
		t.Helper()
		path := filepath.Join("..", "testdata", name)
		if name == "profile.json" {
			path = filepath.Join("..", "profile.json")
		}
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	for _, role := range []string{"callee", "unconnected"} {
		t.Run(role, func(t *testing.T) {
			inputs := delivery.PromoteInputs{StagingInstance: fixture("staging.json"),
				StagingRelease: fixture("r42.json"), App: fixture("app.json"), Profile: fixture("profile.json")}
			callee := role == "callee"
			if callee {
				inputs.Calls = []byte(`{"kind":"v2-calls","version":1,"revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					"pairs":[{"caller":"demo-shop","callee":"demo-orders","environment":"prod","port":8080}]}`)
			}
			plan, err := delivery.PlanPromotion(inputs, kernel.NewUserKey([32]byte{2}).Public)
			if err != nil {
				t.Fatal(err)
			}
			if !plan.Changed || plan.Before.ReleaseID != "" {
				t.Fatal("expected a first-production plan")
			}
			var archive bytes.Buffer
			writer := tar.NewWriter(&archive)
			authPath := "v2-apps/instances/demo-orders/prod/auth.json"
			var auth []byte
			for _, file := range plan.Files {
				if file.Path == authPath {
					auth = file.Document
				}
				if err := writer.WriteHeader(&tar.Header{Name: "repo-commit/" + file.Path, Mode: 0o644,
					Size: int64(len(file.Document)), Typeflag: tar.TypeReg}); err != nil {
					t.Fatal(err)
				}
				if _, err := writer.Write(file.Document); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			preview, err := console.FilterTarball(archive.Bytes(), true)
			if err != nil {
				t.Fatal(err)
			}
			kept, found := preview[authPath]
			if (len(auth) > 0) != callee || found != callee || !bytes.Equal(kept, auth) {
				t.Fatalf("callee=%v planned auth=%v preview auth=%v identical=%v", callee,
					len(auth) > 0, found, bytes.Equal(kept, auth))
			}
		})
	}
}
