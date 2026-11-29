package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// Connectivity declares the console's three connectivity kinds. v2-connect is transitional: it states calls and event
// subscriptions in one request, is not the future app connect and app subscribe, and offers no record effect the
// command does not already have; v2-disconnect is its reverse, and v2-allow states who may call the instance. Each
// edits the instance's record as a delta, and each call answers a fresh value, so no caller can change another's.

// reviewed are the preconditions of every connectivity request: who asked, and where the pull request goes.
func reviewed() []string {
	return []string{
		"who asked: the signed-in identity, or --requested-by",
		"a GitHub repository and token to open the pull request with",
	}
}

// ConnectDeclaration is the transitional v2-connect: calls to add and events to subscribe to.
func ConnectDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "v2-connect",
		Takes:         []string{"call", "subscribe"},
		Any:           []string{"call", "subscribe"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the record already states every call and subscription asked for (ConnectionSettings)",
		},
		Result:   "a pull request whose commit edits the instance's calls and subscriptions and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// DisconnectDeclaration is calls to drop and event subscriptions to end.
func DisconnectDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "v2-disconnect",
		Takes:         []string{"drop-call", "drop-subscription"},
		Any:           []string{"drop-call", "drop-subscription"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: a list it would change, calls or subscriptions, would stay as it is (ConnectionSettings)",
		},
		Result:   "a pull request whose commit edits the instance's calls and subscriptions and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// AllowDeclaration is who may call the instance: grants to add and to revoke.
func AllowDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "v2-allow",
		Takes:         []string{"allow", "disallow"},
		Any:           []string{"allow", "disallow"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the record's grants already are what was asked for (AllowSettings)",
		},
		Result:   "a pull request whose commit edits the instance's grants and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}
