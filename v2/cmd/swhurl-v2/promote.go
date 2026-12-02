package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/samclement/swhurl-platform/v2/adapters/files"
	"github.com/samclement/swhurl-platform/v2/delivery"
	"github.com/samclement/swhurl-platform/v2/kernel"
)

// promote moves one app's production to the release its staging selects, from the tree both instances keep their
// records in: --records DIR, --app, and the production environment --env.

const promoteKind = "v2-promote"

// promoteNote is what the document says about itself. A promotion's direction is not decided from the records: a
// release states no build order, so the two releases are stated and a person reads a rollback from them.
const promoteNote = "the release staging selects; production's own configuration, grants, calls, storage and broker identity are unchanged, and a promotion's direction is not decided from the records"

type promoteRelease struct {
	ReleaseID string `json:"releaseId"`
	Digest    string `json:"digest"`
	Commit    string `json:"commit"`
}

// promoteDocument is the report: the release staging selects, production's before it, and what was written.
type promoteDocument struct {
	Kind        string          `json:"kind"`
	Version     int             `json:"version"`
	Application string          `json:"application"`
	Environment string          `json:"environment"`
	Staging     promoteRelease  `json:"staging"`
	Before      *promoteRelease `json:"before"`
	Changed     bool            `json:"changed"`
	Identities  promoteIdentity `json:"identities"`
	Files       []files.Outcome `json:"files"`
	Note        string          `json:"note"`
}

type promoteIdentity struct {
	ReleaseID string `json:"releaseId"`
	Revision  string `json:"instanceRevision"`
}

func (c cli) promote(r request) int {
	if r.volumeSizeSet && r.volumeSize == "" {
		return fail(c.diagnostic, fmt.Errorf("invalid: volume-size: expected a positive signed-32-bit MiB size"))
	}
	if c.appTreeRefused(r.out) {
		return 2
	}
	result, err := c.promoteIn(r.checkout(), r.app, r.env, r.expected, r.volumeSize)
	if err != nil {
		for _, outcome := range result.Written {
			fmt.Fprintf(c.out, "%s %s\n", outcome.State, outcome.Path)
		}
		return c.failure(err)
	}
	revision, err := result.Instance.Revision()
	if err != nil {
		return fail(c.diagnostic, err)
	}
	var before *promoteRelease
	note := promoteNote
	if result.Before.ReleaseID != "" {
		release := describeRelease(result.Before)
		before = &release
	} else {
		note = "the release staging selects; production is created from staging with a fresh broker identity and its own storage, not staging data"
	}
	document := promoteDocument{Kind: promoteKind, Version: 1, Application: result.Instance.Application,
		Environment: result.Instance.Environment, Staging: describeRelease(result.Staging),
		Before: before, Changed: result.Changed,
		Identities: promoteIdentity{ReleaseID: string(result.Release.ReleaseID), Revision: string(revision)},
		Files:      result.Written, Note: note}
	fmt.Fprintln(c.diagnostic, result.Summary())
	data, err := json.Marshal(document)
	if err != nil {
		return fail(c.diagnostic, err)
	}
	return emit(c.out, c.diagnostic, data)
}

func describeRelease(release kernel.ReleaseBundle) promoteRelease {
	return promoteRelease{ReleaseID: string(release.ReleaseID), Digest: release.Artifact.Digest,
		Commit: release.Source.Commit}
}

// promoteIn supplies a first production's identity; an expected revision can only update an existing instance.
func (c cli) promoteIn(tree files.Checkout, app, env, expected, volumeSize string) (delivery.Promotion, error) {
	var size int64
	if volumeSize != "" {
		var err error
		if size, err = strconv.ParseInt(volumeSize, 10, 32); err != nil || size <= 0 {
			return delivery.Promotion{}, fmt.Errorf("invalid: volume-size: expected a positive signed-32-bit MiB size")
		}
	}
	var seed [32]byte
	if expected == "" {
		var err error
		if seed, err = c.seed(); err != nil {
			return delivery.Promotion{}, &files.Error{Code: files.IO, Path: "randomness", Reason: "cannot read a seed"}
		}
	}
	return delivery.PromoteFirstIn(tree, app, env, kernel.InstanceRevision(expected), seed, int32(size), c.writer, c.encrypter)
}
