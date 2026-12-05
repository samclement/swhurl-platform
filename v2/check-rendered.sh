#!/usr/bin/env bash
# Every file v2 derives from the records must be what Git holds: the resolution (v2-records/calls.json), each
# instance's compiled folder and unit (v2-apps/ and clusters/home/app-*.json), the egress allocation and the
# proxy's two files, NATS's user list and Reloader's watch list, and the same for the app-template
# live test's fixture (tests/fixtures/app-template). `records render --check` renders them from the records in the
# working tree and compares, so an uncommitted record change counts; it writes nothing.
# make check-v2 runs it, which is how CI runs it. How to re-render: docs/services.md#egress-proxy.
set -Eeuo pipefail

cd "$(git rev-parse --show-toplevel)"
chart=""
if [ "$#" -ne 0 ]; then
  if [ "$#" -ne 2 ] || [ "$1" != --chart ] || [ -z "$2" ]; then
    echo 'usage: check-rendered.sh [--chart LOCAL_DIR]' >&2
    exit 2
  fi
  chart="$2"
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# SWHURL_V2 reuses the caller's CLI; standalone invocations build their own.
v2=${SWHURL_V2:-}
if [ -z "$v2" ]; then
  v2="$work/swhurl-v2"
  (cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off CGO_ENABLED=0 go build -o "$v2" ./cmd/swhurl-v2)
fi
if ! "$v2" records render --records v2-records --profile v2/testdata/profile.json --out . --check; then
  echo "not what the records render (docs/services.md#egress-proxy): render them from the working tree, review"
  echo "the diff and commit it; do not edit a derived file by hand."
  exit 1
fi
# The app-template live test deploys instances rendered from its own records; Flux reads them from Git.
fixture=tests/fixtures/app-template
if ! "$v2" records render --records "$fixture/records" --profile v2/testdata/profile.json --out "$fixture" --check; then
  echo "$fixture is not what its records render: run make v2-render, review the diff and commit it."
  exit 1
fi

# check-apps acquires the profile-pinned chart with the explicit Go `records chart` command, then requests
# `records policy`.
if [ -n "$chart" ]; then
  "$v2" records policy --records v2-records --profile v2/testdata/profile.json --out . --chart "$chart"
fi
