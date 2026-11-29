package rules

// An operation is one request the top-level API declares in the capability that owns its meaning
// (docs/api-surface-review.md#5-the-top-level-api-this-exercise-defines). Connectivity declares one so far, and only
// transitionally: the console's v2-connect, which states calls and event subscriptions in one request. It is not the
// future app connect and app subscribe, and it offers no record effect the command does not already have; the other
// connectivity kinds keep their grammar in the console's table until each is declared.

// OperationDeclaration is one declared connectivity request: its grammar, what it is to, and what it may do.
type OperationDeclaration struct {
	// ID is the operation's one name, as the console's kind and branch name it today.
	ID string
	// Takes are the flags the request may state, Needs the ones it must, and Any a group it needs one of.
	Takes, Needs, Any []string
	// Envs are the environments the request may name, one at a time.
	Envs []string
	// Preconditions are what the caller must supply before the request is read at all.
	Preconditions []string
	// Refusals are what the request is refused for, each naming the code or check that words it; the sentence stays
	// its producer's.
	Refusals []string
	// Result is what an accepted request leaves behind.
	Result string
	// Effects are the effect classes it offers, and Surfaces the adapters that run it.
	Effects, Surfaces []string
}

// ConnectDeclaration is the transitional v2-connect: calls to add and events to subscribe to, applied to the
// instance's record as a delta. Each call answers a fresh value, so no caller can change another's.
func ConnectDeclaration() OperationDeclaration {
	return OperationDeclaration{
		ID:    "v2-connect",
		Takes: []string{"call", "subscribe"},
		Any:   []string{"call", "subscribe"},
		Envs:  []string{"staging", "prod"},
		Preconditions: []string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
		},
		Refusals: []string{
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"no flag of Any stated (the console's flag check)",
			"nothing_changed: the record already states every call and subscription asked for (ConnectionSettings)",
		},
		Result:   "a pull request whose commit edits the instance's calls and subscriptions and renders what they derive",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}
