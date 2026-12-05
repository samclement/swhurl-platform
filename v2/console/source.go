package console

import (
	"context"
	"strings"
	"sync"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/adapters/github"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// The paths a console page may read from the platform repository: compilation inputs, records, offers and
// generated production output for a complete promotion preview. Nothing else is kept from the archive.
const (
	consoleProfile = "v2/testdata/profile.json"
	consoleCalls   = kernel.RecordsRoot + "/calls.json"
	consoleEgress  = "platform/egress/allocation.json"
	consoleApps    = "v2-apps/instances"
)

// selected is whether a page may read one repository path.
func selected(file string) bool {
	if file == consoleProfile || file == consoleCalls || file == consoleEgress || file == stacksPath {
		return true
	}
	parts := strings.Split(file, "/")
	switch parts[0] {
	case kernel.RecordsRoot:
		return recordFile(parts)
	case "clusters":
		return productionUnit(parts)
	case "v2-apps":
		return len(parts) >= 5 && parts[1] == "instances" && instanceFile(parts)
	}
	return false
}

// recordFile adds the one non-JSON offer document to the existing JSON record read.
func recordFile(parts []string) bool {
	return strings.HasSuffix(parts[len(parts)-1], ".json") ||
		(len(parts) == 5 && parts[3] == "offers" && parts[4] == kernel.DocumentRoles["events"])
}

// productionUnit is the default profile's generated Flux unit for a production instance.
func productionUnit(parts []string) bool {
	return len(parts) == 3 && parts[1] == "home" &&
		strings.HasPrefix(parts[2], "app-") && strings.HasSuffix(parts[2], "-prod.json")
}

// instanceFile keeps each instance's HelmRelease and offers, plus production's generated files. Declared inputs
// such as the encrypted broker seed are not generated output.
func instanceFile(parts []string) bool {
	if len(parts) < 5 {
		return false
	}
	if len(parts) == 5 {
		return parts[4] == "helmrelease.json" || (parts[3] == "prod" && kernel.Rendered(parts[4]))
	}
	return parts[4] == "offers"
}

// FilterTarball is the console's one archive read: the selected files of one commit, by repository path, read as
// files.ReadArchive reads any repository archive.
func FilterTarball(content []byte, prefixed bool) (map[string][]byte, error) {
	tree, err := files.ReadArchive(content, prefixed, selected)
	if err != nil {
		return nil, err
	}
	found := make(map[string][]byte, len(tree))
	for _, file := range tree {
		found[file.Path] = file.Body
	}
	return found, nil
}

// Source is where a console reads its pinned tree: GitHub at main's commit, or the operator's own checkout
// under --dev. Revision is resolved once per request and never falls back to a moving branch.
type Source interface {
	Revision(ctx context.Context) (string, error)
	Tree(ctx context.Context, revision string) (map[string][]byte, error)
	// Files is the regular files among paths at one commit, without the rest of its tree. A path is missing from the
	// answer only when the commit's whole tree was known not to hold it; anything less is an error.
	Files(ctx context.Context, revision string, paths []string) (map[string][]byte, error)
}

// Bundle serves one source's trees, keeping at most 60 commits' bytes in the order they were read.
type Bundle struct {
	Source Source
	// Max is how many commits are kept; zero is sixty.
	Max int

	mu    sync.Mutex
	trees map[string]map[string][]byte
	order []string
}

// Revision resolves the source's pinned commit.
func (b *Bundle) Revision(ctx context.Context) (string, error) {
	return b.Source.Revision(ctx)
}

// Cached is whether one commit's tree is already in hand: a page's bounded reads are spent on the ones it must fetch.
func (b *Bundle) Cached(revision string) bool {
	_, found := b.Held(revision)
	return found
}

// Held is one commit's tree when it is in hand, without reading it.
func (b *Bundle) Held(revision string) (map[string][]byte, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	found, ok := b.trees[revision]
	return found, ok
}

// Tree is one commit's selected files, from the cache or read once. A failed read is never kept.
func (b *Bundle) Tree(ctx context.Context, revision string) (map[string][]byte, error) {
	b.mu.Lock()
	if found, ok := b.trees[revision]; ok {
		b.mu.Unlock()
		return found, nil
	}
	b.mu.Unlock()
	files, err := b.Source.Tree(ctx, revision)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.trees == nil {
		b.trees = map[string]map[string][]byte{}
	}
	limit := b.Max
	if limit <= 0 {
		limit = 60
	}
	if _, raced := b.trees[revision]; !raced {
		for len(b.order) >= limit {
			delete(b.trees, b.order[0])
			b.order = b.order[1:]
		}
		b.trees[revision] = files
		b.order = append(b.order, revision)
	}
	return b.trees[revision], nil
}

// SourceOf is the adapter-backed console source: GitHub's tarball at main's commit, and one commit's files
// by blob.
type SourceOf struct {
	Console    github.Console
	Repository string
	Token      string
}

// Revision resolves main's commit.
func (s SourceOf) Revision(ctx context.Context) (string, error) {
	return s.Console.Revision(ctx, s.Repository, s.Token)
}

// Tree downloads and filters one commit's tarball.
func (s SourceOf) Tree(ctx context.Context, revision string) (map[string][]byte, error) {
	tarball, err := s.Console.Tarball(ctx, s.Repository, s.Token, revision)
	if err != nil {
		return nil, err
	}
	files, err := FilterTarball(tarball, true)
	if err != nil {
		return nil, err
	}
	return files, nil
}

// Files reads the paths at one commit from its complete tree listing, and nothing else: no tarball, no other commit.
func (s SourceOf) Files(ctx context.Context, revision string, paths []string) (map[string][]byte, error) {
	return s.Console.CommitFiles(ctx, s.Repository, s.Token, revision, paths)
}
