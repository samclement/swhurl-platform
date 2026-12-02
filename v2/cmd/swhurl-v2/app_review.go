package main

import (
	"flag"
	"slices"
	"strings"

	"github.com/samclement/swhurl-platform/v2/kernel"
)

// appReview decodes each operation's own argv into the existing review declaration and steps. Composite scale and
// connect requests keep their grammar in the console; setting commands state just one setting each.
func (r request) appReview() *changeSpec {
	s := *r.review
	s.app, s.env, s.revision = r.app, r.env, r.expected
	switch r.command {
	case "team":
		s.kind = map[kernel.TeamAction]string{
			kernel.AddTeam: "team-add", kernel.DescribeTeam: "team-edit", kernel.RenameTeam: "team-edit",
			kernel.RemoveTeam: "team-remove", kernel.GiveChannel: "team-channel-set", kernel.DropChannel: "team-channel-remove",
		}[kernel.TeamAction(r.action)]
		s.team, s.description, s.rename, s.transport = r.team, r.description, r.rename, r.transport
		s.registryAction = kernel.TeamAction(r.action)
	case "create":
		s.kind, s.env, s.team, s.image, s.exposure = "new", "staging", r.team, r.image, r.exposure
	case "app deploy":
		s.kind = "deploy"
	case "remove", "promote":
		s.kind, s.volumeSize = r.command, r.volumeSize
	case "app scale":
		s.kind, s.replicas = "scale", r.replicas
	case "app memory":
		s.kind, s.limit = "scale", r.limit
	case "app expose":
		s.kind, s.exposure = "expose", r.exposure
	case "app move":
		s.kind, s.team = "team", r.team
	default:
		r.appDeclarationReview(&s)
	}
	return &s
}

// appDeclarationReview binds the setting verbs that state a delta rather than a whole scalar.
func (r request) appDeclarationReview(s *changeSpec) {
	switch r.command {
	case "app connect":
		s.kind, s.calls = "connect", r.add
	case "app subscribe":
		s.kind, s.subscriptions = "connect", r.add
	case "app disconnect":
		s.kind, s.dropCalls = "disconnect", r.drop
	case "app unsubscribe":
		s.kind, s.dropSubscriptions = "disconnect", r.drop
	case "app allow":
		s.kind, s.allows = "allow", r.add
	case "app disallow":
		s.kind, s.disallows = "allow", r.drop
	case "app egress":
		s.kind, s.grants, s.dropGrants = "egress", r.add, r.drop
	}
}

// appEffectValid separates the two effects' inputs: a review always edits its downloaded Git base, never the local
// record tree or its rendered output. --expect pins that base; it does not assert that main has not advanced.
func (r request) appEffectValid(flags *flag.FlagSet) bool {
	valid := r.command != "team" || r.teamActionValid()
	flags.Visit(func(f *flag.Flag) { valid = valid && r.appEffectFlagAllowed(f.Name) })
	if !valid || !r.openPR {
		return valid
	}
	identity := r.review.requestedBy
	return r.appReviewTargetValid() && strings.TrimSpace(identity) != "" && !strings.ContainsAny(identity, "\r\n")
}

// appReviewTargetValid distinguishes a review's source environment from record promotion's target.
func (r request) appReviewTargetValid() bool {
	if r.command == "team" {
		return r.team != ""
	}
	if r.app == "" {
		return false
	}
	if r.command == "create" {
		return r.team != "" && r.image != ""
	}
	if r.command == "app deploy" {
		return r.env == "staging"
	}
	if r.command == "promote" {
		return r.env == "staging" && r.review.image != ""
	}
	return r.env == "staging" || r.env == "prod"
}

// appEffectFlagAllowed refuses even explicitly empty or false flags from the other effect's context.
func (r request) appEffectFlagAllowed(name string) bool {
	if r.openPR {
		if slices.Contains([]string{"records", "profile", "out", "calls", "egress", "instance", "release", "current-release"}, name) {
			return false
		}
		return !(name == "expect" && r.expected == "" || name == "repository" && r.review.repository == "")
	}
	switch name {
	case "image":
		return r.command == "create"
	case "expect":
		return slices.Contains([]string{"promote", "app deploy"}, r.command)
	case "env":
		return !slices.Contains([]string{"app move", "app deploy"}, r.command)
	}
	return !slices.Contains([]string{"requested-by", "repository", "dry-run"}, name)
}
