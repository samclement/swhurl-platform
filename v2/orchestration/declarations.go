package orchestration

import "github.com/samclement/swhurl-platform/v2/operations"

// The team registry's requests the console opens (docs/api-surface-review.md#5-the-top-level-api-this-exercise-defines):
// orchestration changes the registry (ChangeRegistryIn), so it declares them; an app's membership of a team is apps'
// v2-team. A registry request names a team and no environment. Each call answers a fresh value.

// registryRequest is one registry request: its flags, what it needs beyond the review, the refusals its change has,
// and what it leaves.
func registryRequest(id string, takes, needs, refusals []string, result string) operations.Declaration {
	return operations.Declaration{
		ID:    id,
		Takes: takes,
		Preconditions: append([]string{
			"who asked: the signed-in identity, or --requested-by",
			"a GitHub repository and token to open the pull request with",
		}, needs...),
		Refusals: append([]string{
			"no team named (the change's environment check)",
			"a stated flag Takes does not list, the first by name (the console's flag check)",
			"a team name, description or channel the registry cannot hold (ChangeTeams)",
		}, refusals...),
		Result:   "a pull request whose commit " + result + " and renders the notification routes the registry derives",
		Effects:  []string{"review"},
		Surfaces: []string{"cli", "console"},
	}
}

// TeamAddDeclaration registers a new team, with its description.
func TeamAddDeclaration() operations.Declaration {
	return registryRequest("team-add", []string{"description"}, nil,
		[]string{"team_exists: a team of that name is registered (ChangeTeams)"}, "adds the team to the registry")
}

// TeamEditDeclaration is a team's new description and, when it names another, its new name.
func TeamEditDeclaration() operations.Declaration {
	return registryRequest("team-edit", []string{"description", "rename"}, nil, []string{
		"no_team: the registry holds no team of that name (ChangeTeams)",
		"team_exists or team_in_use: a rename onto a registered team, or of one a record names or grants (ChangeTeams)",
	}, "changes the team's description and name")
}

// TeamRemoveDeclaration deletes a team nothing names, once its channel is gone.
func TeamRemoveDeclaration() operations.Declaration {
	return registryRequest("team-remove", nil, nil, []string{
		"no_team: the registry holds no team of that name (ChangeTeams)",
		"team_in_use: a record names or grants the team, or it keeps a channel (ChangeTeams)",
	}, "deletes the team from the registry")
}

// ChannelSetDeclaration gives a team its notification channel, its address encrypted beside the registry.
func ChannelSetDeclaration() operations.Declaration {
	return registryRequest("team-channel-set", []string{"transport"},
		[]string{"the channel's address on standard input, never in an argument"}, []string{
			"no_team: the registry holds no team of that name (ChangeTeams)",
			"channel_taken: another team's channel has the name (ChangeTeams)",
			"an address that is not an ntfy topic URL (ChannelSecret)",
		}, "gives the team its channel with the address encrypted")
}

// ChannelRemoveDeclaration drops a team's notification channel and its encrypted address.
func ChannelRemoveDeclaration() operations.Declaration {
	return registryRequest("team-channel-remove", nil, nil, []string{
		"no_team: the registry holds no team of that name (ChangeTeams)",
		"a team with no channel (ChangeTeams)",
	}, "drops the team's channel and its encrypted address")
}
