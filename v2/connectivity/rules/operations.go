package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// Connectivity declares the console's three connectivity kinds. connect is transitional: it states calls and event
// subscriptions in one request, is not the future app connect and app subscribe, and offers no record effect the
// command does not already have; disconnect is its reverse, and allow states who may call the instance. Each
// edits the instance's record as a delta, and each call answers a fresh value, so no caller can change another's.

// reviewed are the preconditions of every connectivity request: who asked, and where the pull request goes.
func reviewed() []string {
	return []string{
		"who asked: the signed-in identity, or --requested-by",
		"a GitHub repository and token to open the pull request with",
	}
}

// ConnectDeclaration is the transitional connect: calls to add and events to subscribe to.
func ConnectDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "connect",
		Takes:         []string{"call", "subscribe"},
		Any:           []string{"call", "subscribe"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the change would state every call and subscription the record already has (Connect)",
		},
		Result:   "a pull request whose commit edits the instance's calls and subscriptions and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// DisconnectDeclaration is calls to drop and event subscriptions to end.
func DisconnectDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "disconnect",
		Takes:         []string{"drop-call", "drop-subscription"},
		Any:           []string{"drop-call", "drop-subscription"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the change would remove nothing the record states (Connect)",
		},
		Result:   "a pull request whose commit edits the instance's calls and subscriptions and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// AllowDeclaration is who may call the instance: grants to add and to revoke.
func AllowDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:            "allow",
		Takes:         []string{"allow", "disallow"},
		Any:           []string{"allow", "disallow"},
		Envs:          []string{"staging", "prod"},
		Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the record's grants already are what was asked for (Allow)",
		},
		Result:   "a pull request whose commit edits the instance's grants and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// EgressDeclaration is the outside hosts to grant and revoke. The CLI offers review; the console has no form.
func EgressDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:    "egress",
		Takes: []string{"grant", "drop-grant"}, Any: []string{"grant", "drop-grant"},
		Envs: []string{"staging", "prod"}, Preconditions: reviewed(),
		Refusals: []string{
			"an environment Envs does not list (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the record's outside hosts already are what was asked for (Egress)",
			"a host the record's egress parser refuses (Egress)",
		},
		Result:  "a pull request whose commit edits the instance's outside hosts and renders what they derive",
		Effects: []string{"review"}, Surfaces: []string{"cli"},
	}
}
