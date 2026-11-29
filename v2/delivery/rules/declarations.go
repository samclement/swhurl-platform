package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// PromoteDeclaration is the console's v2-promote (docs/api-surface-review.md#5-the-top-level-api-this-exercise-defines):
// production selects the release staging selects. It names staging and changes production, writing production's
// record pair beside staging's. Each call answers a fresh value.
func PromoteDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:        "v2-promote",
		Takes:     []string{"image"},
		Envs:      []string{"staging"},
		TargetEnv: "prod",
		BothEnvs:  true,
		Preconditions: []string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
		},
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"stale_review: staging selects another image than the --image a person reviewed (the console's promote steps)",
			"wrong_release or wrong_application: the candidate is not staging's release, or crosses apps (SelectPromotion)",
			"unsupported: a volume's user would change (SelectPromotion)",
			"stale_instance: production's record changed since the working copy was read (kernel's SelectRelease)",
		},
		Result:   "a pull request whose commit selects staging's release in production's record and renders what it derives",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}
