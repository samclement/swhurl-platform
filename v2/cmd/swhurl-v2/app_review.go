package main

import (
	"flag"
	"slices"
	"strings"
)

// appReview decodes each operation's own argv into the existing review declaration and steps. Composite scale and
// connect requests keep their grammar on change and the console; setting commands state just one setting each.
func (r request) appReview() *changeSpec {
	s := *r.review
	s.app, s.env = r.app, r.env
	switch r.command {
	case "remove":
		s.kind = "remove"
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
	valid := true
	flags.Visit(func(f *flag.Flag) { valid = valid && r.appEffectFlagAllowed(f.Name) })
	if !valid || !r.openPR {
		return valid
	}
	if r.env != "staging" && r.env != "prod" {
		return false
	}
	identity := r.review.requestedBy
	return r.app != "" && strings.TrimSpace(identity) != "" && !strings.ContainsAny(identity, "\r\n")
}

// appEffectFlagAllowed refuses even explicitly empty or false flags from the other effect's context.
func (r request) appEffectFlagAllowed(name string) bool {
	if r.openPR {
		if slices.Contains([]string{"records", "profile", "out", "calls", "egress"}, name) {
			return false
		}
		return !(name == "expect" && r.review.revision == "" || name == "repository" && r.review.repository == "")
	}
	return !slices.Contains([]string{"requested-by", "repository", "expect", "dry-run"}, name) &&
		(name != "env" || r.command != "app move")
}
