package workstreams

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// cited is a commit a page names: an abbreviated or full hash in backticks.
var cited = regexp.MustCompile("`([0-9a-f]{7,40})`")

// trackedProblems: every path a row owns must hold a tracked file, not merely exist on this disk. An untracked
// folder only exists in one checkout, so a claim it satisfies would fail on a fresh clone.
func (c Checkout) trackedProblems(rows []row) []string {
	var found []string
	for _, r := range rows {
		for _, path := range r.paths {
			if !slices.ContainsFunc(c.Tracked, func(file string) bool { return under(file, path) }) {
				found = append(found, fmt.Sprintf("%s: %s: Paths names %s, which holds no tracked file", Registry, r.name, path))
			}
		}
	}
	return found
}

// cited: every commit a status page cites must be reachable from a ref, not merely in the object store. A rewritten
// commit still resolves locally through the reflog while no reader of the repository can find it. In a shallow
// checkout the history is not there to check, which is a warning rather than a pass.
func (c Checkout) cited(pages []row) Result {
	if c.Shallow {
		return Result{Warning: "the checkout is shallow, so cited commits were not checked against history"}
	}
	var found, seen []string
	for _, r := range pages {
		for _, match := range cited.FindAllStringSubmatch(c.Markdown[r.file()], -1) {
			hash := match[1]
			if slices.Contains(seen, hash) {
				continue
			}
			seen = append(seen, hash)
			if !slices.ContainsFunc(c.Commits, func(commit string) bool { return strings.HasPrefix(commit, hash) }) {
				found = append(found, fmt.Sprintf("%s: cites %s, which no ref reaches (rewritten by a rebase, or never committed)", r.file(), hash))
			}
		}
	}
	return result(found, "every cited commit is reachable from a ref")
}

// changedProblems: a change under a workstream's paths must also change that workstream's page. A change is anything
// uncommitted, an untracked file included.
func (c Checkout) changedProblems(r row) []string {
	if len(r.paths) == 0 {
		return nil
	}
	var touched []string
	for _, file := range c.Uncommitted {
		if underAny(file, r.paths) {
			touched = append(touched, file)
		}
	}
	if len(touched) == 0 || slices.Contains(c.Uncommitted, r.file()) {
		return nil
	}
	return []string{fmt.Sprintf("%s changed without %s: record the slice on its page in the same change", firstOf(touched, 3), r.file())}
}

// orphanProblems: a tracked `docs/*-status.md` page no row names is a second, unchecked record of progress.
func (c Checkout) orphanProblems(rows []row) []string {
	var found []string
	for _, file := range c.Tracked {
		if !strings.HasPrefix(file, "docs/") || !strings.HasSuffix(file, statusSuffix) {
			continue
		}
		if !slices.ContainsFunc(rows, func(r row) bool { return r.file() == file }) {
			found = append(found, fmt.Sprintf("%s: a status page no row of %s names", file, Registry))
		}
	}
	return found
}
