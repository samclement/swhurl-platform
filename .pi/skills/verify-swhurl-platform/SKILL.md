---
name: verify-swhurl-platform
description: Verify swhurl-platform through its real swhurl-v2 CLI and web console. Use when proving instance edits, connections, promotion, deployment views or platform health; capture user actions and resulting evidence without silently changing the live homelab.
---

# Verify swhurl-platform

Read the repository's `AGENTS.md`, [feature index](features/README.md) and the chosen feature before driving anything. Resolve bundled links relative to this skill directory. Run shell commands from the repository root through Pi's `bash` tool; inspect artifacts with `read`. Invoke explicitly with `/skill:verify-swhurl-platform`; `/reload` discovers changes to this skill.

The primary surface is the web console; the terminal operation surface is the real `swhurl-v2` binary; `make` retains composite operator recipes. This is a GitOps platform, not a standalone local app. An offline CLI proof does **not** prove browser behaviour, authentication, Flux reconciliation or a running deployment.

## Operation and review surfaces

Drive the operation's own CLI spelling: `app scale`, `app connect`, `app disconnect`,
`promote`, `create`, `remove` or `team --action …`, not `change --kind …`.
The recipes below use record mode in isolated scratch state. Review mode adds
`--open-pr --requested-by IDENTITY` instead of local record context
([review contract](../../../docs/api-surface-review.md#t63-app-setting-review-effects)).
**A review dry run still reads GitHub and needs credentials**; it is not an isolated offline recipe.

Console forms resolve the operation once and pass typed input through an in-process review job.
Their `scale` combines replicas and memory; `connect`/`disconnect` retain calls and subscriptions.
One CLI setting recipe does not prove that composite or its browser form. Historical `v2-` report
kinds such as `v2-edit` and `v2-promote` are document contracts, not command aliases; keep their assertions.
One approved live promotion remains operator-gated and unexercised by this migration. Do not
open a real PR, merge, reconcile or select a live target as part of the offline checks.

## Launch

### Default: isolated CLI

Requires Bash, Git, tar, Go 1.26.0, jq, sha256sum and Linux `unshare` with user/network namespaces enabled. Dependencies must already be cached: [build prerequisites](../../../docs/contributing.md#validation). If the offline build fails for missing modules/toolchain, report the exact failure; `make v2-deps` is the documented network bootstrap, not part of this offline run. Do not install dependencies silently.

Use one Bash process for Launch, Doctor, the selected feature and Cleanup: Pi shell calls do not retain variables or functions. Prefer saving these blocks in one run-specific script outside the checkout. No server or PTY is needed for this non-interactive, short-lived CLI. Launch builds the current working source once, then seeds an isolated tree from committed HEAD. Record both identities; uncommitted records are deliberately not used.

```bash
set -Eeuo pipefail
umask 077
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"
mkdir -p "$ROOT/.pi/tmp/verification"
EVIDENCE=$(mktemp -d "$ROOT/.pi/tmp/verification/run.XXXXXX")
SCRATCH="$EVIDENCE/scratch"
mkdir "$SCRATCH"
cleanup() {
  rm -rf -- "$SCRATCH"
  printf 'scratch removed; evidence retained at %s\n' "$EVIDENCE" > "$EVIDENCE/cleanup.txt"
}
finish() {
  local code=$1 outcome=failed
  if [ "$code" -eq 0 ]; then outcome=incomplete; fi
  printf '%s\n' "$code" > "$EVIDENCE/run.exit"
  printf '%s\n' "$outcome" > "$EVIDENCE/result.txt"
  cleanup
}
trap 'finish "$?"' EXIT
printf 'Evidence: %s\n' "$EVIDENCE"
# Probe before building: no substitute for network isolation on failure.
unshare -Urn true
REVISION=$(git rev-parse HEAD)
printf '%s\n' "$REVISION" > "$EVIDENCE/records-commit.txt"
git status --porcelain=v1 > "$EVIDENCE/source-status.before.txt"
git diff --binary HEAD | sha256sum > "$EVIDENCE/source-diff.before.sha256"
git show-ref > "$EVIDENCE/refs.before.txt"
git archive "$REVISION" | tar -x -C "$SCRATCH"
BIN="$SCRATCH/swhurl-v2"
(cd "$ROOT/v2" && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off CGO_ENABLED=0 \
  go build -o "$BIN" ./cmd/swhurl-v2) > "$EVIDENCE/build.stdout" 2> "$EVIDENCE/build.stderr"
GOTOOLCHAIN=go1.26.0 go version > "$EVIDENCE/go-version.txt"
sha256sum "$BIN" > "$EVIDENCE/binary.sha256"
unset GITHUB_TOKEN APP_REPOS_TOKEN IMAGE_WEBHOOK_TOKEN NATS_SEED NATS_URL OTEL_EXPORTER_OTLP_ENDPOINT
export KUBECONFIG="$SCRATCH/no-kubeconfig"
RECORDS="$SCRATCH/v2-records"
PROFILE="$SCRATCH/v2/testdata/profile.json"
# Capture each real command separately, including failures. Never use shell xtrace with credentials.
drive() {
  local label=$1 code=0
  shift
  printf '%q ' "$@" > "$EVIDENCE/$label.command"
  printf '\n' >> "$EVIDENCE/$label.command"
  "$@" > "$EVIDENCE/$label.stdout" 2> "$EVIDENCE/$label.stderr" || code=$?
  printf '%s\n' "$code" > "$EVIDENCE/$label.exit"
  return "$code"
}
```

Ready means the build succeeded **and Doctor passes on the seeded tree**. A binary existing is insufficient. Each run gets its own tree, binary and evidence directory; parallel offline runs share only Go's normal build/module caches. Never reuse another run's scratch directory.

### Opt-in: real console

Do not launch it for the default offline proof. First read [local console operation](../../../docs/console.md#run-it-locally). The dev console is **not a sandbox**: given a kubeconfig, it can write its `console/console-jobs-dev` record, and its buttons can mutate the cluster or open real PRs. Different ports do not isolate that shared state. Get approval before driving it; refuse a second concurrent driver. Do not decrypt Secrets to obtain tokens.

`make console-dev` currently refuses at startup: its recipe supplies neither `--kubeconfig` nor `--in-cluster`. Setting `KUBECONFIG` alone does not supply the CLI flag. Do not use that target as a launch recipe until it is fixed separately. With an approved kubeconfig and an unused port, build as above and launch the binary directly from the checkout:

```bash
# Only in an explicitly approved live-console run, not the default offline recipe.
export KUBECONFIG="$HOME/.kube/config"
# The CLI needs JSON kubeconfig; this file is private scratch state, never evidence.
kubectl config view --raw -o json > "$SCRATCH/kubeconfig.json"
"$BIN" console --dev --port 18080 --kubeconfig "$SCRATCH/kubeconfig.json" \
  > "$EVIDENCE/console.log" 2>&1 &
CONSOLE_PID=$!
# Install immediately, including cleanup after failed readiness checks.
trap 'code=$?; kill "$CONSOLE_PID" 2>/dev/null || true; wait "$CONSOLE_PID" 2>/dev/null || true; finish "$code"' EXIT
```

The log says `serving the console on http://127.0.0.1:18080`. Then require `/healthz` **and** the selected page to load usable data, not an unavailable/unknown report. There is no disposable whole-platform seed, migration or empty-cluster setup here: the existing cluster, committed records, network access and appropriate auth are preconditions. Missing preconditions are a blocked live journey, not permission to invent a local stack.

## Doctor

This is the default read-only instance check. It compares all seeded rendered files with their records through the real CLI, inside a network namespace with no external connectivity. It must exit 0 and report `check: true` with no differences. It writes evidence, not application state. If it fails, inspect its stderr/report and stop; do not repair the source checkout to make verification pass.

```bash
drive doctor unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --check
jq -e '.kind == "v2-render" and .check == true and (.differences | length) == 0' \
  "$EVIDENCE/doctor.stdout" > "$EVIDENCE/doctor.assertion.txt"
```

For an approved console run, also confirm the listening process belongs to the recorded PID (`ss -ltnp 'sport = :18080'`), compare the binary hash with `binary.sha256`, GET `/healthz`, and GET the selected feature's page. The dev page must identify `operator@localhost (dev)` and show usable data. A health probe alone does not establish auth or cluster readiness. Production uses real browser sign-in: never forge `X-Auth-Request-Email` as proof of authentication. See [protection](../../../docs/console.md#how-it-is-protected).

## Drive

Read [features/README.md](features/README.md). Start each feature with fresh Launch and Doctor unless explicitly continuing that same feature. The fully scripted initial proof is [instance configuration](features/instance-configuration.md): it makes a real file edit, reads the persisted state and generated HelmRelease, checks a repeated edit refuses without writing, and rechecks the whole render.

Use `drive LABEL COMMAND ...` for CLI actions so evidence captures command, stdout, stderr and exit status. Use Pi's browser tool only if one is actually available for an approved browser journey; this skill installs no browser extension and invents no `browser` command. Follow the stable routes and visible labels in the feature map. HTTP GET through `curl` can prove route content, not interactive controls, layout or sign-in. In-process `httptest` tests are useful supplementary regressions, never a substitute for driving the real console.

## Evidence

Evidence lives in `.pi/tmp/verification/run.XXXXXX/` (already Git-ignored). `result.txt` records passed, failed or incomplete; `run.exit` records the shell exit code. Missing result files mean an interrupted run, never success. Keep the path in the final report. This is local evidence, not committed deployment evidence; do not update `docs/current-state.md` to imply a live change.

Proof requires the user action **and** resulting state, plus persisted side effects through a second read. Capture the feature ID and entry point, input commit, source status, binary hash, command outputs/exit codes, filtered before/after records and rendered values. Browser proof also needs action history, screenshot and an accessible-tree snapshot with app identity visible. Do not capture cookies, tokens, raw kubeconfig, Secret values or decrypted files. Preserve unknown, failed, absent and skipped as different outcomes. A missing prerequisite is a failure/block with its reason, not a weakened journey.

Use production entry points; no internal setters or test-only endpoints. Mocks belong only at existing external boundaries and must be labelled. The default proof uses the actual binary and filesystem, with network access denied by `unshare -Urn`; no mock or stand-in cluster is involved. It is **not** a dry run: only disposable files are edited. For any added dry-run journey, observe files, network and Git refs to prove what it skips; do not trust the flag's name.

## Cleanup

Finish the default run with this block. On any failure the EXIT trap still removes scratch state, and the command's nonzero exit must remain a failure. Do not create a success summary after a failed assertion.

```bash
git status --porcelain=v1 > "$EVIDENCE/source-status.after.txt"
git diff --binary HEAD | sha256sum > "$EVIDENCE/source-diff.after.sha256"
git show-ref > "$EVIDENCE/refs.after.txt"
cmp "$EVIDENCE/source-status.before.txt" "$EVIDENCE/source-status.after.txt"
cmp "$EVIDENCE/source-diff.before.sha256" "$EVIDENCE/source-diff.after.sha256"
cmp "$EVIDENCE/refs.before.txt" "$EVIDENCE/refs.after.txt"
cleanup
test ! -e "$SCRATCH"
test -s "$EVIDENCE/doctor.stdout"
test -s "$EVIDENCE/cleanup.txt"
printf '0\n' > "$EVIDENCE/run.exit"
printf 'passed\n' > "$EVIDENCE/result.txt"
trap - EXIT
printf 'Proof completed; evidence retained: %s\n' "$EVIDENCE"
```

For a console run, stop and wait for **only** `CONSOLE_PID` before cleanup; never kill by process name or remove shared cluster records. Stop the approved live journey if it creates unexpected jobs, PRs or resources; report them and follow the repository's confirmation rules rather than deleting them automatically. Evidence survives teardown, but scratch paths in command transcripts will no longer exist. Copy any needed filtered results before cleanup.

## Helpers

No bundled executable, extension, new dependency or Make target. `drive`, `cleanup` and `finish` above are session-local shell functions, with their invocations shown in the recipes. Existing repository checks remain authoritative; this skill does not replace `make check` or grant commit/push/reconcile permission.

## Maintain the map

When a user-visible route, command, control, prerequisite or observable result changes, update the corresponding feature and its index status in the same change. Re-run Launch → Doctor → the affected journey → Cleanup, and report exactly which entry points were proved. Ask Pi to “maintain verify-swhurl-platform for this change”; there is no separate maintenance command installed by this skill.
