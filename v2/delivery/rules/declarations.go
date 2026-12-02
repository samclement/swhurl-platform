package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// PromoteDeclaration is the console's promote (docs/api.md#operation-contract):
// production selects the release staging selects. A first promotion copies staging's facts with production's own
// volume and broker identity; later promotions keep production's facts. It writes production's record pair
// beside staging's. Each call answers a fresh value.
func PromoteDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:        "promote",
		Takes:     []string{"image"},
		Envs:      []string{"staging"},
		TargetEnv: "prod",
		BothEnvs:  true,
		Preconditions: []string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
			"first production needs a fresh broker identity and a stated size for any new volume",
		},
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"stale_review: staging selects another image than the --image a person reviewed (the console's promote steps)",
			"wrong_release or wrong_application: the candidate is not staging's release, or crosses apps (SelectPromotion)",
			"unsupported: a volume's user would change (SelectPromotion), or a first production volume has no stated size (StartProduction)",
			"invalid: invalid staging facts, a source outside staging, or a missing, reused or invalid production broker key (StartProduction)",
			"stale_instance: production's record changed since the working copy was read (kernel's SelectRelease)",
		},
		Result:   "a pull request whose commit selects staging's release in production's record and renders what it derives",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// DeployDeclaration discovers the newest published image for one staging instance, in the reviewed Git base.
func DeployDeclaration() operations.Declaration {
	return operations.Declaration{
		ID: "deploy", Envs: []string{"staging"},
		Preconditions: []string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
			"one staging app in the downloaded Git base; --expect pins that base, not freshness",
		},
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list (the console's flag check)",
			"no_tag_matches: the registry has no image matching the delivery policy",
			"invalid image metadata or an unsupported declaration (DeployImage)",
			"stale_instance: the instance changed since the working copy was read (SelectRelease)",
			"nothing to propose: staging already selects the newest image; no render or publication",
			"failed record, registry, render or GitHub I/O stops the review",
		},
		Result:  "a pull request selecting the newest image's own declaration in one staging instance and rendering what it derives",
		Effects: []string{"review"}, Surfaces: []string{"cli"},
	}
}
