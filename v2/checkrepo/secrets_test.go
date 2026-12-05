package checkrepo_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/samclement/swhurl-platform/v2/adapters/git"
	"github.com/samclement/swhurl-platform/v2/adapters/git/gittest"
	"github.com/samclement/swhurl-platform/v2/adapters/manifests"
	"github.com/samclement/swhurl-platform/v2/checkrepo"
	"github.com/samclement/swhurl-platform/v2/orchestration"
)

func TestCheckRepoCompiledSecrets(t *testing.T) {
	const folder = "v2-apps/instances/app/staging/"
	const backup = `{"apiVersion":"v1","kind":"Secret","metadata":{"name":"app-backup","namespace":"app-staging"},"type":"Opaque","stringData":{"AWS_ACCESS_KEY_ID":"${BACKUP_AWS_ACCESS_KEY_ID}","AWS_SECRET_ACCESS_KEY":"${BACKUP_AWS_SECRET_ACCESS_KEY}"}}`
	const plain = `{"apiVersion":"v1","kind":"Secret","metadata":{"name":"fixture"},"stringData":{"key":"fixture-plaintext"}}`
	cases := []struct {
		name, file, content string
		change              func(map[string]any)
		refused             bool
		secrets             int
	}{
		{name: "compiled plaintext JSON", file: folder + "secret.json", content: plain, refused: true},
		{name: "compiled plaintext YAML", file: folder + "secret.yaml", content: "apiVersion: v1\nkind: Secret\nmetadata: {name: fixture}\nstringData: {key: fixture-plaintext}\n", refused: true},
		{name: "platform plaintext JSON", file: "platform/service/secret.json", content: plain, refused: true},
		{name: "cluster plaintext JSON", file: "clusters/home/secret.json", content: plain, refused: true},
		{name: "infra plaintext YAML", file: "infra/service/secret.yml", content: "kind: Secret\nstringData: {key: fixture-plaintext}\n", refused: true},
		{name: "generated backup", file: folder + "backup-secret.json", content: backup, secrets: 1},
		{name: "plaintext backup filename", file: folder + "backup-secret.json", content: plain, refused: true},
		{name: "wrong backup filename", file: folder + "other.json", content: backup, refused: true},
		{name: "legacy backup filename", file: folder + "backup.yaml", content: backup, refused: true},
		{name: "platform backup filename", file: "platform/service/backup-secret.json", content: backup, refused: true},
		{name: "nested backup filename", file: folder + "nested/backup-secret.json", content: backup, refused: true},
		{name: "wrong backup name", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["metadata"].(map[string]any)["name"] = "other" }, refused: true},
		{name: "wrong backup namespace", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["metadata"].(map[string]any)["namespace"] = "other" }, refused: true},
		{name: "wrong backup type", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["type"] = "kubernetes.io/basic-auth" }, refused: true},
		{name: "wrong backup API", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["apiVersion"] = "other/v1" }, refused: true},
		{name: "mixed plaintext", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["stringData"].(map[string]any)["AWS_ACCESS_KEY_ID"] = "fixture-plaintext" }, refused: true},
		{name: "unknown substitution", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["stringData"].(map[string]any)["AWS_ACCESS_KEY_ID"] = "${OTHER}" }, refused: true},
		{name: "swapped substitution", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) {
			s["stringData"].(map[string]any)["AWS_ACCESS_KEY_ID"] = "${BACKUP_AWS_SECRET_ACCESS_KEY}"
		}, refused: true},
		{name: "extra substitution", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["stringData"].(map[string]any)["extra"] = "${BACKUP_AWS_ACCESS_KEY_ID}" }, refused: true},
		{name: "missing substitution", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { delete(s["stringData"].(map[string]any), "AWS_ACCESS_KEY_ID") }, refused: true},
		{name: "empty stringData", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["stringData"] = map[string]any{} }, refused: true},
		{name: "additional data", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["data"] = map[string]any{"key": "Zml4dHVyZQ=="} }, refused: true},
		{name: "empty data", file: folder + "backup-secret.json", content: backup, change: func(s map[string]any) { s["data"] = map[string]any{} }, refused: true},
		{name: "encrypted event seed", file: folder + "events.sops.yaml", content: `{"apiVersion":"v1","kind":"Secret","metadata":{"name":"fixture"},"stringData":{"key":"ENC[AES256_GCM,fixture]"},"sops":{"age":[{"recipient":"fixture"}],"mac":"ENC[fixture]","encrypted_regex":"^(data|stringData)$"}}`, secrets: 1},
		{name: "plaintext sops payload", file: folder + "events.sops.yaml", content: `{"kind":"Secret","stringData":{"key":"fixture-plaintext"},"sops":{"age":[{}],"mac":"ENC[fixture]","encrypted_regex":"^(data|stringData)$"}}`, refused: true},
		{name: "ordinary compiled JSON", file: folder + "namespace.json", content: `{"apiVersion":"v1","kind":"Namespace","metadata":{"name":"app-staging"}}`},
		{name: "compiled invalid JSON", file: folder + "secret.json", content: `{`, refused: true},
		{name: "compiled scalar", file: folder + "secret.yaml", content: `not a manifest`, refused: true},
		{name: "OpenAPI offer", file: folder + "offers/openapi.json", content: `{"openapi":"3.1.0","info":{"title":"fixture"}}`},
		{name: "flag offer array", file: folder + "offers/flags.json", content: `[]`},
		{name: "AsyncAPI offer", file: folder + "offers/asyncapi.yaml", content: "asyncapi: 3.0.0\n"},
		{name: "app named offers is still scanned", file: "v2-apps/instances/offers/staging/secret.json", content: plain, refused: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := tc.content
			if tc.change != nil {
				var secret map[string]any
				if err := json.Unmarshal([]byte(content), &secret); err != nil {
					t.Fatal(err)
				}
				tc.change(secret)
				data, err := json.Marshal(secret)
				if err != nil {
					t.Fatal(err)
				}
				content = string(data)
			}
			files := map[string]string{checkrepo.Catalogue: `{"kind":"platform-names","version":1,"names":[]}`, tc.file: content}
			read := func(path string) ([]byte, error) {
				if data, ok := files[path]; ok {
					return []byte(data), nil
				}
				return nil, fs.ErrNotExist
			}
			report, err := orchestration.CheckRepo("/repo", gittest.New("/repo", git.Checkout{Present: []string{checkrepo.Catalogue, tc.file}}), manifests.YAML{}, read)
			if err != nil {
				t.Fatal(err)
			}
			for _, result := range report.Results {
				if result.Check != "sops-secrets" {
					continue
				}
				if got := len(result.Problems) > 0; got != tc.refused {
					t.Fatalf("refused = %v, want %v; problems: %v", got, tc.refused, result.Problems)
				}
				if !tc.refused && !strings.HasPrefix(result.Okay, fmt.Sprintf("%d Git-managed Secrets ", tc.secrets)) {
					t.Fatalf("success result %q does not count %d Secrets", result.Okay, tc.secrets)
				}
				return
			}
			t.Fatal("missing sops-secrets check")
		})
	}
}
