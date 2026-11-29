package rules

import "github.com/samclement/swhurl-platform/v2/operations"

// Connectivity declares one operation so far, and only transitionally: the console's v2-connect, which states calls
// and event subscriptions in one request. It is not the future app connect and app subscribe, and it offers no record
// effect the command does not already have; the other connectivity kinds keep their grammar in the console's table
// until each is declared.

// ConnectDeclaration is the transitional v2-connect: calls to add and events to subscribe to, applied to the
// instance's record as a delta. Each call answers a fresh value, so no caller can change another's.
func ConnectDeclaration() operations.Declaration {
	return operations.Declaration{
		ID:    "v2-connect",
		Takes: []string{"call", "subscribe"},
		Any:   []string{"call", "subscribe"},
		Envs:  []string{"staging", "prod"},
		Preconditions: []string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
		},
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
