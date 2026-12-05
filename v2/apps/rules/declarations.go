// Package rules is the apps capability's pure rules. So far it holds the requests apps declares for the console's
// kinds (docs/api.md#operation-contract): a new app, its settings, its team and
// removing an instance. Each declaration states what the request means; the console's table keeps only its review.
package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// reviewed are the preconditions of every request apps offers as a review: who asked, and where the pull request goes.
func reviewed() []string {
	return []string{
		"who asked: the signed-in identity, or --requested-by",
		"a GitHub repository and token to open the pull request with",
	}
}

// NewDeclaration is a new app: its staging records stated from the image its repository published, then the other
// settings it was asked for.
func NewDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "new",
		Takes:         []string{"team", "exposure", "call", "subscribe", "allow", "grant", "replicas", "limit", "image", "preface"},
		Needs:         []string{"team", "image"},
		Envs:          []string{"staging"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"a flag of Needs not stated, the first by name (the console's flag check)",
			"nothing_requested: no team among the settings (the console's new steps)",
			"the_image_names_no_app_repository, or a label the published image does not state (apps' create)",
			"already_set or a value the kernel rule refuses (apps' Edit)",
		},
		Result:   "a pull request whose commit adds the app's staging records, applies its other settings and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// ScaleDeclaration is the instance's size, as the scale form asks for it: its replicas and its memory, one of the two
// at least.
func ScaleDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "scale",
		Takes:         []string{"replicas", "limit"},
		Any:           []string{"replicas", "limit"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_requested: no setting stated (the console's setting steps)",
			"already_set or a value the kernel rule refuses (apps' Edit)",
		},
		Result:   "a pull request whose commit edits the instance's size and renders what it derives",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// ExposeDeclaration is who can reach the instance, as the access form asks for it.
func ExposeDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "expose",
		Takes:         []string{"exposure"},
		Needs:         []string{"exposure"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"a flag of Needs not stated (the console's flag check)",
			"nothing_requested: no setting stated (the console's setting steps)",
			"already_set or a value the kernel rule refuses (apps' Edit)",
		},
		Result:   "a pull request whose commit edits the instance's exposure and renders what it derives",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// TeamDeclaration is the app's team: an app-level setting, so whichever environment asked, both are rewritten.
func TeamDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "team",
		Takes:         []string{"team"},
		Needs:         []string{"team"},
		Envs:          []string{"staging", "prod"},
		BothEnvs:      true,
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"a flag of Needs not stated (the console's flag check)",
			"nothing_requested: no setting stated (the console's setting steps)",
			"already_set or the_app_has_no_instance (apps' SetTeam)",
		},
		Result:   "a pull request whose commit changes the app's team and renders what both environments derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// RemoveDeclaration is one instance deleted with everything v2 rendered for it.
func RemoveDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "remove",
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"any stated flag, the first by name (the console's flag check)",
			"called_by or subscribed_by: another instance still calls it or receives its events (apps' remove)",
		},
		Result:   "a pull request whose commit deletes the instance's records and compiled folder (including its auth ConfigMap), removes its unit and renders what the rest derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}
