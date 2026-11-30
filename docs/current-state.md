# Current state

What has been verified on the live cluster, and when: current facts first, then evidence by change, oldest first. Paths not yet exercised are noted in each section. Never record Secret values, kubeconfig contents or private keys here.

## Unversioned review operation IDs offline (30 November 2026)

- **Owning capabilities:** apps, connectivity and delivery declare the review operations; console owns
  their review branches, lookups and job presentation. Task 135 implements only T6.1 on base `main`.
- The eight `v2-` review IDs are now `scale`, `expose`, `connect`, `disconnect`, `allow`, `team`,
  `remove` and `promote`. Existing versionless forms dispatch those exact IDs; new review branches
  and parity fixtures use them too. No aliases or registry were added. JSON document kinds are unchanged.
- Scale still composes replicas and memory, connect still composes calls and subscriptions, and allow
  retains grant/revoke semantics. Existing step, refusal, form and publication parity tests pass with
  only identifier/branch expectations changed.
- Regression coverage loads all eight old action strings from stored job JSON and checks Activity and
  the rendered job page: identity, original output, pull request link and `Merged (historical)` survive.
  No historical target, current render or cluster read is allowed; no job is rewritten or resumable.
  Separate tests reject old IDs as lookup aliases and as new review branches.
- Verification: baseline owning-capability/console/page/command Go tests passed before edits; the
  updated console and command tests, `make check`, `make check-v2`, `make check-docs` and
  `git diff --check` passed after edits. No cluster, credentials, push, deployment or live mutation was used.
- **T6 remains partial.** Next is deploy/release selection, then declared review effects and
  declaration-driven console routing/jobs. Live promotion is separately gated on an operator-named
  target and cleanup. [v2 status](v2-status.md#remaining-work) owns the handoff.

## Runtime flags browser set and clear verified against live NATS (30 November 2026)

- **Owning capability: console**, using orchestration's runtime flag operations. Task 134 verified unchanged
  source `70350016cde0` (base `main`), built offline from cached Go dependencies; CLI SHA-256
  `e400b6ba4e09f6c9b9bc1e48fd997e6f0279f4d18765e94e35fe3936aff708fd`.
- **Approved boundary:** reviewer accepted a real headless browser on the local dev console with live NATS
  as T5's console gate; the operator freshly confirmed an exclusive window for only
  **`swhurl-try-10/staging/shout`**. No fallback target, install, push, deployment or T6 work.
  The console seed stayed in process memory; private JSON kubeconfig was scratch, never evidence, and removed.
- **Before mutation:** independent direct JetStream reads validated the exact subject, stream, sequence,
  timestamp and restorable headers. Original state was logical absence (empty DEL tombstone).
  EXIT/INT/TERM handlers were installed before writes; restoration precedes stopping the owned localhost
  NATS port-forward. Unknown/unrestorable state aborts. Two preliminary attempts stopped before browser
  writes (missing default cached-browser revision, then an overly strict text-content assertion); each
  independently verified restoration and cleanup. The successful run explicitly used existing cached
  Chromium 1248 and the cached Playwright package, with no installation.
- **Observed browser proof:** at `/apps/swhurl-try-10/staging`, the `shout` boolean row initially showed
  Declared `true`, Override `none`, Now `true`. The browser selected `false` via **New value of shout** and
  clicked **Set**: POST returned 303, the redirected rendered row showed Override `false`, Now `false`,
  and a separate direct store connection read exact bytes `false`. Clicking **Clear** returned 303,
  rendered Override `none`, Now `true`, and another connection observed an empty DEL tombstone.
  Screenshots, accessible-tree snapshots, rendered cells and action history retain the app/environment identity.
  The console's entire audit output matched exactly these two lines, with no extra audit:

  ```text
  [AUDIT] operator@localhost (dev) flag swhurl-try-10/staging shout = false
  [AUDIT] operator@localhost (dev) flag swhurl-try-10/staging shout cleared
  ```

- **Restoration and cleanup:** the successful run snapshotted tombstone sequence 29, read set sequence 30
  and clear sequence 31, then restored and independently read logical absence at sequence 32. Original
  value-or-absence is restored, not JetStream history or timestamps. No restoration remains outstanding.
  Owned browser, console and port-forward were stopped; ports 18080/14222 were no longer listening and
  no private scratch remained. No credential, kubeconfig, browser profile or cookie is retained as evidence.
- **Evidence:** ignored local `.pi/tmp/verification/task134.bsDnlH/` contains the bounded script, browser
  driver, independent direct-store helper, source/binary identities, snapshots, screenshots, accessible trees,
  exact audit comparison, restoration receipt and cleanup receipt. Successful `run.exit` is **0**;
  `attempt1/` and `attempt2/` retain the preliminary failures separately.
- **Checks:** `(cd v2 && go test ./cmd/swhurl-v2 ./console ./orchestration ./adapters/nats)`,
  `make check` and `git diff --check` passed. The first documentation check caught a 251-line progress page;
  the updated page is within its 250-line limit. Only the four scoped documentation pages changed.
- **Test it yourself — command actually run** (from this worktree, using its ignored local script):
  `E=$(cat /tmp/task134-evidence-path); bash "$E/run.sh"`. This is a **live mutation**, not an offline check:
  rerun only with a fresh exclusive-window approval for that same flag. It performs Set false/Clear and
  verified restoration; evidence is local, not a portable repository test.
- **Acceptance / limits:** combined with [task 133's live CLI proof](#runtime-flags-cli-read-back-verified-live-console-deferred-30-november-2026),
  **T5 is complete** under the reviewer-approved local-dev surface. OAuth/sign-in, the deployed console image,
  external HTTP/HTTPS and app-visible behavior were not verified; the unrelated revision comparison remained
  unavailable in the local page. Nothing was pushed or deployed. T6 review as an effect is the next gate.

## Runtime flags CLI read-back verified live; console deferred (30 November 2026)

- **Owning capability: console**, using orchestration's runtime flag operations. Task 133 built the unchanged
  task-132 implementation at recorded base `main`, `9c40b71267b8`; CLI SHA-256
  `108abcf6de08fddedd376a3ec828e979c6fdad262b274d6bee7e306d6916dc9c`.
- **Boundary and approval:** reviewer-approved reversible acceptance, with an operator-confirmed exclusive
  window for **only `swhurl-try-10/staging/shout`**. No fallback key, console interaction, push, deployment,
  repository creation or T6 work. The console NATS seed was read into process memory only; no credential was
  printed or persisted. A localhost-only port-forward belonged to the verification process.
- **Before writing:** an independent store read found logical absence: an empty `KV-Operation: DEL`
  tombstone. The first attempt rejected its server metadata and stopped without mutation. The next attempt
  validated the known stream, subject, timestamp and sequence metadata before accepting absence as restorable.
  EXIT/INT/TERM cleanup was installed before mutation; restoration ran before stopping/waiting on the owned
  port-forward PID. Unknown state still aborted rather than selecting another key.
- **Live CLI proof:** `app flag set --app swhurl-try-10 --env staging --name shout --value false
  --requested-by task-133-operator-approved --json` exited 0. Its `v2-flags` version-1 JSON reported a readable
  boolean override `false` and effective `false`; stderr was exactly
  `[AUDIT] task-133-operator-approved flag swhurl-try-10/staging shout = false`.
  `app flag clear` with the same identity and target exited 0, reported `overridden: false`, effective `true`
  from the staging declaration, and exactly the corresponding `shout cleared` audit line. Separate store
  connections independently observed stored bytes `false` after set and a DEL tombstone after clear.
- **Restoration:** cleanup restored the original logical absence and independently verified it before closing
  the owned transport. This restores the value-or-absence contract, not JetStream history: the original
  tombstone sequence 24 became 27 and the server timestamp advanced. No restoration remains outstanding.
- **Evidence and checks:** local, ignored evidence is `.pi/tmp/verification/task133.auMeyx/`: source identity,
  binary hash, commands, stdout/stderr and exit codes, non-secret before/set/clear/restored store snapshots,
  restoration receipt and port-forward cleanup. The final bounded run exited 0. Both offline builds used
  cached dependencies (`GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off CGO_ENABLED=0 go build`); afterwards,
  an isolated `unshare -Urn` records-render Doctor on a disposable archive of HEAD passed with no differences.
  `make check` and `git diff --check` passed after correcting the progress page's gate, uncommitted marker
  and size; only the four scoped documentation pages changed.
- **Next gate:** CLI live read-back is proved for this boolean flag only. **At task 133, console proof was deferred; task 134 now completes that gate**
  ([browser evidence](#runtime-flags-browser-set-and-clear-verified-against-live-nats-30-november-2026)). OAuth and the deployed image remain unverified. T6 has not started.

## Runtime flags have one spelling and one audit format, offline (30 November 2026)

- **Owning capability: console**, with shared flag operations and the pure audit formatter in orchestration.
  Task 132, base `main` at `27755b40`. `app flag set --name --value` and `app flag clear --name` replace the
  standalone `flags` command, its `--set` / `--clear` options and its terminal read-only mode, without aliases.
  Both require a nonblank, single-line `--requested-by`; an explicitly empty string is still a set value.
  The console retains its card, routes, forms and signed-in identity. Both adapters use `orchestration.FlagAudit`.
- **Runtime contract:** `--open-pr` returns the exact `effect/unoffered` refusal before files, credentials or NATS
  are read, including when runtime inputs are missing. No `--expect` or compare-and-set guard is offered.
  JSON retains kind `v2-flags`, version 1, and reports typed stored values read back from the store, not echoed
  request text. Audit goes to stderr, not JSON stdout. A write completed without read-back exits 1 and says so;
  unreadable or absent stored values audit as `unknown`, distinct from JSON `null`. No refused write is audited.
  The classification now has 52 verbs; allocation names both operations on the one console flag route.
- **Verification performed:** the existing baseline passed before editing. After the change,
  `(cd v2 && go test ./cmd/swhurl-v2 ./console ./orchestration && go test ./archtest -run '^TestPublicAPI$')`
  passed. Tests exercise the real CLI parser and dispatcher against the in-memory NATS boundary: boolean,
  integer, string, false, zero, empty and explicit stored null values; clear with absent/malformed declarations; identity and grammar
  refusals; exact review refusal before I/O; no-seed, file, sign-in, write and read-back failures; a newer stored
  value instead of the requested one; and one shared audit format. The public API golden was regenerated with
  `go test ./archtest -run '^TestPublicAPI$' -update`, then checked without update.
  `make check check-v2` and `git diff --check` passed: documentation shape/links, formatting, vet, Go tests,
  architecture/complexity guards, policy and render comparisons (172 platform files and 27 fixture files, no
  differences). The offline **Test it yourself** command below passed. A temporary built CLI also reported 52
  operations with exactly `app flag set` and `app flag clear` classified runtime; both `--open-pr` smoke checks
  produced the exact refusal, exit 2 and empty stdout, while standalone `flags` produced usage and exit 2.
- **Not exercised / next gate:** **live T5 acceptance remains incomplete and approval-gated**. No Secret was
  decrypted, no live runtime store write or cluster access ran, and nothing was deployed, created or pushed.
  An approved live read-back against NATS is still required; T6's review-as-effect slice follows that gate.

**Test it yourself (offline, run with `!` from the repository root):**

```bash
(cd v2 && go test ./cmd/swhurl-v2 -run 'TestFlags' && go test ./console -run 'TestAFlagChange' && go test ./orchestration -run 'TestFlagAudit')
```

## Post-edit vocabulary matches the typed operations, offline (30 November 2026)

- **Capabilities: console, apps and connectivity.** Task 131, from `dcec9c81`. Comments and documentation only:
  console step comments name `SettingStep`, `CallsStep`, `SubscriptionsStep`, `AllowsStep` and `RenderStep`, and
  `BranchTarget` points at `change.go`. The teams guide names the refusal's `app move --team` and
  `app disallow --name team:…` remedies. The new-app evidence describes `app-repo`'s current typed flags rather than
  the deleted `--set` boundary. No runtime behavior, command spelling, test assertions, status or next gate changed.
- **Verification performed:** `cd v2 && go test ./console/ -run 'TestSteps|TestDeclarationStepsAreTheRecordsDelta'
  -count=1` and `go test ./cmd/swhurl-v2/ -run TestAppRepoCLIKeepsEveryBootstrapSetting -count=1` passed. These existing
  tests cover the steps and their command lines, declaration no-ops and the typed bootstrap settings reaching the
  staging change. `make check check-v2` and `git diff --check` passed; the full gates include documentation checks,
  Go formatting/vet/tests and rendered-record comparisons (172 platform files and 27 fixture files, no differences).
- **Not exercised:** no deployment, cluster read, live console job, repository creation or push; this is an offline
  vocabulary correction, not new live evidence.

## Finishing a new app needs its record's version, offline (30 November 2026)

- **Capability: the console.** Task 130, from `f19cf609`. A job page offers **Finish creating this app** only for a
  new-app job that ended without its pull request and kept a record this console reads back: `console.Finishable` asks
  for kind `new-app` and `schemaVersion` 1, holding the version as this console wrote it (an `int`) and as the store
  decodes it (a `float64`). A job stored before the versioned record, or by a console that wrote another version, keeps
  its history and its page, but `console.JobPageOf` offers it no form: `JobPage.ResumeNote` carries
  `console.OldRecordProblem` there instead, and `POST /jobs/{id}/resume` is refused 409 with that same sentence behind
  `jobToFinish`, before the record is read back, so no choice of an earlier shape reaches the work. `console.Resumable`
  keeps its meaning — the job ended without its pull request and nothing later took its place — so a job that is gone
  or superseded is still 404, and `pages.NewAppFromRecord` stays the full guard once the record is read against the
  catalogue (a missing field, an unknown field, a type or exposure the catalogue no longer holds). The job page's
  goldens did not move, because the fixture's interrupted new-app job states version 1.
- **Verification performed:** `cd v2 && go test ./console/ ./cmd/swhurl-v2/ -count=1` while changing, then the gates
  (`make check-v2`, `make check`), `go test ./archtest -run TestPublicAPI -update` for the intended
  `console.Finishable`, `console.OldRecordProblem` and `JobPage.ResumeNote`, and `make check-docs`. New cases cover
  `Finishable` for this console's own record and the store's decoded one, and its refusals (no version, version 2, a
  version that is a string, another kind); an old record's page (no form, the sentence); and a finish asked for from a
  page left open (409 and the same sentence).
- **Not exercised:** offline only; no console pod held a stored pre-version new-app job, so the page and the refusal
  are proven by tests, not by a live browser.

## The `app` operations replace `edit`, offline (30 November 2026)

- **Capabilities: apps and connectivity** (Top-level API T4, the replan's fifth and last slice, task 127, from
  `06a85d74`). One named setting is one operation, and the `--set name=value` bag, `edit` and `apps.ParseSetting` are
  deleted with no alias: `app scale --replicas N`, `app memory --limit MiB`, `app expose --exposure …`,
  `app connect|disconnect --call APP`, `app subscribe|unsubscribe --event APP.EVENT`,
  `app allow|disallow --name NAME`, `app egress --grant HOST|--drop-grant HOST` and `app move --team TEAM` (the one
  app-level operation, which names no environment). A whole value — replicas, memory, exposure, the team — is the value
  its flag states; a declaration is a delta on the record the tree holds, so a call or grant merged but not yet applied
  is not undone by the next change, and a change that alters nothing refuses `nothing_changed` before writing.
  `connectivity/rules` gained `Egress` (drops first, then grants, both through the record's own host parser) beside
  `Connect` and `Allow`; the console plans typed `CallsStep`, `SubscriptionsStep` and `AllowsStep` steps whose quotes
  are these commands, and a new app's calls, subscriptions and allows are its own steps in the same pull request. Every
  operation reports the unchanged `v2-edit` document. `api` classifies 51 verbs, `allocation.go` binds each operation
  to its own handler, and `make app-repo` passes `--team`.
- **Verification performed:** `make check` and `make check-v2` (the gates `tk done 127` runs), the `bash -n` loop over
  `host/*.sh` and `tests/fixtures/*.sh`, and `git diff --check`; while changing, `cd v2 && go test ./...` and
  `go test ./archtest -run TestPublicAPI -update` for the intended API change. New cases cover each operation's written
  fact and report, its refusals (the record's, the kernel's, a no-op, an absent instance, a flag it does not take, a
  scalar stated twice), the egress delta and its `allocationStale`, the team operation's two environments, and every
  console kind's steps quoting exactly the request they run. The change-parity goldens moved only where a quoted
  command changed; the files every kind carries are byte-identical.
- **Not exercised:** offline only; no live command ran and no pull request was opened, so the deployed console keeps the
  previous binary until Validate deploys the image this commit builds.

## New-app choices are typed and versioned, offline (30 November 2026)

- **Capabilities: apps, the console and the orchestration it runs** (Top-level API T4, the replan's fourth slice, task
  126, from `be9b9c04`). The New app form's answers are typed choices: `pages.NewAppChoices` carries the team,
  exposure, calls and subscriptions beside the name, stack, description, type and template answers, and the job keeps
  them as versioned typed fields — `kind: new-app`, `schemaVersion: 1`, and no `extra` settings list. A resume reads
  that document through `pages.NewAppFromRecord`, which refuses no version, another version, a field version 1 does
  not state, a value it cannot read, and choices that disagree with the catalogue or with their own type (missing
  team, an exposure v2 does not model, answers that are not the type's) in the console's own words. Old job metadata
  is kept; a record from before the version is not translated and cannot be recreated or resumed. The console builds
  the staging change from the choices as typed `console.Request` settings and runs it through `typedChange`, so no
  typed value is turned back into flag text on the way to a step. `orchestration.AppRepoInputs.Team` replaces the
  settings list with the one fact creating a repository needs. Since the public cutover (task 127), the CLI's
  `app-repo` takes typed flags — `--team`, `--replicas`, `--limit`, `--exposure`, `--call`, `--subscribe`, `--allow`
  and `--grant` — into the same staging change; memory overrides, caller grants and outside hosts become their own
  `app memory`, `app allow` and `app egress` steps. Task 126 itself kept every command spelling, quote, report and
  refusal unchanged, and its parity goldens did not move.
- **Verification performed:** the gates `tk done 126` runs (`make check check-v2`, the `bash -n` loop over `host/*.sh`
  and `tests/fixtures/*.sh`, and `git diff --check`); while changing, `cd v2 && go test ./...` and
  `go test ./archtest -run TestPublicAPI -update` for the intended API change. New cases cover the typed form fields,
  the record's versioned shape, a JSON round-trip through the job's stored document, every rejection above, the
  console's typed create/connection steps, and the then-CLI's extra settings reaching the staging pull request.
- **Not exercised:** offline only; no live repository was created and no console job ran. The transitional CLI input
  boundary used by task 126 was deleted by the public `app …` cutover (task 127), with no compatibility alias.

## Scalar and team console plans are typed, offline (30 November 2026)

- **Capabilities: apps and the console** (Top-level API T4, the replan's third slice, task 125, from `4c8ac87a`).
  A scale's replicas and memory, an access form's exposure and an app form's team are concrete values from the moment
  the form reads them: `pages.ConsoleFormFlags` carries `Replicas` and `MemoryMiB` (nil for a field the form left
  empty, so an explicit zero stays a stated value), `Exposure` and `Team`, and `console.Request.Settings` is a typed
  `[]console.SettingChange` — the `apps.Setting` a step runs and the value its line quotes. `swhurl-v2 change` decodes
  its legacy `--set` text once, at the flag boundary, into the same typed request; one typed `console.SettingStep`
  replaces the string `EditStep`, and the command runs `apps.EditIn` or `apps.SetTeamIn` without parsing the line
  again. A console form's proposal reaches that same executor through a typed input, so no typed value becomes an
  executable `name=value` between the page and the record. Every command spelling, quote, report, refusal code and
  all 14 console kinds and routes are unchanged; the parity goldens did not move.
- **Verification performed:** the gates `tk done 125` runs (`make check check-v2`, the `bash -n` loop over
  `host/*.sh` and `tests/fixtures/*.sh`, and `git diff --check`); while changing, `cd v2 && go test ./pages/ ./console/
  ./cmd/swhurl-v2/` and `go test ./archtest -run TestPublicAPI -update` for the intended API change. New cases cover a
  scale form's combined fields, an omitted field against a stated zero, the typed settings a form's change carries,
  and a console scale proposal running through the same executor to the record the pull request holds; the refusal
  inventory gains an environment a team change does not name.
- **Not exercised:** offline only; no live behaviour changed. `edit --set`, `change --set` and `apps.ParseSetting`
  remain the CLI's input boundary until the public `app …` cutover, and `pages.ConsoleFormFlags.Settings` still holds
  the name=value spellings the allocation review maps to commands; neither is executed. New-app bootstrap settings are
  untouched (the replan's task 3).

## Connectivity plans typed declaration changes, offline (30 November 2026)

- **Capabilities: connectivity and the console** (Top-level API T4, the replan's second slice, task 124, from
  `1c2681f3`). `v2/connectivity/rules/declarations.go` replaces `ConnectionSettings`, `AllowSettings` and their
  `name=value` strings with typed results: `Declaration` (a whole list and whether the change alters it) and
  `Connections` (calls and subscriptions), produced by `Connect` and `Allow`. A list the request leaves as it is is
  absent from a mixed change, so only the steps that move are planned; a request that alters no list refuses
  `nothing_changed` before any write. Merging keeps the record's order, deduplicates additions, removes before
  adding, lets an addition win an overlap, and treats an absent removal or a duplicate addition as nothing. The
  console's typed setting step carries the typed `apps.Calls`/`apps.Subscriptions`/`apps.Allows` setting from task
  123 and its values; `swhurl-v2 change` runs that setting through `apps.EditIn` rather than re-parsing text, and
  the pull request's `--set` line is rendered from the typed values. Every command spelling, quote, report, refusal
  code and all 14 console kinds and routes are unchanged; the parity goldens did not move.
- **Verification performed:** the gates `tk done 124` runs (`make check check-v2`, the `bash -n` loop over
  `host/*.sh` and `tests/fixtures/*.sh`, and `git diff --check`); while changing, `cd v2 && go test
  ./connectivity/... ./console/ ./cmd/swhurl-v2/`, the connect and quote tests, and `go test ./archtest -run
  TestPublicAPI -update` for the intended API change. New cases cover typed deltas and refusals, merge
  order/deduplication/overlap, the omitted unchanged list, caller-list ownership, the console's compound and mixed
  steps, and the command's compound connect and no-op refusal with no GitHub write.
- **Not exercised:** offline only; no live behaviour changed. `edit --set` and `ParseSetting` remain until the
  public `app …` cutover, and the scalar and team console steps remain strings until their slice.

## Typed edit bindings land behind the unchanged parser, offline (30 November 2026)

- **Capability: apps** (Top-level API T4, the replan's first slice, task 123, from `db9e8ef1`).
  `v2/apps/operations.go` holds one typed binding per editable instance setting — `Replicas`, `Memory`,
  `Exposure`, `Calls`, `Allows`, `Subscriptions` and `Egress` — each returning the `Setting` (a setting's name and
  its kernel rule bound to a typed value) that `Edit` and `EditIn` already take. `ParseSetting` parses the text and
  calls those bindings; the closures it used to build (`instanceSetting`, `releaseSetting` and `settingInteger`) are
  deleted, and `listSetting` is only the text reader now. `teamSetting`, `SetTeam` and connectivity's string delta
  plans are unchanged: the team is still a use case of its own and the deltas remain connectivity's decision.
  Every setting spelling, command, quote, report kind and version, and refusal word is unchanged;
  `v2/archtest/api.txt` gains only the seven bindings. `edit_test.go` builds its changes from the bindings instead of
  duplicating kernel rules (`applyFor` and `change` deleted), and `operations_test.go` pins that a typed binding and
  its `name=value` spelling produce the same record, compilation, written files and refusal words, that a refused
  edit writes nothing, and that a whole-list binding neither changes the caller's list nor shares it with the record.
- **Verification performed:** `make check check-v2`, the `bash -n` loop over `host/*.sh` and `tests/fixtures/*.sh`,
  and `git diff --check`, as `tk done 123` reruns them; `go test ./apps/ ./archtest/ ./cmd/swhurl-v2/` in `v2/` while
  changing.
- **Not exercised:** offline only. The public `app scale|memory|expose|connect|disconnect|allow|disallow|subscribe|unsubscribe|egress|move`
  spellings do not exist yet: `edit --set` and the console's string settings still call `ParseSetting`, and the
  connectivity deltas remain string-producing until the next slices.

## The derivation commands run live, and T4's edit baseline is pinned (30 November 2026)

- **Capability: the console** (Top-level API T3, deployed). Validate run `46383801105` for the pushed merge
  `9ebe695b` built console image `src-3c091ae1edbeb85e`
  (`sha256:84d85ee5735f348030074dea7b145081a3e927d4511e7c63f45d9f8616ffbb11`) and pinned it in bot commit `49c999d0`
  (`platform/console/helmrelease.yaml` and `platform/notify/helmrelease.yaml`). After the reconcile the console rolled
  out, `make verify-platform` passed with no stale-image warning, `demo-orders/staging` was Healthy, and a scheduled
  notification checker job succeeded on the image. These live outcomes were reported by the deploying session and not
  rerun by task 121; task 121 checked only the two committed pins.
- **Capability: apps and connectivity** (Top-level API T4 baseline, task 121, tests only, from `49c999d0`). Before the
  typed cutover removed `edit --set`, the then-current behaviour was pinned: `connectivity/rules` — a request that
  names calls and subscriptions writes calls first; a list the request names but leaves as it is refuses the whole
  request even beside a list it changes (`nothing_changed: <list> already states exactly that`); an absent removal
  beside a real change is nothing, not a refusal. `console` (`TestDeclarationStepsAreTheRecordsDelta`) — a connect,
  disconnect or allow planned from a working-copy record gives one edit per changed list in that order, then the
  render; a refusal returns no steps; planning leaves the record's bytes unchanged. `apps` — `Edit` reports
  `ResolutionStale` for calls and allows, `AllocationStale` for egress and neither for memory, keeps the record it read
  as `Before` and leaves the caller's document unchanged; a rule refusal (calling itself, subscribing without a broker
  key, an invalid egress host) writes and prunes nothing; `SetTeam` to the same team is `team: already_set` with no
  write. No production code changed.
- **Verification performed:** `make check check-v2` and `git diff --check`, as `tk done 121` runs them; each new case
  was run before the docs changed (`go test ./apps/ ./console/ ./connectivity/...`).
- **Not exercised:** the T4 baseline is offline only; the typed `app …` operations are not delivered.

## Derivation commands are spelled under records, release and instance, offline (30 November 2026)

- **Capability: the command** (Top-level API T3, task 120, from `ea5edc3c`). `swhurl-v2 records render|compile|policy|proxy|chart`,
  `release id` and `instance id` replace `render`, `compile`, `policy`, `proxy`, `chart`, `release-id` and
  `instance-revision`, which are deleted with no alias. `commands()` keys are the two-word spellings; `parse` joins a
  noun and the word after it, so a lone noun or an unknown second word is a usage refusal (exit 2) and
  `records --help` prints the usage. JSON document kinds and versions (`v2-render`, `v2-compilation`, …) and every flag
  are unchanged. The Makefile, `v2/check-rendered.sh`, `v2/chart.sh`, the console's quoted render command (in its
  pull request bodies and pages), the verification skill and the docs follow; dated entries below keep the spellings
  they ran.
- **Verification performed:** the gates `tk done 120` runs: `make check check-v2`, `make check-repo check-docs
  check-apps`, `go test ./...` in `v2/`, `bash -n` over every script, and the skill's doctor (`records render --check`
  in a network-less namespace over the working tree's files: no differences). `TestCommandWords` proves each
  old spelling and a lone noun parse as unknown commands and each new one parses to its key; `TestUsageNamesEveryCommand`
  fails on a dispatched command without a usage line or a usage line in an old spelling. The 9 parity and 4 page
  goldens changed only in the quoted command's spelling.
- **Not exercised:** offline only in this entry; the console image built from it was deployed later
  ([live](#the-derivation-commands-run-live-and-t4s-edit-baseline-is-pinned-30-november-2026)).

## A memory-only scale is allocated to app memory, offline (29 November 2026)

- **Capabilities: the command and the console** (Top-level API T2, task 118, at `ca572a4bcc2e`). The final review of
  T2 found `v2-scale` allocated to `app scale` alone, though the scale form also sends memory alone
  (`memoryMiB=`). `allocation.go` now states `app scale, app memory` for it. The final independent review (recorded by task 119) approved
  T2 at `e1b40ee4` with no issues; it reran only `git diff --check`, no tests and nothing live. T3 has not started.
- **Verification performed:** the gates `tk done 118` runs (as for task 117 below). The new
  `TestAllocationKindsStateWhatTheirFormsWrite` reads replicas-only, memory-only, both, and access submissions through
  `pages.ConsoleFormChange`, takes the kind from the route's own selectors, and checks the kind and `edit` state each
  setting's operation; with the old `app scale` it failed on the memory-only and the combined submission.
  Task 118's gates passed: full Go tests, `make check-v2`, parity, allocation, the memory-only real-form regression,
  `api --json` byte-identical to `1e40270d`'s and `make check` on a clean snapshot. On the docs-only finalization
  (task 119) `make check`, `make check-v2` and `git diff --check` passed again.
- **Not exercised:** offline only; no behaviour, output, flag, route or render change, nothing deployed. The refusal
  cross-checks remain partial.

## Every verb and route is allocated, offline (29 November 2026)

- **Capabilities: the command and the console** (Top-level API T2, task 117, at `650c5d0782f3`).
  `v2/cmd/swhurl-v2/allocation.go` allocates the 41 dispatched verbs (`api` apart) and the console's 26 route
  registrations (24 routes, `/healthz` and `/static/`): each with the step it is bound to, the noun-first spelling
  that replaces it or the group that is not the API, the command a route runs where the classification puts it on
  the console, and the kinds or actions `change`, `unit`, `team` and the selector routes dispatch on; each of the 14
  kinds names its owning capability and operation. Data only: nothing reads it at run time.
- **Verification performed:** the gates `tk done 117` runs (`go test ./...`, `make check-v2`, the parity and
  team-channel goldens and `api.go` unchanged, `api --json` byte-identical to `1e40270d`'s, `make check` on a clean
  snapshot). `allocation_test.go` parses `commands()` and `routes()` with `go/parser`; a table test proves the check
  reports a missing, stale, misbound and doubly allocated entry, and a hand mutation (`POST /teams/{action}` bound to
  `s.changeChannel`, `add` to `team-edit`) failed both checks before it was undone.
- **Not exercised:** offline only; no behaviour, output, flag, route or render change, nothing deployed. The noun-first
  spellings are the plan's, not yet commands (T3 onward).

## All 14 console kinds are declared by their owners, offline (29 November 2026)

- **Capabilities: connectivity, delivery and orchestration's team registry** (Top-level API T2, task 116, at
  `6232d9d78ae5`). Connectivity declares `v2-disconnect` and `v2-allow` beside `v2-connect`; delivery/rules
  declares `v2-promote` (scope `staging`, target `prod`, both environments); `v2/orchestration/declarations.go`
  declares `team-add`, `team-edit`, `team-remove`, `team-channel-set` and `team-channel-remove`, since
  orchestration owns the registry change and apps only an app's team membership. Every row of the console's table
  is now a `declaredChange`, keeping only title, operations and steps. Archtest adds the `delivery/rules ->
  operations` edge; `api.txt` gains the eight constructors.
- **Verification performed:** the gates `tk done 116` runs (`go test ./...`, `make check-v2`, the parity and
  team-channel goldens unchanged, `api --json` byte-identical to `1e40270d`'s, `make check` on a clean snapshot).
  New tests: each declaration whole and fresh with the grammar its kind had; producer-backed refusal codes from
  `kernel.ChangeTeams` (`team_exists`, `no_team`, `team_in_use`, `channel_taken`), `SelectPromotion` and
  `SelectRelease` (`wrong_release`, `stale_instance`), `ConnectionSettings`/`AllowSettings` (`nothing_changed`) and
  the console's `stale_review`; the console's 14 rows match 14 unique declarations.
- **Not exercised:** offline only; no behaviour, output, flag, route or render change, nothing deployed. The routes'
  allocation followed (task 117).

## Apps and connectivity declare six kinds in one shape, offline (29 November 2026)

- **Capabilities: apps and connectivity** (Top-level API T2, task 115, at `1e40270d2c59`). `v2/operations`
  (`declaration.go`, pure, layer 0) is the one shape a capability declares a request in: `Declaration` (id,
  `Takes`/`Needs`/`Any`, scope as `Envs`, `TargetEnv` and `BothEnvs`, preconditions, refusals named by their
  producers, result, effects, surfaces) and `Check`, which refuses an empty refusal set, result, precondition,
  effect or surface, or a needed flag not taken; no registry, lookup or execution. The new pure `v2/apps/rules`
  declares `new`, `v2-scale`, `v2-expose`, `v2-team` and `v2-remove`; connectivity's `ConnectDeclaration` moved
  onto the shape (its own `OperationDeclaration` deleted). The console's `declaredChange` projects each one's name,
  flags and scope into its row (the other 8 followed in task 116), and every refusal keeps its producer's
  sentence. Archtest registers both packages as pure with the two `operations` edges; `api.txt` gains the six
  constructors, the type and `Check`, and drops `OperationDeclaration`.
- **Verification performed:** `cd v2 && go test ./... -count=1`; `make check-v2`; `go test ./cmd/swhurl-v2/ -run
  'Parity|TeamsWithAChannel'` with every golden unchanged; `swhurl-v2 api --json` byte-identical to
  `1e40270d`'s; `make check` on a clean snapshot of exactly this change (all run by `tk done 115`). New tests:
  `Check`'s table, each apps declaration whole and fresh with the grammar and scope its kind had, the console's
  six rows projecting their declarations, and the console's own `nothing_requested` refusals named by `new`,
  `v2-scale`, `v2-expose` and `v2-team`.
- **Not exercised:** offline only; no behaviour, output, flag, route or render change, nothing deployed or
  reconciled. Apps' own refusal codes (`already_set`, `called_by`, ...) are named in the declarations but not
  cross-checked by a test.

## Connectivity declares the transitional v2-connect, offline (29 November 2026)

- **Capability: connectivity** (Top-level API T2, task 114, at `a2b7e1ffe3c2`). `ConnectDeclaration`
  (`v2/connectivity/rules/operations.go`) is the first operation declared in its owning capability
  ([plan](api-surface-review.md#8-plan)): the console's composite `v2-connect` (calls and subscriptions in one
  request, not T4's `app connect`), with its flag grammar, environments, preconditions, refusals named by their
  producers, result, `review` effect and `cli`/`console` surfaces. The console's `v2-connect` row reads its name
  and `Takes`/`Needs`/`Any` from it; the other 13 kinds keep their grammar in the table, and `CheckFlags` and
  `ConnectionSettings` still word every refusal.
- **Verification performed:** `cd v2 && go test ./connectivity/rules/ ./console/ -count=1` (new tests: the
  declaration is whole and fresh, its refusal code is the one `ConnectionSettings` refuses with, the console row
  derives from it and agrees on environments, mixed, absent and false flags, the first refusal is deterministic,
  the other 13 kinds' grammar is pinned); `go test ./cmd/swhurl-v2/ -run 'Parity|TeamsWithAChannel'` with every
  golden unchanged; `make check-v2`; `make check` on a clean snapshot of exactly this change; and
  `swhurl-v2 api --json` byte-identical to `a2b7e1ff`'s. `v2/archtest/api.txt` gains the two new exports.
- **Not exercised:** offline only; no production behaviour, output, flag, route or render change, nothing deployed
  or reconciled.

## The console's 14 kinds of change are pinned, offline (29 November 2026)

- **Capability: console** (Top-level API T2, task 113, at `2c9ad5a7071c`). Before the kinds' meaning moves into
  the owning capabilities' declarations ([plan](api-surface-review.md#8-plan)),
  `v2/cmd/swhurl-v2/change_parity_test.go` pins what each kind does today, generated from unchanged production
  and reviewed by hand. `TestChangeKindsParity` runs every kind through `change` against one rendered fixture
  tree and compares a golden per kind (`testdata/change-parity/<kind>.txt`: job lines, pull request title, head,
  base and body, branch, commit, and the carried tree with each file's sha256); a second run must match, and no
  channel address or token reaches the transcript. `TestChangeKindsRefusalParity` pins 26 exact refusals (exit 2,
  no GitHub reads); `TestChangeKindFormsParity` pins the form action each kind starts from;
  `TestTeamsWithAChannelIsPinned` pins the team page's channel-removal form (`testdata/teams-channel.html`).
- **Verification performed:** `cd v2 && go test ./cmd/swhurl-v2/ -run 'Parity|TeamsWithAChannel'`, `make check-v2`,
  and `make check` on a clean snapshot of exactly this change.
- **Not exercised:** offline only; no production, API or refusal change, nothing deployed or reconciled. The
  declarations themselves and the 24 routes' allocation remain for T2. Two defects found and left as follow-ups:
  `/teams` fails to render when an app names an unregistered team (`teams.html` reads `$.Apps`, which its data
  lacks), and a team step's `--description` is not shell-quoted in the generated command line.

## Activity keeps merged targets and outcomes in job records, offline (28 November 2026)

- **Capability: console.** Tasks 106 (`654377c511a7`) and 107 (`9cca4c1d`) put merged instance changes' targets
  and first-seen end times in `console/console-jobs`, through `console.Jobs.Capture` and `Jobs.Reach`. Activity and
  job-page observations can amend an ended job from an earlier pod; a running foreign job remains its owner's.
  The one-replica, `Recreate` deployment is the writer boundary. The
  [job contract](iteration-2-plan.md#23-the-console-server-in-go-the-pages-the-jobs-and-the-consoles-last-python-proposed-9-november-2026)
  defines `target` and `outcomes: true`; [console stages](console.md#stages-of-a-change) explain what the operator sees.
- **Reads and migration:** the first successful merged-target read takes the app, instance and release records
  and committed HelmRelease, or uses an already-held tree, then saves the fingerprint once. Later pages reuse it
  while reading current main and live status as needed; a failed target read can be retried. A record without
  `outcomes`, target or reached time shows **Merged (historical)** and triggers no render or cluster reads; an
  already-recorded end survives a later failed read. There is no history backfill. `ActivityFacts.reached`,
  `ConsoleEvidence` and the merge-tree cache, queue and per-page history budget are deleted; `Source.Files` remains.
- **Verification performed for task 108:** `make check-docs` passed before and after the documentation edits
  with zero errors or warnings; `git diff --check` passed.
  `cd v2 && go test ./console/... ./pages/... ./cmd/swhurl-v2/...` passed all three packages. Existing regressions
  cover stored facts deciding without merge history, historical rows making no render reads, capture-once and
  retry-on-failure, outcomes surviving a new `Jobs` load, and Activity/job-page four-file reads.
- **Documentation:** task 108 updates the job-store contract, operator states, console progress row and registry
  in the same change. The completed Offers/pages boundary is no longer listed as an open gate; the next gate is
  operator selection of the next capability slice.
- **Not exercised:** this is offline evidence only. Nothing was deployed, reconciled or changed live; no real
  signed-in Activity or job-page request was made. Task 107 separately reported races in the unchanged unit-action
  fake's `SetConfigMapKeys` during a broad race run; task 108 did not run the race detector or resolve that follow-up.

## The DNS updater stops on a failed address lookup, offline (27 November 2026)

- **Change:** [`host/aws-dns-updater.sh`](../host/aws-dns-updater.sh) reads the public address with
  `curl --fail --silent --show-error --max-time 10 https://checkip.amazonaws.com` and exits before any `aws` call
  when curl fails (an HTTP error status, a timeout) or the answer is not an IPv4 address. It used plain HTTP,
  no timeout and `|| true`, so an error page's body reached the address check.
- **Verification:** [`tests/host/dns-updater.sh`](../tests/host/dns-updater.sh) runs the script against the
  fakes in `tests/fixtures/dns/`: a changed address writes, an unchanged one only reads, and an HTTP error, a
  timeout or a non-address answer exits 1 with no Route 53 call; it also asserts the HTTPS URL, `--fail` and
  `--max-time`. `shellcheck` and `make check` pass.
- **Not exercised:** nothing live changed; the installed timer was not run against Route 53. A failed Route 53
  read is still taken as an empty old address, so the run then writes the record.

## The console's code leaves orchestration, offline (27 November 2026)

- **Change:** tasks 73–77, 82 and 83 are merged on `main` (`655d9fe3e1d7`), finishing the
  [console slice](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)'s moves.
  Every kind's steps run as typed calls to apps, delivery, provisioning and orchestration's registry change, each
  quoted line derived from its step, and a change returns its pull request's address (tasks 73, 74, `0f802b2b`,
  `f49a8753`). `console.Change` is the one kind list; `pages` keeps none.
- **What moved into `v2/console`:** the composition root and page rendering (task 75, `62a78e4c`), the app and
  instance pages, their actions and readers (task 76, `e0c116df`), Activity, the change job, the new-app job,
  publishing and merge evidence (task 77, `519a8721`), the flag and secret handlers' work (task 82, `2ba30e19`),
  and the pinned tree's source and cache as `console.Bundle`, `Source`, `SourceOf` and `FilterTarball`, with
  `console.FlagStore` wording the flag audit line the command writes (task 83, `1eae0ac5`). `orchestration`
  holds no console file, and its workflow edges to `health` and `apps` are retired: `console` → `orchestration`,
  `health`, `apps` and `orchestration` → `provisioning`.
- **What stays in `orchestration`:** the job registry (`Jobs`, `NewJobs`, `ConsoleJobs`, `JobWork`), the team
  registry change, the Flux unit actions, the flag operations and the ordered decoder (`DecodeOrdered`).
- **Verification:** each task's own checks are in its notes, not re-claimed here; this record ran only
  `make check-docs` and `make check-repo`.
- **Not exercised:** nothing live changed; no console page, job, promotion or flag change ran against the
  cluster or a deployed console. **Remaining:** the Offers types (`pages.Offers`, `OfferedAPI`, `OfferedEvent`)
  leave `pages` once the operator chooses their owner, connectivity or apps (task 85); then a check lets only
  `console` and the command import `pages` (task 86). Today `adapters/appsource` (Offers) and
  `orchestration/jobs.go` (`pages.Job`, `pages.Value`) import it too.

## Slice 6 begins: the console's change kinds and one records reader, offline (27 November 2026)

- **Change:** the operator approved the [console slice](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)
  on 26 November 2026. Tasks 65, 66, 67, 69 and 72 are merged on `main` (`bc613a7a471c`); 68 was cancelled
  and recreated as 69.
- **Console promotion (task 65, `e60227cd`):** the console's promote step expected staging's record revision,
  but `promote` compares `--expect` with production's record, so every console promotion was refused as stale.
  It now expects production's revision and quotes `--expect=<revision>` in the pull request's lines; a test parses
  every kind's quoted line back to its request, and a `v2-promote` change runs end to end against the fixture tree.
- **One records reader (tasks 66 and 67, `9e553386`, `34858d93`):** `adapters/files` reads a repository archive
  (`ReadArchive`, moved from `orchestration`, one 8 MiB bound per file) and a records tree (`Records` over an
  archive, `ReadRecords` over a directory, the same result): every folder holding `instance.json`, in app and
  environment order, and a missing `release.json` or `app.json` refuses the whole tree. Kernel owns the layout:
  `kernel.RecordsRoot` replaces the four records-root constants, and `InstanceRecordPath`, `ReleaseRecordPath` and
  `InstanceRecordOf` replace hard-coded paths; the operator approved `pages` importing `kernel`.
- **Deploy, edit and promote read through it (task 69, `1c3b4767`):** `deploy --records`, `promote` and `edit`
  read the whole tree with `files.ReadRecords`, so a missing record now exits 2 rather than 1, and any half-read
  instance refuses.
- **The change-kind table (task 72, `a71ebfac`):** `v2/console` (layer 2, edge `console` → `orchestration`) holds
  `console.Changes`, one row per kind: `pages`' branch facts looked up by kind, the flags it takes or needs
  (from the command's deleted `changeShapes`) and its planned operations in order. `swhurl-v2 change` reads a kind
  only through it; a test keeps its kinds equal to `pages.ConsoleChanges` and requires every kind's steps to run
  only its planned operations. `swhurl-v2 change`'s flags, refusals and output are unchanged.
- **Verification (task 81):** `make check-v2` passed on `87ac4ca4bfd9` (gofmt, `go vet`, `go test -count=1 ./...`,
  and the render checks: 172 platform files and 27 fixture files, 0 differences); each task's own checks are in
  its notes, not re-claimed here.
- **Not exercised:** nothing live changed; no console promotion, deploy, edit or browser path ran against the
  cluster. The rest of the slice is [recorded above](#the-consoles-code-leaves-orchestration-offline-27-november-2026).

## Ownership follow-ups and job-test synchronization, offline (22 November 2026)

- **Change:** tasks 56–60 are done and merged in this task's base (`837a4b265f1a`). The
  [§36 follow-up contracts](iteration-2-plan.md#ownership-follow-up-contracts-approved-22-november-2026)
  record the shared owners: `provisioning/rules.Documents` replaces the root validator without a shim;
  connectivity privately merges declaration lists, removing `kernel.MergeDeclarations`;
  `provisioning.EncryptedSeed` serves Create and Mint without moving Mint's wider workflow; and
  `delivery/rules.ImageMetadataOf` validates image evidence for Create and Deploy. Mechanical refusal
  helpers remain local. Missing recipients now surface `provisioning.Refusal` directly, with unchanged
  message/CLI exits, no encryption or writes, and seed-before-record ordering retained. Missing image
  evidence maps to the caller's own refusal; malformed evidence retains kernel errors.
- **Test synchronization:** task 59 changes only `orchestration/jobs_test.go`: persisted-record and audit
  assertions wait for the fixture's first terminal audit event, after the final store save attempt, including
  the failed-job audit path. No production ordering or best-effort persistence contract changed, and no
  sleep or retry was added as the fix. Its baseline race repetitions did not reproduce the intermittent
  failure; the change follows the observed finish ordering rather than claiming a reproduced race defect.
- **Prior task evidence:** task notes record each ownership task's targeted Go/architecture suites and
  `make check-v2` passing. Task 59 records 20 race-enabled repetitions of
  `TestJobsRunOneJobPerTargetAndRecordItsLines`, `go test -race ./orchestration` and `make check-v2`
  passing. A separate post-completion guardrail intermittently failed
  `TestExecCancellationWhileWaitingForUpgrade` (`exec_test.go:408`, withheld upgrade not cancelled).
  Its machine-leased recheck passed 50 repetitions in `./adapters/kube`, then `make check-v2` passed
  (run `01M82G133SF5GQ7CRB5ZS6YJZF`). A pre-handler timeout is only an unproven explanation: no defect
  is established and no extra task or code change is authorized. Revisit only if it recurs.
- **Documentation:** task 61 replaces the capability/status registry row and removes the resolved helper
  duplication deferral; the canonical status page stays within 250 lines. Tests live in provisioning's
  [document cases](../v2/provisioning/rules/documents_test.go), [seed cases](../v2/provisioning/seed_test.go),
  [connectivity cases](../v2/connectivity/rules/declarations_test.go), delivery's
  [image cases](../v2/delivery/rules/image_test.go) and the console's
  [job cases](../v2/console/jobs_test.go), with Create/Deploy/Mint entry-point regressions.
- **Task 61 verification:** `make check-repo`, `make check-v2`, `make check-docs` and `git diff --check`
  passed on this documentation task tree under a machine lease (run `01M82HAD3FNGDGRE80C4GDRQ3D`).
  Render comparisons checked 172 platform files and 27 fixture files, with zero differences; documentation
  checks reported zero errors/warnings. Prior task results above are not claimed as post-merge verification.
- **Not exercised:** no live cluster, deployment, bucket or browser behavior was exercised; nothing live
  changed. Observation Version 6, composed apps status, healthy rollback/no-alert behavior, exit codes and
  cluster-read counts are retained by the implementation tasks, not re-proved live here. Console composition
  stays in `orchestration`; the console capability slice is **unapproved**. **Next gate:** operator approval
  of its separate scope and offline acceptance criteria.

## Slice 5 complete: status, provisioning, connectivity and apps lifecycle, offline (22 November 2026)

- **Change:** [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)
  slice 5 is complete offline (tasks 45–54). Apps composes delivery's deployment-health verdict and revision
  currentness into one status state: a healthy rollback is `rolled back`, a stuck/retrying release or blocked
  unit is `stalled`, an active rollout is `updating`, and unreadable facts are `unknown`. Known unready
  workloads remain `failing`, including when suspended. `DeploymentVerdict.RolledBack` qualifies health without
  making incident alert on a healthy rollback. `observe.StateOf` is deleted; `observe.Explain` supplies facts
  and findings, not a second state judgement. Observation documents are Version 6; console labels and CSS handle
  both new states. Flags, exit codes and API read counts are unchanged.
- **Owners:** `provisioning` owns `CompileInto`, `WriteCompiled`, `Documents`, `InstanceDocuments` and
  `RecordFiles`, including optional-document validation, offers placement/refusals and instance-folder prune
  scope. `delivery/write.go` is deleted; delivery and apps write through provisioning. `connectivity/rules`
  owns optional-document readers and the calls/events resolvers, while kernel retains their document types;
  `connectivity.ConnectionSettings` and `AllowSettings` own declaration deltas called by `swhurl-v2 change`.
  Apps owns creation, editing, SetTeam and removal, in addition to single/bulk status. Creation writes records
  only; edits and team changes re-render through provisioning. Removal refuses connected instances and updates
  registrations before deletion, leaving platform-wide regeneration to `make v2-render`. Recovery owns restore
  sequencing and refusals, taking apps' status as a command-wired port rather than importing apps.
- **Evidence:** [status regressions](../v2/apps/status_state_test.go),
  [delivery health cases](../v2/delivery/rules/health_test.go),
  [writer contracts](../v2/provisioning/provisioning_test.go),
  [connectivity deltas](../v2/connectivity/rules/declarations_test.go), and apps'
  [create](../v2/apps/create_test.go), [edit/team](../v2/apps/edit_test.go) and
  [remove](../v2/apps/remove_test.go) regressions cover the completed ownership moves.
  This documentation change overwrites the capability row, removes the resolved copied-writer deferral,
  corrects the plan's slice-2 wording and aligns the registry's gate. Helper ownership follow-ups were
  subsequently [completed offline](#ownership-follow-ups-and-job-test-synchronization-offline-22-november-2026);
  mechanical refusal helpers intentionally remain capability-local.
- **Checks:** `make check-repo`, `make check-v2` and `make check-docs` pass on this task tree.
  The two task-specific absence checks (obsolete slice-2 wording and resolved status-page deferrals) and
  `git diff --check` pass. No post-merge checks are claimed.
- **Not exercised:** no cluster, bucket, browser, deployment, promotion, restore or notification run was made
  for this completion record; nothing live was changed or verified. Console composition remains in
  `orchestration`. **Next gate:** operator approval of the separate console capability slice's scope and
  offline acceptance criteria, not further slice-5 implementation.

## Slice 5 begins: provisioning rules, apps status and restore sequencing, offline (22 November 2026)

- **Change:** the first part of [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)
  slice 5, under the operator's principle that a capability owns its decisions and sequencing and a pure rules
  package holds a verdict shared across capabilities. `delivery/rules/health.go` owns the one deployment-health
  verdict (`DeploymentHealthOf`, `ReleaseHealthOf`, `RequestedImage`), judged on the Flux unit, HelmRelease and
  owned workloads and pods; `notifications/rules/incident/health.go` is deleted and incident maps the verdict to
  its persisted faults through a new `incident` → `delivery/rules` pure edge, with its 138 legacy goldens unchanged.
  New pure `provisioning/rules` owns an instance's compilation (`Inputs`, `Compile`, `Declare`), moved from
  `orchestration/orchestration.go`; `Declare` now reports a malformed release before a malformed profile when both
  are. `apps/` owns the status and status-all use cases (from `orchestration/status*.go`): `swhurl-v2 status` and
  `status-all` call it, and `orchestration.ConsoleStatus` reaches it through the second registered workflow edge,
  `orchestration` → `apps`; console composition stays in `orchestration`. `recovery.Prepare` owns restore's
  observe → refuse an instance with no database → plan → the plan's archive in the observation, and
  `Prepared.Confirm` its confirmation and readiness refusals; `swhurl-v2 restore` wires `apps.Status` in as a port,
  so there is no `recovery` → `apps` edge (an archtest fixture refuses one), and keeps its flags, document and errors.
  The deferred incident deployment-health and restore CLI sequencing rows are resolved and removed. Still
  [deferred](v2-status.md#deferred-features): `delivery/write.go`'s copied write decisions, for provisioning's
  writers, and status's own health judgement (`observe.StateOf`), which does not use delivery's verdict: adopting it
  would change status's behaviour and is the operator's decision.
- **Checks:** `make check-v2` and `make check-repo` pass on the integrated tree. The Go suite includes the new
  `delivery/rules` table test over every health branch, the moved compilation and status tests, recovery's new
  `Prepare` table tests, public API snapshots and the workflow-edge fixtures. `make check-docs` passes on this
  documentation change (registry, gate agreement, progress shape and size).
- **Not exercised:** no cluster, bucket, console, status, restore, incident or notification run was made on the
  moved code; nothing live was changed or verified. **Next gate:** the operator approves the rest of slice 5
  (provisioning's writers, connectivity, apps' creation, editing and removal, and console) and decides whether
  status adopts delivery's deployment-health verdict.

## Health is the fourth capability package, offline (22 November 2026)

- **Change:** [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)
  slice 4. The platform model, catalogue, report and checks moved from `observe/platform*.go` to
  `health/rules/`; collectors and tests moved from `orchestration/platform*.go` to `health/`. Health reports
  observe facts and recovery’s archive verdict through named pure dependencies. The shared `AppLabel` and
  `StagingEnvironment` vocabulary belongs to `kernel`; GitHub Hook types, checkout checks, compiled-instance
  and ClickStack helpers belong to `health/rules`. Verify calls health directly. `orchestration.ConsoleChecks`
  keeps console composition through the sole registered `orchestration` → `health` workflow edge, a
  transitional compromise to revisit when console moves in slice 5, not blanket peer-import permission.
  Notifications’ pure rules own the platform destination Secret names shared by heartbeat and dashboards.
  Observe now derives `unit.revision` from `delivery/rules.CurrentnessOf`; its duplicate parser and five reason
  constants are deleted. Exact applied and proved-unaffected remain positive; a recognised different commit
  without comparison/relevance proof stays `Different`/`Updating`, even with unknown currentness. A short
  digest such as `main@sha1:deadbeef` now follows delivery’s `unrecognised_revision`: unassessed/Unknown,
  not the old parser’s known Different/Updating. Observation Version 5, JSON and error formats are unchanged;
  the platform report stays `v2-platform-checks` version 1 with unchanged field order and output semantics.
  The [deferred ownership violations](v2-status.md#deferred-features) remain: incident deployment health and
  restore CLI sequencing/refusals/report mutation await apps/status; copied delivery write decisions await
  apps/provisioning. The channel-address read-loop copy contains no duplicated business verdict.
- **Checks:** `make check-v2` and `make check-repo` pass on the integrated documentation tree. The Go suite
  includes health’s pure-rule tests, verify/console bad-evidence and refusal/failure regressions, revision
  presentation cases (comparison proof, no proof, malformed/short revision), public API snapshots and
  architecture fixtures for pure clock refusal and directional workflow edges/reverse edges/cycles. Rendered
  comparisons remain unchanged. Read-only documentation checks confirm gate/status alignment, local links
  and removal of the deleted operational/contributing paths; `git diff --check` passes. Status/gate agreement
  and progress shape/size checks pass. `make check-docs` passes now that the workload-identity row's Paths
  name only its own page, so documentation edits elsewhere no longer count against its `Uncommitted: none`.
- **Not exercised:** no cluster, bucket, console, restore, deployment, promotion, notification or live verify
  run was performed for this integration; nothing live was changed or verified. **Next gate: operator approval of slice 5** (connectivity, provisioning, apps and
  console), including the named ownership corrections; no slice-5 implementation is approved by this record.

## Notifications is the third capability package, offline (22 November 2026)

- **Change:** [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026) slice 3.
  `v2/notifications` owns the notify service's accept and delivery use cases, the checker's pass and the host
  heartbeat's pass (from `orchestration/{notify,notifications_check,notifications_heartbeat}.go` with their tests).
  `v2/notifications/rules/{incident,heartbeat,notify}` (pure) own the incident transitions and the health rule with
  the state document, freshness and its transitions, and a message's validation, the sender rule, the outbox and
  routes; each moved unchanged with its testdata and kept its package name. `orchestration/platform_scope.go` takes
  copies of `channelAddresses` and `errNoRoutesKey` from `notifications/notify.go`, each naming its origin, until
  slice 5. `archtest`: `notifications` is a listed use-case package, the three `notifications/rules/*` packages are
  pure, and `PureDependencies` gained no edge.
- **Checks:** `make check-v2` passes; `swhurl-v2 notify-serve`, `notifications-check` and `notifications-heartbeat`
  command tests pass with only package and type names changed; the moved rules' tests pass in
  `notifications/rules`; new archtest fixtures show `notifications/rules/incident` and
  `notifications/rules/heartbeat` reading the clock refused and `notifications` importing `orchestration` refused.
- **Not exercised:** no live run was made on the moved code: no message, checker pass or heartbeat after the move
  was observed. The behaviour is unchanged, and so are the commands, their flags, documents, logs and effects.

## Delivery is the second capability package, offline (22 November 2026)

- **Change:** [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026) slice 2.
  `v2/delivery` owns promotion, deployment and flux-wait (from `orchestration/{promote,deploy,flux_wait}.go`), with
  `delivery/write.go` copying the write plumbing they share from `orchestration`, each copy naming its origin, until
  slice 5. `v2/delivery/rules` (pure) owns promotion's rule `SelectPromotion` (from `kernel/promote.go`), a unit's
  rollout verdict `FluxUnitAt` (from `observe/flux_wait.go`), the landed-revision verdict (`Currentness`,
  `Changes`, `CurrentnessOf`, from `observe/changes.go`) and `PromotionReadiness` (from `observe/live.go`, now on
  its own `Readiness` input), with their tests. `observe` reports currentness and readiness through
  `delivery/rules`; `kernel.SelectRelease` stays in `kernel`. `archtest`: `delivery` is a listed use-case package,
  `delivery/rules` is pure, and `PureDependencies` allows `observe` → `delivery/rules` and `delivery/rules` →
  `kernel`.
- **Checks:** `make check-v2` passes; `swhurl-v2 promote`, `deploy` and `flux-wait`'s command tests pass unmodified;
  the instance report keeps `Version` 5 and its JSON; new archtest fixtures show `delivery/rules` reading the clock
  is refused and `delivery/rules` → `observe` is refused.
- **Not exercised:** nothing live changed: no promotion, deployment or `flux-wait` was run on the moved code, and
  the slice is not on `main`.

## One archive verdict: an archive counts only with its metadata, offline (22 November 2026)

- **Change:** [D1](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026), decided by
  the operator: `recovery/rules` alone decides whether an archive counts, and it counts only when its metadata is
  listed beside it, aged by S3's `LastModified`. Restore and app status skip a half-uploaded newest archive for the
  previous complete one (they used to choose it and then refuse the restore as `incomplete`); an archive named with
  `--from` (`FROM=`) is still chosen without metadata and refused as `incomplete/archive_metadata_absent`.
  `verify-platform`'s `sqlite-backups` check takes `rules.InstanceArchive` and its MongoDB backups check
  `rules.NewestArchive` (the `.archive.gz.age` suffix), both now aged by S3's time rather than the stamp in the
  archive's name; `observe`'s own rule (`backupSet`) is deleted. A backup location with an empty prefix
  (`s3://bucket/`) now makes `sqlite-backups` report `not_confined_to_the_instance`, as the instance report already
  did; the profile uses `app-sqlite/`.
- **Checks:** `make check-v2` passes, including new `recovery/rules` tests (a newest archive without metadata falls
  back, a named one is refused, one with no `LastModified` is malformed) and `observe`'s platform-check fixtures
  with a `LastModified` per archive.
- **Not exercised:** nothing live changed: no restore and no `make verify-platform` against the bucket were run on
  the new rule, and the slice is not on `main`.

## Recovery is the first capability package, offline (22 November 2026)

- **Change:** [§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026) slice 1.
  `v2/recovery/rules` (pure) now owns archive selection and eligibility, archive metadata, the restore plan's
  decision, the backup location URI and the backup state vocabulary, moved from `observe/{archive,restore}.go` with
  their tests; `v2/recovery` owns the restore workflow (from `orchestration/restore.go`) and the restore plan's reads
  (from `cmd/swhurl-v2/restore.go`). `observe` reports recovery's archive verdict through `rules.InstanceArchive`,
  `adapters/s3` speaks `rules` types, and the egress lookup both use cases share is `kernel.InstanceEgress`.
  `archtest`: `recovery` is a listed use-case package, `recovery/rules` is pure, and `PureDependencies` allows
  `observe` → `recovery/rules` alone.
- **Checks:** `make check-v2` passes; `swhurl-v2 restore`'s command tests pass with only type names changed; new
  archtest fixtures show a pure capability package reading the clock is refused and the reverse edge
  `recovery/rules` → `observe` is refused.
- **Not exercised:** no live restore was run; nothing is deployed.

## S3 signing on AWS's signer (16 November 2026)

- **Change:** `adapters/s3` signs its listing and object requests, and the presigned URL a restore pod reads one
  archive with, through `aws-sdk-go-v2`'s `aws/signer/v4` package (v1.48.0, with `smithy-go`; no service client),
  approved as a [third-party module](iteration-2-plan.md#third-party-modules). The hand-written canonicalisation,
  signing key and HMAC chain (about 150 lines) are deleted; the key's path is still escaped once by the adapter,
  and S3's no-second-escape option is set on the signer.
- **Checks:** AWS's published GET Object and presigned-GET vectors pass on the SDK (the presigned one compared as
  query values: the SDK orders the parameters differently). A new vector for a key with a space and a `+` holds the
  signatures the hand-written signer gave it, and fails if the no-second-escape option is dropped.
- **Live** (`67ecda66`, 09:45 UTC): `swhurl-v2 status --archive` for swhurl-try-10 staging, with the operator's AWS
  credentials, discovered the bucket's region, listed its prefix and reported `Archive current`.
- **Not yet exercised live:** a restore's presigned read on the SDK signer (covered by the published and pinned
  vectors).

## The exec WebSocket on `coder/websocket` (16 November 2026)

- **Change:** `adapters/kube`'s `Executor` opens the exec WebSocket with `coder/websocket` v1.8.15 (no
  dependencies of its own), approved as a [third-party module](iteration-2-plan.md#third-party-modules): the
  handshake, RFC 6455 framing, masking, pings and the close exchange were hand-written (`exec_frames.go`, 159 lines,
  and the handshake check, deleted). The Kubernetes v5 channels, the terminal status, the 1 MiB bound, the fixed
  error reasons and the 30 s limit stay the adapter's. Its callers (`verify`, the dashboard reconciler, ClickStack
  bootstrap, the team scenario) are unchanged.
- **One semantic change:** after terminal status, a stream that ends one byte into a frame header now reads as the
  stream ending (the library reports it as EOF, like an end between frames), not as `incomplete_stream`; a frame
  cut in its length or body still fails. The test says so.
- **Checks:** the adapter's tests still drive a server writing raw frames (fragments, ping and pong, close codes,
  masked and reserved bits, oversize and truncated frames, refused handshakes, cancellation), all passing with
  `-race -count=3`; a refused-handshake test server now closes its connection, because the library reads up to
  1 KiB of a refusal's body for at most 3 s.
- **Live** (`67ecda66`, console image `src-37a2e7d2ef7c31eb`, 09:42 UTC): the console's dashboard job ran on the new
  image and completed its pass, which reads ClickStack's MongoDB through exec; `make verify-platform`, which also
  execs into pods, passed.

## The console's flag store reconnects (16 November 2026)

- **Symptom:** the swhurl-try-10 staging page's Feature flags card said "Overrides could not be read: NATS closed
  the connection: write tcp 10.42.0.135:39820->10.43.199.131:4222: write: broken pipe". The client address was the
  console pod `console-655ccdc674-5qq5w` (up 41 hours), the server the `nats` Service; `nats-0` had been up 4.9
  days with no restart since. The console opened one connection on its first page load and kept it, and its
  hand-written client answered the server's keep-alives only during a request and never reconnected, so once NATS
  closed the socket every card failed until the pod restarted. The apps, on the official clients, were unaffected.
- **Change:** `adapters/nats` wraps the official `nats.go` client (with `nkeys` for the seed) behind the same `KV`
  interface, so the flag model, `swhurl-v2 flags` and the console are unchanged; the console still keeps one store,
  which now reconnects by itself, fails a call made while it is down at once with the reason, and is safe for
  concurrent requests. Rule `stdlib-only` became `approved-modules`
  ([third-party modules](iteration-2-plan.md#third-party-modules)): pure packages stay standard-library-only and
  each module names the adapters that may import it. The kernel's seed decoding and signing, the scripted server
  and its seven raw frames are deleted (the adapter is 193 lines, down from 491). `make v2-deps` and the console image download every
  module in `go.mod`.
- **Checks:** the adapter's contract runs against an embedded NATS server v2.15.2 (the cluster's version) under the
  console's permissions as `kernel.RenderUsers` renders them, with the bucket created from the staging `KeyValue`
  spec; a restarted server is reconnected to and its stored value read back; 64 concurrent reads each get their own
  answer (`go test -race -count=3`). `make check-v2` and `make check` passed; `make check-docs` passes on the
  committed tree.
- **Live** (`95bf6643`, console image `src-876bb17d6720d916`, pod `console-99d45b547-95sbj`, 08:50 UTC): Validate
  passed and deployed the console; `make verify-platform` passed; `make app-status APP=swhurl-try-10 ENV=staging`
  reconciled and ready. Through a port-forward with a test identity, the swhurl-try-10 staging card read its
  overrides; setting `shout` to `false` and clearing it each returned 303 and wrote an audit line
  (`= false`, then `cleared`), the first read back from NATS. After six idle minutes (08:51 to 08:57) the card
  read its overrides again, and the console's log held no NATS error.
- **Not yet exercised:** a signed-in browser through oauth2-proxy on this image, and a `nats-0` restart under the
  live console (the embedded-server test covers the reconnect).
- **A failed first sign-in** (same day, follow-up): the card said "This console has no NATS key" when the console held
  a key but NATS refused or could not be reached, because a failed open looked like no store. The console now keeps
  the reason for the minute before it tries again, the card says "Overrides could not be read: <reason>" and offers
  no change, and a Set or Clear answers 502 with it (`orchestration.UnreachableFlags`; console tests through
  `flagCard` with a moving clock). Live on `src-37a2e7d2ef7c31eb`: the card still reads swhurl-try-10 staging's
  overrides. Not exercised live: a failed sign-in, which needs NATS down while the console starts.

## Console traces and metrics (14 November 2026)

- **Capability:** slice 3b of [platform telemetry](platform-telemetry-status.md): the console sends its own spans and
  metrics over v2's stdlib OTLP/JSON exporter (`806f3ba5`, image `src-e009430f9e0df466` pinned by Validate in
  `6daa8d80`); the contract is in [services](services.md#clickstack-and-otel).
- **Offline:** `make check-v2` and `make check` passed; goldens pin both OTLP documents; the adapter's contract runs
  against the fake and a scripted collector (partial rejection, redirect, unreachable, timeout); the console's tests
  check a page's span tree, a continued `traceparent`, failed spans, a job's span, the 2,048-span bound and one log
  line per export state change, under `-race`.
- **Live:** after `make flux-reconcile` the console pod ran the new image with `OTEL_EXPORTER_OTLP_ENDPOINT` set to
  its node's collector. The baseline's ten routes loaded twice each through a port-forward, with the identity set by
  hand: cold/warm seconds within the baseline's spread (`/` 2.12/0.87, `/apps` 1.90/0.56, `/activity` 2.25/1.67,
  `/platform` 0.08/0.09). In ClickStack (service `console`, 15 minutes): 25 span names with no error status; every
  request line (22 of 22) carries the `trace_id` its record was given; a request sent with a hand-set `traceparent`
  is one trace with `GET /platform` as the caller's child and its nine reads and render beneath it;
  `console.requests` and `http.server.request.duration` are stored. No export-failure line. `make verify-platform`
  passed (88 OK).
- **What the spans say** (two loads per page, summed; reads run concurrently, so phases can exceed the page):
  `/activity`'s two seconds are 14 `github.Pull` calls (4.2 s), not archives; `/`'s cold second is the pinned
  tree's tarball (1.1 s); `/apps` reads seven apps' `swhurl.yaml` from GitHub (1.3 s); every page asks GitHub for
  `main`'s revision (about 0.22 s each) and makes seven `kube.ListAllNamespaces` (about 0.11 s); a render is 1–30 ms.
- **Not exercised:** a signed-in browser request through Traefik (the edge's own `traceparent`), a job's span live,
  the SIGTERM flush, and dashboard tiles over the new metrics.

## Console page latencies (14 November 2026)

- **What:** how long each console page takes, measured before instrumenting it (slice 3b's baseline): a
  port-forward to the console's Service, the identity and `Origin` headers a console page sends, two sequential
  GETs per route. Seconds, cold then warm; nothing wrote.
- **Measured:** `/` 2.15 then 0.99; `/apps` 2.65 then 0.53; `/activity` 2.27 then 1.96; an app's page
  (`/apps/demo-shop/staging`) 0.78 then 0.73; its promotion review 0.80 then 0.77; `/catalogue` 0.64 then 0.69;
  `/teams` 0.61 then 0.64; `/egress` 0.59 then 0.58; `/new` 0.53 then 0.55; `/platform` 0.17 then 0.11; a job's
  page (`/jobs/68`) 0.004 both times.
- **What it points at:** `/platform` names units only and costs 0.1 s; every page that calls `readRows` (the pinned
  tree at main's commit, `ConsoleStatus` over the cluster, per-app GitHub reads) costs about half a second warm and
  two seconds cold; `/activity` pays about two seconds every time because it reads archives. A job's page is cheap
  because its record is in memory. Which of those inside a page is the cost is what slice 3b's spans are for.
- **Caveat:** one sample per pass, warm caches after the first, the identity header set by hand rather than a
  signed-in browser, and the console ran alone on the cluster.
- **Also checked:** the deployed node collector accepts OTLP/HTTP JSON at `$(HOST_IP):4318` — an empty
  `{"resourceSpans":[]}` to `/v1/traces` and `{"resourceMetrics":[]}` to `/v1/metrics` both answered 200 with
  `partialSuccess` — so `v2/adapters/otlp` needs no SDK and no protobuf encoder.

## Console and notify telemetry (14 November 2026)

- **Capability:** slice 3 of [platform telemetry](platform-telemetry-status.md): the console and notify report their own
  requests, and the console reports its own jobs, as structured JSON lines ClickStack parses without a second
  collector change. The console's generated dashboard gains job tiles, and notify's request tiles read its lines
  because nothing reports spans for it.
- **Scope:** `v2/orchestration/jobs.go` reports a `JobEvent` (id, action, target, identity, state, link, duration)
  instead of a formatted line, and `v2/cmd/swhurl-v2` writes it: `jsonlog.go` keeps the console's line shape and
  gained extra fields, `requestlog.go` wraps the console's and notify's handlers, `jobline.go` writes a job's audit
  words plus its fields, and the console and notify construct the writer. `v2/dashboards/platform.go` gained
  `RequestMarker` and `JobMarker`; the console entry carries the job marker, notify the request marker.
- **Semantics settled while implementing:** a request line states its method, the route *pattern* the mux matched
  (`GET /apps/{app}/{env}`, or `unmatched` when it matched none), the status and `duration_ms`; never the path, query,
  header or form value, so a token cannot reach the log. `/healthz` and `/static/` write no line: a probe every few
  seconds and every page's assets would bury what an operator did. A 5xx is an ERROR line; 4xx stays INFO because it
  is the caller's. A job writes two lines — `started`, and `succeeded`, `failed` or `interrupted` — whose message is
  the audit line the console has always logged (`[AUDIT] <who> <action> <target>: … (job N)`, with the PR's link),
  so `[AUDIT]` still finds it, and whose fields are `event`, `action`, `target`, `state`, `job` and, once it ended,
  `duration_ms`. Only ends count as runs; an interrupted job counts as a failure; its duration is how long it ran
  before the next pod called it interrupted.
- **Boundaries:** the registry prints nothing: it reports the event, and the command decides the line. The collector
  needs no change — its JSON parser maps each field to an attribute, proved by three new cases in
  `tests/fixtures/logs.json` through the deployed collector. Request lines are charted only where no spans exist
  (notify); the console's requests stay Traefik's spans by request host, so nothing is counted twice.
- **Offline:** `go test ./...` in `v2/` passed, including the job event's fields, a request line with a token in its
  query absent from the output, the `unmatched` and 5xx cases, a stream flushing through the status recorder, the
  console's 401 and its unlogged probe, notify's line and the dashboard's job and request tiles. `make check-otel`
  passed with 77 node fixtures, the three new ones carrying `event`, `route`, `state` and `duration_ms` attributes.
  `make check-v2` passed after the exported-API baseline gained `orchestration.JobEvent`, the new `JobsInputs.Audit`
  type and the two `dashboards.Service` fields.
- **Deployed and live:** CI pinned console `src-f17abb9c1208419c` as `1a327f2a`, and `make flux-reconcile` restarted
  the console and notify pods on it; the two console CronJobs took it on their next run. The dashboard pass at
  00:38:05 logged `updated Platform: console` and `updated Platform: notify`, and every later pass (00:47:04) lists
  both as up to date, so the two definitions are the cluster's.
- **Live lines:** through a port-forward with the identity and `Origin` headers a console page sends, `GET /`,
  `GET /apps` and `GET /services` answered 200, 200 and 301, and the console's log held one line each —
  `"route":"GET /","status":200,"duration_ms":1961`, `"route":"GET /apps",…,"duration_ms":2339` and
  `"route":"GET /services","status":301` — while `/healthz` and `/static/app.css` wrote none. A request with no
  identity wrote `"route":"unmatched","status":401`. The POST that started job 68 wrote the same line with
  `"method":"POST","status":303`. Notify's port-forwarded `POST /v1/notify` with no token wrote
  `"route":"POST /v1/notify","status":401`.
- **Live job lines:** `POST /units/platform-notify/reconcile` started job 68 and the console logged
  `[AUDIT] sam@swhurl.com reconcile platform-notify: started (job 68)` with `event=job`, `action=reconcile`,
  `state=started`, then the same message as `succeeded` with `duration_ms=4157`.
- **In ClickStack:** within minutes `default.otel_logs` held those lines with `event`, `route`, `method`, `status`,
  `action`, `state` and `duration_ms` as attributes, and the tiles' own predicates counted them — the console's
  finished jobs: 1 with p95 4157 ms; notify's request lines: 1. `make verify-platform` passed, including
  `dashboard and alert sync succeeded in the last 5 minutes`.
- **Found live and fixed:** the first image logged every answered request as `route=unmatched`, because the identity
  middleware attached the operator to a copy of the request and the mux wrote its matched pattern on the copy. The
  fix (`3bb8d76d`) attaches the identity to the request the middleware was given, and job 68's POST still showed
  `unmatched` while the next image's page loads did not.
- **Not exercised:** a signed-in browser session (the live page loads carried the identity header by hand), and an
  interrupted job's line.

## Platform dashboards (13 November 2026)

- **Capability:** slice 2 of [platform telemetry](platform-telemetry-status.md): the dashboard reconciler keeps one
  HyperDX dashboard per platform service, `Platform: <service>`, tagged `swhurl-platform`, so the platform's own
  components are charted the way apps are instead of only living in logs.
- **Scope:** a fixed Go catalogue in [`v2/dashboards/platform.go`](../v2/dashboards/platform.go) with thirteen
  entries — the console, its two CronJobs, notify, Traefik, oauth2-proxy, the Flux controllers, cert-manager, NATS,
  Reloader, the egress proxy, the backup jobs and HyperDX — each stating its kind, and the namespace, container, log
  marker or request host its tiles read. `v2/dashboards/plan.go` gained one family planner used by both passes;
  `orchestration/dashboards.go` runs the platform pass after the app alerts, reusing the sources it already picked,
  and records nothing for the console and creates no alerts.
- **Semantics settled while implementing:** Traefik's spans carry the OpenTelemetry semantic conventions and no
  router or service name (`server.address`, `http.request.method`, `http.response.status_code`, `entry_point`), so a
  web service's request tiles filter Traefik's `Server` spans by its request-host prefix — no SDK and no router name
  in the catalogue. Traefik marks no span status for a 4xx (`StatusCode` is `Unset` for the scanners' 404s), so a
  failed edge request is `http.response.status_code >= '500'`. A job's runs are the one log line that marks a
  completed run (**`Published …`** for a backup, the console jobs' pass-completed lines), and its failures are error
  lines, because a failed run writes no marker.
- **Boundaries:** the families are disjoint by tag — the app pass never reads, updates or deletes a `Platform:`
  dashboard and the platform pass never touches an `App:` one — and only the app pass records ids for the console
  and keeps the default alerts. A platform dashboard is deleted only when its name is `Platform: <x>` and `x` is no
  longer in the catalogue; an empty catalogue is a failure (`ErrNoServices`), never "delete everything".
- **Offline:** `go test ./...` in `v2/` passed, including the catalogue test that fails when a directory under
  `platform/` or `infra/` is in neither the catalogue nor the test's explained list, the per-kind tile tests, the
  family-isolation and prune tests, and the idempotence test. `make check-v2` passed after the exported-API
  baseline gained the new catalogue and planner names (the `no-subprocess` rule named `flux` in the new file, so
  the service is called `flux-controllers`, which is also what it is). The first dry run against the live cluster
  read the apps as up to date, kept the two reserved webhooks and the seven apps' alerts, and planned thirteen
  `would create Platform: …` lines, writing nothing.
- **Deployed and live:** CI passed on `e4045d50` (its first run failed only on an unformatted test file, which
  `gofmt` fixed), its Deploy job pinned console `src-c349f08ec4b6608e` as `85f676ce`, and `make flux-reconcile`
  reported `platform-console`. The `console-dashboards` job that first ran on that image
  (`console-dashboards-29910251`, 00:11:10 UTC) logged `created Platform: …` thirteen times and then
  `ClickStack dashboard pass completed, dry_run=false`; the next run (`…-29910252`) logged 22 `is up to date` lines
  — the thirteen services, seven apps and the two webhooks — and no create, update or delete, so a second pass
  changes nothing. `make verify-platform` passed, including `dashboard and alert sync succeeded in the last 5
  minutes`.
- **The tiles read data:** the definitions' own filters against ClickHouse count 13 `Platform: console` requests in
  two hours (Traefik's `Server` spans whose `server.address` starts `console.`), 6 backup runs in thirty hours
  (`Published …` lines) and 120 console-notification runs in two hours, so the platform family is charted rather
  than merely created. Evidence is the API's listing and the job's log, not a browser session.
- **Not exercised:** the dashboards in a signed-in browser, a tile opened from HyperDX for a platform service, and
  the deletion path — no catalogued service has been removed since the family existed.

## Traefik's requests reach ClickStack (13 November 2026)

- **Capability:** slice 1 of [platform telemetry](platform-telemetry-status.md): every request at the edge leaves one
  JSON access line and one Traefik span in ClickStack, so the platform services behind the ingress are observable
  without an app's own telemetry. Traefik's Prometheus and OTLP metrics were held back to slice 4, whose rule is a
  keep-list and a day-long cost baseline before any new metric source.
- **Scope:** [`infra/traefik/helmchartconfig.yaml`](../infra/traefik/helmchartconfig.yaml) turns on
  `logs.access.enabled` (format `json`, already set) and Traefik's own OTLP tracing at a 100% sample rate, and adds
  `HOST_IP` from the pod's `status.hostIP` plus
  `--tracing.otlp.http.endpoint=http://$(HOST_IP):4318`, the address apps already send to. Nothing writes
  the host's address into Git, and no other unit or app changed.
- **Offline:** `helm template` of the pinned chart (traefik 38.0.201, app v3.5) with these values renders
  `--accesslog=true`, `--accesslog.format=json`, `--tracing.sampleRate=1`, `--tracing.otlp=true`,
  `--tracing.otlp.http=true`, `--tracing.otlp.http.endpoint=http://$(HOST_IP):4318/v1/tracing` and the `HOST_IP`
  environment variable from `status.hostIP`; the chart emits no empty endpoint argument that could override it. A
  local `traefik:v3.5` container accepted exactly those tracing flags and posted to an OTLP/HTTP sink at
  `/v1/tracing` when a request was made, so the flags are Traefik's and the export happens. The new `traefik-access`
  case in `tests/fixtures/logs.json` is a real line from that container (a 200 response with platform values):
  `make check-otel` parses it through the deployed collector (74 node fixtures) as `log.parser=json` with
  `ClientHost`, `DownstreamStatus`, `RequestMethod`, `RequestPath`, `entryPointName` and `RouterName` as attributes
  and INFO severity.
- **Deployed and live:** commit `b8de9170` was reconciled; the k3s helm-controller upgraded Traefik (pod started
  23:32:00 UTC, then 23:40:47 for the endpoint fix in `2d34d85c`) and `kubectl exec` on the pod shows
  `--tracing.otlp.http.endpoint=http://192.168.1.200:4318`, with `HOST_IP` expanded by the kubelet. A page load
  then left a JSON access line in Traefik's log carrying `TraceId`, `SpanId` and `RouterName`, and ClickHouse held
  the matching trace: `kube-system/traefik` contributed 194 `Server` spans and 5 `Client` spans in eight minutes,
  and `host/telemetry-inventory.sh 1` lists the service beside the apps (4,832 trace rows an hour, 12,006 log rows,
  both within the traffic's normal swing). Traefik's `Server` spans are roots, and its `AuthRequest` client span
  is their child, so the edge's own request tree is intact. `make verify-platform` passed.
- **What the flags nearly hid:** Traefik's documented default endpoint path, `/v1/tracing`, is answered `404` by
  the collector's OTLP/HTTP receiver (which serves `/v1/traces`), the export fails with no error in Traefik's log,
  and the first reconcile looked correct — flags present, access lines present — while ClickHouse held no Traefik
  span at all. The endpoint therefore carries no path and Traefik appends `/v1/traces`. A trace that never arrives
  is checked at the receiver, not in the sender's configuration.
- **Not exercised:** a signed-in request, so no app span has yet been seen parented by a Traefik span (every app
  route needs sign-in); most access lines are internet scanners asking for `test-2.homelab.swhurl.com`'s `.env`,
  `.git/HEAD` and similar, so the edge's spans count scan traffic as well as real requests; and no `Platform:`
  dashboard or tile reads any of it yet (slice 2).

## Python tests and the host probe retired offline (13 November 2026)

- **Capability:** the approved cleanup drops all top-level `tests/*.py`, `make test` and its CI step,
  and the host connectivity probe, its systemd templates, make targets and installer support. Nothing
  replaces those regression checks or diagnostics. Manifest/workflow/image/script checks, catalogue
  consistency, automatic plan-only dry runs and the ClickStack chart-secret render check are lost.
- **Kept:** `tests/fixtures/` for Go, collector and live checks; v2 and backup Go tests; the read-only
  codegraph tool and its separate Python tests. Its README now scans the surviving package at HEAD.
  Copier is the only direct Python runtime dependency; Jinja2 and PyYAML in the console image are
  its transitive dependencies. The retained Go chart tests separately call `python3` with PyYAML:
  Validate and Deploy v2 explicitly install test-only `PyYAML==6.0.3` with Python 3.12, outside the
  Copier-only project groups. Repo/apps jobs still install no Python dependencies.
- **Offline evidence:** before deletion, `make test` passed all 110 tests. Afterwards `make check`
  passed (including 98 codegraph tests, Ruff/ShellCheck, 79 OTel log fixtures and all-instance policy),
  as did `make check-v2` and the backup module's `gofmt`, `go vet ./...` and `go test -count=1 ./...`.
  After review identified the Go chart tests' PyYAML subprocess,
  `REQUIRE_HELM=1 REQUIRE_SOPS=1 make check-v2` passed again with a clean Python 3.12 venv first on `PATH`, only pip and explicitly
  installed `PyYAML==6.0.3`, and user/global site packages excluded. `yaml` was absent before install;
  its version, module location, all distributions and site-package paths were verified inside the venv.
  This run used checksum-verified Helm 3.19.0, sops 3.12.1, kubectl 1.34.4 and cached pinned charts.
  Shell syntax checks covered existing `host/*.sh` and `tests/fixtures/*.sh` files without failing on
  an unmatched glob. The four remaining host timer install/delete dry runs passed; `probe` and missing
  installer arguments refused with exit 2; `make -n test`, `make -n host-probe` and
  `make -n host-probe-delete` each refused. README snapshot/entries/reach/journeys/view examples produced real documents
  (156 nodes at HEAD); the historical example now names reachable `d39300aa` rather than an unknown ref.
  `uv lock --check` passed with no retained package version changed; a fresh Copier-only environment
  rendered a local template and omitted the retired packages. The console Dockerfile's Alpine `deps`
  stage built; Copier 9.18.2 rendered the same template as UID 65532 with a read-only root and no network.
  Workflow YAML parsed, the lifecycle fixture rendered, and `git diff --check` passed.
- **Host inspection / delivery:** the parent session inspected the installed probe: its timer was
  `active/waiting`, its service `failed/failed`, and both `FragmentPath` values named their respective
  `/etc/systemd/system/connectivity-probe.*` files. Its `sudo -n true` check exited 1, so non-interactive
  sudo was unavailable. No host change was performed; the units have not been stopped or removed.
  Use the [host removal runbook](operations.md#connectivity-probe) in an interactive terminal.
- **Delivery and CI:** cleanup `efdcd9d7` was pushed to `main`; [Validate run 43518286630](https://github.com/samclement/swhurl-platform/actions/runs/43518286630)
  passed all nine jobs, including the Go chart tests with explicit PyYAML, codegraph, backup, templates,
  image builds and Deploy the console. Bot pin `c0eb0397` set both console and notify to
  `src-0705661c3972e762`, index digest `sha256:1628dda9ce93cf0ffbdeb8a8cb2d3aa38e6b572b80c9bc61565903e56c70b189`.
  The clean checkout pulled that pin with `git pull --rebase`. CI's Node.js 20 action-deprecation and
  ubuntu-latest migration notices were non-blocking; action upgrades are outside this cleanup.
- **Live evidence at the bot pin:** with `KUBECONFIG` exported, `make flux-reconcile` settled all 32 units
  at `c0eb0397`; `make verify-platform` passed with 88 OK and no BAD/WARN, and `make app-status` reported
  all 11 instances healthy at that revision. Console and notify each had one Ready pod, zero restarts,
  and the exact tag/digest above. `console-dashboards-29910143` and `console-notifications-29910143`
  both completed on that image. A tiny `importlib.metadata`/module-presence check in each deployment
  found Copier 9.18.2 and 21 distributions, with httpx, Starlette, uvicorn, pymongo and ruamel absent.
  Public HTTP `/`, `/healthz`, `/apps`, `/catalogue` and `/new` returned 301 to HTTPS; their signed-out
  HTTPS requests returned 302 to Google sign-in. Temporary loopback port-forwards proved console and
  notify `/healthz` both return 200 and the console root without an identity returns 401; the forwards
  were stopped afterwards. No identity header was forged and no form was submitted.
  GHCR's linux/amd64 compressed layers total 71,107,077 bytes, down from 71,922,329 (815,252 bytes, 1.1%).
- **Host retirement verified (13 November 2026):** after the operator reported removal, both unit
  files were absent from `/etc/systemd/system`, both units had `LoadState=not-found` and empty
  `FragmentPath`, and `systemctl list-timers --all` listed no probe. The timer was `inactive/dead`;
  the service retained its historical `failed/failed` state, not a running or installed service.
  No agent sudo or host-unit change was performed. The probe retirement and approved cleanup are complete.
- **Still unexercised:** genuine signed-in browsing and end-to-end New app creation on this image;
  no public app repository, instance, data or credential was created, changed or removed by these checks.

## The last of `tools/` leaves (13 November 2026)

- **Capability:** `tools/swhurl` is gone and no workflow runs Python of this repository's own but the tests
  ([§35](iteration-2-plan.md#35-the-last-of-tools-the-clickstack-render-test-pulls-its-own-chart-and-validates-classifier-is-bash-approved-13-november-2026)).
  The ClickStack render test pulls its chart with `helm pull --untar` and keeps its four assertions; `charts.py`,
  `run.py`, `platform.py`, `yamlio.py` and their tests are deleted, and the Flux unit reader lives in
  `tests/test_manifest_policy.py`. Validate's records-only rule is `.github/records-only.sh` over `v2-records/` and
  the channel Secrets; `tools/ci_changes.py` and its app-only fast path, which matched only v1's layout, are deleted.
  The console image no longer copies `tools/`, the settings ConfigMap or `v2/contract/`, and its content tag no
  longer hashes them.
- **Changed for the operator:** none in use. A pull request of only records (under `v2-records/`) is now checked
  rendered, as one of `apps/` records was in v1; a change to `tools/make-help.awk` no longer rebuilds the console.
- **Offline evidence:** `make test` (110 tests) passed; with one `valuesFrom` entry removed from the ClickStack
  HelmRelease, `test_every_chart_secret_comes_from_the_sops_secret` failed naming `MONGODB_PASSWORD`. The classifier
  printed true for records with a channel Secret and false for an empty list, a rendered file beside a record, the
  routes, `channels/kustomization.yaml`, a fixture's records, a v1 path and pull request #113's files.
- **Delivery and health:** Validate run `43509526814` failed for `99dff8f2` in `make check-v2` (`TestCoexistence`
  still required `tools` among the console's content-hash inputs), so nothing was deployed; `630f98ad` corrected the
  guard, and run `43510290326` passed every job, its classifier printing `records_only=false` for the push, and bot
  commit `87502212` deployed console image `src-61767c40649334ef`. After `make flux-reconcile`, `make
  verify-platform` passed with no BAD or WARN line. In the new pod `/app` holds only `.venv`, `PYTHONPATH` is unset
  and `copier --version` prints 9.18.2; `/healthz`, `/apps`, `/catalogue` and `/new` (its stacks from the pinned
  tree) answered 200 through a port-forward; both console CronJobs completed on the new image.
- **Not changed:** anything on the cluster but the console's image.

## The command catalogue leaves Python (13 November 2026)

- **Capability:** no `make` target runs Python. Each target is one line at the top of the Makefile
  (`## <target> | <touches> | <dry run> | <help>[ | <variables>]`, under `##@ <section>`), and `make help` is
  `awk -f tools/make-help.awk Makefile`
  ([§34](iteration-2-plan.md#34-the-command-catalogue-leaves-python-make-help-over-the-makefiles-own-lines-approved-13-november-2026)).
  `tools/swhurl/commands.py`, `__main__.py`, `report.py` and `kube.py` are deleted with `tests/test_kube.py` and the
  `Report` and CLI tests; `tests/test_commands.py` checks the lines against `.PHONY`, `make help` and
  [commands](commands.md), and `tests/test_command_safety.py` takes its 13 plan-only targets from them.
- **Changed for the operator:** `make help` prints the same list (only `help`'s own line changed), and
  `make help DRY_RUN=true` prints it instead of refusing. The AGENTS.md rule: new operator logic is `swhurl-v2` or
  bash, and a new target is a recipe plus its `##` line.
- **Offline evidence:** `make help` byte-identical to the Python list but for that line, under gawk 5.4, Debian's mawk
  and busybox awk 1.37; `make test` (160 tests) and `make check-lint` passed; four mutations of the lines (a target
  dropped, `plan` set to `-`, a required variable made optional, a wrong touch) each failed `make test K=test_commands`.
- **Delivery and health:** Validate run `43506793232` passed for `68580551` (tooling tests, lint and dry runs
  included), and bot commit `d7fa1eb6` deployed console image `src-347c1bd136e159b2`, rebuilt only because the image
  copies `tools/`. After `make flux-reconcile`, `make verify-platform` passed with no warning, and both console
  CronJobs scheduled on the new image.
- **Not changed:** anything else on the cluster. What Python remains is `run.py`, `yamlio.py`, `platform.py` and
  `charts.py` for the ClickStack render test, `tools/ci_changes.py` in Validate, and Copier in the console image.

## The app-template test runs Go over instances v2 renders (13 November 2026)

- **Capability:** `make live-test-app-template` is `swhurl-v2 app-template-test`. It deploys the two prod
  instances v2 renders from `tests/fixtures/app-template/records` (team `smoke`: `smoke-worker`, private, on
  demo-notifier's image; `smoke-web`, signed-in, SQLite on 64 MiB, on demo-shop's image) through their own rendered
  units, checks them and removes them
  ([§33](iteration-2-plan.md#33-live-test-app-template-in-go-over-instances-v2-renders-approved-13-november-2026)).
  The render is committed; `make v2-render` writes it and `make check-v2` fails while it is stale. A new read-only
  adapter, `adapters/route`, makes the one HTTPS request for the sign-in redirect. `tools/swhurl/livetests/`,
  `tests/fixtures/apps` and its `.sops.yaml` rule are deleted, and `v2/notifications/rules/incident` no longer accepts the old fixture
  root.
- **Dropped:** the two Secret checks (a declared secret without a value; SOPS decrypted and injected): v2 refuses
  `secrets`, and they return with that [deferred feature](v2-status.md#deferred-features).
- **Offline evidence:** pure, orchestration (a passing run, each leftover refused, a failed install cleaned up, the
  namespace and volume guards, a cancelled run), route-adapter (an `httptest` TLS server) and command tests;
  `go test ./...`, `make check-v2` (the fixture render: 27 files, none differing) and `make check` passed on
  `ae244962`; `DRY_RUN=true make live-test-app-template` printed the plan and read nothing.
- **Live proof:** on `ae244962` after `make flux-reconcile`, every line was `[OK]`: both units Ready, the worker
  without Service or Ingress, the web pod non-root without a service-account token,
  `https://smoke-web.homelab.swhurl.com` answering 302 to Google sign-in, the claim Bound on `local-path-retain`,
  `/data/app.db` non-empty, the image pinned by digest, `DATABASE_PATH=/data/app.db`, one replica with `Recreate`,
  and the pod Ready on its `/healthz` probes. This also shows both template images run without the events, NATS and
  telemetry settings. `App template test passed.`, then `[INFO] Cleaned up app-template test instances`.
- **Cleanup:** independent reads found neither namespace, neither unit and no volume claimed from a `smoke`
  namespace.
- **Delivery and health:** Validate run `43498815262` passed for `ae244962`, and bot commit `1f83d180` deployed
  console image `src-733e608e0214ac52`; after reconciling it, `make verify-platform` passed with no warning.
- **Not exercised:** the backup CronJob `smoke-web` brings with it (the test does not span its schedule).

## Host suspend and resume use Go (13 November 2026)

- **Capability:** `make suspend` and `make resume` retain TARGET's Kustomization and HelmRelease forms but call
  `swhurl-v2 unit --target`, sharing the lifecycle test's unit action rather than `host/ops.sh`'s Flux CLI path
  ([§32](iteration-2-plan.md#32-make-suspend-and-make-resume-use-go-approved-13-november-2026)). Resume waits for the
  selected object's handled request, current generation and Ready. Dry runs only print a plan.
- **Offline evidence:** API-path/output tests, release suspend/resume and generation checks, exclusive-target
  refusals, missing objects and malformed-name write regressions; make-level fake executables cover argument
  passing, failure propagation, reminders, private kubeconfig cleanup and read-free plans. `make check-v2` passed;
  `make check` passed (188 Python tests, the Go workstream check, render/policy, collector fixtures, lint and
  codegraph checks). Host shell syntax checks passed with `nullglob` enabled: this checkout has no
  `tests/fixtures/*.sh` files. `git diff --check` passed.
- **Live proof:** on `5685d0e3`, after the operator approved the disposable resources and their cleanup, the labelled
  `suspend-resume-test` Kustomization applied `tests/fixtures/suspend-resume` from Git: a labelled namespace and an
  app-template 5.3.0 HelmRelease running one unprivileged BusyBox sleeper, with no service or storage. For each of
  `TARGET=kustomization/suspend-resume-test` and `TARGET=helmrelease/suspend-resume-test/suspend-resume-test`,
  `make suspend` succeeded and `spec.suspend` read back true, while the Deployment stayed Available and the same
  pod UID stayed Running, ready and at zero restarts. `make resume` succeeded, `spec.suspend` read back false,
  `lastHandledReconcileAt` matched the requested annotation, `observedGeneration` matched metadata's generation,
  and Ready was true. The unit printed applied revision `main@sha1:5685d0e3…`; the release printed `5.3.0`.
  Both resumes left that same pod running. This closes §31's make-entrypoint coverage gap and proves the release
  branch against the controller, not only the fake.
- **Cleanup:** the test namespace had no PVCs; deleting the owned test unit pruned its HelmRelease and workload,
  then the label-guarded namespace deletion completed. Independent reads confirmed the test unit, namespace and
  HelmRelease absent. No PVC or PV was created or deleted.
- **Delivery and health:** Validate run `43487282510` passed for `5685d0e3`; bot commit `59e7a346` deployed console
  image `src-66ddbea6b2e62bf4`. After pulling and `make flux-reconcile`, `make verify-platform` passed without
  warnings, and `make app-status APP=… ENV=…` reported healthy for all 11 recorded instances. The initial check
  warned about the old console image while its deployment was pending; that warning cleared on the new image.
- **Review boundary:** independent review was unavailable because the reviewer model's quota was exhausted;
  the implementation was self-reviewed. Live failure and timeout branches remain offline-tested only.

## The lifecycle test runs Go (13 November 2026)

- **What changed:** `make live-test-lifecycle` is `swhurl-v2 lifecycle-test` ([§31](iteration-2-plan.md#31-live-test-lifecycle-in-go-approved-13-november-2026)):
  the pure `lifecycletest` package holds the plan, the documents and the verdicts, and `orchestration.LifecycleTest`
  creates its two throwaway units and reader pod through the API server, suspends and resumes through v2's unit
  action and destroys the claim through `orchestration.DestroyData`, in process. `Kustomization` and `Pod` join the
  `kube` adapter's writable kinds. `tools/swhurl/livetests/lifecycle.py` and its tests are deleted.
- **Deliberately changed:** `make suspend` and `make resume` (still `host/ops.sh` over `flux`) are no longer proven
  live; cleanup destroys only the volumes the run saw its claim bound to, not every volume whose claim lived in the
  namespace; a failed read is `[BAD]` with v2's reason.
- **Checked on the live cluster:** Python from `HEAD` and then Go from the working tree each passed; their output was
  identical line for line apart from the volume's name (`pvc-eff38af8…`, `pvc-0b3520bf…`). Afterwards no
  `lifecycle-test` namespace, unit or volume remained, including the volume the Orphan step's claim bound.
- **CI and live:** Validate and Render passed for `d2d40215`, and Validate deployed console image
  `src-95c8cb9c5d1ef162` (`b83534cc`). After `make flux-reconcile`, `make verify-platform` passed with no warning and
  the console on the new image, and every recorded instance's `make app-status` was healthy.
- **Not exercised:** a failed step live (every check passed) and an interrupt during the run; each failure path and
  its cleanup is covered offline.

## The team scenario runs Go (13 November 2026)

- **What changed:** `make live-test-team-scenario` is `swhurl-v2 team-scenario` ([§30](iteration-2-plan.md#30-live-test-team-scenario-in-go-approved-13-november-2026)):
  the pure `teamscenario` package chooses the chain and judges ClickHouse's answers, and `orchestration.TeamScenario`
  takes each instance's declaration from its records and queries ClickHouse by API-server exec.
  `tools/swhurl/livetests/team_scenario.py` and its tests are deleted.
- **Deliberately changed:** the chain comes from the records alone (no temporary build, kubeconfig copy or live
  `status --all`); names and the trace ID are checked before they enter a query; records that do not compile exit 2.
- **Checked on the live cluster, read only:** Python from `HEAD` and Go printed the same lines for `ENV=staging`
  (`demo-shop` → `demo-orders` → `demo-orders.created` → `demo-notifier`, every check `[OK]`, the same trace
  `ae5a2514…` when run back to back), and the same `[ERROR] no prod instances form a chain` for `ENV=prod`.
  `make live-test-team-scenario` through the new recipe passed in staging, and `DRY_RUN=true` printed the plan.
- **CI and live:** Validate and Render passed for `5f6793df`, and Validate deployed console image
  `src-d0e0bb21db645cd7` (`515f5092`). After `make flux-reconcile`, `make verify-platform` passed with no warning,
  every recorded instance's `make app-status` was healthy, and `make live-test-team-scenario` passed again at
  `HEAD` (trace `30269914…`).
- **Not exercised:** a failed check live (every staging check passed); each is covered offline.

## `destroy-data` runs Go (13 November 2026)

- **What changed:** `make destroy-data` is `swhurl-v2 destroy-data` ([§29](iteration-2-plan.md#29-destroy-data-in-go-approved-13-november-2026)):
  the pure `datadestroy` package decides, `orchestration.DestroyData` reads and changes the cluster through the API
  server, and Helm's records are read by a new metadata-only `SecretNamer`, so no Secret's data is fetched. The recipe
  refuses a missing `TARGET` or a differing `CONFIRM` before building anything. `tools/swhurl/lifecycle.py` and
  `tests/test_lifecycle.py` are deleted, and the lifecycle live test calls `make destroy-data`.
- **Deliberately changed:** a read that fails refuses (Python took an unreadable Flux unit for a deleted one); the
  dry run describes its changes in words instead of `kubectl` lines; a failed change names v2's reason.
- **Checked on the live cluster, read only:** `make destroy-data … DRY_RUN=true` from `HEAD` (Python) and from the
  change (Go) gave the same exit status (2) and `[ERROR]` line for eight targets: two mounted claims
  (`observability/data-volume-clickstack-mongodb-0`, `demo-shop-staging/demo-shop`), a missing claim, a bound volume,
  a missing volume, a differing `CONFIRM`, a short target and another kind. The only differences were make's own line
  number and the usage line's indent. Nothing was changed.
- **CI and live:** Validate and Render passed for `977e8b85`, and Validate deployed console image
  `src-d72f8f73e99ea961` (`ef1db518`). `make live-test-lifecycle` passed through the new path: `make destroy-data`
  without `CONFIRM` exited 2 and left the claim, then deleted `lifecycle-test/data` and its volume
  `pvc-1e0c90df…`; the local-path provisioner logged the host directory deleted at 11:38:30 UTC, and no namespace,
  unit or volume of the test remains. After `make flux-reconcile`, `make verify-platform` passed with the console on
  the new image.
- **Not exercised:** the Helm and Flux refusals live (every claim on the cluster is mounted, so the pod check refuses
  first); they are covered offline.

## `platform-certs` runs Go (13 November 2026)

- **What changed:** `make platform-certs-staging` and `make platform-certs-prod` are `swhurl-v2 platform-certs`
  ([§28](iteration-2-plan.md#28-platform-certs-in-go-approved-13-november-2026)): the pure `certissuer` package
  decides the one-line edit, `orchestration.SetCertIssuer` parses through `adapters/manifests` and writes atomically
  through `adapters/files`. `tools/swhurl/settings.py`, `tests/test_settings.py` and `platform.ISSUERS` are deleted;
  the catalogue keeps both targets without a function.
- **Deliberately changed:** settings or issuer files that are not YAML, and an edit that would leave the settings
  not YAML, are one `[ERROR]` line instead of a traceback.
- **Checked offline:** in scratch copies of the real settings and issuers, Python from `HEAD` and Go agreed on
  stdout, stderr, exit status and the resulting files in 62 of 64 runs: eight settings variants (the real file, a
  trailing comment, the key missing, a second line, a Secret, a nested `CERT_ISSUER`, an anchor, no file) by four
  issuers (`letsencrypt-staging`, `letsencrypt-prod`, `selfsigned`, `letsencrypt-prd`) by dry run or not. The two
  others are the anchor's update and dry run, where Python crashed and Go refused with exit 1 as designed. On the
  real tree `make platform-certs-prod DRY_RUN=true` printed `already set` and `make platform-certs-staging
  DRY_RUN=true` printed `would update`, and the file was unchanged.
- **CI and live:** Validate passed every job for `8c667797` and deployed console image `src-bc30918e5993c15a`
  (`001e08f3`). After `make flux-reconcile`, `make verify-platform` passed: the console, the notify service and
  both console CronJobs run that image, and the notification checker succeeded on it. The command itself changes
  nothing on the cluster.
- **Not exercised:** a real switch of the issuer, which needs a commit, a reconcile and new certificates.

## `check-secrets` runs Go (13 November 2026)

- **What changed:** `make check-secrets` is `swhurl-v2 check-secrets` ([§27](iteration-2-plan.md#27-check-secrets-in-go-approved-13-november-2026)):
  the pure `secretcheck` package decides, `orchestration.CheckSecrets` lists the tracked files through
  `adapters/git` and decrypts each through the new `sops.Decrypter`, which runs `sops decrypt` with only
  `SOPS_AGE_KEY_FILE` in the child's environment. `tools/swhurl/secrets_check.py` and `tests/test_secrets_check.py`
  are deleted; the catalogue keeps the target without a function, and the recipe refuses `DRY_RUN=true` as the
  dispatch did.
- **Deliberately changed:** a `data` value that is not base64, a `data` or `stringData` that is not a map, and a
  failed Git listing are one line each instead of a traceback; the four smaller differences are listed in §27.
- **Checked offline:** on the real tree the two checks printed the same 46 lines (`diff` empty) and both exited 0,
  and `make check-secrets` then printed them again. In a scratch clone with dummy values only, seven cases gave
  identical output and exit status from Python and Go: the tree as it is, a `REPLACE_ME` value, a double-encoded
  `data` value in the second document of a file and an empty value (exit 1), differing ingestion-key copies (1), a
  missing webhook-token copy (1), ntfy copies differing only in their query (0) and in their topic (1), and a file
  encrypted to another recipient (1). No dummy value appeared in any output. The adapter's contract test decrypted
  what it encrypted with a throwaway identity the test makes itself and refused a wrong one; `make check-v2`,
  `make check` and `make test` passed.
- **Delivery:** the first push, `8350c078`, failed Validate's v2 job: the contract test then ran `age-keygen`, which
  the runner lacks. The test now makes its identities with `crypto/ecdh`, so CI needs no new tool. [Validate
  43342322253](https://github.com/samclement/swhurl-platform/actions/runs/43342322253) for `6c60571f` passed every
  job, and its deploy job pinned the console to `src-d9a0e0b492429084` (`544fc73c`). At `544fc73c`,
  `make flux-reconcile` and `make verify-platform` passed (the console and the notify service on the new image,
  built from the current tooling), and `make check-secrets` reported 0 errors and 0 warnings.
- **Live:** nothing changed on the cluster but the console image the tooling change rebuilt; the check reads only
  the checkout and the local key.
- **Not exercised:** a real Secret that is not base64 or not a map (none exists; the pure tests cover both).

## The bots and the console image pin leave Python (12 November 2026)

- **What changed:** `tools/swhurl/bots.py`, `tools/swhurl/images.py` and `tests/test_bots.py` are deleted, with
  the `bot-render` and `bot-deploy-v2` internal commands and `platform.CONSOLE_IMAGE_INPUTS`. Render, Deploy v2
  and Validate's deploy job run [`host/push-main.sh`](../host/push-main.sh) `render`, `deploy` and
  `console-image --expect src-<hash>`: a fresh worktree of the newest `main`, the change, the checks, one commit
  with `main` as its parent and a push that is never forced, five attempts, as before. `make console-image` is
  [`images/pin-console.sh`](../images/pin-console.sh), which takes the content tag from `images/content-tag.sh
  console --committed` (the only computation of it now) and the digest from GHCR with the token on `curl`'s
  standard input. Render and Validate's deploy job no longer install Python; Deploy v2 keeps it for `check-v2`'s
  chart test.
- **Deliberately changed:** the merge gate's extra commit parents and `ready` hook are gone with it (nothing used
  them since §20); the console pin prints `pushed <commit> to main` like the other two.
- **Checked offline:** `tests/test_push_main.py` (18 cases) runs both scripts against a real bare `origin`, with a
  fake `make` that can push from a second clone while the bot checks: a render and its message, nothing to
  render, a lost push landing on top of the other writer, five lost pushes failing, a failed check shown, not
  pushed and not retried, a held deploy pushing the others and failing, the pin on the newest `main` (both
  HelmReleases, only four lines, the render carried, the checkout untouched, the token never in an argument), a
  `main` that builds other inputs or moved to them after a lost push, already pinned, unpublished, uncommitted
  inputs, a release with two tag lines or an unmarked notify release, and `make console-image DRY_RUN=true`.
  Eight mutations of the scripts (a forced push, four attempts, a failed check not stopping, a held deploy not
  failing, no `--expect` check, a lax tag count, the token off stdin, no uncommitted refusal) each failed the
  tests. `make check-repo check-apps` passed with `python` and `python3` stubbed to fail on `PATH`.
- **Delivery:** [Validate 43201097337](https://github.com/samclement/swhurl-platform/actions/runs/43201097337) for
  `cef8e66a` passed every job, and its deploy job, without Python, pinned both HelmReleases to
  `src-66d7cd4be9cc65cf`, checked 172 rendered files and pushed `2577d4e8` as `github-actions[bot]` with `cef8e66a`
  its only parent. [Render 43201097219](https://github.com/samclement/swhurl-platform/actions/runs/43201097219)
  found `main` rendered and stopped before the bot, and a dispatched
  [Deploy v2 43201550107](https://github.com/samclement/swhurl-platform/actions/runs/43201550107) ran
  `host/push-main.sh deploy` to `Nothing changed.` At `2577d4e8`, `make flux-reconcile` passed,
  `make verify-platform` passed with no warning (the console and the notify service on `src-66d7cd4be9cc65cf`,
  built from the current tooling) and `swhurl-v2 status --all` reported all eleven instances healthy.
- **Not exercised:** Render's push (it needs a records-only commit), a deploy that moves an image, and a push lost
  to another writer on GitHub; all three are covered by the offline tests against real Git.

## The Flux commands leave Python (12 November 2026)

- **What changed:** `tools/swhurl/flux.py` and `tests/test_flux.py` are deleted. `make flux-reconcile` ends with
  `swhurl-v2 flux-wait`, which reads the `swhurl-platform` GitRepository and every Kustomization in `flux-system`
  through the API server and waits up to 20 minutes for each to be Ready at the fetched revision, with the same
  lines, the same following of a newer commit and the same exit status as before; the per-unit decision is
  `observe.FluxUnitAt`. `make reconcile UNIT=` runs `swhurl-v2 unit --action reconcile` (the source, then the
  unit), which waits 10 minutes instead of 20 and refuses `cluster-sources` and `cluster-stack` (before: allowed;
  `flux-reconcile` reconciles both). `make flux-install` is bash, [`host/flux-install.sh`](../host/flux-install.sh),
  over `flux install --export`, `kubectl kustomize` and a server-side `kubectl apply` as the `flux` field manager:
  v2 gains no install effect, by the operator's choice of 12 November.
- **Checked live:** before the push, from this change's working tree, `make flux-reconcile` passed with all 32
  units `[OK]` in about 7 s; `make reconcile UNIT=app-swhurl-try-10-staging` fetched and applied
  `main@sha1:c65b8aff…`; `make reconcile UNIT=cluster-stack` was refused with exit 2 and no request; and
  `make flux-install DRY_RUN=true` with `flux` 2.8.1 printed `[OK] no changes` (the live controllers match the
  render) and the commands it would run.
- **Checked offline:** Go tests of the unit decision (ready, waiting at an older revision or generation, not-yet
  reasons, still reconciling, failed, suspended, another source), the wait (following a commit, first failure,
  suspended skip, timeout, no artifact, failed and malformed reads) and the command over a TLS test server; the
  script's refusal of another `flux` CLI before any `kubectl` call, of a render without the patched arguments, a
  dry run that only diffs, and a real run's apply, rollouts and deletes, with fake `flux` and `kubectl`.
- **Not exercised:** a real `make flux-install` (it would change nothing while the diff is empty), and a wait
  that stops at a failing unit on the cluster.
- **Delivery:** the first Validate run for `6d25c985` failed one new test, which compared `make reconcile`'s plan
  without `-s` and so saw a parent make's directory lines; with that fixed in `be0fc9e6`,
  [Validate 43178817509](https://github.com/samclement/swhurl-platform/actions/runs/43178817509) passed every job
  and its bot commit `09b87d27` deployed console image `src-a4bd5a569f8e4e40`. At that HEAD `make flux-reconcile`
  waited through `swhurl-v2 flux-wait` with all 32 units `[OK]`, `make verify-platform` passed with no warning
  (the Flux controllers at v2.8.1 with the settings in Git), and `swhurl-v2 status --all` reported all eleven
  instances running.

## The team scenario reads running traffic, and three live proofs are retired (12 November 2026)

- **What changed:** `live-test-network-policy`, `live-test-reloader` and `live-test-call-identity` are deleted
  without replacement, under the rule that a one-time proof of k3s or a third-party component is retired. Their
  evidence stays below ([call identity and network policy](#team-platform-t0-call-identity-and-network-policy-proofs-10-october-2026),
  [Reloader](#reloader-pr07a)); what this
  repository owns is checked offline by `check-apps`' `network-policy` and `call-tokens` rules and by
  `make check-v2`'s comparison of the rendered keys and Reloader's watch list. `live-test-team-scenario` no longer
  takes `CALLER`, `CALLEE` and `SUBSCRIBER` or sends a request: it builds `swhurl-v2`, reads `status --all --json`
  over the records at HEAD, takes in `ENV` the first callee by name that has a caller and publishes an event someone
  subscribes to, and checks the newest trace of the last 10 minutes in which the callee served that caller: the
  publish and the subscriber's `process <callee>.<event>` span in it, each app's spans carrying the team its records
  name (before: its namespace label), and the callee's log line naming the caller. With nothing left reading a
  deployed HelmRelease, `tools/swhurl/apps/`, `interface.py` and `clickstack.py` are deleted with
  `tests/test_instance.py`; `lifecycle` and `app_template` keep the three literals they used. Python under `tools/`
  and `tests/` loses 1,191 lines and gains 151.
- **Checked live, read-only:** `make live-test-team-scenario` chose `demo-shop` → `demo-orders` → `demo-notifier`
  in staging from the records and passed its six checks on trace `aa34d699…`, which demo-shopper's traffic had
  produced. The first version sent the old request from the Traefik pod and got a 404: the demo apps do not keep the
  stack templates' `/call/<app>` example route, which is why the scenario now reads traffic instead of driving it.
- **Checked offline:** `make test` passes, including the scenario's verdicts for no matching trace, a trace without
  the event, a wrong or missing team, no caller-naming log line, no chain in the environment and an unusable status.
- **Not exercised:** a live failing verdict, and an environment where no app drives the chain (the check then says
  so rather than sending traffic).
- **Delivery:** [Validate 43174919971](https://github.com/samclement/swhurl-platform/actions/runs/43174919971)
  passed every job for `18fe84a7`, and its bot commit `daf5c333` deployed console image `src-5e93eb235891c3d0`.
  After pulling it, `make flux-reconcile` and `make verify-platform` passed with no warning, `swhurl-v2 status --all`
  reported all eleven instances healthy, and `make live-test-team-scenario` passed again at that HEAD.

## Log coverage is a saved query (11 November 2026)

- **What changed:** [`platform/clickstack/log-coverage.sql`](../platform/clickstack/log-coverage.sql) replaces
  `make verify-logs`, its command-catalogue row, `logs.py` and the two Python tests. It returns only aggregate
  counts, workload/service/parser identities and the latest timestamp; unclassified logs are labelled explicitly.
  The [run instructions](services.md#structured-logs) pass a typed `minutes` parameter through ClickHouse's client.
  This diagnostic no longer inventories running pods or warns about quiet containers; no rows means no logs
  observed in the selected window, not a successful health check. The 79 offline parser fixtures stay in
  `make check-otel`. `clickstack.py` remains only for the team scenario and leaves with its reshape.
- **Checked live, read-only:** the saved query returned 59 aggregate groups over 15 minutes and 151 over
  60 minutes. Every row had exactly the documented ten columns, a nonempty parser label and coverage counts
  between zero and its record count. No log bodies or arbitrary attribute values were selected or printed.
  The retiring Python command's two tests passed before deletion. A zero-minute window returned no rows, and
  a nonnumeric `minutes` parameter failed with a nonzero exit. Full `make check` passed: 237 Python tests,
  98 codegraph tests and all 79 OTel fixtures; shell syntax checks and `git diff --check` also passed.
- **Delivery:** [Validate 43124131229](https://github.com/samclement/swhurl-platform/actions/runs/43124131229)
  passed all jobs for `9d4a8cf9`. Its bot commit `5e1d60f8` deployed console and notify image
  `src-51266ac8f66864e8`. After pulling it, `make flux-reconcile`, `make verify-platform` and
  `make app-status APP=<app> ENV=<env>` for all eleven recorded instances passed. No collector or ClickStack
  configuration changed.

## `check-otel` runs in the collector's own image (11 November 2026)

- **What changed:** `make check-otel` is [`platform/otel/check.sh`](../platform/otel/check.sh), bash with no Python.
  It renders each collector's HelmRelease with `helm template --repo` at its pinned version, reading the YAML with
  `kubectl patch --local`. It runs `validate` in the image the rendered workload names, with the rendered config
  byte for byte and the rendered feature gates. Only the pod's environment is stubbed: an empty directory at each
  volume mount, a placeholder service-account token with a throwaway CA, the API server's variables, and
  `127.0.0.1` for `valueFrom`. It then runs `tests/fixtures/logs.json` through the logs pipeline's transform and
  filter processors in that image; [`fixtures.jq`](../platform/otel/fixtures.jq) builds the input and the runtime
  config and compares the output. `otel.py` and its test are deleted, and so are `logs.py`'s fixture harness and
  its tests, ported to `tests/test_check_otel.py`. With them go the checksum-verified `otelcol-k8s` download and
  its CI cache, the `root_path` and `auth_type` rewrites and the deprecated-alias scan. `verify-logs`' live half and
  `charts.py`, which the ClickStack render test still uses, stay.
- **Checked offline:** `make check-otel` with podman: both collectors are accepted by
  `docker.io/otel/opentelemetry-collector-k8s:0.163.2`, and 6 events and 73 node fixtures pass, the counts the
  Python check reported. A pipeline naming a removed processor fails with the collector's reason, and a wrong
  fixture expectation fails as `pino: incorrect severityNumber`. The jq verdict matched `logs.check_records` on
  every fixture and on six altered record sets before the Python was deleted. `make test` passes, with fake Helm
  and runtime cases for a rejection, a render failure and a runtime failure. Full `make check` passed locally,
  including 239 Python tests, 98 codegraph tests and both collectors with all 79 fixtures; shell syntax and
  `git diff --check` passed. The parent reviewed the code directly after both independent review attempts hit
  a provider quota limit.
- **CI and live:** [Validate 43122753382](https://github.com/samclement/swhurl-platform/actions/runs/43122753382)
  passed every job for `bd1b3f4d`, including collector validation and fixtures with `CONTAINER_RUNTIME=docker`.
  Its bot commit `74706642` deployed console and notify image `src-43797f5c5dba4563`. After pulling it,
  `make flux-reconcile`, `make verify-platform` and `make app-status APP=<app> ENV=<env>` for all eleven
  recorded instances passed; each instance was healthy at the applied revision. The collector manifests and
  live collector configuration did not change.

## The MongoDB restore test is deleted (12 November 2026)

- **What changed:** the operator decided MongoDB's restore test is not worth porting: ClickStack's MongoDB holds
  telemetry metadata that `make clickstack-bootstrap` and the dashboard reconciler rebuild, and no app uses MongoDB.
  `make live-test-restore-mongodb` is gone with `recovery.py`, `backupset.py`, their two test files, the mongosh
  helpers in `clickstack.py` only it used, and `platform.py`'s MongoDB backup location, ingestion-key names and the
  already unread `sqlite_s3_uri`. The backup jobs were already Go (`swhurl-backup`), so nothing that runs in the
  cluster changes: `backup-mongodb` still archives nightly, and `swhurl-v2 verify` still checks its freshness.
- **Checked offline:** `make check` passes: 245 Python tests (262 before) and 98 others, and the docs link check
  after two historical links to `backupset.py` became plain text.
- **Verified live:** Validate passed on `5e170323` and deployed console `src-f9fcfd551712cd2b` (`cc080f14`), which
  the console pods run; `make flux-reconcile` brought every unit Ready, and `make verify-platform` passed with no
  warnings, its newest MongoDB backup 19.2 h old and every app SQLite backup under 20 h. No manifest changed.

## The unreachable Python leaves, and the console is signed off (12 November 2026)

- **What changed:** with the console Go, the v1 records model had no importer left outside the tooling's own
  tests, and neither did the rest of what the console port orphaned. `tools/swhurl/apps/` loses the model
  (`apps/model/`, 1,541 lines), `contract.py`, `declaration.py`, `offers.py`, `promotion.py`, `release.py`,
  `ops.py`, `state.py`, `egress.py`, `channels.py`, `nkeys.py`, `connections.py`, `defaults.py`, `errors.py` and
  `yaml_file.py`; `statestore.py` and `platform_checks.py` go with them. Six test files and the helper they shared
  (`full_settings.py`), the frozen sample instance `tests/fixtures/instance/` and the fixture generator
  `tests/fixtures/apps.sh` are deleted; 62 files and 4,725 lines, 4,288 of them Python. `apps/` keeps 349 lines in
  five files — `instance.py`, `calling.py`, `events.py` and `helmrelease.py` — and its own docstring now says so, as
  they are what `live-test-team-scenario` reads from a deployed release, and `app-template` and `network-policy` read
  only `platform.base_domain()` and a local name grammar in their place. `tests/test_manifest_policy.py` keeps its
  live subject (units, namespaces, hosts, sign-in, console policy) with the two namespace names it used to import.
- **Checked offline:** `make test` 262 tests pass in 9.6 s (Python in `tools/` and `tests/` is 8,497 lines, down from
  12,785), and every live module imports: `swhurl.livetests.app_template` renders `smoke-web.homelab.swhurl.com` and
  `network_policy` renders `network-policy-test.homelab.swhurl.com` from the platform settings, as `contract.py`'s
  constant did. The fixture root is still what `live-test-app-template` deploys and what
  `tests/test_v2_policy_gate.py` passes to `v2/check-apps.sh`.
- **Not exercised:** the three live tests that use the kept modules (`live-test-team-scenario`,
  `live-test-app-template`, `live-test-network-policy`) need a cluster and were not run this turn; they are unchanged
  apart from those imports.
- **The console:** the operator's verdict on the deployed Go console is that it is good, so its capability row is
  `done`; the next gate is the first live Python command to leave, `recovery` with `backupset`.
- **Landed:** `eeb03fde` failed Validate on one check the deletion made false rather than on the deletion itself:
  `v2/coexistence_test.go` read `tools/swhurl/apps/model/store.py` to prove v1 record discovery was unchanged.
  `562f13d0` drops that assertion — there is no v1 discovery left to guard, and the rest of the test (Flux never
  consuming `v2/`, the console's content-hash inputs, its image build context) still holds — and Validate passed.
  Deploy pinned console `src-a594d106f3bfcc1a` in `6f78c45d`.
- **Verified live:** `make flux-reconcile` brought every unit to `6f78c45d`; `make verify-platform` passed with no
  warnings, and `swhurl-v2 status --all` reports all 11 instances healthy and `applied/revision_matches` at that
  commit. The console pod `console-b7dcc65c5-6vbhj` runs the new image, and the minute checkers ran on it:
  `console-dashboards-29907244` and `console-notifications-29907244` both completed, the dashboards pass reporting
  seven apps up to date.

## One Renovate PR bumps app-template everywhere (11 November 2026)

- **What changed:** `renovate.json` adds a regex manager for `chart.version` in `v2/testdata/profile.json` (helm
  datasource, the `bjw-s` repository's URL) and groups `app-template` across managers, so the profile moves in the
  same PR as the console's, egress proxy's and notify's HelmReleases. The v2 tests that repeated the version
  (`TestPolicyVisitsEveryInstanceEvenAfterARenderFailure`, the real-chart path in `cmd/swhurl-v2/policy_test.go` and
  `policy/chart_test.go`, `TestProfileDecoding`'s bad version, `TestCompiledResources`) read it from the profile;
  the goldens stay literal ([chart updates](operations.md#chart-updates)).
- **Checked offline:** `renovate-config-validator` accepts the file. A local `renovate --platform=local
  --dry-run=lookup` extracts app-template 5.3.0 from the three HelmReleases and the profile; on a scratch copy with
  all four at 5.2.1 it proposes 5.3.0 for each on the one branch `renovate/app-template`. With only the profile set
  to 5.2.1, the failing tests are the goldens alone: `TestProfileIdentity`, `TestGoldenCompilations`, `TestBinary`
  and `TestFullFeatureFixtureMatchesRealPinnedChart` (`chart_mismatch`). `make check` and `make check-v2` pass.
- **Not exercised:** the hosted Mend app on a real app-template release; it reads `renovate.json` from `main`, so
  the next release's PR is the first evidence.

## `make app-hooks` runs Go (11 November 2026)

- **What changed:** `make app-hooks` is `swhurl-v2 app-hooks` ([§26](iteration-2-plan.md#26-the-image-webhooks-in-go-app-hooks-approved-11-november-2026));
  `tools/swhurl/imagehooks.py` and `tests/test_app_hooks.py`'s Python cases are deleted, and the file now tests the
  recipe. A malformed staging release record is now an app's `[ERROR]` and a failing exit, where Python skipped it.
- **Checked offline:** the kernel, orchestration and command tests (selection, every plan case, dry run, per-app
  failures that let the others run, refusals before any call, no credential in output) and the recipe test with fake
  `gh`, `sops` and `go` (stops on a failed or empty `gh auth token`, a failed or empty decrypt; tokens only in the
  command's environment, not the build's) pass; the adapter's request test checks that create sends `name: web`
  and update omits it. A dry run over this checkout's records selects `demo-shop` → `samclement/demo-shop` as Python
  did. `make check-v2` and `make check` pass.
- **Live:** `make app-hooks DRY_RUN=true` and then `make app-hooks` both exited 0; all seven repositories
  (`demo-notifier`, `demo-orders`, `demo-shop`, `demo-shopper`, `swhurl-try-10`, `swhurl-try-30`, `test-01`) reported
  `is in place`. Neither pass planned or performed a webhook write. `make verify-platform` exited 0: the
  `app-images` Receiver is Ready and each repository's latest delivery returned 200. Its separate Image Automation
  group initially warned that `demo-orders/staging`'s newest registry image differed from this checkout's release
  record; pulling its deployment bot commit brought the checkout current, and post-push verification has no warning.
- **Landed and verified:** `01bc9d73` passed [Validate](https://github.com/samclement/swhurl-platform/actions/runs/43093259523),
  including the full template matrix; Deploy pinned console and notify image `src-281c75ccd9eb6900` in `0c1d0f29`.
  `make flux-reconcile` brought every unit to that commit; `make verify-platform` passed without warnings, and
  `make app-status` reported all 11 instances healthy, current at `0c1d0f29`. The console pod
  `console-55b8b6d745-nk2wz` runs the new image, and scheduled jobs `console-dashboards-29907129` and
  `console-notifications-29907129` both completed on it at 20:09Z: the CronJobs kept scheduling through the rollout.
- **Not exercised live:** creating a missing hook or updating a stale one; those paths have offline tests.
  No token was rotated and no hook changed.

## A new worker from the Go console, test-01 (11 November 2026)

- **What happened:** the console's New app (job #67) opened #113 for `test-01/staging`, a TypeScript worker on team
  `payments` subscribed to `demo-orders.created`. Merging it (`a03b2ca8`) failed `platform-auth` and
  `platform-reloader` on `namespaces "test-01-staging" not found`: the PR carried the unit file but not its line in
  `clusters/home/kustomization.yaml`, the reviewed edit (as for `swhurl-try-34`). Registered in `02c46b28`; both units
  went Ready after a reconcile (`reloader` with `--reset` after its rollback).
- **Render now writes the registration:** `swhurl-v2 render` adds each instance's unit line to
  `clusters/home/kustomization.yaml` after the entries there, keeping every other byte, and `render --check` (so
  `make check-v2` and CI) names the file when a line is missing. Checked on this tree: with test-01's line deleted the
  check found `1 differ: clusters/home/kustomization.yaml`, and `make v2-render` put back the identical file. A New app
  pull request now carries the line; not yet exercised by one.
- **Then its stream was refused:** `insufficient storage resources available (10047)`. Each stream reserves its 64 MiB
  cap, and 1,009 of JetStream's 1,024 MiB were reserved, 448 MiB by seven streams of removed throwaways that
  `preventDelete: true` had kept (`prod-swhurl-try-12`, `staging-swhurl-try-{12,13,31,32,33,34}`). With the operator's
  approval they were deleted from a one-off `nats-box` pod using the controller's nkey, each only after checking it had no
  Stream object and 0 messages. Reserved fell to 514 MiB; `staging-test-01` went Ready, `app-test-01-staging` Ready, and
  the pod processes events with no `503` since.
- **`make verify-platform`'s egress check was wrong for it:** it wanted a proxy port for every instance, while the render
  gives one only to an instance with a grant or a database (`kernel.NeedsEgress`, since 26 October); test-01 is the first
  instance created with neither. The check now reads the port from the instance's compiled NetworkPolicy and requires
  that one, alone, in the allocation; `make verify-platform` passes with `6 instance(s) use the proxy, each on a port of its own`.
- **A stage that has not happened says so on screen:** the operator read job #67's **Merged** stage as done, because its
  state was in screen-reader text only. The console now shows the state under any stage not done or reached (*waiting
  for you*, *not reached*); the page fixtures and asset hash (`93e3b193821e`) changed with it. Seen in a headless
  browser over the fixture, not yet on the deployed console.
- **The leftover streams are now a warning:** with `preventDelete` kept (the operator's choice), `make verify-platform`'s
  `events` group reads JetStream's store from `nats-0`'s monitoring port and warns when less than one stream's cap is
  unreserved, naming every stream no instance declares; live it reads `JetStream has 446 of 1024 MiB unreserved` and
  finds none. Cleanup is [an operator step](operations.md#leftover-event-streams), with live ownership checked before
  explicit deletion confirmation. Offline tests cover the exact capacity boundary, missing or invalid reservation
  evidence, sorted leftovers and message counts, platform key-value exclusions, and the read-only exec request;
  `make check` and `make check-v2` pass. The first full v2 run timed out in the unchanged exec-cancellation test;
  that test passed three repeats and the full rerun passed. No stream was deleted by this change.
  After `bd119499` was pushed, `make flux-reconcile` completed and `make app-status APP=test-01 ENV=staging` reported
  healthy at that revision. `make verify-platform` passed with the same 446 MiB unreserved and no leftovers;
  its only warning was the old console image while Validate built its replacement.
- **Not exercised:** the console job reaching "Live in staging" was not watched after the fixes.

## Platform telemetry baseline (11 November 2026)

- **Measured** with `host/telemetry-inventory.sh 24` (read-only ClickHouse queries in its pod), before any change, for the [platform telemetry](platform-telemetry-status.md) workstream. Rows per hour: metrics ≈586,000, logs ≈12,600, traces ≈4,700.
- **Logs:** every platform namespace reaches ClickStack, parsed (console, notify, flux-system, ingress, cert-manager, messaging, platform-system, egress, logging, observability). The console's lines are the notification checker's minute line (≈15,900 a day) and page timing lines (`page files … elapsed_ms=`, ≈17,700 a day), with no line per request or job. Traefik wrote **2 lines in 24 hours**: `logs.access.format: json` is set in `infra/traefik/helmchartconfig.yaml`, but access logs are not enabled.
- **Traces:** only the apps and HyperDX (`hdx-oss-api`, 10% sampled). No platform service sends spans.
- **Metrics:** each platform service has only its kubelet and cluster metrics (25–31 names). No Prometheus endpoint is scraped, so there are no Flux, cert-manager, oauth2-proxy, NATS or Reloader service metrics. Backup jobs appear as one `ServiceName` per job run.
- **Dashboards:** only `App: <app>`. The [apps page](apps.md#dashboards) describes a scheduled-job row that the Go reconciler does not build: `v2/dashboards/apps.go` refuses a CronJob release, and no Go code has the "Last runs" tile.

## History rewritten without the committed `v2/swhurl-v2` binary (11 November 2026)

- **Cut over at 13:49 UTC:** the runbook in [the task record](git-history-rewrite-rehearsal.md#12-cutover-runbook-11-november-2026)
  force-pushed all 32 branches in one atomic, leased push. `main` went from `ae5df1da` to
  `d00a61adb97b5dd51a432612822d0ccb7e0a047f` with an identical tree. **Every commit id changed** and 76 signatures
  were removed. Deploy v2 was disabled from 13:44 to 13:57 as the freeze.
- **Gate at the frozen tip:**
  - 2,552 commits, 0 dropped, 0 unexplained differences;
  - all 10 binary blobs absent;
  - the 32 gate mutation tests passed;
  - `make check-docs` passed on the rewritten `main`.

  The backup bundle of the frozen remote (sha256 `eecf5c2a…`) is in `/home/sam/history-cutover/run/backup/`, outside
  Git. Keep it: `90-rollback.sh` reads it.
- **After the push:**
  - GitHub serves exactly the plan.
  - A fresh clone holds no old root commit and no removed blob, and passes `fsck --strict`.
  - All 31 Flux units applied `d00a61ad` and are Ready, and all 22 HelmReleases are Ready. Nothing in the cluster
    changed.
  - `make verify-platform` reported 0 failures. `make app-status` reports all ten instances healthy at `d00a61ad`.
  - The push's Validate and Render runs passed, and neither made a commit.
  - Renovate PRs #111 and #112 moved to their rewritten heads with the same diff and stay mergeable.
- **Checkout:** the operator's checkout is now a fresh clone at the same path, with its ignored files and local
  excludes carried over. The old one is kept whole as `swhurl-platform.pre-rewrite-20261111`, with its 22 worktrees
  repaired and its push URL disabled.
- **Not yet seen:** whether Renovate keeps updating #111/#112 itself or asks for a rebase. GitHub's 17 retained
  `refs/pull/*` and old merge commits still reach the binary on GitHub; no Support request was made.
- **Deploy v2 fixed (`bb37939f`):** it had failed since 9 November because its `make check-v2` ran Python without
  PyYAML (`ModuleNotFoundError: No module named 'yaml'`). The fault was unrelated to the cutover. The workflow now
  installs the `check` dependency group, as Validate and Render do. Its next run passed and deployed the six staging
  images it had been holding back (`d56cadcd`). `make verify-platform` then had no failures or warnings, and all ten
  instances are healthy.

## NATS chart 2.15.2, and flag watches that survive a restart (10 November 2026)

- **Deployed and live:** #60 merged as `18d20573`; `make flux-reconcile` applied it, `messaging/nats` runs `nats:2.15.2-alpine` (restarted 23:42:24 UTC) and is Ready, `make verify-platform` passed and `make app-status` passed for all ten instances. The apps' NATS errors stopped within a minute.
- **Fixed, and why it existed:** after the restart, the TypeScript apps' feature-flag watches did not come back, and the apps kept serving meanwhile. `nats.js` re-creates its ordered consumer on `$JS.API.CONSUMER.CREATE.KV_flags-<env>`, without a consumer name or filter, and carried the filter in the request body, which the apps' users did not hold (they had `…CREATE.KV_flags-<env>.*.$KV.flags-…`). The server logged **Publish Violation** and the app `unable to recreate ordered consumer KV_flags-<env>`; it was seen in both `demo-shop` environments and both `swhurl-try-10` and `swhurl-try-30`, and any NATS restart causes it, not 2.15.2. `flagAllow` in `v2/kernel/users.go` now also grants that subject for the instance's own environment's stream and for no other bucket, so an app may read another instance's overrides in its own environment (flag values, not secrets); `platform/nats/users.json` is re-rendered from the records. The six affected pods were restarted one at a time and each came back Ready.
- **Live proof (`c9183f36`):** after the render, the mounted `nats.conf` in the pod showed the six nameless grants; `nats-0` was then deleted so it restarted (23:57 UTC) and the server logged **no** `Publish Violation` and none of the six apps logged a re-create failure, where the same restart at 23:42 had failed. A `shout` override set from the console's app page reached the running `demo-shop` staging pod within 3 s without a restart (`/api/hello` answered `HELLO FROM DEMO-SHOP`, then `hello from demo-shop` with the override, then the default again once cleared).

## app-template 5.3.0 for the platform and every instance (10 November 2026)

- **Deployed and live:** #47 merged as `a2f7b2b9`; `make flux-reconcile` applied it and all 13 app-template releases (console, egress, notify and the ten instances) report 5.3.0 applied and Ready. **No pod was replaced**: every `app.kubernetes.io/controller=main` pod kept its start time across the reconcile, as the render predicted. `make verify-platform` passed (the five staging-image warnings predate it) and `make app-status` passed for all ten instances. Because the change touched `v2/`, Validate deployed console `src-ca5a187729c47afc` (`0c5e20d1`); after a reconcile the pod runs it and both console CronJobs completed on it.
- **Scope:** app-template 5.2.1 → 5.3.0 in the console's, egress proxy's and notify's HelmReleases and in the profile (`v2/testdata/profile.json`), so `make v2-render` moved all ten `v2-apps/instances/*/helmrelease.json` to it. The v2 tests and fixtures that name the version moved with it: the compiled goldens (regenerated with `-update`), the profile identity (the new id is the SHA-256 of the new canonical bytes, checked apart from the test), and the real-chart fixture `policy/testdata/chart-prod.json`; `TestClaimConvention` now renders its frozen v1 document with the profile's chart, as its comment says, instead of the document's own 5.2.1, which only a local cache still held (CI run `42924140687` failed on it). Renovate's own PR changed only the three platform files and failed `TestProxyManifests`, because `make check-apps` caches only the profile's chart version ([chart updates](operations.md#chart-updates)).
- **What the chart changes:** the full-feature fixture re-rendered with 5.3.0 differs from 5.2.1 only in the `helm.sh/chart` label on each object's metadata, not in a pod template; `helm template` of the console, notify and the egress proxy with both versions differs only in the order of one label. So no pod should restart; that is read from the render, not yet seen on the cluster.
- **Offline:** `make check-v2` and `make check` passed with `REQUIRE_HELM=1` and the 5.2.1 chart removed from the local cache, as on CI.

## Activity reads a merge commit's four files, not its archive (10 November 2026)

- **Deployed and live:** Validate passed on `b89c64c1`, its Deploy job pinned `src-8202b8a2926b1280` (bot commit `2e7ae111`), `make flux-reconcile` reported `platform-console` at it and `make verify-platform` passed (its five warnings are staging images newer than their records). Cold, after deleting the pod at 23:11 UTC so its caches started empty (`console-7f474687c6-vmf2q`, Ready in about a second), timed through a port-forward to the pod: `/jobs/41` took **10.0 s**, then `/jobs/42` 2.4 s, then `/activity` 2.3–2.8 s for four reads that each still showed a row **Unknown** and from the fifth none, with **Nothing is running, nothing waits for you and nothing that failed is left open**, at 2.7 s and then 1.9 s. Before, the same cold path took 18.3 s for the first page and 16.3–17.1 s for a page that fetched an archive. Warm, on the earlier pod of the same image, ten `/activity` loads took 1.66–2.29 s and `/jobs/41` and `/jobs/42` 1.22–1.35 s, about the 1.7–1.8 s before. Every load returned 200. The console logs no per-request timing, so how the first page's 10 s splits between `main`'s whole-tree bundle, which the change keeps, and its merge commit's files is inferred, not measured.
- **Scope:** Activity's and a job's page's merge-commit evidence ([read performance](console.md#read-performance)). A new read-only call on the console's GitHub port, `CommitFiles`, lists the commit's complete recursive tree and reads only the requested regular-file blobs by id, each id once and at most four at a time, checking each blob's Git id and declared size. A truncated or malformed listing, an unsafe path, any failed, oversized or corrupt blob or a cancelled read returns nothing. `ConsoleSource` (now `console.Source`, with `ConsoleSourceOf` now `console.SourceOf`) gains `Files` (GitHub through `CommitFiles`; `--dev` from the checkout's `git archive`), and the new `orchestration.ConsoleEvidence` (now `console.ConsoleEvidence` in `v2/console/evidence.go`) reads the four files a unit's render takes and keeps each render by commit and unit (at most 240), proved absences included and failures never. `ChangeReads.Renders` and `Cached` now take each commit's units, so a commit kept for one unit still costs the page's one read for another; the one-merge-commit-per-page rule, the progress states and `main`'s whole-tree bundle are unchanged. A malformed record now refuses only its own unit, where the archive read refused the whole commit.
- **Why:** the offline experiment measured a median 14.358 s for an 8.3 MB archive and 0.717 s for the tree listing and four blobs ([rehearsal §9](git-history-rewrite-rehearsal.md#9-stage-a-activity-read-experiment-10-november-2026)).
- **Offline:** `make check-v2` and `make check` passed, with the exported-API baseline in `v2/archtest/api.txt` gaining `Console.CommitFiles`, `ConsoleSource.Files`, `ConsoleSourceOf.Files`, `ConsoleEvidence` and the fake's `CommitFiles` and `History`, and the changed `ChangeReads`, all intended. `go test -race` passed for `adapters/github/...` and `orchestration`, and for the Activity and job page tests in `cmd/swhurl-v2`. The tests cover the adapter (including the shared contract run against the scripted server and the fake), parity with the archive path for every unit and for each of the four files missing, the cache's keys, absences, retries, bound and concurrent use, the page budget, and the Activity and job goldens through the server's own reads with only the cluster injected, plus a `--dev` page that asks GitHub for no tree or file. Details: [rehearsal §10](git-history-rewrite-rehearsal.md#10-stage-b-the-targeted-reader-implemented-offline-10-november-2026).
- **Not exercised:** a failed tree listing or blob on the deployed console, rate limits and concurrent users.

## Activity keeps a change it saw and reads history one archive at a time (10 November 2026)

- **Scope:** two fixes in `pages.ProgressOf`, `pages.Progress`'s saved end, `orchestration.mergeTrees` and its new `toFetch`, and `ConsoleBundle.Cached` (all three now in `v2/console`: `changes.go` and `console.Bundle.Cached`). A read that fails after a change was seen at its end no longer undoes it: the new `unchecked` progress keeps the row in **Finished**, saying "…; a later read could not check it again", where it used to fall back to **Unknown** in **In progress or waiting for you**. Activity also fetches at most one historical archive per request, newest change first, and a tree the bundle already holds costs no fetch, so one slow archive neither holds the page open nor contends with the others.
- **Why one archive:** measured from this host, an 8.3 MB archive of an old commit takes 14.1 s alone and two in parallel take 28.1 s (about 600 kB/s) against the page's 20 s `readTimeout`. Those two are the commits inside the window when the 11 MB `v2/swhurl-v2` binary was committed (`ca776af5`, 26 October, to `58b5fe62`, 3 November), so any batch above one would have fetched them together on every request and left the larger rows unreadable.
- **Observed before the fix, live:** `/activity` answered in 20.04 s on every request and listed `swhurl-try-10/staging`'s jobs 41 and 42 under **In progress or waiting for you** as **Unknown**, "the target or current render could not be read": the two 8.3 MB trees never finished inside the deadline, and a failed tree read is never cached. Reading `/jobs/41` (16.1 s) and `/jobs/42` (16.2 s) cached both trees, after which `/activity` took 2.0 s, said **Nothing is running, nothing waits for you and nothing that failed is left open**, and showed #42 **Live in staging** ("runs it, with a newer image") and #41 **Superseded** in **Finished**.
- **Offline:** `make check-v2` and `go test ./...` in `v2/` passed, including `TestAFailedReadKeepsAChangeThatWasSeenAtItsEnd` (the merge tree, `main`'s tree and the cluster unread, with and without a recorded end), the `unchecked` row's sentence and end stage, and `TestActivityReadsOneHistoricalTreePerPage` (one fetch per page, then the next, a tree in hand free, the unreached rows unknown). The exported-API baseline gained `ChangeReads.Cached` and `ConsoleBundle.Cached` in `v2/archtest/api.txt` — the intended change, since only the server knows what its bundle holds.
- **Deployed and live:** Validate passed on `daa152b8`, its Deploy job pinned `src-a974c6075dc7ed68` in `platform/console/helmrelease.yaml` (bot commit `76efb92b`), `make flux-reconcile` reported `platform-console` and `platform-notify` at it, and the pod `console-6879c679f5-flzqn` runs that tag with both CronJobs completing on it. The bundle starts empty, so the reads after the restart were the cold path: the first page took 18.3 s with three changes unknown, the pages that fetched one of the two 8.3 MB archives took 16.3 s and 17.1 s and **succeeded**, and after eight reads every change was decided; a merged change whose tree the page had not reached yet read **Unknown** for that read and moved to **Finished** as soon as its turn came (jobs 37 and 43 as they were fetched, then jobs 31 and 32 as **Live in prod from 19 Oct …; a later read could not check it again**). With all fourteen trees in the bundle the page takes 1.7–1.8 s, says **Nothing is running, nothing waits for you and nothing that failed is left open**, and no row says it could not be re-read; job 42 reads **Live in staging** ("runs it, with a newer image") in **Finished**. `make verify-platform` and `make app-status APP=swhurl-try-10 ENV=staging` (ready, route and TLS ready, backup current) passed.
- **Not exercised:** an archive that cannot finish inside the page's budget on its own (the 8.3 MB ones do, at 14 s, which is why one per page works); a cold page whose newest uncached archive is one of them, since the order is newest first and they come after the recent ones; and the `unchecked` state after a change's end read fails on the deployed console — the two rows seen were trees not yet fetched, which is the same path but not a failed fetch.

## The console is v2's (10 November 2026)

- **Scope:** §23 step 4's cutover. `images/console/Dockerfile`'s command is `swhurl-v2 console --in-cluster --port
  8080`, so the pod runs the Go server; the image no longer installs `kubectl` (the server reaches the API server
  itself) and keeps Python only for Copier, which renders a new app's repository. `tools/swhurl/console/` is deleted —
  26 modules — with its eight test files, `console_observation.py`, `render_console_goldens.py` and the internal
  `console` command: 3,966 lines. `make console-dev` is a Makefile recipe that builds and runs the Go console, and
  `console-dev`'s `commands.py` entry keeps its variable and loses its `run=` function; no command is wrapped in `uv`
  any more, which `test_commands` now states.
- **One record, two consoles:** a console started from a checkout now keeps its jobs in `console/console-jobs-dev`
  rather than the pod's `console/console-jobs`, so a developer's run neither writes over what Activity shows the
  operator nor takes an id from it. That was the one hazard a dev-port console shared with the deployed one.
- **Docs:** `docs/console.md`'s pull-request, token, repository-token, state and progress sections name the Go files
  that decide them; `docs/commands.md` and `docs/contributing.md` describe the recipe, and the `kubectl`-in-a-pod
  paragraph is gone with the reader that needed it.
- **Offline:** `make check` passed, after three tests that named the deleted console were corrected: `test_commands`
  states that no command runs under `uv` any more and that `console-dev` is a recipe; `test_images` checks helm's pin
  and that no Dockerfile instruction installs `kubectl`; and `test_manifest_policy` names the `console` namespace
  directly instead of importing it from the deleted job store. `v2/cmd/swhurl-v2`'s job fixtures read
  `console-jobs-dev`, which is the record a checkout's console keeps.
- **Live:** Validate passed on `e88e8ed2` and its Deploy job pinned `src-f8357ffbe51b71f1` in
  `platform/console/helmrelease.yaml` (bot commit `60410859`, which pins the same tag for `platform/notify`), and the
  pod flipped to it: `console-6d587f4695-llvjc` started 20:20Z, Ready, on
  `ghcr.io/samclement/swhurl-console:src-f8357ffbe51b71f1`, logging `serving the console on http://0.0.0.0:8080
  (reads as serviceaccount in console)`. Both CronJobs ran to completion on the new image 20:30Z
  (`console-dashboards-29905710`, `console-notifications-29905710`), so the stale-`CronJob` caveat did not bite;
  `make flux-reconcile` found every unit at its revision and `make verify-platform` passed.
  `http://console.homelab.swhurl.com` answers 301 to https and a signed-out https request 302 to Google's consent with
  the oauth callback, so the sign-in path reaches the proxy intact.
- **The deployed pod's first signed-in change:** job 60 in `console/console-jobs` — `reconcile` of
  `app-demo-notifier-staging`, identity `sam@swhurl.com`, owner `console-6d587f4695-llvjc` (the Go pod, not a
  developer's console), succeeded in four seconds having annotated and waited on the `GitRepository` and then the
  `Kustomization`, whose `lastHandledReconcileAt` is 20:37:15Z and whose applied revision is `da08a8b2`. So the
  deployed server's own credential and its Flux wait work end to end.
- **A job outlives the pod it ran on:** job 61 (`reconcile platform-reloader`, identity `sam@swhurl.com`) started on
  `console-6879c679f5-flzqn` and that pod was force-deleted mid-job (`--grace-period=0 --force`, 21:29:04Z — a crash,
  not the drain a normal delete gets). The replacement `console-6879c679f5-vs627`, same deployment, image
  `src-a974c607`, settled the record `interrupted` at 21:29:07Z keeping the three lines the dead pod had written
  (`annotating GitRepository`, `waiting for GitRepository reconciliation`, `fetched revision
  main@sha1:8d5e467b`) and adding `[ERROR] interrupted: the console restarted before this job finished. What it had
  done by then is above; nothing later happened`; its log holds `sam@swhurl.com reconcile platform-reloader:
  interrupted (job 61)`. Flux was never at risk: `platform-reloader` applied `8d5e467b` with
  `lastHandledReconcileAt` 21:29:04Z, so the annotation the job did land before it died took effect.
- **A bug the gate found, fixed here:** the first unit page rendered after that job died failed its template —
  `template: console:5:43: executing "job" at <.State>: can't evaluate field State in type string` — because
  `unit.html` and `teams.html` handed the `job` partial a state string where it reads a field of a job. The
  byte-identical fixtures have no jobs, so no such row had ever rendered. Both call sites now pass the job
  (`{{template "job" .}}`, `{{template "job" .Job}}`), and `TestJobRowsRender` renders a unit's `interrupted` and
  `running` rows and a team's last change. Its own image rolled out as `src-e6cea2936294e725` (`console-7c68b65cdf-vl64b`,
  bot commit `8024f6bf`) and the pages that failed now render: `GET /units/platform-reloader` and `GET /jobs/61` answer
  200 (read through the pod's port with the proxy's `X-Auth-Request-Email` header, as the forms pass did) with jobs 61
  to 64 listed, `Job #61 interrupted` and its sentence, and no template error in the pod's log. Jobs 62, 63 and 64 are
  the operator's own reconciles on the replacement pod, all `succeeded`.
- **Not exercised:** the signed-in page-by-page pass — the operator's. The forms pass below exercised the same
  handlers from a console built from this tree; the deployed pod's own path has run the changes recorded here.

## The Go console's forms, exercised live (10 November 2026)

- **How:** the deployed console was scaled to zero for the pass, so one Go console was the only writer of the
  `console-jobs` record (`kubectl -n console scale deploy console --replicas=0`, the console built from this tree run
  with `--kubeconfig` as JSON, then the deployment restored — it runs the Python image `src-454e453` again). Signed in
  through the `X-Auth-Request-Email` header the proxy sets, with `Origin` matching the host.
- **What held:** every page answered 200 (`/jobs` 301 to `/activity`); no identity answered 401; a POST with no
  `Origin` answered 403 and the same POST with one 303; `POST /units/platform-console/reconcile` started a job that
  succeeded with Flux's own lines and the applied revision; `POST /apps/swhurl-try-30/staging/scale` opened
  [pull request 110](https://github.com/samclement/swhurl-platform/pull/110) from a job that succeeded, and the job's
  link was the `Opened` line (the pull request and its branch were closed and deleted afterwards — it was an exercise);
  the egress and schedule refusals, reachable only where the pinned commit and the cluster are, answered with their
  sentences; `POST /new/repo` with an invalid name answered the New app page with the name sentence and created
  nothing. A job a Go process left running was settled `interrupted` by the Python console that came back, keeping its
  lines — the record's shape is shared both ways.
- **Two bugs found, both fixed here:** a change's command had no file reader and no file writer, so `edit` panicked
  inside a job goroutine and took the process with it (two runs died that way; `command` now gives a command the CLI's
  own effects, `readInput`, `files.New()`, the real archive, registry, seed, encrypter and in-cluster reader, and the
  new-app job hands `app-repo` the pinned commit's catalogue as a file); and the Egress page's row counted
  `$.Egress` — the page's — instead of its own hosts, which no fixture had reached because every fixture's table was
  rendered empty. `TestEgressPageRendersAGrantedHost` renders a row with two grants.
- **Not yet exercised:** the New app form creating a real repository (its refusal page was exercised; the creation is
  the same `app-repo` command the Python console has been running all along), a flag override write, a team change, and
  a job surviving a pod replacement of the *Go* console, which needs the image.

## The New app form is the Go console's, with its resume (9 November 2026)

- **Scope:** §23 step 4's fifth and last landing of wiring: `POST /new/repo` and `POST /jobs/{id}/resume`. The form's
  choices are `pages.NewAppChoose` — a pure decision over the fields and the pinned commit's stack catalogue: the name
  is a DNS label and is not `notify`, the type must be built with the chosen stack, the team must be registered, v2
  derives the address so a host is refused, public exposure is not modelled, a worker has no exposure at all, and the
  connections become `calls=`/`subscriptions=` — and the job's record is the same `new-app` document the Python console
  kept, so a job cut short before the cutover can still be finished after it (`pages.NewAppFromRecord`, which refuses
  a record whose choices v2 no longer supports rather than finishing it with them). `POST /jobs/{id}/resume` shares
  the console's one `resumable` rule with the Activity page's button. `pages.NewAppPage` gained the two ticked lists a
  refused form shows again.
- **One command, run in the console's process:** `swhurl-v2 app-repo` renders the pinned template with Copier, creates
  the public repository with its first commit and webhook, waits for the first image and opens the staging pull
  request (`--resume` finds the repository instead). Its input file is read from the pinned commit rather than the
  image's disk, its four tokens come from the console's own fields, and its `Opened` line is the job's link.
- **Offline:** `make check-v2` passed with 13 table cases for the form (a web app, a chosen exposure, a worker with
  none, connections, a cleaned description, and eight refusals) each round-tripped through the record, 7 for the
  record (unusable name, stack and flags, a publication, and a type derived from the answers only when they are
  exactly one type's) and 4 for the resume guard (a resumable job without tokens answers 409; a running, a failed
  non-new-app, an unknown and a malformed id answer 404). `make check`'s repo, apps, otel, lint, codegraph, docs and
  Python suite passed.
- **Not exercised:** a real repository creation and its pull request, which is a live action, and the refusal page
  that needs the pinned commit and the cluster. The deployed console is still the Python image.

## A team and its channel are forms the Go console answers (9 November 2026)

- **Scope:** §23 step 4's fourth landing: `POST /teams/{action}` (add, edit, remove) and
  `POST /team-channel/{action}` (set, remove). `pages.ConsoleTeamChange` reads the form: the team's name and its new
  name are DNS labels (the registry and the branch carry them), a description collapses its whitespace, an unchanged
  name is no rename, and the channel's transport defaults to `ntfy`. A refusal is the Teams page again with the
  sentence on it, because that is where the button was. A channel's address is never an argument: it reaches
  `swhurl-v2 team` on the command's standard input and the job's redactor at the same moment, so it cannot appear in a
  process listing, a page or a log line — the job's lines are the command's own.
- **Offline:** `make check-v2` passed with eight more table cases in `pages` (a cleaned description, a rename, a name
  that is its own, an invalid new name, a channel with and without a transport, a removal) and two handler cases (a
  team and a channel without a token answer 409). `make check`'s repo, apps, otel, lint, codegraph, docs and Python
  suite passed.

## An app's forms are the Go console's (9 November 2026)

- **Scope:** §23 step 4's third landing: three more of the eight forms. `POST /apps/{app}/{env}/{change}` serves scale,
  access, connections, access lists, team, promotion and removal; `POST /apps/{app}/{env}/flags/{flag}` sets or clears
  one override in NATS with its one audit line and returns to the card; and `POST /catalogue/{env}/use` is the same
  connection form with the chosen app in the path. The form's flags are `pages.ConsoleFormChange` — a pure decision
  that reads the fields as v2's own flags and refuses in the console's words what would change nothing (an empty
  scale, an unregistered or unchanged team, a caller that is already allowed, a publication removed as if it were a
  connection) — and the handler adds the checks that need the pinned commit: the environment the kind names, the two
  things no form offers (an egress grant, a schedule), production's records for a first promotion, the staging
  report's promotion verdict, and the connection lists the page itself offered. What is left is `swhurl-v2 change` run
  in the process (`cli.change` with the console's token and repository), whose lines are the job's and whose `Opened`
  line is the job's link. `api.txt` gained `pages.ConsoleFormChange` and `ConsoleFormFlags`.
- **Offline:** `make check-v2` passed with the table test of every app form's flags and refusals (25 cases: both scale
  values, an unmodelled CPU, a bad exposure, a host, connections and their labels, three disconnect roles, allow and
  disallow including "changes nothing", a registered and an unregistered team, an unchanged team, removal and
  promotion) and the handler test of what each form answers when it cannot start: 404 for no such change, 409 for no
  token or no job registry, 405 for a page that cannot be posted to, 404 for an unknown instance's flag, 400 for a
  catalogue Use without an app. `make check`'s repo, apps, otel, lint, codegraph, docs and Python suite passed.
- **Not exercised offline:** the guard that names the instance's records (`appRow`) and the egress and schedule
  refusals behind it read the pinned commit and the cluster, so their sentences are reached only live; a real app
  change from the Go server is step 4's live proof.

## A unit action is a POST the Go console answers (9 November 2026)

- **Scope:** §23 step 4, second landing: the first of the eight forms, and the request guards every form needs. Every
  route is now a method-scoped pattern (`GET /platform`, `POST /units/{unit}/{action}`), so a read cannot be posted to
  and a form cannot be fetched; a non-GET or non-HEAD request must carry an `Origin` whose host is the request's own
  (`:authority` under HTTP/2, never `X-Forwarded-Host`), else a 403 in the Python console's words. A unit action is a
  job: `orchestration.Flux` over the console's one credential, with the browser's answer the console always gave — the
  `started` fragment where an htmx button was, which re-reads that page in ten seconds, or a 303 to the job's page
  from a plain form — and a root unit's refusal as the job's last line. `consoleConfig` gained the write port, so the
  console's own `kube.API` serves the read and the patch. Found and fixed on the way: the unit page was registered at
  the prefix `/units/`, so it answered 404 for every unit; it is `GET /units/{unit}` now.
- **Offline:** `make check-v2` passed with the handler tests — a plain form's 303, a button's fragment byte for byte,
  a root unit's failure line, three refused `Origin`s and an allowed GET, the unit route's own pattern, and a console
  with no record refusing a form with its reason. `make check`'s repo, apps, otel, lint, codegraph, docs and Python
  suite passed.
- **Not exercised live:** the deployed console is still Python and its own `actions.py` still serves these posts; a
  signed-in click through the Go server is step 4's live proof.

## The console keeps its own jobs (9 November 2026)

- **Scope:** §23 step 4, first landing: the job lifecycle's store and the drain, before any console form is wired to
  it. `adapters/kube.JobRecords` is the store — the `console/console-jobs` ConfigMap read as the records it holds and
  written as one merge patch of `job-<id>` keys with nil deleting, plus the pod read that says whether the job's pod
  still exists — and `swhurl-v2 console` builds `orchestration.NewJobs` over it, with the pod's own name as owner,
  `time.Sleep`, and a `jobRedactor` over the three tokens it reads from its environment (`GITHUB_TOKEN`,
  `APP_REPOS_TOKEN`, `IMAGE_WEBHOOK_TOKEN`). Pages read that registry, so a record is shown, a job whose pod is gone
  is settled to `interrupted`, and the stream reads the same registry. SIGTERM now closes the deal: the server stops
  taking jobs and waits up to 840 seconds inside the pod's 900, printing when one outlasts the wait. The guardrail
  gained the one exception that needs, `syscall` in `cmd/swhurl-v2` only, with its rule statement, the plan's table
  row and the rule's own fixture updated; `restore.go`'s comment says why a restore still ignores SIGTERM.
- **Offline:** `make check-v2` passed, including the new `JobRecords` tests (key order, an absent ConfigMap is no
  records, one patch that writes and deletes, present/absent/unreadable pod reads) and the console tests showing a
  server over a record settles a running job whose pod is gone and keeps its resume record, while a server with no
  record runs and shows none. `api.txt` gained `kube.JobRecords`' four entries; the archtest fixture now shows
  `syscall` accepted in the command and refused in `orchestration`; the render check found no difference.
- **Not exercised live:** the deployed console is still Python, so this store has not yet written a record from a real
  job, and the drain has not met a real SIGTERM. Both are step 4's live proof, after the eight POSTs are wired.

## The New app path takes the app's own image (9 November 2026)

- **Scope:** §23 step 3's live proof, from the deployed console `src-f60c3e074bea8316` (on `ba015917`; fixed by
  `4e8b1fbc`). Job 49
  created `samclement/swhurl-try-34` and its image webhook, and the template's seed `0-2c7e03a` was published 14
  seconds after run 1 started. `swhurl-v2 create` refused it: `invalid: source.revision: the tag's suffix does not
  abbreviate the revision`. The seed is a copy of the template's smoke-tested image, so its
  `org.opencontainers.image.revision` states the template's pinned commit `c28c7a0d…` while the tag names the app's
  commit `2c7e03a`; its declaration also carries the template's generic description and `smoke-app` AsyncAPI.
  `swhurl-v2 app-repo` now ignores run 0 and waits for the app's own `1-<sha>` image (published 70 seconds later
  here), so the release, its description and its offered documents are the app's own; the seed stays published but
  no release is created from it. The Go tests gained the seed-only timeout and the own-image choice; `api.txt` and
  `Layers` are unchanged.
- **Offline:** `make check-v2` passed, including the orchestration test that publishes both tags and takes
  `1-<sha>`, the test that only a seed times out after ten minutes without a `Published` line, the resume test on
  `1-aaaaaaa`, and the CLI test whose create line names `1-<commit>`; `api.txt` and `Layers` are unchanged.
  `make check`'s repo, apps, otel, lint, codegraph and docs checks passed; its Python suite failed only in
  `test_commands`, on another session's in-flight connectivity-probe Makefile target and `docs/commands.md` row,
  which this change does not touch.
- **Live:** the deploy bot pinned console `src-41ee4d8b055706bc` (`6d926207`), Flux rolled it, and
  `make verify-platform` passed (79 OK; only the pre-existing staging-image warnings). **Finish creating this app**
  resumed job 49 as job 50 (08:24:55): it found the repository and its newest commit `2c7e03a`, printed
  `Published ghcr.io/samclement/swhurl-try-34:1-2c7e03a@sha256:5fbf78a7…`, wrote the six record files, rendered 24
  files and opened [#108](https://github.com/samclement/swhurl-platform/pull/108) in 27 seconds. The PR's release
  states source `2c7e03a`, image `1-2c7e03a`, digest `5fbf78a7…`, this app's description, and its own AsyncAPI
  (title `swhurl-try-34`) and flags; the webhook was active for `package,registry_package` with a 200 delivery.
  Merged as `0f75e709`; the PR carried the records, the unit file and the platform documents but **not** the unit's
  registration in `clusters/home/kustomization.yaml`, so the reviewed edit was made in `6276a608` and the unit then
  reconciled. `make app-status` reported **healthy**, applied `6276a608`, the running digest `5fbf78a7…`, route
  `https://staging-swhurl-try-34.homelab.swhurl.com` with its certificate ready, and the signed-out route answered
  302 to Google. The console's **Open uninstall PR** opened [#109](https://github.com/samclement/swhurl-platform/pull/109),
  whose files include that registration line and the auth, egress, NATS and Reloader registrations; merged as
  `f15b5437` and reconciled, the unit, Kustomization, HelmRelease and JetStream stream were gone, and the namespace
  `swhurl-try-34-staging` with its 1Gi retained volume and TLS Secret remained, as the removal says. The repository and
  its GHCR package were deleted with the tokens in `secrets/`: both deletions answered deleted, the repository and
  package reads 404, and GHCR's anonymous tag list 401. On the operator's word its data went next: a dry run of
  `make destroy-data TARGET=pvc/swhurl-try-34-staging/swhurl-try-34` passed every guard, the confirmed run deleted the
  claim and PV `pvc-2a603398…` (the reclaim policy went to Delete, and the provisioner logged the host directory
  deleted at 13:46:54 UTC), and `kubectl delete ns swhurl-try-34-staging` removed the namespace, which then held only
  its TLS Secret. No backup of it existed: the S3 backup bucket holds no `try-34` object. `make verify-platform`
  passed afterwards.
- **Not exercised:** a name GitHub already holds, the webhook permission a token without Webhooks: Read and write
  gets, a promotion of an app created this way, and a job surviving a pod replacement.

## The New app repository is Go's (9 November 2026)

- **Scope:** §23 step 3, on `58b09ca0`. `swhurl-v2 app-repo --app NAME --type TYPE [--stack S]
  --set NAME=VALUE... --requested-by IDENTITY [--repository OWNER/REPO] [--owner OWNER] [--hook-host HOST]
  [--contract FILE] [--resume] [--dry-run]` reads `v2/contract/stacks.json`, refuses a name that is not a DNS label
  (or `notify`) and a type or stack the catalogue does not state, reads the stack's `copier.yml` at its pinned revision
  through the GitHub read port and refuses an answer the template no longer offers, runs one `copier copy --vcs-ref`
  (the adapter prefers an installed `copier`, else `uvx copier@9.18.2`, under a five-minute deadline and an environment
  with no token), then creates the public repository with the rendered tree as its first commit, adds the image webhook
  (a failure there is a warning), waits for the first image through the registry adapter (the template's seed `0-<sha>`
  first, else the newest run: 10 minutes) and runs the existing `create` publication, so the console's New app, its
  resume job and `make app-repo` are one command. `apps/repo.py`, its tests and the console's Python repository client
  are deleted; `apps/hooks.py` moves to `imagehooks.py` unchanged, because `app-hooks` (repointing existing webhooks after
  a rotation) has no Go replacement yet. `make app-repo` is now a recipe over the command and needs `TEAM` and the four
  tokens in its environment (`CONSOLE_TOKEN`, `CONSOLE_REPO`, `APP_REPOS_TOKEN`, `IMAGE_WEBHOOK_TOKEN`).
- **Offline:** `make check-v2` (Go tests for the Copier adapter's questions and refusals, the GitHub write port's
  contract, the use case's create/resume/dry-run/seed/timeout/webhook paths, the CLI's argv and token environment, and
  the registry the command reads), `make test` (469 Python tests), `make check`, `make check-docs`. `archtest/api.txt` is
  regenerated for the intended API (`adapters/copier`, `github.RepositoryWriter`, `orchestration.AppRepo*`), and the
  `no-subprocess` and `stdlib-only` allowlists name `adapters/copier` with the reason.
- **Not exercised:** the live creation from the deployed console (a throwaway repository, its image webhook and its
  staging pull request), a resumed job after a pod restart, a name GitHub already holds, and the webhook permission a
  token without Webhooks: Read and write gets (a warning in the command, as in Python).

## The console's Flux actions run `swhurl-v2 unit` (9 November 2026)

- **Scope:** §24 step 2b, on `3d809fd8`. `swhurl-v2 unit --action reconcile|suspend|resume --unit NAME` reads the
  Kustomization, refuses `cluster-sources`/`cluster-stack` and a reconcile of a suspended unit before any write,
  patches `spec.suspend` or annotates `reconcile.fluxcd.io/requestedAt` through the kube write port, and waits (10
  minutes, polling every 2 s) until `lastHandledReconcileAt` equals its token **and** `observedGeneration` equals
  `metadata.generation`, then reports the revision or the controller's own failure message. The console's three POSTs
  relay it through `console/v2.py` as changes already did, so `actions.py`'s `Flux` class and its `kubectl
  get/annotate/patch`, `TIMEOUT`, `POLL` and `SOURCES` are deleted. `orchestration.Jobs` (the console's job registry,
  record keys and trim, redaction, drain) is ported with its tests and has no reader until the cutover.
- **Offline:** `make check`, `make check-v2` (`api.txt` regenerated for the intended API: `Flux*`, `Jobs*`,
  `JobStore`, `JobsInputs`, `Data.SetConfigMapKeys`; kind table gained `OCIRepository` and `Bucket`), `make test`
  (480 Python tests), `make check-docs`. Go tests pin the request order (source before unit), a handled-but-failing
  request, the timeout, both root refusals, suspend/resume, a missing unit, the one multi-key merge patch, and the
  console relay's argv, credential and last-line refusal.
- **Live:** Validate built and deployed console `src-1c33a175b6814f62` (deploy `8a97c956`, applied by Flux; the pods
  and both CronJobs ran on the new image). Through `kubectl port-forward` with `X-Auth-Request-Email` and `Origin` on
  the throwaway `swhurl-try-30/staging` (`app-swhurl-try-30-staging`): **suspend** (job 45) succeeded in 3 s with
  `► suspending …` and `✔ Kustomization … suspended`, and the unit carried `spec.suspend: true`; **reconcile** while
  suspended (job 46) failed in under a second with exactly `… is suspended; resume it instead (resume also
  reconciles)` as its last line and `exited 2` in its audit line, and made no write; **resume** (job 47) succeeded in
  5 s with `► resuming …`, `► annotating Kustomization … in flux-system namespace`, `◎ waiting …` and `✔ applied
  revision main@sha1:8a97c956…`, leaving `spec.suspend: false`, Ready and the same revision; **reconcile** (job 48)
  succeeded in 4 s, annotating `GitRepository swhurl-platform` first (`✔ fetched revision …`) and then the unit. Each
  job's page showed its lines and its Prepared/Applied stages as Python's did, and each start and finish wrote one
  `[AUDIT]` line with the same fields. `make verify-platform` passed.
- **Not exercised:** the job stream in a browser (Python still serves `/jobs/{id}/events`), the 10-minute timeout, the
  Go job lifecycle (no reader yet), and everything §24's record left open: New app's POST from the deployed console, a
  promotion, team and channel changes, connect/allow/remove, and a second change while the first is open.

## The console relays every change to `swhurl-v2 change` (9 November 2026)

- **Scope:** §24 step 2a's second half, on `70415863`. `console/proposal.py` is a relay now: it names the form's values
  as v2's flags, runs `swhurl-v2 change` in the pod with `CONSOLE_TOKEN` in the child's environment and a channel's
  address on its standard input, streams its lines into the job and takes the job's link from the last (`Opened
  <url>`). `console/changes.py` keeps only the form-facing view (branch environments, job, target, values as flags);
  `snapshot`, `download`, `publish`, `run_tool` and the command builders are deleted. `change` gained the `new` kind
  (`create`, the form's edits, one render, with `--preface` naming the repository and template) and
  `PublishInputs.Preface`; `api.txt` was regenerated for that field.
- **Offline:** `make check`, `make check-v2` (157 rendered files, 0 differ; `Layers` and `api.txt` updated), `make
  test` (480 Python tests), `make check-codegraph` and `make check-docs`; Go tests cover every kind end to end against
  a tarball and the real disk, `TestChangeCLICreatesANewApp` pins the creation's carried files, title and preface, and
  the console's relay cases assert the argv, `CONSOLE_TOKEN`, standard input and the last-line link.
- **Live:** Validate built and deployed console `src-74092628c9d772bf` (deploy `d9cc965b`; Flux applied it and the pod
  rolled). Through `kubectl port-forward` with `X-Auth-Request-Email` and `Origin`, a scale of the throwaway
  `swhurl-try-30/staging` to 2 replicas (job 44) downloaded `main` at `d9cc965`, edited, rendered and opened
  [#107](https://github.com/samclement/swhurl-platform/pull/107) in 11 s; the audit line carried the URL. Field by
  field against [#106](https://github.com/samclement/swhurl-platform/pull/106), which the Python console opened on
  8 November: same title, same body shape (`Generated by the console with:` then the two `swhurl-v2` lines joined by
  `&&`, with `--revision @base`, then `Requested-by:`), same commit author `Console` and message body, same branch
  pattern `console/v2-scale-<app>-<env>-<sha7>`, same four files (the instance record, its HelmRelease, `calls.json`
  and `egress/allocation.json`), no labels. Only the values differ: `--set replicas=2` rather than `memoryMiB=128`, and
  the identity is the signed-in `sam@swhurl.com` rather than #106's `operator@localhost (dev)`. `make verify-platform`
  passed.
- **Cleanup:** #107 was closed unmerged and its branch deleted; the app still runs 1 replica.
- **Not exercised:** the New app POST from the deployed console (its repository creation is still Python until step 3),
  a promotion, a team or channel change, connect/allow/remove, and a second change while the first is open. The
  operator's signed-in browser pass is still outstanding.

## The app page, pending, promotion and New app are the console's (9 November 2026)

- **Scope:** `swhurl-v2 console`'s `/apps/{app}/{env}` (an instance's page and the page that waits while it is not
  deployed), `/apps/{app}/staging/promotion` and `/new`, §23 step 1's last pages. `pages/app.go` computes the app
  page (tabs, state, team, desired image, database, hosts, exposure, problems, routes, certificates, connections,
  promotion problem, running job, logs and dashboard links, scale fields, the committed environment, feature flags),
  the two pending states, the promotion review and the New app form; `orchestration/console_app.go` (now
  `console/app.go`) reads the stack
  catalogue from `v2/contract/stacks.json`, the committed HelmRelease's environment in document order, the
  configuration the Scale form starts from, the team registry and the Feature flags card in the template's own words.
  The Feature flags card reads NATS through the console's own seed, opened once and retried at most once a minute;
  with no seed it states the same problem the flags command states. Nothing is written: the new routes are reads
  only: `/new/repo` is not registered at all (404), and a POST to a page's address answers 405, until step 2.
- **What was verified:** `go test ./...` in `v2/`: seven pages compared byte for byte with the Python console's render
  of one fixture (`v2/cmd/swhurl-v2/testdata/app.html`, `app-prod.html`, `pending-removing.html`,
  `pending-absent.html`, `pending-new.html`, `promotion.html`, `new-repo.html`, all from
  `tests/render_console_goldens.py` and the same `app-fixture.json` of records, rows, one job and one pull request).
  The fixture has two apps in both environments, a call, a subscription and a publication, an allowed caller, a web
  route, an egress grant, a SQLite database, a team registry with channels, a promotion whose images differ, a
  removed instance, one whose records Flux has not applied, and a new app with a job and an open pull request.
  `make check-v2` (with `archtest/api.txt` updated for the four `orchestration` readers and the `pages` helpers the
  two pages use), `make check` and `make check-docs`; `orchestration` tests for a HelmRelease's environment in the map
  and list forms and for the configuration the Scale form reads.
- **Live side-by-side:** the Go server (`--dev`, the host kubeconfig, the console's GitHub token and NATS seed in its
  environment, NATS port-forwarded to the host) beside a port-forward of the deployed console. `/apps/demo-shop/staging`,
  `/apps/demo-shop/prod` and `/apps/demo-orders/staging` differ only in the `--dev` identity line, and
  `/apps/demo-shop/staging/promotion` is the same; `/apps/demo-shop/staging` shows the live flag override (`shout`,
  set 21 days ago) and the same disabled Set, because the flags card reads NATS. `/new` is the same once the console
  image carried the template change (`f98b322e`): 17,587 bytes against 17,597, the identity line only. An instance
  neither server knows answers the same 404 on both.
- **Found live and fixed:** a HelmRelease's environment as a map (not the list form) lost a `valueFrom`'s source, so
  `HOST_IP` read "from a reference" where the Python console says "from the pod (status.hostIP)"; the object form now
  reads its own `valueFrom`, with a test for both forms.
- **What is not:** the POSTs behind the pages' forms, the job's event stream, and the operator's signed-in pass. The
  golden fixture gives the app page no flag override, so its Feature flags table is covered there only in its no-key
  state; flag rows are covered by the flags tests and this live read.
- **Deliberate differences from the Python console:** the New app form reads the team registry and each team's
  channels from the pinned tree (the registry's own channel), where Python reads two files from GitHub's `main`;
  in production the tree is that commit, and the render derives the routes from the registry. Go's `html/template`
  drops JavaScript comments inside `<script>`, so the New app script's two explanatory comments became template
  comments on both sides, and a `prose` helper escapes a contract's own text without writing `+` as `&#43;`, so
  "Vite+" still reads as it did.

## Activity and a job's page are the console's (9 November 2026)

- **Scope:** `swhurl-v2 console`'s `/activity`, `/jobs/{id}` and `/jobs/{id}/events`, §23 step 1. `pages` holds the
  one model of how far a change has got (`stages.py`'s, for the renders v2 makes: records and HelmRelease in one
  commit, so its v1 render-hash cases are gone): a job's stages, its pull request's, and a merged change's progress
  against main's render and the cluster. `orchestration.ConsoleRenders` reads an instance's render from a pinned tree
  and `ConsoleChanges` makes the rows, reading closed pull requests and merge-commit trees eight at a time. Overview's
  **Recent activity** and the header's running-jobs badge now read the jobs too (both were empty in Go). Nothing is
  written: when a change is first seen at its end is remembered in memory only, since the job record stays the
  writing pod's until step 2. The events route is 404 for every job, because this server runs none. `--dev` reads pull
  requests when a token is set, as the Python console's does. Nothing is deployed.
- **What was verified:** `go test -race ./...` in `v2/`: six pages compared byte for byte against the Python console's
  render of one fixture (`v2/cmd/swhurl-v2/testdata/activity.html` and `job-*.html`, from
  `tests/render_console_goldens.py`), with jobs running, waiting for a merge, live, failed, interrupted and
  resumable, closed and on main, and an open pull request no job opened; `pages` table tests ported from
  `tests/test_console_stages.py`; `orchestration` tests for the renders and for reads that fail or have no token.
  `make check-v2`, `make check-docs` and `make check`.
- **Live side-by-side:** the Go server (`--dev`, host kubeconfig, the console's GitHub token in its environment)
  beside a port-forward of the deployed console. `/activity` (30 changes, 190 KB) and `/jobs/43`, `/42`, `/27`, `/23`
  differ only in the `--dev` identity line; `/jobs/1` is the same 404. A first read took 3.5 s, then 1.4 s
  (the deployed console: 1.7–1.8 s).
- **What was not:** a running job or an open pull request on the live cluster (there were none at the time), the job
  page's live stream (step 2 runs jobs), the resume POST, and the operator's signed-in pass.

## The catalogue is the console's, documents and all (9 November 2026)

- **Scope:** `swhurl-v2 console`'s `/catalogue`, §23 step 1: every API and event of one environment, filtered by
  environment, kind and team, one card per app with what it uses, and one row per offer with its documented routes or
  its payload's fields and example, who uses it and who could. Each app's own OpenAPI and AsyncAPI documents are read
  from the pinned tree's offers folder by `adapters/appsource.Describe`; `producer.EmittedEvents` is now the one walk of
  an AsyncAPI document's send operations, of which `Publications` is the names, and `pages` words and prints what the
  documents say. Nothing is written and nothing is deployed.
- **What was verified:** `go test ./...` in `v2/` with byte comparisons of the page's three states against the Python
  console's own render (`v2/cmd/swhurl-v2/testdata/catalogue*.html`, rendered by `tests/render_console_goldens.py`): the
  fixture with nothing described, the fixture that keeps both documents beside `orders/staging`, and a filter that
  leaves nothing; `pages` table tests for the payload rows (`caller.type`, `lines[].item`, an optional parent's fields
  not required), the schema printed as `json.dumps(indent=2)` prints it, and the group order a kind filter leaves;
  `adapters/appsource`'s `Describe` for both documents and for what it refuses; `producer.EmittedEvents` for a
  channel's description, payload schema and first example. `make check-v2` with `api.txt` updated for the new exports,
  `make check-docs` and `make check`.
- **Live side-by-side, `/catalogue`:** the Go server (`swhurl-v2 console --dev`, reading the host kubeconfig) and a
  port-forward of the deployed console served the same cluster at the same moment; the page reports 3 APIs, 4 events
  and 6 described by their app in both. After normalising the read time, the two differ only where `--dev` differs by
  design — the identity `operator@localhost (dev)`, the no-token banner, and the change forms it disables — 37,025
  bytes against 36,683, with no other line different.
- **One deliberate difference:** a filter link is written as the Python console's Jinja macro wrote it, so the `&`
  between parameters stays and a value's markup is escaped; a team name that itself contains `&` would render
  differently. Nothing else is.
- **What was not:** the page's POST (`/catalogue/{env}/use`, which opens a connection pull request, §23 step 2), the
  rest of step 1's pages, and the operator's signed-in pass through the console.

## The console server serves its pages (9 November 2026)

- **Scope:** `swhurl-v2 console`, §23 step 1: the command, the embedded templates and assets, the
  oauth2 identity rule, `/healthz`, `--dev`, the pinned GitHub tarball filtered to the records a page may show, and
  seven pages: Overview, Platform, Deployments (the list and its map), Egress, a Flux unit, and Teams. Offline only:
  nothing written, nothing deployed, the Python console still serves the live console.
- **What was verified:** `go test ./...` in `v2/` with byte comparisons of the seven pages against the Python console's
  own render of the same fixture (`v2/cmd/swhurl-v2/testdata/*.html`, rendered from `tests/test_console.py`'s fixture by
  `tests/render_console_goldens.py`, whose fixed clock makes a golden reproducible), the embedded static hash equal to
  the Python console's (`92d0885d31c0`), the identity middleware's 401 and trailing-slash 308, and `make check-v2` with
  `pages` declared a layer-0 pure package.
- **Live side-by-side, Overview and Platform:** the Python console (`swhurl console --dev`, reading the host kubeconfig
  with `swhurl-v2` on its PATH) and the Go server served the same cluster at the same moment; `/` and `/platform` were
  byte identical once the read time was normalised (4,104 and 73,062 bytes).
- **What the pages read:** Deployments decodes the pinned tree's records once, asks the cluster once, and reads each
  app's `swhurl.yaml` and each named app's dashboard id only for the apps the list shows (kept for an hour, a failure
  for five minutes); Egress, a unit's page and Teams read the same rows; Teams reads the registry from the pinned tree
  rather than `main`, and shows the apps of a team it cannot find instead of failing.
- **What was not:** the catalogue (its offers documents are not read in Go yet), Activity and a job's page (the change
  path), the app page, New app, and the promotion and pending pages; nothing is deployed and no job or pull request is
  opened.

## The change report reads v2 as Git carries it (8 November 2026)

- **Scope:** the v2 guardrails' report, `make v2-report`, which tells a reviewer or an agent what a change does to
  `v2/`. Offline only: no cluster, no app and no live effect.
- **The problem:** the report compared two directories file by file with a filesystem walk, so anything under `v2/`
  that Git ignores counted as a change. An 11 MB binary left by a `go build` on 29 October (`v2/swhurl-v2`, ignored
  by `.gitignore`) made every report since say `files: 1 added` while `git status` was clean, and a guardrail message
  read as if a turn had added a file.
- **What changed:** `report.sh` asks `git ls-files --cached --others --exclude-standard` for the working tree's paths
  and passes them as `-after-list`; `readTree` hashes exactly those (a listed path that is gone is a removal, not an
  error) and `loadModule` parses exactly their Go files, so files and packages count the same set: none under
  `testdata`, a dot directory or an underscore one, in the walk and in a list alike. The revision side is unchanged,
  `git archive` already carrying only tracked files.
- **Verification:** four new tests in `report_checks_test.go` (an artefact the paths leave out is not a change while
  the walk still sees it, a listed path that is gone is removed, a list counts `testdata` files without making them
  packages, and the list is read from NUL-separated repository paths keeping only `v2/`); `make check-v2` passed
  (gofmt, vet, every package, archtest budgets, layers, API unchanged, 157 rendered files unchanged). Through
  `make`: `make v2-report` with an ignored `v2/swhurl-v2` present prints `files: 6 changed` and no added file, and the
  same tree with a non-ignored stray file still reports it added — Git would carry that one.

## Feature flags are Go's, and the console's card asks it (8 November 2026)

- **Scope:** [§22](iteration-2-plan.md#22-feature-flags-in-go-the-overrides-adapter-and-the-consoles-card-approved-8-november-2026),
  approved: the console's Feature flags card moves to `swhurl-v2 flags`, and the one dependency v2 lacked — NATS's
  key-value store — becomes `adapters/nats`, an external-effect adapter the operator approved with the slice.
- **What changed:** `adapters/nats` is the protocol only: a signed CONNECT over the server's nonce, one request at a
  time on the console's inbox, `MSG`/`HMSG` with a status line, JetStream's `STREAM.INFO` listing, `MSG.GET` read and
  a write's acknowledgement, with `natstest.Contract` held to raw frames by a scripted server and to an in-memory
  fake. The kernel gained `DecodeUserSeed` and `Sign` beside the seed it already wrote, and `ConsoleInbox`,
  `FlagsBucket`, `FlagsStream`, `FlagsPrefix` and `FlagSubject` are exported where the users' permissions already
  stated them. `producer.Declarations` reads the image's `flags.json` with the rules `swhurl.yaml` already had.
  `orchestration/flags.go` states the card (declared flags in name order with their environment's value, then
  overrides of flags the image no longer declares; a tombstone is not an override; an override's age in whole days,
  stale at 14; an unreadable stored value leaves the declared value effective) and both writes (a set types the
  form's text before publishing, a clear writes the `DEL` tombstone). `swhurl-v2 flags` prints the rows or the
  `v2-flags` document and prints the card it read back after a write, and its declaration is the record's own
  `offers/flags.json`, not GitHub at the cluster's annotation. The console's app page and its form call it through
  the pinned bundle, so `console/flagstore.py` (237 lines) and `tests/test_flagstore.py` are deleted, the template
  reads v2's field names, and the console's flag tests script the binary and assert its words.
- **Offline:** `make check` passed (475 Python tests, four fewer than before, lint, `check-repo`, `check-apps`,
  `check-otel`, the code graph's 98 tests and `check-docs`), `make check-v2` passed (gofmt, vet, Go tests, 157
  rendered files unchanged, archtest layers, budgets and API) and `make test` ran every dry run. `api.txt` gained the
  kernel, adapter and orchestration names above, and both new packages are layer 1.
- **Live, in the console pod against the real broker:** `swhurl-v2 flags --records … --app demo-shop --env=prod`
  listed `shout = false` with no problem, and `--json` reported the declaration, `writable: true` and no override.
  Through the deployed console (an in-cluster request with the forward-auth header): the card rendered `shout`,
  `boolean`, declared `false`, no override, effective `false`; a **Set** of `true` answered 303, logged
  `[AUDIT] sam@swhurl.com flag demo-shop/prod shout = true`, the app logged
  `{"flag":"shout","value":true,"msg":"flag override set"}` without a restart, and the card then showed the override
  `set today`; a **Clear** logged `… shout cleared`, the app logged `flag override cleared`, and the card returned to
  the declared `false`. A value of `yes` was refused with `shout: choose true or false` and `gone` with
  `gone: demo-shop/prod runs an image that does not declare gone`, both a 400 page in v2's own words; the binary
  answered the same two refusals with exit 2, and `--clear 'Not A Flag'` with `not a flag name`.
- **Found live and fixed in the same change:** a JetStream answer arrives as `MSG <inbox> <sid> <size>`, with no
  reply-to, and the client was matching the reply-to field, so it discarded every answer and each read timed out
  while the rows still came from the declaration. The contract suite had emitted the permissive frame, so it could
  not see it; it emits the real one now. `a451d007`. The text card also said `set today ago`.
- **Not exercised live:** a throwaway instance of its own (this ran against `demo-shop/prod`, whose one flag was set
  and cleared in the same minute), an override at the 14-day mark, an override of a flag the image no longer
  declares, a malformed `flags.json`, and the card's no-NATS-key state.

## The console reads its apps from Go's inventory (8 November 2026)

- **Scope:** [§21](iteration-2-plan.md#21-the-apps-inventory-and-connections-in-go-approved-8-november-2026),
  approved: `swhurl-v2 status --all` carries an `inventory` block per instance and a `removing` list, and the console
  reads its rows from them instead of listing HelmReleases, namespaces and Ingresses itself.
- **What changed:** `swhurl-v2 status --all` is `v2-observations` version 2 (single status stays version 5). Each entry
  keeps its report and adds `inventory`: team, kind, exposure, port, hosts, cluster address, API address, artifact,
  database path, offers commit, egress port and grants, calls/allows/callers/publishes/subscriptions, and one row per
  connection with `role`, and `outcome` (`connected`, `waiting`, `refused`, or empty for a declaration with no
  counterpart) plus a `reason` code. Deleted with it: `console/records.py` (166 lines), `cluster.apps` and its four
  `kubectl` lists, `cluster.ingress_hosts`, the HelmRelease variable parsing behind them, and the app page's own
  `release.json` read. The Apps list compares staging with production by digest; the rows that said "connected in Git,
  not yet observed live" are gone, because the page's revision line states currentness once.
- **Offline:** `make check` passed (481 Python tests over 170 console ones, lint, `check-repo`, `check-apps`,
  `check-otel`, the code graph, `check-docs`) and `make check-v2` passed (gofmt, vet, Go tests, 157 rendered files
  unchanged, archtest budgets and API). The new Go tests pin every field and every row outcome, and the console's
  pinned scenarios became blocks.
- **Live, 10 instances:** `swhurl-v2 status --all --json` against the cluster and the real records reports 10
  instances, `removing: []`, and blocks that match the pages: `demo-orders/prod` is `web`, `authenticated-web`, port
  8080, host `demo-orders.homelab.swhurl.com`, team `demo`, egress port 30111 with the backups bucket granted;
  `demo-shopper/staging` is a `worker` with no host and one outgoing call; `demo-notifier/staging` subscribes to
  `demo-orders/created`, and `demo-orders/staging` shows it as a subscriber. Three runs of the binary took 919, 1001
  and 1059 ms.
- **Live, the pages** (in-cluster request with the forward-auth header, after the console image redeploy): `/apps`
  showed every app with its team, host and promotion pill, `/apps?view=map`, `/egress`, `/teams`,
  `/apps/demo-shop/staging` and `/apps/demo-orders/prod` rendered without an error page, and the project's
  `demo-orders.prod` page showed the backups bucket's `host:port` as a reaches row. Warm latency: `/apps` 622 ms,
  `/egress` 607 ms, the map 732 ms, an app page 662 ms; the first request after a rollout took 6.9 s (its caches
  cold), and the catalogue 4.2 s. `https://console.homelab.swhurl.com/apps` signed out is a 302 to Google's consent
  page.
- **Found live and fixed in the same change:** a `reaches` row keeps its host in `host`, which the console mapped to
  the event column only, so every grant rendered with an empty What column. `f20147db`.
- **Not exercised live:** a row that is `waiting` and one that is `removing` (both covered by Go's tests and the
  console's fixture, which states a pending call and a unit-and-release removal); signing in through Google itself,
  which the header-authenticated in-cluster read stands in for.

## The console has no merge gate (8 November 2026)

- **Scope:** [§20](iteration-2-plan.md#20-the-merge-gate-is-retired-approved-8-november-2026), approved: the merge gate
  is deleted rather than ported. Every console change kind had long been `gated=False` (the New app on 1 November, the
  teams and every `v2-*` kind on 2 November), so the gate's queue held no labelled branch and the Auto-merge workflow
  skipped every pull request that woke it.
- **What changed:** `tools/swhurl/console/merge.py` became `console/changes.py` (654 → 318 lines). Deleted: the merge
  engine and its constants, the v1 rule leftovers no caller reached (`recipients`, `new_app_records`, `check_events_key`,
  `settings_of`, `checked_host`, `team_commands`, `channel_commands`, `SCALE_FIELDS`), `judge` and the two `manual_*`
  stand-ins, `.github/workflows/auto-merge.yml`, the internal `console-merge` command, the console's label and comment
  plumbing (`AUTO_MERGE_LABEL`, `refusal()`, `PullRequest.labels`/`refused`/`auto`), `promotion.merge_mode`'s label
  branches, the "merges itself" and "Hold for manual review" wording, and the Activity branch that said the gate was
  checking a pull request. `Action` lost `gated`, `again`, `kind`, `read` and `rule`. The pull request body keeps one
  optional line, **Merge plan:** it <reason>., written only when a person must do something beyond merging it
  (`changes.encrypted_reason`: a changed `*.sops.yaml` needs its values set); `proposal.merge_plan` reads it back for
  Activity's row, and a change that needs nothing else has no line.
- **Offline:** `make check` passed (481 Python tests, lint, `check-repo`, `check-apps`, `check-otel`, the code graph and
  `check-docs`), and `make test` ran every dry run. The two broken links the change left were found by `check-repo`
  (a removed workflow and a renamed heading): `console.md`'s `## Auto-merge` is now `## Review and merge`, and its
  anchors moved with it in `README.md`, `apps.md`, `architecture.md`, `contributing.md`, `plan.md` and here.
- **Live:** the console's own write path, from a local `console --dev` with the console's GitHub token and a
  `swhurl-v2` on `PATH`. Opening a scale change on `swhurl-try-30/staging` (`memory=192`) created **#105** with no
  label, no comment, and no `Auto-merge` run among its workflow runs (the workflow's newest run anywhere is from
  before this commit); its job page said *Merge plan: you merge it on GitHub* and Activity said
  *Waiting for you: merge #105 on GitHub; then live in staging*. The pull request carried four files (the record, the
  derived HelmRelease, the allocation and `calls.json`), merged by hand as `c8421cdc`, and `make flux-reconcile` left
  the instance **healthy** at that revision with the deployment requesting **192Mi**. A second change (`memory=128`)
  merged the same way as **#106** (`3d2791b7`) returned it to 128Mi, healthy, so nothing is left scaled.
- **One copy fix, made false by §19:** `templates/egress.html` said v2 models no egress grant. It now says a grant is
  the instance record's `grants.egress`, written by `swhurl-v2 edit --set egress=<host>` and carried to the proxy by the
  render; a hand-made POST to `/apps/<app>/<env>/egress` answers with that command, and a schedule POST still says v2 has
  no schedule.
- **Not exercised live:** the pages behind browser sign-in (the deployed pod serves the same code, but the forms were
  driven through `--dev`), and `main`'s protection state, which is unchanged: unprotected, as the bots that push to it
  need.

## An instance's egress grants are its record's (8 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#19-egress-grants-an-instance-declares-approved-8-november-2026):
  an instance record's `grants.egress` states the hosts it may reach outside the cluster, `swhurl-v2 edit --set egress=`
  writes them in one normalised form, and the render carries them through the allocation into the proxy's
  configuration and the instance's annotation. No record declares a grant yet, so nothing on the cluster changed.
- **Offline:** `make check-v2` passed — `gofmt`, `go vet`, every Go test, and `check-rendered.sh` (157 files, 0 differ:
  the new field and the revision it takes part in change no rendered file, because a revision is a compilation input
  and not a manifest value). `archtest/api.txt` gained `kernel.EgressGrants`, `kernel.WithEgress`,
  `Grants.Egress` and `orchestration.Edition.AllocationStale`; no budget entry was added. New tests: the normalised
  form (lowercase, port implied, sorted), each refusal (not a host, a port outside range, granted twice, covered by a
  wildcard in either order), the record round trip and identity, an edit reporting `allocationStale`, a render carrying
  a declared grant to the allocation, the proxy's `dstdomain` ACLs, the annotation and the proxy variables, and no
  allocation for an instance that declares nothing. The instance revision of every record moved (`prod.json`
  `inst-sha256:3df1beaf…` → `inst-sha256:6f3f654a…`, verified independently in Python), so a `--expect` revision from
  before this commit is stale, as any record-shape change makes it.
- **Live:** `swhurl-try-30/staging`, granted one host and then cleared again. `swhurl-v2 edit --set egress=example.com`
  wrote the record (13 files, `allocationStale: true`, the note asking for the render); the render kept the instance's
  port **30109** and put the grant behind it — `acl swhurl-try-30-staging-443 dstdomain -n example.com` and its
  `http_access allow` in the proxy's configuration, the `platform.swhurl.com/egress` annotation and the proxy variables
  in the release, and the proxy port in the instance's policy. Committed as `183d574f`, pushed, `make flux-reconcile`:
  the proxy rolled on the ConfigMap's checksum and served the new configuration, the app pod rolled with
  `HTTPS_PROXY=http://egress.egress.svc.cluster.local:30109`, and from a `kubectl debug` container in that pod (the
  pod's own network, so its policy applied) `https://example.com` answered **200** while `https://example.org` failed
  with `curl: (56) CONNECT tunnel failed, response 403`. The proxy logged both:
  `granted=yes … host=example.com:443 status=200/TCP_TUNNEL` and
  `granted=- … host=example.org:443 status=403/TCP_DENIED`.
- **Cleared:** `edit --set egress=` then the render put the tree back — the allocation keeps port 30109 with no hosts in
  it, the ACL and allow line are gone from the proxy, the release's annotation and proxy variables are gone, and the
  compiled files are byte-identical to `ae62431c`. Committed as `02b43637` (rebased past the console image deploy
  `4da3ebe7`, which the two corrected console messages triggered), reconciled: the proxy rolled again and
  `make app-status APP=swhurl-try-30 ENV=staging` is healthy. `make verify-platform` passed.
- **Not exercised:** an app's own SDK or HTTP client using the proxy (the check passed `-x` to curl from a debug
  container), a wildcard grant live, the `granted=-` line read in ClickStack rather than the proxy pod's stdout, and a
  grant on an instance that had no allocation before it (30109 already existed with no hosts behind it).
- **Delivery:** the slice is `1982d519`; the grant and its revert are the two live-check commits above.

## The snapshot export leaves Python and v2's migration tools are retired (8 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#18-the-snapshot-export-and-the-migration-tools-are-retired-approved-8-november-2026):
  `make v2-snapshot`, `v2-users` and `v2-reloader` are gone with `tools/swhurl/v2snapshot.py` and its test, and
  `render` is now the only producer of the files derived from the records. The Deploy v2 bot runs `make v2-deploy` and
  then `make v2-render`. v2's `auth`, `users`, `reloader`, `resolve`, `egress`, `shadow`, `migrate` and `preview`
  commands are deleted, and with them the `legacy` and `shadow` packages and `orchestration.Migrate`.
- **Parity in a scratch worktree** at `7ac63363`, before the deletion: `make v2-deploy` left every staging instance
  unchanged; `make v2-users` and `make v2-reloader` afterwards and `make v2-render` afterwards both wrote nothing, and
  `platform/nats/users.json` (`b0a26ac4…`) and `platform/reloader/values.json` (`1d9460f0…`) were the same bytes. On a
  synthetic record change that adds a subscription, both routes wrote the same user list (`e07e0bf9…`); the render
  route also wrote `v2-records/calls.json`, the allocation and the compiled consumer, and moved the two documents'
  recorded revision from `6a549014…` to `7ac63363…`. A delivery cannot change those inputs — an image cannot add a
  secret, change a database or declare a subscription — so a Deploy v2 commit gains no such churn.
- **Offline:** `make check-v2` passed (`gofmt`, `go vet`, every Go test with the smaller `archtest/api.txt` and layer
  maps, and `check-rendered.sh`: 157 files, 0 differ); `make test` ran 481 tests; `make check-repo`, `make check-apps`,
  `make check-lint`, `make check-codegraph`, `make check-otel` (two deprecation warnings, no failure) and `bash -n`
  over `host/*.sh tests/fixtures/*.sh` passed. `bots.py`'s test proves the bot calls `make -s v2-render`.
- **Live:** Deploy v2 run
  [`42488012065`](https://github.com/samclement/swhurl-platform/actions/runs/42488012065) on `8be327e8` (a manual
  dispatch of the scheduled job) completed every step: the bot ran `make v2-deploy` and then `make -s v2-render`,
  which exited 0 and wrote nothing because the tree already matched the records, so it pushed no commit. The hourly
  schedule runs the same job. After the push, `make flux-reconcile` settled every unit and `make verify-platform`
  passed with no warning.
- **Not exercised live:** the scheduled trigger itself, which runs exactly the job the dispatch ran.
- **Delivery:** commit `8be327e8`.

## check-repo runs Go and validate.py is retired (8 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#17-check-repo-in-go-the-decisions-not-the-subprocesses-approved-8-november-2026)
  (reviewed and committed 8 November 2026): `swhurl-v2 check-repo` (pure `v2/checkrepo`, the new `adapters/manifests` decoder,
  `orchestration.CheckRepo` and `RenderPath`) decides; `make check-repo` is `v2/check-repo.sh`; `validate.py`,
  `tests/test_validate.py` and `apps/checks.py` are deleted, and the pinned `flux-schema` install leaves Validate,
  Render and auto-merge. Nothing on the cluster changed.
- **Parity on this tree:** the Python `make check-repo` and the Go one both passed with the same counts (relative links,
  21 shared units, 46 interface entries, 128 compiled files, 17 Secrets) and the same 32 render paths in the same
  order; for every path, `--rendered` printed byte for byte what `validate.py` substituted. The standing check took
  7.6 s (Python with `flux-schema`, about 20 s); `make check-repo SCHEMA=1` passed all 32 paths in 16.5 s.
- **Parity on faults**, one at a time in a scratch clone: a broken anchor, a unit missing from the Flux units table, an
  unlisted emitted name, an unencrypted Secret value, a `spec.path` escaping the repository and an unresolved `${...}`
  in a substituting unit each failed both and were named by both. An absent `BASE_DOMAIN` crashed `validate.py`
  (`KeyError`) and is named by Go. A misspelled `HelmRelease` field (`valuez`) now passes the standing check and fails
  `SCHEMA=1` (`/spec: additional properties 'valuez' not allowed`), as the contract decided. The read-only review
  injected four faults together (a broken anchor, a plaintext Secret, no `CERT_ISSUER`, `${BASE_DOMAINX}`): all
  seven problems were named in one run, which exited 1.
- **Delivery:** commit `276a3bd3`. Validate run 42470114210 passed all nine jobs on its fourth attempt, the new
  script in the manifests job from the first; the tooling job's first three attempts failed only on GitHub release
  downloads (`setup-uv` 504 twice, then `helm pull` of the ClickStack chart 502, the scheduled Deploy v2 run hitting
  the same 504 on `sops`). The console deploy pinned `src-e31eb1a4ffd45af3` (`09fd8d84`); `make flux-reconcile`
  succeeded and `make verify-platform` passed (84 OK, no warning), console and notify service on that image.
- **Not exercised:** the auto-merge gate running the new script (`auto-merge.yml` has no Go setup step, though it
  already ran `check-apps`, which builds `swhurl-v2`).

## ClickStack bootstrap runs Go (7 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#16-clickstack-bootstrap-in-go-approved-7-november-2026):
  `make clickstack-bootstrap` builds and runs `swhurl-v2 clickstack-bootstrap` with a private JSON kubeconfig;
  `tests/test_clickstack.py` and the bootstrap half of `tools/swhurl/clickstack.py` are deleted.
- **Live acceptance** (working tree before commit, against the live cluster): `DRY_RUN=true` and then a real run
  each printed `HyperDX API is ready`, `a team exists; registration is closed`, the admin's account found and `team
  ingestion key matches CLICKSTACK_INGESTION_KEY`, and exited 0 in about five seconds; neither wrote anything.
- **After the push** (`043bf835`): Validate deployed console image `src-2cbb3c74cca32644` (`7a4308df`); `make
  flux-reconcile` had every unit Ready at that revision and `make verify-platform` passed with no warning, the console
  check reporting the image built from the current tooling.
- **Not exercised live:** registration and setting a differing key, which need a fresh ClickStack or a changed key;
  the Go tests cover both against the contract fake and the real adapter's programs.

## The host heartbeat runs Go and its Python is retired (7 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#15-the-host-heartbeat-in-go-approved-7-november-2026), step 2
  (`c996613e`): `make notifications-heartbeat` builds and runs `swhurl-v2 notifications-heartbeat` with a private JSON
  kubeconfig, silently, `DRY_RUN=true` as `--dry-run` and `ARGS` passed on; `tools/swhurl/notifications/`,
  `tests/test_notification_heartbeat.py` and `tests/test_notice.py` are deleted. The operator reinstalled the timer
  first (`make host-heartbeat`); the installed unit's `PATH` includes `/usr/local/go/bin`.
- **Live acceptance:** scheduled runs at 20:21, 20:26, 20:31 and 20:36 UTC logged `Heartbeat for notification
  checker: fresh` from logger `notifications-heartbeat` and the service's result was `success` (the timer runs this
  checkout's working tree, so it ran Go from when the recipe was edited, before the push); no error line since. The
  real state file still reads no incident, unchanged. A dry run planned nothing, and `ARGS="--max-age 1s"` with
  `DRY_RUN=true` planned `notification checker stale (priority 4)`. With the operator's approval, one real pass with
  `--max-age 1s` and a throwaway `--state` sent `notification checker stale` (state saved, mode 0600) and the next
  sent `notification checker recovered` (state cleared); ntfy accepted both. After Validate deployed the console
  image (`af0f11dc`) and `make flux-reconcile`, `make verify-platform` passed with no warning.
- **Test harness fix:** `tests/test_commands.py`'s fake exec now stops like a real one; before, `make()` went on to
  run the command in-process after the fake returned. While finding this, one test run started the real
  `flux-install` path in-process before it was killed; the Flux deployments' generations, the `flux` field manager's
  timestamps and the controller pods were unchanged, and `make verify-platform` passed.
- **Not exercised:** the hourly reminder live (covered by Go tests), and a phone display check by the operator.

## The host heartbeat in Go, offline (7 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#15-the-host-heartbeat-in-go-approved-7-november-2026),
  offline step 1: the pure `heartbeat` package, `adapters/hoststate` with its fake and contract suite,
  `orchestration.NotificationsHeartbeat` and `swhurl-v2 notifications-heartbeat`, and `/usr/local/go/bin` on the
  heartbeat unit's `PATH` in its template. **Nothing live:** the timer still runs the Python through `make
  notifications-heartbeat`; the installed unit is unchanged until the operator reinstalls it; nothing was pushed or
  run against the cluster or ntfy.
- **Offline evidence:** 35 new Go tests (12 pure, 6 adapter and fake, 11 use case, 6 command); all 13 Python
  heartbeat cases and the heartbeat's use of the notice tests are [mapped](../v2/notifications/rules/heartbeat/testdata/README.md).
  Three state files written by Python's own `save_state` round-trip byte for byte, and the live state file has the
  shape of one of them. `make check-v2` and `make check` pass.
- **Review:** an independent read-only review found nothing blocking; it confirmed Go-written files read back in
  Python's `read_state`, so a reverted cutover continues from Go's file. Fixed from its P2s: the destination's
  Secret names are the package's existing constants; a use-case test now proves a reminder keeps the incident's
  start; two unlisted differences (an address that is not an HTTPS topic, missing parent directories made 0700)
  are in the case map. Carried to the cutover: the recipe stays silent and maps `DRY_RUN=true` to `--dry-run`.
- **Not exercised:** a real CronJob read with the host kubeconfig, a real ntfy post, and the systemd run with Go
  on `PATH`; the cutover's acceptance is that gate.

## The dashboard reconciler's Python is retired (7 November 2026)

- **Scope:** step 3 of [the approved slice](iteration-2-plan.md#14-the-dashboard-reconciler-in-go-approved-7-november-2026):
  `tools/swhurl/dashboards.py`, `app_alerts.py`, `clickstack_ntfy.py`, `tests/test_dashboards.py` and
  `tests/test_clickstack_ntfy.py` are deleted. The console's link reader (`dashboard_urls` in
  `console/context.py`) reads `console/app-dashboards` itself, by the job's rule (an app name and an ObjectId), so the
  console no longer imports the dashboard job and the v1 model has one importer fewer. The job's manifest and
  Secret RBAC checks moved to `tests/test_images.py`; the 40 behaviour cases stay [mapped to Go](../v2/dashboards/testdata/README.md#all-40-python-cases).
- **Offline evidence:** `make test` 533 tests (572 before: 40 deleted, 1 moved in), the console's dashboard-link
  test unchanged and passing; `make check`.
- **Live:** `5c9c9195` built console image `src-51ea9009ad2cc8b0` (`c8c779bf`); after reconciling, the console and the
  CronJob run it, and the 19:08 UTC scheduled pass succeeded on it with no writes. The moved reader, run against
  the live record with the operator's kubeconfig, links all six apps. `make verify-platform` passed with no warnings.
  Not exercised: the reader inside a signed-in console page (the unchanged console test covers its markup).

## The dashboard reconciler switches to Go (7 November 2026)

- **Scope:** step 2 of [the approved slice](iteration-2-plan.md#14-the-dashboard-reconciler-in-go-approved-7-november-2026):
  the `console-dashboards` CronJob runs `timeout 50 swhurl-v2 clickstack-dashboards --cluster --in-cluster` and
  `make clickstack-dashboards` runs the Go command against `v2-records`. `dashboards.py`, `app_alerts.py` and
  `clickstack_ntfy.py` stay until the retirement step; nothing runs them on a schedule or from `make`.
- **Live dry run before the switch:** `swhurl-v2 clickstack-dashboards --dry-run` with the operator's kubeconfig,
  both `--cluster` and `--records v2-records`, exited 0 with identical plans: both reserved webhooks, all six app
  dashboards (`demo-notifier`, `demo-orders`, `demo-shop`, `demo-shopper`, `swhurl-try-10`, `swhurl-try-30`) up to
  date, six apps with their default alerts. A dry run skips the record, so the live `console/app-dashboards`
  record was read and passed through `dashboards.Record` in a throwaway test: identical bytes, six entries.
  `DRY_RUN=true make clickstack-dashboards` gave the same plan.
- **The job's account:** `kubectl auth can-i --as system:serviceaccount:console:dashboard-sync` allows every request
  the Go pass makes (HelmRelease and Namespace list, the four named Secrets, the `clickstack-app` Deployment, pod
  list and exec in `observability`, get and patch of the record) and refuses exec in `console`. No RBAC change.
- **Image:** the offline commit `3d42b1d0` gave console image `src-77d032b5f13aa857` (`40b517b9`), which carries the
  subcommand; Validate passed.
- **Live:** after `e93fd47e` reconciled, the CronJob ran the Go command on `src-77d032b5f13aa857`: scheduled passes
  at 13:45, 13:46 and 13:47 UTC succeeded and wrote nothing (every webhook and dashboard up to date, six apps'
  alerts kept), and the record stayed byte-identical. Validate then pinned `src-2fd4681baa7a3214` (`8ef24823`);
  the CronJob kept scheduling through that Helm update, and its 13:50 pass succeeded. `make verify-platform` passed
  with no warnings, its dashboard check included.
- **Not exercised:** a Go pass that writes (a new or removed app, a repaired webhook); the first real app change
  shows it. The retirement step (delete the three Python modules and their tests) is next.

## The dashboard reconciler in Go, offline (7 November 2026)

- **Scope:** [the approved slice](iteration-2-plan.md#14-the-dashboard-reconciler-in-go-approved-7-november-2026),
  offline step 1: the pure `dashboards` package, `adapters/clickstack` with its fake and contract suite,
  `kube.Data.GetSecret`, `orchestration.SyncDashboards` and `swhurl-v2 clickstack-dashboards`. **Nothing live:**
  the CronJob and `make clickstack-dashboards` still run the Python job; nothing was applied, pushed or run
  against the cluster or HyperDX.
- **Offline evidence:** 52 new Go tests (24 pure, 6 adapter and contract, 19 use case, 3 command) and the
  named Secret GET in the kube data contract; every one of the 40 Python cases is
  [mapped](../v2/dashboards/testdata/README.md#all-40-python-cases). Python-produced goldens pin the web and worker
  definitions and both webhooks byte for byte, so cutover rewrites neither. `make check-v2` passes, and `make
  check` passes (572 Python tests, 98 codegraph tests) once this entry and the commit exist.
- **Review:** an independent read-only review accepted the slice with one P1: a failed webhook update was reported
  as done. Fixed, with the report checked in the test. Also fixed from its P2s: discovery reads values only of app
  releases and checks `service` before `cronjob`, as Python did; an app's dashboard listed without tiles stops the
  alert plan instead of deleting its alerts; the exec failure's reason reaches the error; the fake gives tiles fresh
  ids on every write, and a new test proves alerts on a dashboard created or rebuilt in the same pass name its new
  tiles; the records mode is an explicit option. Not changed: duplicate alerts are found after the dashboard writes,
  as in Python, because the alerts are listed again after those writes anyway; the invalid email or URI cases rely
  on HyperDX finding no access key.
- **Not exercised:** a real HyperDX answer, the real exec into ClickStack's pods, and the job's RBAC for the
  requests after the first exec. The cutover's live dry run is that gate.

## Notification checker lifecycle acceptance and Python retirement (7 November 2026)

- **Scope and confirmation:** the operator approved installing/removing only the existing no-data
  `smoke-worker-staging` Helm fixture, then retiring the checker Python after readback. The standard
  `live-test-app-template` was not run because it also creates web and database fixtures. The existing
  `fixture_unit` helper pointed only the worker unit at its pushed Git fixture; existing apps and data
  were untouched. Namespace/unit absence was checked before creation; matching UIDs, app labels and
  zero PVCs were checked before removal. The worker reached Ready and its unit and namespace are gone.
- **Readback, not just HTTP acceptance:** the platform topic and demo team's `platform` channel are
  distinct destinations. Each contained the fixture's notice; the notify service logged acceptance
  for exactly one channel and delivery to `platform` for both actions. No address or Secret value was
  printed or saved with the evidence.

  | Notice | Platform readback (UTC, message ID) | Team readback (UTC, message ID) |
  | --- | --- | --- |
  | `smoke-worker/staging deployed` | 09:40:01, `SIMKUYE81tig` | 09:40:02, `KeU2xdAz42m0` |
  | `smoke-worker/staging uninstalled` | 09:41:02, `jD9Y8eE1C4Om` | 09:41:02, `YN394xmC7VZA` |

- **State continuity:** after removal, version 1 and the original `started` were preserved, with zero
  pending notices. This test did not encounter the possible namespace-removal race: both team copies
  were actually delivered and read back. It proves topic availability, not display on a subscriber's phone;
  rollback and timed unhealthy/recovery delivery remain separate live exercises.
- **Retirement:** removed the Python check/main entry point, evaluator, state and delivery modules,
  checker-only forwarding and 700-line checker test file. The Make entry already invokes Go and the
  command catalogue already has no Python `run` function. Shared `notice.py` and `errors.py` remain for
  the heartbeat/dashboard importers. Go retains the 139 frozen evaluations, the 42-case coverage map
  (two intentional scheduled-job omissions), wiring, decoding and effect/failure/restart tests.
- **Verification before deletion:** 95 focused Python tests passed; Go `incident`, `orchestration`,
  `adapters/notifysvc` and `cmd/swhurl-v2` passed. Retirement adds an absence regression and removes the
  manifest-policy test's dependency on the retired state module. Post-change `make check` passed 572 Python
  tests, 98 codegraph tests and 32 schema-validation entrypoints; `make check-v2`, focused tests,
  shell syntax and `git diff --check` passed. Independent read-only review found no code/retirement
  blockers, accounted for every legacy case, and independently passed 40 Python tests plus the four
  focused Go packages. Production Python is **net −621 lines**; the 700-line checker test file is
  replaced by the retained Go coverage and a 14-line absence regression.
- **Delivered:** retirement `7e4f3086`; [Validate run 42361753469](https://github.com/samclement/swhurl-platform/actions/runs/42361753469)
  passed all nine jobs and bot pin `94744ce5` deployed `src-ee9b79701ca915b4` to both console and notify.
  `make flux-reconcile` reconciled all 31 units. Both Deployments rolled out; scheduled Go Job
  `console-notifications-29900759` succeeded on the new image at 09:59 UTC, delivering `console deployed`
  with 12 remembered identities, zero pending notices, version 1 and the original start time intact.
  The twelfth identity is the removed fixture, retained for the normal history window.
- **Post-deploy verification:** `make verify-platform` passed **84 OK, no warnings or failures**;
  `make app-status APP=<app> ENV=<env>` reported all ten record-backed instances healthy at `94744ce5`.
  An initial invocation without the required APP/ENV was refused before reading status; every instance
  was then checked with explicit arguments. `make notifications-check` completed its Go dry run with
  12 identities and zero pending notices. An import check inside the running console image confirmed
  the retired checker exports/modules/forwarder are absent and shared notice/heartbeat imports work.
  The fixture unit and namespace remain absent.
- **Next gate:** scope and approve the dashboard reconciler's Go slice; the heartbeat and console remain
  separate Python retirements. `docs/v2-status.md` now marks the checker done and removes it from the
  remaining Python row. No real credential rotation, repository creation, stored-data deletion or
  change under `flux-system` was made.

## Notification checker scheduled in Go (7 November 2026)

- **Scope:** [the approved checker contract](iteration-2-plan.md#13-the-notification-checker-in-go-approved-7-november-2026),
  Go implementation, retained-behaviour tests, independent review and scheduled cutover. The state document and delivery
  wire contracts stay version 1; the unsupported scheduled-job path and DaemonSet discovery are intentionally omitted.
- **Boundaries:** named ConfigMap GET and key patch preserve existing state RBAC; lifecycle Events use field selectors;
  a new notify-service HTTP adapter carries team copies. Failed copies must remain in every saved checkpoint.
- **Discovery correction:** current app units use `./v2-apps/instances/<app>/<env>`, a root absent from Python's
  `Instance.of_path`. Go includes that root rather than reproducing the omission. Cutover acceptance must account
  for newly discovered apps, not claim that Python had already observed them.
- **Offline evidence:** the Go implementation is present with a 42-case map (40 retained cases, two scheduled-job
  cases omitted), 139 frozen Python evaluations and Python-produced version-1 round-trip fixtures
  ([fixture contract](../v2/notifications/rules/incident/testdata/README.md)). After the review fix, `make check-v2`, `make check`
  (612 Python tests, 98 codegraph tests, 32 schema-validation entrypoints), focused tests, `git diff --check` and
  139 Python→Go→Python persisted-state/resume comparisons passed. All 157 generated files are unchanged.
  The parent reran `make check-v2` and `make check-docs` successfully; shell syntax checks also passed.
- **Review:** independent read-only review found and then verified the correction of a P1 decoder gap: missing
  notice fields and wrongly typed incident fields now stop immediately after the state GET, before snapshot reads,
  writes or sends. Unknown extensions remain intact. Two synthetic sparse notices in captures 80 and 135 were
  completed with valid notice fields; every original field and the other 137 captures are unchanged. The final
  review accepts offline step 1 with no blocking findings. The fixture is Python-produced, not a live-state export.
- **Cutover approved:** the operator confirmed step 2 on 7 November. Go decoded the actual live version-1
  document (3,964 bytes, 11 identities, no pending or seen keys) and completed a real API dry run with 11
  identities and zero notices to send. Its original `started` is `1791016404.8226876`. This read-only preflight
  did not save state or send a notification. `make notifications-check` also completed its Go dry run with
  11 identities and zero pending notices.
- **Image-first delivery:** pushed offline implementation `cb3e08e7`; Validate run 42356260006 passed all nine
  jobs and bot pin `49d769dd` deployed `src-f9f01a19ed9c3419`. The console is `1/1 Running`; its binary advertises
  `notifications-check`; the CronJob was still completing Python passes before the switch, avoiding an old image
  receiving an unknown Go command.
- **Live cutover:** `36e7a4f2` selects `[timeout, "50", swhurl-v2, notifications-check, --in-cluster]` and removes
  DaemonSet/CronJob discovery permissions. Validate run 42356764702 passed all nine jobs; bot pin `c46ce811`
  deployed `src-b47505268a6f9380`. `make flux-reconcile` succeeded and the console is `1/1 Running`.
- **Scheduled continuation:** Jobs `console-notifications-29900686` and `-29900687` completed real Go passes,
  each with 11 remembered identities and zero pending notices. The first delivered one notice; the next delivered
  none. The state kept version 1 and its original `started`, with two seen keys and a success six seconds old.
  On the final image, Job `console-notifications-29900689` also completed and delivered `console deployed`, with
  zero pending notices. These sends prove transport acceptance, not subscriber readback or app-team forwarding.
- **Live permissions:** the account can list the required collections and get/patch its named ConfigMap, but
  cannot list Secrets, DaemonSets or CronJobs. Scheduled success exercised those real permissions, not just an
  impersonated authorization check.
- **Verification:** `make verify-platform` passed with **84 OK, no warnings and no failures**;
  `make app-status APP=demo-shop ENV=staging` reported healthy at `c46ce811`. The Go Make preview completed with
  11 identities and zero pending notices. Cutover tests passed `make check` (613 Python tests, 98 codegraph tests),
  `make check-v2`, shell syntax and whitespace checks; independent wiring review found no blockers.
- **Acceptance-plan gap:** `make live-test-lifecycle` uses a raw Deployment/PVC outside discoverable app roots;
  it cannot prove Helm lifecycle notices. The no-data worker fixture is a separate confirm-first live action.
- **Next gate:** confirmation to install/remove only the existing no-data worker Helm fixture for deployed and
  uninstalled platform-notice and team-copy readback. No such fixture was created or deleted in this cutover.
  Python sources/tests remain available pending that acceptance; they have not been retired.

## Every platform check is Go (7 November 2026)

- **Scope:** slice 4, the last of [the approved verify retirement](iteration-2-plan.md#slice-the-rest-of-verify-platform-approved-6-november-2026).
  All twenty-four `verify-platform` groups are `swhurl-v2 verify --scope platform`; `tools/swhurl/verify.py`, its
  internal `verify-run`, `tools/swhurl/notifications/checks.py` and `tests/test_verify.py` are deleted, and
  `make verify-platform` runs the binary itself. `platform_checks.py` stays: the console reads the report with it.
- **Host facts as data:** the recipe writes `systemctl show --timestamp=unix` for the heartbeat timer and service to
  a file the binary parses; Go decides every verdict with Python's wording (not supplied, unreadable, inactive
  timer, failed run, unreadable timestamp, older than 15 minutes, clock skew over a minute). A systemctl failure
  truncates the file to empty, which reads as "cannot read the host notification heartbeat", never as a fresh run.
- **One Flux source:** `clusters/home/flux-system/install/flux.json` states the release, the extra and removed
  components and the controller arguments, read by `make flux-install` and by `flux-controllers`. A Python test
  pins its arguments to the kustomize patches, so the install and the check cannot drift. The catalogue is the
  single source of each group's name, section, "Passes when" and "Reads"; Go tests compare the operations page
  row for row and the real report in order.
- **Review fix, deployed and proven:** independent review found that reading `flux.json` at import time broke the
  console, whose image ships no checkout and whose `apps/state.py` imports `WAITING_REASONS` from `swhurl.flux`.
  The read is now lazy. The console deploy from this push built `src-a662394ab0e65bf3`, the pod reached
  `1/1 Running` and `/healthz` answered 200 — the path that would have crash-looped was exercised.
- **Also restored from the deleted Python:** its only tests of `validate.check_config` (the SOPS-Secret and settings
  rules `make check-repo` enforces) and the system-interpreter import guard now live in `tests/test_validate.py`;
  the text report keeps the closing "Validation passed." line.
- **Delivery:** commits `34b920fe` and `1f227771`; Validate run 42321076120 passed all nine jobs including the
  console deploy; `make flux-reconcile` succeeded with `platform-console` Ready; the console runs
  `src-a662394ab0e65bf3`, matching this checkout's content tag, and the fresh checker Jobs completed on that image.
  `demo-shop/staging` reads healthy at `9938f91a`.
- **Live comparison:** `make verify-platform` printed **24 sections, 83 OK, zero warnings and one `[BAD]`** — the
  pre-existing ClickHouse failed-merge fault (1 in that hour, `default.otel_logs`), so it exits 2. Flux Controllers
  reported all five controllers at v2.8.1 with kustomize-controller's Git settings, and Notification heartbeat
  reported the active timer with a fresh success. The merge fault is reported, not fixed here.
- **Not exercised:** `make flux-install` against a real `flux` CLI reading the new `flux.json`; it is covered
  offline by `tests/test_flux.py` and a real `kustomize` render of the install folder.

## Pod-query platform checks move to Go (6 November 2026)

- **Scope:** slice 3 of [the approved verify retirement](iteration-2-plan.md#slice-the-rest-of-verify-platform-approved-6-november-2026).
  `runtime-secrets`, `ingestion-key`, `registration` and `retention` are Go groups, retaining both ingestion
  headings as approved. Platform scope has twenty-two groups; only Flux controllers and the host heartbeat
  remain Python. The console's six default cluster groups remain unchanged.
- **Boundary:** a separate Kubernetes Executor uses the API server's WebSocket v5 protocol with the existing
  credential, masked frames, bounded output and cancellation. Reader still cannot execute or read Secrets.
  The fixed Mongo query gets its connection URI only on stdin; reports retain presence/equality/error facts,
  never key bytes, URI, raw output or stderr. Registration selects a ready, nonterminating app pod from its
  installed Deployment's selector. Retention keeps the existing three SELECT queries independent and reads the
  MongoDB PVC/PV reclaim policy. Live metadata confirmed the ClickHouse container is `clickhouse-server`.
- **Retirement and tests:** Python's three verifier routines and verify-only helpers are removed; shared Mongo,
  HyperDX, ClickHouse, bootstrap and recovery helpers stay. Go tables retain their failure cases; real TLS
  upgrade tests and a shared real/fake contract cover protocol behavior, stdin, exit status, output limits,
  cancellation and credential-safe diagnostics. New public APIs are the Executor and narrow read facts/inputs;
  no dependency, budget exception or guardrail weakening was added. The retained system-log query checks TTL
  presence, not duration; its “7 days” message is not a duration measurement.
- **Validation:** parent `make check-v2` and `make check` passed (628 Python and 98 codegraph tests; docs zero
  errors/warnings); host/fixture Bash syntax and `git diff --check` passed. An earlier notify timeout-test
  failure did not reproduce in ten focused reruns; no notify code/test or timing threshold was changed.
- **Local live comparison:** before and after both returned 83 OK, zero warnings and one retention BAD
  (29 then 24 failed ClickHouse merges in the last hour). All migrated verdicts/messages agree apart from that
  existing merge count; backup ages and the approved intermediate section order also differ. This is not a
  fully healthy-platform claim. No database writes, RBAC/credential changes or live resource mutations were made.
- **Review findings fixed:** independent review found two fail-open gaps. A syntactically valid error Close
  (1002, 1008, 1011, …) after a success status now fails the run, with 1000/1001 and no code still orderly; and a
  101 that selects a WebSocket extension this client never offered is refused. Both have real-TLS regression
  tests. No baseline, dependency or guardrail changed.
- **Delivery:** commit `3f959d9f`, rebased over the Deploy workflow's `demo-notifier` commit and pushed as `main`.
  Validate run 42300927175 passed all nine jobs (tooling, policy, templates, OTel, manifests/docs), including the
  console deploy; the console and notify service now run `src-df394ce2e9e9a51a`, built from this tooling and
  `[OK]` in the Console check. `make flux-reconcile` succeeded and `demo-shop/staging` reads healthy at
  `bc25a9f9`. The post-deploy `make verify-platform` returned **83 OK, zero warnings and one `[BAD]`**: the same
  pre-existing ClickHouse merge failures (16 in that hour, `default.otel_metrics_histogram`), so it exits 2.
  That is an existing live fault reported, not a migration failure, and it is not fixed here.
  The first Validate run failed only because this page still said the slice was uncommitted; `13393cf5`
  corrected the status line the registry compares.

## GitHub platform checks move to Go (6 November 2026)

- **Scope:** slice 2 of [the approved verify retirement](iteration-2-plan.md#slice-the-rest-of-verify-platform-approved-6-november-2026).
  `push-webhook`, `image-webhooks` and `console-token` are Go's; platform scope now has eighteen checks and
  five remain Python. The default cluster scope is unchanged and reads neither Secrets nor GitHub.
- **Inputs and boundaries:** webhook settings come from the installed `platform-settings` ConfigMap and the
  GitRepository named by the profile, as approved. App repositories come from staging release records; the
  operator token lists hooks and the two console tokens are checked separately against the platform repository.
  The new GitHub adapter is read-only, fixed to `api.github.com`, refuses redirects, bounds response size/time
  and pagination, and discards partial results on failure. It retains no webhook secret/path in observation
  evidence, reports no raw response body, and accepts only standard HTTP reason text as a delivery message.
  Host matching is exact rather than substring-based. Missing operator credentials are BAD; a denied listing
  warns; failed Secret reads are BAD, distinct from an absent optional repository token.
- **Retirement and tests:** Python's three checks and `console/checks.py` are deleted; shared app-hooks logic
  stays. Go pure tables, real/fake adapter contracts and use-case/CLI tests retain their cases and cover
  malformed/oversized responses, pagination, redirects, hostile hosts, expiry boundaries and credential absence.
  An additional regression keeps whitespace-only credentials missing in the CLI and real/fake adapter alike.
  Exported API changes add the GitHub read port, its narrow facts and platform-scope inputs; no dependency,
  budget exception or guardrail weakening was added. Independent read-only review found no issues.
- **Local live comparison:** before and after the port both returned 83 OK, zero warnings and one BAD from the
  unchanged ClickHouse retention check (31 then 33 failed merges in the last hour). The three migrated live
  sections are identical; other differences are elapsed backup ages. This is not a fully healthy-platform claim.
- **Offline validation:** parent runs of `make check-v2` and `make check` passed, including after the whitespace
  regression fix (630 Python and 98 codegraph tests; docs zero errors/warnings). Host/fixture Bash syntax and
  `git diff --check` passed.
- **Delivered:** `7164b03f` passed Validate run `42289777045`; `ef9d5ee4` pinned image
  `src-0c69d900750f1c70`. Flux reconciliation and both console/notify rollouts succeeded; both have one ready
  replica. Post-deployment `make verify-platform` returned 83 OK, zero warnings and one existing retention BAD
  (28 failed ClickHouse merges in the last hour). All eighteen Go checks passed, both scheduled console checks
  had succeeded within five minutes, and `make app-status APP=demo-shop ENV=staging` was healthy. Public console
  HTTP/HTTPS returned 301/302 signed out. A real signed-in browser session was not exercised for this slice.
  No credentials, webhook configuration or rollout strategy changed.

## Nine more platform checks move to Go (6 November 2026)

- **Scope:** slice 1 of [the approved verify retirement](iteration-2-plan.md#slice-the-rest-of-verify-platform-approved-6-november-2026).
  `swhurl-v2 verify --scope platform` adds image automation, isolation, signing keys, events, egress,
  notification channels, MongoDB and SQLite backup freshness, and console image/job-record checks to the six
  cluster checks. The console keeps the unchanged default cluster scope; eight checks remain Python.
- **Boundaries:** the kube adapter gains ImagePolicy, StatefulSet, Stream and Consumer reads and a separate
  issuer/JWKS port. Secrets remain outside `Reader`; channel checks use the notify service's labelled Secrets.
  The MongoDB backup location is the live CronJob's; a complete archive needs its sibling metadata by name.
  `images/content-tag.sh` supplies the same content tags as the former CI expressions for both images, and
  `make verify-platform` exports the operator's AWS credentials as `restore-sqlite` does.
- **Local live comparison:** the saved pre-change run and the new run both returned 78 OK, five warnings for
  staging records behind the registry, and one BAD from the unchanged Python retention check. That check counted
  17 failed ClickHouse merges before the change and 25 in the later hour; it is an existing live fault, not a
  passing platform run. The moved checks agree apart from elapsed backup age and the documented ordering change.
  No cluster resource, credential, database, backup location or Flux installation was changed by these checks.
- **Offline verification:** `make check-v2` passed, including the new adapter real/fake contracts, pure decision
  tables and CLI/use-case tests. `make check` passed (634 Python and 98 codegraph tests, docs zero errors/warnings);
  host/fixture/new-script Bash syntax and `git diff --check` passed. Independent read-only review found no issues.
  Added regressions reject non-finite/overflowing backup ages and prove a missing Git input stops content-tag
  generation without printing a partial tag. Both image tags equal the previous inline CI computation.
- **Delivered:** `e7f5dadf` passed all nine Validate jobs in run `42282142672`; `93e37f44` pinned image
  `src-2f1fd168b247a7c2`. Flux reconciliation succeeded, the console HelmRelease reached Ready, and the notify
  service runs the same image. Both scheduled console checks succeeded within five minutes on the new image.
  Post-delivery `make verify-platform` returned 83 OK, zero warnings and one BAD: the existing retention check
  counted 33 failed ClickHouse merges in the last hour. All fifteen Go checks passed; `make app-status
  APP=demo-shop ENV=staging` reported healthy. This is not a fully healthy-platform claim.
- **Console outage during deployment:** the operator saw “no available server” while the existing `Recreate`
  strategy had no ready backend. Events showed roughly 110 seconds from the old console's termination request to
  creation of its replacement. Concurrent console CronJobs spent about 105 seconds pulling the new image; the
  replacement console's own pull took 2.6 seconds. The relative contribution of graceful shutdown versus image
  availability to the gap was not isolated. The new console started at 19:48:57 UTC, its probes returned 200 and
  its service endpoint became ready. Its direct homepage
  returned 401 without identity, direct health returned 200, and public HTTP/HTTPS returned 301/302 signed out.
  The operator confirmed browser recovery. No manual cluster patch or rollout-strategy change was made;
  overlap safety for background jobs has not been evaluated. Allow for this deployment gap in subsequent slices.

## ClickHouse merge rewrites (2 November 2026)

- **Stuck merge, 7 November 2026:** `system.metric_log` retried one merge every 0.4 s from 6 November 13:05:40,
  failing with `Code: 241` at progress 0 (partition `20261030`, four parts, 27.87 MiB, `Regular` plus `Horizontal`,
  memory climbing past 2.5 GiB): 9,000 errors an hour, 53,836 `MEMORY_LIMIT_EXCEEDED` since the server started, and
  85 queries killed with `241` in 24 hours (HyperDX's own dashboard reads; two of this session's diagnostic queries
  also died). Two other merges and `text_log` flushes failed the same way, and partitions 12 to 14 days old were
  still present because their TTL could not run. The same task had failed 10 to 12 times an hour since 1 November,
  before both the 30 s and 60 s flush changes; what turned the retry into a loop at 13:05 is unknown, and no commit
  matches it. Each day's part is under the 10 MiB `min_bytes_for_wide_part`, so it is Compact and merges
  horizontally over all columns.
- **Fix, applied by hand and then in Git:** `SYSTEM STOP MERGES system.metric_log` stopped the loop (0 errors in the
  next 20 s), and `ALTER TABLE … DROP PARTITION ID '20261030'` removed the stuck parts, whose rows had passed the
  7-day TTL a day earlier (86,400 rows); tracked memory fell from 3.6 GiB to 442 MiB and CPU from 645m to 340m. The
  seven other expired partitions of the renamed table (`20261024` to `20261031`, 590k rows) were dropped the same
  way, with its merges stopped.
- **The Wide-part attempt failed and was reverted (`db6e4b29`, reverted next):** applying
  `min_bytes_for_wide_part = 0` made the operator recreate `metric_log` (the old one became `metric_log_0`, so
  HyperDX's own metrics start again from empty) and the loop moved to the renamed table until its merges were
  stopped. The real effect was worse: a Wide part allocates a compression buffer per column, so every 60-row flush
  of the 1,350-column table asked for 3.6 GiB, failed with `241`, and `metric_log` took no row at all for six hours
  while its buffer grew past 21,600 entries. The setting is reverted and the parts stay Compact; the memory limit is
  the remaining lever.
- **Headroom, then cleanup:** the ClickHouse limit is now 8Gi (a 7.2 GiB accounting cap; request unchanged at 2Gi)
  with `mark_cache_size` capped at 2 GiB, so the cache cannot take the room the merges need. `metric_log_0`
  (520,846 rows) and the empty `metric_log_1` were dropped, leaving one `metric_log` that was still accepting rows
  (842 in seven minutes).
- **8Gi live (`9f12c4fc`):** ClickHouse restarted at 07:01:51 UTC with the 8Gi limit; it reports
  `max_server_memory_usage` 7.2 GiB and `mark_cache_size` 2 GiB, and the node's memory requests stayed at 20% while
  its limits rose from 52% to 64%. In the 24 minutes after: no `241`, tracked memory 314 to 336 MiB, CPU 73m,
  `metric_log` grew to 2,344 rows, every ClickStack pod running, and `make verify-platform` passed (84 OK, no
  warning). The one error logged was unrelated (below).
- **A failed login every four hours, an upstream bug:** ClickHouse logs `AUTHENTICATION_FAILED` for `app` from the
  HyperDX pod at :14:33 every 4 hours (about 12 lines a day since at least 1 November). It is HyperDX's usage-stats
  task (`tasks/usageStats.js`, `setInterval` 4h, on because `USAGE_STATS_ENABLED` is `true`): it reads the saved
  connections with a plain `find()`, and the connection model declares `password` with `select: false`, so the task
  logs in without one. The one saved connection (`Local ClickHouse`, user `app`) holds the live password, compared by
  SHA-256 against `clickstack-runtime-inputs`, and HyperDX's own queries succeed. Harmless; nothing changed.
- **After the revert (`51cb9529`):** ClickHouse restarted at 06:45:57 UTC, `metric_log` took 181 rows in its first
  three minutes, `min_bytes_for_wide_part` reads the default 10 MiB again, and five minutes of one-second samples
  showed no `241`, tracked memory steady near 390 MiB (from 3.6 GiB) and CPU at 61m (from 645m). Each config change
  recreated the table again, so the leftovers are `metric_log_0` (520,846 rows, 138 MiB, no longer written) and
  `metric_log_1` (empty); nothing reads either. `make verify-platform` passed with 84 OK and no warning.

- **Cause, read-only on `system.part_log`, `system.parts` and `system.metric_log`:** ClickHouse used 0.2 to 0.6
  cores an hour over 48 hours (1-second peaks 2.5 to 3.5 of 4), following merge time; HyperDX's selects used about
  50 CPU-seconds a day and insert flushes about 1,100. Each metrics table's daily partition held 2 to 9 parts, and
  every ~30 s the merge selector rewrote the day's largest part (`otel_metrics_sum` `20261102_481037_*`, levels 463
  to 487 in 12 minutes, 1.05M to 1.10M rows, about 5 s each) together with ~5 new parts of 15 to 1,500 rows: its
  fixed cost per part (5 MiB) outweighs these ~1 MiB compressed parts, so any 5 or 6 qualify. New parts follow the
  collector's 5 s batch timeout (about 13,000 a day per metrics table; async insert's 200 ms window does not
  combine them). Over 24 hours the three metrics tables spent 15,119 merge-seconds of 18,700, for 12M rows in.
  Merge time rose through each day (430 s in the 00:00 UTC hour to 1,600 to 2,400 s in the evening) as the part
  grew, and reset at the new partition.
- **Change:** `HYPERDX_OTEL_BATCH_TIMEOUT: 30s` in `hyperdx.config` (the collector takes `clickstack-config` as its
  environment and the batch processor reads `${env:HYPERDX_OTEL_BATCH_TIMEOUT:-5s}`), config revision 2 (`23f39769`).
  The reconcile restarted HyperDX but not the collector: its `checksum/config` covers only its own ConfigMap, so it
  ran on without the variable. `c9b4bffb` gives the collector the same `config-revision` pod annotation; it rolled at
  23:17:34 UTC with the variable set to `30s`.
- **First six minutes:** every `otel_*` table received 2 new parts a minute (from 5.6 to 12 in the hour before),
  `otel_metrics_sum` 2 or 3 merges, and its newest row was 7 s old. Collector logs showed one OpAMP `500` from
  HyperDX while that restarted, nothing since.
- **MongoDB OOM during the rollout:** `mongod` (limit 500M) was OOM-killed at 23:18:03, 30 s after the collector
  restarted, its third restart in 34 days (the previous one 3 days earlier); a `make verify-platform` running then
  could not read the team. It came back by itself at 178Mi and the rerun passed.
- **mongod 1Gi (`407daa01`):** after backup `20261102T232755Z` (14 collections, uploaded to S3) the HelmRelease sets
  `mongod`'s limit to 1Gi (requests unchanged at 500m and 400M; the agent keeps the operator's 500M). The operator
  rolled the StatefulSet; the container's cgroup reads 1073741824, the resource is `Running`, `mongod` used 117Mi,
  `make verify-platform` passed (a team exists, the newest backup 0.1 h old) and the ClickStack host returned 301
  over http and 302 to sign-in over https. What drove the earlier peaks above 500M was not investigated.
- **Measured 5 November (22:44 UTC), `system.metric_log` per day:** average CPU 0.333 and 0.292 cores on 1 and
  2 November, 0.124, 0.125 and 0.142 on 3 to 5 November; 1-second p99 1.9 to 1.05 to 1.26 cores; merge-seconds an
  hour 1,022 to 1,197 before, 413 to 481 after; inserts an hour 2,626 to 3,013 before, 600 after. The kubelet's
  `k8s.pod.cpu.usage` for the ClickHouse pod: 0.35 to 0.41 cores a day before, 0.19 to 0.21 after. On 4 November the
  `otel_metrics_*` tables merged for 604 to 684 s each (5,331, 4,407 and 5,381 s in the 24 hours first measured),
  all `otel_*` tables about 2,200 s of the server's ~10,000, and merge time no longer rose through the day. No
  ClickStack container restarted; `mongod`'s working set peaked at 272 MiB in 60-second samples.
- **Next cost, ClickHouse's own logs:** of 40 samples of `system.merges` 3 s apart, 23 found a `system.metric_log`
  merge and 6 an `asynchronous_metric_log` one (`part_log` does not record system tables). Both ran on the default
  7.5 s flush, and today's `metric_log` part was at level 244. The HelmRelease now flushes both every 60 s
  (`collect_interval_milliseconds` stays 1 s, so the HyperDX ClickHouse page keeps its resolution).
- **60 s flush live (`88a01e0d`):** the operator recreated the ClickHouse pod at 22:52:26 UTC to apply the config.
  New level-0 parts of both tables came 7 to 8 s apart before it and exactly 60 s apart after; neither table was
  renamed (no new `metric_log_N`). Four minutes later `otel_logs` and `otel_metrics_sum` held rows 25 s old, the
  ClickStack collector had logged no errors or dropped data across the restart, no container had restarted, and
  `make verify-platform` passed (one warning: GitHub's latest push delivery to the Flux webhook had failed to
  connect, while the receiver answered and logged requests in the same half hour). Its effect on a day is not
  measured yet.

## The Python notify service is retired (5 November 2026)

- **Approved scope:** deleted the unused 375-line Python service, its two-line internal command entry and its
  311-line service-only test file after the live Go cutover. The Go service retains all 17 original test cases.
  The checker, heartbeat and their shared notice/delivery modules and tests remain unchanged.
- **Boundary checks:** the new command-inventory regression test was first observed failing against the Python
  entry, then passed after deletion; it checks that the module and internal command are absent, the obsolete
  Python CLI refuses `notify-serve`, and the HelmRelease selects Go. The existing ClickStack webhook-template
  test now compares the producer's firing/recovered output with a [shared fixture](../v2/notifications/rules/notify/testdata/clickstack-alerts.json);
  [Go tests](../v2/notifications/rules/notify/alert_test.go) consume those same bodies and verify the resulting messages. No Python
  service parser or replacement public CLI was kept just for that test.
- **Offline verification:** `make check` passed (671 tooling tests, 98 codegraph tests; docs zero errors and
  warnings); `make check-v2`, host/fixture shell syntax and `git diff HEAD --check` passed. Focused command,
  webhook and shared checker suites passed (19, 3 and 43 tests). Independent read-only review found no issues.
  No exported Go API or complexity-budget change is part of this retirement.
- **Delivered:** `c3602352` passed Validate `42092566503` (every job) and Render `42092566496`;
  `172352d3` pinned rebuilt image `src-ee45793094788457`. `make flux-reconcile` and the notify rollout
  succeeded. A shell-only check in the running container confirmed the Python service file is absent and the
  Go binary present; its command remains `[swhurl-v2, notify-serve]`. The application protocol, RBAC, routes,
  Secrets and version-1 outbox are unchanged.
- **Post-rebuild acceptance:** health was `200 ok`; no token and a forged token got 401; a wrong nonempty alert
  secret got 401. A checker token queued one copy and repeating the key queued none. The unchanged Python
  checker's real `forward()` client also sent and retried a separate notice. Both messages were read back from
  ntfy and the outbox drained to zero pending. The rebuilt service loaded the version-1 outbox with two
  remembered keys before these tests.
- **Post-rebuild health:** `make verify-platform` reported 84 OK with no BAD or WARN; `make app-status
  APP=demo-shop ENV=staging` passed; `swhurl-v2 status --all` reported all ten instances healthy. Both scheduled
  console jobs succeeded on the new image at 19:22 UTC. No credentials or topic addresses were printed.
- **Rollback:** after an image built from this deletion is deployed, reverting only the Go command is not a
  Python rollback: that image no longer contains the service. Restore both a pre-retirement image such as
  `src-043f8c6e6233b3ab` and `[python, -m, swhurl, notify-serve]` through Git. No state migration/reset is needed.

## The notify service switches to Go (5 November 2026)

- **Approved cutover:** the HelmRelease selects `[swhurl-v2, notify-serve]` in the already-built console image
  `src-043f8c6e6233b3ab`. The command is the only manifest change: replicas, `Recreate` strategy, RBAC, routes,
  Secrets, health checks and version-1 outbox were unchanged. Python was retained at cutover; the
  [subsequent retirement](#the-python-notify-service-is-retired-5-november-2026) changes the rollback prerequisite.
- **Implementation delivery:** `10b90c44` passed every Validate job and Render; `9603766d` pinned the new image.
  Reconciliation and `make verify-platform` passed before the command switch while Python was still serving.
- **Live:** `6285d4a9` switched the command; Validate `42085207060` and Render `42085207088` passed.
  `make flux-reconcile` and the notify Deployment rollout succeeded: one ready Go replica on the pinned image.
  `/healthz` answered `200 ok`. No token and a forged token got 401; a wrong nonempty alert secret got 401,
  exercising the live named-Secret read and comparison. A ten-minute checker token for audience `notify`
  got 202 for `demo-shop/staging` and one team channel; the same key got `202 {"channels":[]}`. The message
  was read back from ntfy and the version-1 outbox drained to zero pending.
- **Caller compatibility:** the unchanged Python checker's actual `forward()` client sent a second unique notice
  through the port-forward with a checker token file; both the original request and its retry were accepted.
  Its copy was independently read back from ntfy, with zero pending copies. No fake transport, induced app
  failure or Secret change was used; credentials and topic addresses were never printed. This proves the real
  client/TokenReview/transport path, not a newly generated lifecycle incident from a scheduled job.
- **Platform evidence:** `make verify-platform` reported 84 OK, no BAD or WARN; `make app-status
  APP=demo-shop ENV=staging` passed; `swhurl-v2 status --all` reported all ten instances healthy. The 18:36 UTC
  scheduled checker and dashboard jobs succeeded on `src-043f8c6e6233b3ab`. Go JSON logs showed four accepted
  requests (two retries), two deliveries, three expected refusals and zero delivery-pass failures.
- **Rollback at cutover:** the then-current image still included Python, so reverting the `6285d4a9` command
  switch could restore it without resetting the outbox or rotating a Secret. After the
  [subsequent retirement](#the-python-notify-service-is-retired-5-november-2026), rollback requires the old image
  as well. The [approved contract](iteration-2-plan.md#12-the-notify-service-in-go-approved-5-november-2026)
  keeps these steps separate. SIGTERM interruption with an in-flight copy, forced projected-token rotation,
  a real correctly signed ClickStack webhook and a new spontaneous checker incident were not induced; their
  corresponding Go tests remain; the checker’s shared Python delivery tests also remain.

## The notify service in Go, offline (5 November 2026)

- **Scope:** the Go implementation was delivered separately from its live cutover. This implementation slice
  left Python serving live; no HelmRelease, RBAC, Secret or cluster state changed in it. The operator approved
  delivery and the separate live cutover on 5 November, with the acceptance and rollback contract in [section 12](iteration-2-plan.md#12-the-notify-service-in-go-approved-5-november-2026).
- **Implemented:** the pure message/alert rules and version-1 outbox; Kubernetes TokenReview and namespaced
  ConfigMap/Secret ports; the HTTPS ntfy publisher; locked acceptance/delivery use cases; and
  `swhurl-v2 notify-serve` with HTTP handlers, JSON logs and the 30-second delivery loop. Each request and pass
  opens a fresh ServiceAccount connection. Routes, team labels and Secrets are not retained between uses.
- **Evidence:** [pure tests](../v2/notifications/rules/notify/notify_test.go), [outbox tests](../v2/notifications/rules/notify/outbox_test.go),
  [handler tests](../v2/cmd/swhurl-v2/notify_test.go) and [delivery tests](../v2/notifications/notify_test.go)
  port the Python service's cases. Kubernetes Reviewer/Data and ntfy contracts run against both httptest
  adapters and their fakes. The API baseline deliberately adds the notify domain, those adapters and their
  contract helpers, the orchestration entry points and `kube.NewAPI` for a single owned service client;
  no complexity budget exception was added.
- **Independent review:** four findings were reproduced and fixed: earlier retries missing from later
  checkpoints; a large legal outbox exceeding the PATCH response cap; unbounded API calls holding the outbox
  lock; and unused keep-alive clients accumulating connections. A focused re-review found all four resolved.
  Regression tests cover checkpoint failure plus restart, 85 heavily escaped copies, timeout/cancellation and
  connection closure. The service now bounds API round trips at ten seconds without retaining idle connections;
  it still rereads the mounted credentials. Other Kubernetes writer response bounds are unchanged. The follow-up
  constructor nil-interface regression was fixed and tested too.
- **Final verification:** `make check-v2` passed with no rendered differences; `make check` passed (687 tooling
  tests, 98 codegraph tests; docs reported zero errors and warnings). The race detector passed with `-count=1`
  over `notify`, `orchestration`, `cmd/swhurl-v2`, `adapters/kube/...` and `adapters/ntfy/...`, including the new
  regression tests. All host/fixture shell scripts passed `bash -n`; `git diff --check` was clean.
- **Still unverified:** real API TokenReview/RBAC, actual ntfy delivery, loading and draining the live outbox,
  the running checker's next requests and SIGTERM. These belong to the confirmed live acceptance test; this
  entry is not live evidence.

## Check-apps leaves Python (5 November 2026)

- **Approved scope, delivered:** `make check-apps` is `v2/check-apps.sh`: `swhurl-v2 chart` acquires the
  profile-pinned chart, then `check-rendered.sh --chart` runs render equality and Go policy. Validate and
  Deploy-v2 fetch through the same `v2/chart.sh`. `apps/validation.py` (45 lines) and the command's run
  function are deleted; `charts.py` stays for OTel and ClickStack. [Contract](iteration-2-plan.md#chart-acquisition-approved-5-november-2026).
- **API baseline:** eight intended `api.txt` lines, generated against a snapshot of `ae34779a`: `helm.Acquirer`,
  `Pin`, `Repository`, `Command.Acquire`, the `helmtest.Acquisition` fake and its contract, and
  `orchestration.AcquireChart`. Rendering stays local-only; acquisition is a separate port.
- **Offline evidence:** the replaced wrapper's 10 tests passed before editing. The committed tree, without the
  operator's uncommitted notify work, passed `REQUIRE_HELM=1 make check-v2`, `make check` (687 tests), shell
  syntax and `git diff --check`; a real cold `helm pull` and a cached repeat passed in a temporary cache.
  `check-v2` caught a decoder over the complexity budget (split, no exception); the cold pull caught Helm
  reading the operator's repository list (now a private config and index cache per pull).
- **Review:** independent read-only review found no blockers; its findings (a stale `AGENTS.md` line, fixed
  failure reasons, untested script arguments and registry) are fixed. Kept as they were: name-only repository
  matching, and the CI apps job's now-redundant Python setup (an adjacent cleanup).
- **Live (5 November 2026):** pushed `d7613afe`; Validate run `42049085336` passed every job, its tooling job
  fetching the chart with `bash v2/chart.sh` on a cold runner, and Render run `42049085143` passed. Validate
  pinned console image `src-ab4735e51aabbf11` (`eaf06d51`). `make flux-reconcile` applied it; `make
  verify-platform` reported 84 OK with no BAD or WARN; `swhurl-v2 status --all` read all **10 instances
  healthy**; the console runs the new image and both scheduled jobs (`console-dashboards`,
  `console-notifications`) succeeded on it at 14:58 UTC. Nothing else on the cluster changed: this slice
  moves only offline checks.
- **Not in this commit:** the notify service port's paused step 1 (`v2/notifications/rules/notify/`, the kube `Data`/`Reviewer`
  ports, their archtest entries and plan section 12) stays uncommitted in the operator's checkout, so its
  untested API is not admitted to the baseline. There, local `make check-v2` and `check-docs` report it until
  it is finished.

## The workstream check leaves Python (5 November 2026)

- **Approved scope, implemented:** `make check-docs` is `swhurl-v2 workstreams --repo-root .`
  ([contract](iteration-2-plan.md#the-workstream-check-in-go-approved-5-november-2026)); `tools/swhurl/docs.py`
  and `tests/test_docs.py` are deleted, and `check-docs` is a Makefile recipe, listed in `commands.py` without a run
  function. The operator
  approved the third subprocess adapter, `adapters/git`, for four fixed read-only Git commands; the
  `no-subprocess` allowlist names it, and its fake is still refused. No dependency, network access or Git write
  was added. One deliberate tightening: a change is anything `git status` reports, so a new untracked file under a
  workstream's paths needs its page too.
- **Retained behaviour, shown by parity:** a throwaway clone checked by both the Python checker and the Go command
  gave identical findings in eleven cases: clean, a Status mismatch, a broken evidence anchor, a missing evidence
  file, an unreachable cited commit, code changed without its page, a named but clean Uncommitted path, a missing
  section, an orphan status page, two workstreams in progress and a page over 250 lines. The parity script was
  a throwaway and is not kept.
- **Offline validation:** every Python test case is ported in `v2/workstreams` (passing and failing variants), with
  use-case and command tests (usage, shallow warning, refused roots, a symlink out of the checkout refused). The
  adapter's contract runs on a temporary repository and the fake; removing `--no-optional-locks` made the
  write-nothing test fail on a stale index entry, so that test detects an index refresh.
- **Independent review** (read-only): no blockers. It found, and this change fixes, a rename only in the working tree
  stopping the read, a stray untracked Markdown symlink stopping the check (the check now reads only what it uses), a
  refused root exiting 1 rather than the CLI's 2, the CI step running after the records render could write into the
  tree, and one stale "two adapter directories" line; also unmerged files, inherited `GIT_*` variables, unbounded
  output and two rules no test caught. Each fix has a test that fails without it.
- **CI:** Validate's tooling job gains a "Check the workstream record" step right after `make v2-deps`; until now the
  real tree was checked only through `tests/test_docs.py` inside `make test`.
- **Delivery (5 November 2026):** `d9e56d03` pushed to `main`. Validate run 41987093515 passed all nine jobs; its new
  step reported 0 errors and no shallow warning on the full-history checkout. Deleting from `tools/` started the
  console deploy (`96057b0a`, image `src-cc5290baa314dc16`). After `make flux-reconcile`, `make verify-platform`
  passed with no `[BAD]` or `[WARN]` lines. Both console CronJobs ran a job on the new image at 07:29:11Z and
  neither is suspended. No credential, data or `flux-system` object changed.

## Legacy app-policy retirement (4 November 2026)

- **Approved scope, implemented:** delete `apps/policy.py` and its Python-only
  characterization tests; retire the explicit legacy-path API. `check-apps` takes no arguments and always
  checks the whole v2 tree. Usage errors exit 2 before reads, chart fetches or Runner calls. No fixtures,
  v1 model-oracle tests, Go policy rules/contracts or dependencies are removed or widened.
- **Ownership:** Go makes all app-policy decisions. Python retains `apps/validation.py` entrypoint glue
  and `charts.py` dependency acquisition; OTel/ClickStack call the relocated helpers. Profile and
  HelmRepository resolution both use the supplied checkout root. Cache reuse, cold/failed pull and
  competing-pull behavior are covered. Legacy reserve/public/alerts/exceptions/provenance semantics are
  retired, not preserved through a bridge or compatibility mode.
- **Offline validation:** before the reshape, seven acquisition/gate tests passed; new entrypoint tests
  failed on the absent module. The focused command
  `PYTHONPATH=tools:tests uv run --frozen python -m unittest test_charts test_v2_policy_gate test_otel test_manifest_policy test_interface test_app_relations test_v1_model_bound test_commands`
  passed **76 tests**, with real charts, on both Helm 4.2 and 3.19. Under `pi-durable-subagents hold machine --`,
  final `make check` passed **720 Python tests**, **98 code-graph tests**, lint/ShellCheck, collector checks,
  the all-ten-instance Go gate, docs shape/link checks and **32 schema entrypoints**;
  `REQUIRE_HELM=1 make check-v2` passed Go formatting, vet, tests and **157 rendered files, zero differences**.
  The host/fixture/v2 `bash -n` loop and `git diff --check` passed. Direct `python3 -m swhurl check-apps`
  reported all ten instances passing; a legacy-path invocation exited 2 with usage. The first full check
  found two import-order errors and a stale evidence anchor; those were corrected before the passing run.
- **Console build smoke:** `podman build --pull=never --network=none -f images/console/Dockerfile -t localhost/swhurl-console:policy-retirement .`
  rebuilt the actual image from cached pinned dependencies. A network-disabled, read-only container
  imported the console, OTel and new validation/chart modules and confirmed the legacy module is absent.
  No image was pushed or pinned. Templates/app types/producer flow did not change, so `check-templates`
  was not needed or run. Existing OTel name and Starlette deprecation warnings remain unrelated.
- **Independent review:** no code regressions found; 76 focused tests, the real whole-tree command,
  explicit-path refusal and Go policy/adapter tests passed. Two stale fixture-policy promises in console
  and operations documentation were corrected to link to the canonical app-policy contract.
- **Final delivery validation:** `make check` and `REQUIRE_HELM=1 make check-v2` passed again after
  fast-forwarding the independent demo-notifier deployment (`69eda2bf`); no app records were overwritten.
  The staged whitespace check caught an extra trailing blank line in the relocated helper; it was removed
  before committing. `make check-docs` passed on the clean committed tree.
- **CI and live (5 November 2026, verified at 02:18 UTC):** implementation `d5c844c8` passed
  [Validate 41953882490](https://github.com/samclement/swhurl-platform/actions/runs/41953882490).
  The deploy job pinned console/notify image `src-481e18f9707cee5e` in `93f8887b`.
  `make flux-reconcile` applied that revision, `make verify-platform` passed, and all ten explicit
  `make app-status` checks reported Healthy with matching applied revisions. Both new-image checker Jobs
  succeeded: `console-dashboards-29897418` and `console-notifications-29897418`, completed at 02:18:17 UTC.
  Live effects were the ordinary console/notify rollout; no credentials, backup destinations or app records
  changed in this slice. No console PR submission or deliberately failing live app was exercised.
  Existing GitHub Node.js action-runtime and runner-image migration warnings remain outside this scope.
- **Next gate:** approve the next console-free Python retirement slice; no implementation scope for it
  is chosen here. Go owns policy decisions, but Python entrypoint and chart-acquisition glue remain.

## App-policy Helm boundary approved (4 November 2026)

- **Operator decision:** proceed with the Go app-policy gate and admit `helm template` as v2's second subprocess
  beside SOPS. The [guardrails contract](iteration-2-plan.md#guardrails) limits it to `adapters/helm`: explicit
  chart and values in, rendered objects or a render failure out. No cluster access, install, upgrade, dependency
  fetching or generic process runner is approved.
- **Offline boundary proof:** with Helm `4.2.2` and cached app-template `5.2.1`, a temporary chart copy retained
  its initialization/defaults and projected the generator's YAML through Helm's `fromYaml` and `mustToJson`.
  All ten committed instances (26 objects) and seven synthetic cases (19 objects, including init containers,
  storage and routes) matched the original chart as full objects. Go decoder tests, 39 framing/parser cases
  and extra-template/changed-entrypoint refusal probes passed. All 171 cached chart files were unchanged.
- **Why that is not the production boundary:** direct numeric probes silently changed `9007199254740993` to
  `9007199254740992`, `9223372036854775807` to `9223372036854776000`, and `18446744073709551615` to
  `18446744073709552000`. Duplicate YAML keys were accepted last-wins; reproducing Helm's removal of literal
  `<no value>` required special handling. Corpus parity does not establish a lossless parser contract.
  Prototype source and retained results are in `/tmp/app-template-json-projection.06tzlh/REPORT.md` on the
  operator's host, not a committed implementation or a durable test suite.
- **Follow-up:** the operator approved one pinned YAML parser confined to the adapter; the
  [implemented boundary](#app-policy-go-gate-4-november-2026) replaces this prototype. Python checks
  remain until Go covers every compiled instance and OTel/ClickStack retain their shared chart helpers.
- **Validation:** final `make check`, `make check-v2` and `git diff --check` passed before documentation commit
  `a9bf3180`. The prototype checks above are offline evidence only, not validation of an implemented Go adapter
  or policy.
- **Live, after the documentation push:** `make flux-reconcile` applied `a9bf3180` to all 31 units;
  `make verify-platform` passed, and explicit `make app-status` checks for all ten instances reported Healthy,
  with that applied revision (4 November 2026, 08:17–08:18 UTC). No workload manifests, images, records or
  credentials changed; the team-registry verification below remains the latest live capability evidence.

## App-policy Go gate (4 November 2026)

**Implemented in `ea09e2c0`; console deployed by `f357f4ba`. Python legacy policy retirement remains incomplete.**

- Addressed six independent-review P1s with observed failing-before regressions. JSON surrogate-pair values
  failed **real** Helm 3.19/4.2 rendering despite passing the validator; validated values now use stdlib
  UseNumber/Marshal before the private write. Real escaped/literal emoji outputs compare equal and numeric
  normalization tests retain exact integer/decimal/exponent spelling. Duplicate/root/depth/range checks remain.
  The numeric guarantee still starts at Helm stdout, not at earlier Helm values/template processing.
- Namespace mutations of Deployment, backup CronJob, Service, PVC, NetworkPolicy, Ingress, ResourceQuota and
  ConfigMap previously produced zero findings. Known instance resources and relationships are now bound
  to the compiled namespace; chart output cannot name a foreign namespace. Omitted namespaces on known
  relationships use the target without changing objects; unknown scopes are not guessed. Compiler-owned
  ImagePolicy/ImageRepository resources in flux-system remain valid (including staging CLI coverage).
- Service external IPs and missing/wrong selectors now fail. Required verification/token mounts reject
  subPath and subPathExpr. HTTP probe checks include scheme (omitted means HTTP), connection host and
  case-insensitive headers, including kubelet's default Accept and version-dependent User-Agent semantics.
  Individual negative mutations and unchanged/equivalent-default positives cover these cases.
- The Go command still checks every compiled instance, staging and production, using existing whole-tree
  resolution/Inputs/Compile and the explicit metadata-verified chart. Findings accumulate, render failures
  are separate, malformed input/evaluation produces no partial policy report and no-workload output fails.
  `check-apps` retains source render equality, the mutable Python fixtures and external chart acquisition.
  The YAML dependency/API/layer declarations remain as approved; no API or complexity-baseline expansion
  was needed for these six fixes.
- **Retirement investigation only:** unchanged Go rejects smoke-web/staging and smoke-worker/staging's
  tag-only images and reports smoke-data/prod's repository:tag@digest as a runtime mismatch. A scratch copy
  allowing source tag/digest pins and defaulting omitted replicas to 1 passes all three authoritative
  baselines, with no repository retirement edits. Mutation probes still demonstrate headroom, team, public
  exposure and alerts missed by Go, exceptions not honored, and the other allowed storage class rejected.
  Provenance has no baseline proof: fixtures are exempt, while direct legacy provenance checks report 1/2/2
  findings. The [retirement decision and residual contracts](iteration-2-plan.md#legacy-policy-retirement-approved-4-november-2026)
  followed this probe; at the Go-gate checkpoint no compatibility mode, source compiler, fixture replacement
  or Python deletion was introduced. Probe scripts/results: `/tmp/swhurl-policy-retirement-probe/` and `/tmp/probe-legacy-policy*`;
  stored input excludes Secret data/stringData, and output contains only rule counts/fixed diagnostics.

**Validation:** focused adapter/policy/orchestration/CLI/guardrail suites and the real Unicode/policy
regressions passed on Helm 3.19 and 4.2. `REQUIRE_HELM=1 make check-v2` passed with Helm 3.19 (157 files,
zero differences); `make check` passed 721 Python tests, 98 code-graph tests, all three legacy fixtures,
the all-instance Go gate, 32 schema entrypoints, lint and docs. Shell syntax checks covered `host/*.sh`,
`tests/fixtures/*.sh` and `v2/*.sh`; `git diff --check` passed. The actual console image rebuilt with
`podman build --pull=never -f images/console/Dockerfile -t localhost/swhurl-console:policy-review .`
(image `c6c5bd9d36c4`). Its non-root, read-only, network-disabled policy run passed all 10 instances and
matched the current host Helm 4.2 report and Helm 3.19 report byte-for-byte: SHA-256
`d6ed7f765cb238c38a146456906f02dfbabff3169761fc306073cc4c65a64b94`.
Logs: `/tmp/swhurl-policy-p1-{v2,check,image}.log`; current runtime report:
`/tmp/swhurl-policy-p1-container.json`. Existing OTel and Starlette deprecation warnings remain.
Independent read-only rereview reproduced the six original failures against the fixes and found no remaining
issues in this checkpoint; it also passed both Helm versions' focused suites, `make check-v2`, all three legacy
fixtures and the all-instance Go gate. Final validation passed `REQUIRE_HELM=1 make check-v2`, `make check`,
`make check-templates`, shell syntax and whitespace checks. An initial push lost to demo-shop's independent
deploy (`a310c292`); the implementation rebased without conflicts and `make check-v2` and `make check` passed
again on the newer records before the push.

**CI and live (4 November 2026; checker completion verified at 14:44 UTC):** [Validate 41849820153](https://github.com/samclement/swhurl-platform/actions/runs/41849820153)
passed on `ea09e2c0` and deployed console/notify image `src-17dcd208bf825a3b` in `f357f4ba`.
`make flux-reconcile` applied that revision; `make verify-platform` passed and all ten explicit `make app-status`
checks reported Healthy with the matching applied revision. Both console CronJobs scheduled at 14:44 UTC
completed successfully on the new image (`console-dashboards-29896724`, `console-notifications-29896724`).
The implementation changes no app records, workload manifests, credentials or backup destinations. Live effects
were the normal console/notify image deployment; policy itself is read-only and is not cluster admission.
No console PR submission or deliberately failing live app was exercised. GitHub's existing Node.js action-runtime
and ubuntu-latest migration warnings remain; no unrelated workflow-version upgrade was included.

**Follow-up:** the operator approved retiring the legacy checker/API rather than preserving its v1-only
contracts; the [retirement record](#legacy-app-policy-retirement-4-november-2026) states its implementation
and verification. Policy remains a read-only Git check, not live admission enforcement.

## The team registry leaves Python (4 November 2026)

- **What changed:** `816ae5bc`. The registry is v2's record, `v2-records/teams.json`, written by `swhurl-v2 team`
  (add, describe, rename, remove, channel, drop-channel); a team has at most one channel and a channel one team.
  `render` refuses an app record or a `team:` grant naming an unregistered team and a channel without its Secret,
  and renders the routes (`platform/notify/routes.json`) and `platform/notify/channels/kustomization.yaml`; the three
  channel Secrets moved there unchanged. `make team-*` are bash over the command; `channel-add` and `channel-remove`
  are gone. Deleted: `tools/swhurl/apps/teams.py`, `test_teams.py`, `channels.py`'s rendering and rules, and
  `check-apps`' team and notify-channels rules.
- **Checked offline:** `make check`, `make check-v2`, and every make recipe on the real tree: a throwaway team added,
  given a channel with real `sops` (encrypted, decrypting to an ntfy address with the platform key, address never
  printed), refused removal while it had one, renamed, its channel dropped and the team removed, `render --check`
  passing after each step and the tree byte-identical at the end; `team-remove NAME=demo` refused (`team_in_use`).
- **Live, at `816ae5bc` after `make flux-reconcile`:** `platform-notify` applied the revision with the same three
  channel Secrets and `notification-routes` holding the same channels and teams. `make verify-platform` passed:
  three teams notify a channel as in Git, three channels have their Secret, ten namespaces carry a registered team.
  After Validate deployed `src-29c01873c1183204` (`797da3f3`), the console's `/teams` answered 401 without an
  identity and, with one, listed demo, insights and payments, each with its channel and no read error; New app
  offered the same three teams.
- **Not exercised:** a team or channel change opened as a pull request from the console (it now runs
  `swhurl-v2 team` in the downloaded tree, with the address on its standard input), and a notification delivered
  through a channel after the move.

## The backup and restore commands leave Python (4 November 2026)

- **What changed:** `make restore-sqlite` runs `swhurl-v2 restore` on the instance's records at `HEAD` (a recipe
  like `app-status`): `CONFIRM=<app>/<env>` is still checked before anything is built or read, `DRY_RUN=true` prints
  v2's plan, and `FROM=<key>` with `MAX_AGE` replaces `BACKUP_FILE`. `make backup-mongodb` and `backup-sqlite` are
  [`host/ops.sh`](../host/ops.sh) with the same jobs, waits, logs and dry runs. Deleted: `backup_job.py` (its pod
  half had been dead since the backup image became Go), `sqlite_restore.py`, `live-test-restore-sqlite` (it drove
  the Python restore through a v1-rendered throwaway) and the backup set's writing and publishing. Validate's
  backup-image check called `age`, `aws` and Python, which the Go image no longer has; it failed on `3838cefa`
  (27 October, after the push) and now checks `mongodump` and the binary's usage, both passing under podman
  against `src-92042b331d76ba64`, the image the platform pins (this change does not rebuild it).
- **Checked offline:** `make check`, `make check-v2` and the ops script's new tests (a fake `kubectl`: MongoDB's job
  is not `backup-sqlite`'s, a failed Job fails the target after its log, the plans read at most the CronJob list).
- **Live, at `2379859d` after `make flux-reconcile`:** `make backup-mongodb` published
  `clickstack-mongodb-20261104T063109Z` (14 collections) in 11 s, and `make backup-sqlite` ran the six app jobs at
  once and published each (`demo-orders` and `demo-shop` 3 tables, `swhurl-try-10` 2, integrity ok) in 18 s, every
  log prefixed by its namespace; both dry runs planned, `backup-sqlite`'s after reading only the CronJob list.
  `make restore-sqlite APP=demo-orders ENV=staging` without `CONFIRM` was refused with exit 2. Its first
  `DRY_RUN=true` failed with `credentials: aws_credentials_are_not_set`: v2 reads S3 credentials from the
  environment only, and the old target used the AWS CLI's own. The recipe now exports those into its shell
  unless `AWS_ACCESS_KEY_ID` is set, and the plan was `ready` from `sqlite-20261104T041301Z.db.age`, observation
  `running` and `current`, its step naming `FROM=` that key.
- **Not exercised:** a confirmed restore through the new target (it is `swhurl-v2 restore --confirm`, last
  performed live on 27 October), `FROM` with `MAX_AGE`, and a backup Job that fails or outlives its deadline.

## Bulk status and revision evidence in Go (3 November 2026)

- **What changed:** `status --all` shares single-instance observation decisions and batches the required lists.
  It reads each database's newest Job by the owner name from selected backup pods (the approved exception:
  fixed core lists plus at most one Job GET per database), without relying on missing Job-template labels.
- **Currentness:** complete comparisons matching the expected and observed applied commits can prove an
  instance unaffected. Relevance uses v2's own record/render folders and unit registrations, including removed
  and renamed paths; shared profile/calls/allocation changes are conservatively relevant. Incomplete, unavailable
  or mismatched comparisons never grant the exemption. Health and image checks are not bypassed.
- **Contract:** individual reports are `v2-observation` version 5 with literal applied revision, currentness,
  nullable live facts and Go's own `promotion:{ready,reason}`; bulk reports are `v2-observations` version 1. The
  new `ListAllNamespaces` operation leaves namespace-scoped reads unchanged and treats partial/malformed lists as
  unavailable, never empty success.
- **Checked offline:** `make check-v2`, `make check`, lint and `git diff --check`; an independent read-only
  review found no issues. Tests cover list/detail agreement, fixed list counts, owner Job reads, namespace/name
  collisions, list failures, v2 paths, renames, revision races and conservative promotion readiness. The public-API
  snapshot changes are intentional additions for these contracts; complexity/line limits are unchanged.
- **Baseline before the console switch:** development-identity requests with local files and the live cluster
  (no GitHub/NATS integration), HTTP 200: Apps list 2.959 s cold / 1.155 s warm with 8 kubectl calls each;
  demo-orders staging 1.989 / 2.133 s and demo-notifier staging 2.465 / 2.383 s, 15 kubectl calls each. These are
  single samples, not a production latency claim or an OAuth login test.
- **Listed objects carry no type of their own:** the first live run of this path reported every instance `unknown`
  with `image not_assessed/pods_unavailable` and `backup unavailable/malformed`. The API server omits
  `apiVersion` and `kind` from a list's items, and the records' fixtures had been captured through `kubectl`,
  whose typed round-trip re-adds them, so both layers demanded a field the real server never sends.
  `kube.collectionIdentity` and `observe.listedRef` now read an absent type as the collection's and still refuse an
  item that states another kind or a foreign namespace; a test at each layer feeds the server's real shape.
  Read-only host checks after the fix, at `98366214` plus it: `make app-status APP=demo-orders ENV=staging` reported
  `image running` and `Backup current`, and `status --all` reported all 10 instances `healthy`.
- **The console reads it:** Validate published image `src-46a1d59853b839ef` (deploy `773dd697`), Flux reconciled it
  and `make verify-platform` passed, its Console check reading that image as built from this tooling. Against the
  running pod, carrying oauth2-proxy's identity header: Deployments, Activity, Teams, Catalogue, Overview and both
  detail pages answered 200 with all 10 instances `healthy`; the list took 0.81 s and a detail page 1.08 s warm.
  Signed out on the public host it still answers 302 to Google, and http redirects to https.
- **Promotion submission, live:** the review page for `demo-orders/staging` showed both digests with an enabled
  submit (Go ready: healthy, current, that digest running); a POST carrying an invented digest was refused 400 with
  Go's own `reviewed digest changed` before any job or pull request existed. An unavailable report's 502 is proven
  by test only, not by a live failure.

## Status with the pod's ServiceAccount (3 November 2026)

- **What changed:** `swhurl-v2 status --in-cluster` reads the mounted token, CA and namespace plus the API service
  address. Exactly one of it and `--kubeconfig` is required; no detection or fallback. Only `status` accepts the
  flag; write commands still require a kubeconfig. The source is `serviceaccount in <namespace>` and no token
  is decoded or printed. The console's account gains `get,list` for backup Jobs, without new credentials.
- **Offline:** `make check-v2` passes, including a fake TLS API server accepting the mounted token and CA,
  missing-part errors, mutually exclusive flags and restore refusing the flag. The sole public-API baseline
  addition is the intended `kube.ServiceAccount` constructor, which validates supplied material without I/O.
- **Live proof at `d58d108a`:** Validate deployed console image `src-82d32b6400993a83`; Flux reconciliation,
  rollout and `make verify-platform` passed. Inside the console pod, `status --in-cluster` reported `healthy`
  with source `serviceaccount in console` for `demo-shop/staging`, `demo-orders/staging` and
  `demo-notifier/staging`, matching host `make app-status`. Both database instances' backups were `current`,
  including the newest Job's completion. The worker had no route or backup. Both console CronJobs succeeded
  on the new image. Only JSON records were copied into a temporary pod directory, removed after the proof;
  no credentials were copied. The console still uses Python for its status reads.
- **Not exercised:** token rotation during a process (each invocation rereads the mount), or expiry/revocation
  live. Missing material and credential-source conflicts are covered offline.

## `swhurl-v2 status` replaces `make app-status` (3 November 2026)

- **What changed (`2cfc7752`):** the console port's first slice. `make app-status` runs `swhurl-v2 status`, which
  compares the cluster with the instance's records at `HEAD` and gives one of the console's six states with the
  fact that decided it. Observation gained failing containers, the expected Ingress and Certificates by name (a
  read-only `Certificate` kind in `adapters/kube`) and the state; `observe`'s entry point is gone. Python's status
  printer went (about 165 lines net); `gather_status` stays for the console and the promotion gate.
- **Checked:** `go test ./...`, `make check-v2`, `make check`, `make check-lint`; Validate passed and deployed
  console image `src-8ac93dce56e47138`, both CronJobs ran on it, and `make verify-platform` passed.
- **Live, read-only:** all 10 instances read `healthy` from `swhurl-v2 status` and from v1's verdict (the console's
  rule) side by side, about a second each including the build. A worker shows no route; an unreachable API server
  gives `unknown: unit transport` with exit 0; an environment with no record exits 2 naming it.
- **Live, on the throwaway `swhurl-try-30-staging`:** with its unit suspended status read `suspended: unit
  suspended`, with its release suspended `suspended: release suspended`, and `healthy` once both were resumed.
- **Not exercised:** a failing container live (the command test covers it), and a Certificate that is not Ready.

## The ownership milestone: every instance is v2's (3 November 2026)

- **What it records:** v2 renders, writes and checks every app instance, and the
  [acceptance](iteration-2-plan.md#8-the-cutover-one-writer-v1s-writer-deleted-approved-31-october-2026) holds. `v2-records/` holds 10 instances
  (`demo-shop`, `demo-orders`, `swhurl-try-10` and `swhurl-try-30` in staging and prod; `demo-shopper` and
  `demo-notifier` in staging), and the cluster runs exactly 10 `app-*` Flux units and 10 app HelmReleases, one for
  each. No v1 record exists, `swhurl-v2 resolve` refuses an instance whose format is not `v2`, and
  `verify-platform` has no v1 branch. The gate moves to a decision brief for the console port.
- **Checked:** `make check-v2` (no differences), `make check-apps` (v2's records render to the files Git holds,
  every app record states a registered team; its "3 instance(s)" are the v1 fixtures the v1 model still judges) and
  `make verify-platform` (passed: 10 instances, each with a port of its own) all passed.
- **Left as they are:** the `swhurl-try-6-staging` and `-prod` namespaces hold only a retained volume each, kept
  for their data when the app was removed; they are not instances. `declaredSubscriptions` in
  `v2/cmd/swhurl-v2/users.go` still reads v1's top-level `subscriptions`, which no record states: dead code for a
  later v2 change.

## One source for each backup location (3 November 2026)

- **What changed:** Python's two copies of the backup locations (`platform.BACKUP_S3_URI`, `platform.SQLITE_S3_URI`)
  are gone. `platform.backup_s3_uri()` reads MongoDB's from the `backup-mongodb` CronJob's `BACKUP_S3_URI`
  (`platform/backup/mongodb.yaml`), and `platform.sqlite_s3_uri()` the apps' from the profile's `backup.s3Uri`,
  from which v2 renders each instance's job; a missing or malformed value fails naming its file. The operator chose
  to drop the environment overrides: `restore-mongodb`, `restore-sqlite`, their live tests and `verify-platform`'s
  backup checks read only those files (`BACKUP_FILE` still restores from a local archive), so the check's "no S3
  location" branch went. Neither value changed. `calling.SIGNING_KEYS_FILE` now names `platform.PROFILE`.
- **Checked:** tests pin both readers to today's URIs, a test fails if the two name different buckets, and the
  freshness check reports a missing or malformed job location as bad; `make check` (721 tests), `make check-lint`,
  `make check-docs`.
- **Live:** `make verify-platform` read MongoDB's backup (9.6 h old) and every SQLite instance's from the two files,
  and passed with console image `src-f8efff595f375bfa`, which Validate deployed; `DRY_RUN=true make restore-sqlite
  APP=demo-orders ENV=staging` found `sqlite-20261103T041300Z.db.age` at the profile's location and planned the
  restore. Not exercised: a real restore.

## The v1 model is bounded (3 November 2026)

- **What changed:** the operator chose to bound the v1 Python model (`tools/swhurl/apps/model`) rather than port its
  importers now. `tests/test_v1_model_bound.py` pinned the 22 files that imported it,
  (17 modules under `tools/` and 5 test files, found by parsing their imports, relative ones included) and its 1,547
  lines, both exactly: a new importer or line fails, and one removed must lower the pin in the same commit. The
  status page had said three console modules import it; most of `apps/` does, so it leaves as they are ported, not
  with one slice. The gate moves to one S3 location.
- **Checked:** the test passes, and fails on a probe module doing `from .apps.model import records` and on one line
  added to the model; `make check`, `make check-docs`.
- **Not exercised:** nothing on the cluster; no behaviour changed.

## The thin operator commands are bash (3 November 2026)

- **What changed:** `make app-logs`, `app-reconcile`, `suspend` and `resume` run [`host/ops.sh`](../host/ops.sh)
  instead of Python, with the same calls, words and exit codes; each name is checked before any call, so a name
  that would read as a flag (`kustomization/-A`) is refused, and `app-reconcile` gains a dry run. `ops.py` keeps
  only `app-status`, which the console shares; `lifecycle.py` keeps only `destroy-data`. The unreachable
  `app check` action, which checked a v1 folder that no longer exists, went with them. The Remaining Python table
  in [v2 status](v2-status.md#remaining-python) now says which of item 2's commands are services, shared with the
  console or safety decisions, and so go to Go rather than bash.
- **Checked:** `make check` (715 tests; the four commands' tests run the script through `make` with fake `kubectl`
  and `flux`), `make check-lint`, `make check-docs`.
- **Live:** `make app-logs APP=swhurl-try-30 ENV=staging TAIL=2` printed two lines; `app-reconcile` planned under
  `DRY_RUN=true` and then applied revision `68940963`, after which `make app-status` was Healthy at it; `make
  suspend` planned without calling flux, and refused `kustomization/nope` with exit 2. `make live-test-lifecycle`
  passed every step, its suspend and resume through `make`, and left no namespace, unit or suspension behind.

## Creation and editing agree (3 November 2026)

- **Decided, no code:** `create` keeps taking only the team and the exposure. The console's New app already turns
  each call and subscription chosen under **Connects to** into an `edit` in the same pull request (`merge.new_commands`),
  so its app arrives connected; a CLI user runs `edit` after `create`, and `allows` is always an edit. A broker
  identity's rotation stays `swhurl-v2 mint --rotate`, which [apps](apps.md#nats-identity-and-rotation) already
  documented, including that the console has none. [Apps](apps.md) and the deferred row in
  [v2 status](v2-status.md#deferred-features) now say this; the gate moves to retiring the Python that is only
  operator convenience.
- **Checked:** `make check-docs` and `make check` pass. Nothing changed on the cluster.

## The app page's Change team (2 November 2026)

- **What changed (`a78aab58`):** the app page's Operate card has **Change team**, offering the teams in
  `apps/teams.yaml` read at the same commit as the page's records. It opens a held PR (`v2-team`) that runs
  `swhurl-v2 edit --set team=` with no environment, then `render`, so either tab moves both environments; the
  console refuses an unregistered team or the current one before a job starts. The Teams page and New app point
  to it instead of the CLI. The registry's text has one parser (`contract.registered_teams`), which the CLI and both console readers use.
- **Checked:** `make check` (718 tests), `make check-docs` and `make check-lint` pass. Validate run `41547428769`
  built and deployed console image `src-b0575415c2a3487a`; `make verify-platform` passes.
- **Live, through a port-forward with `X-Auth-Request-Email`:** `/apps/swhurl-try-30/prod` offers `demo`,
  `insights` (marked current, not selectable) and `payments`. Posting `insights` answered 400
  (`already belongs to insights`); posting `payments` opened PR #103, held for manual merge, carrying
  `v2-records/swhurl-try-30/app.json`, both environments' `namespace.json` (team label `insights` to `payments`) and
  the base-commit line of `calls.json` and the egress allocation. The PR was closed unmerged and its branch deleted;
  both namespaces still carry `insights`. Over the ingress the page answers `301` on http and `302` to Google
  sign-in on https.
- **Not exercised:** the form in a signed-in browser, and a merged team change.

## The team commands see v2's records, and the words stop promising v1 (2 November 2026)

- **What changed:** `team-edit`'s rename and `team-remove` planned against the v1 model, which finds no instance
  now, so the documented refusal could not fire and a rename relabelled nothing. Both read
  `v2-records/<app>/app.json` and each `<env>/instance.json`'s `allows`, and refuse while either names the team,
  naming the `swhurl-v2 edit` that moves it; `--move-apps-to` and the relabel it did went with the v1 model, and the
  console's Delete form says so, offering the button only for a team nothing names. Separately, the contradictions
  [plan item 25](plan.md#0-where-this-paused-and-what-is-left) assessed: no app type is a scheduled job (v2 refuses
  `kind: job`, so the New app wizard could not finish), and [apps](apps.md) stops teaching v1 hand edits — the
  telemetry block comes from the image's declaration and the profile, memory is `edit --set memoryMiB=`, and a
  connection is not created with the app.
- **Checked:** `make test` (713 tests), `make check-docs`, `make check-lint`, `make check-apps` and
  `make check-templates` pass (the last with a built `swhurl-v2` on `PATH`; it renders three types now, not four).
  Read against the live tree and changing nothing, the new reader names `demo-notifier`, `demo-orders`, `demo-shop`
  and `demo-shopper` for `demo`, with `demo-orders/prod`, `demo-orders/staging` and `demo-shop/staging` allowing
  `team:demo`, so `make team-edit NAME=demo ARGS=--rename=…` now refuses instead of renaming silently.
- **Live, `b66ed898`:** Validate run `41528704952` built console image `src-ad2ac2a83675ff5c` and deployed it; the
  console runs it and `make verify-platform` passes. Rendered by that image (a request to the pod with
  `X-Auth-Request-Email`, so the unauthenticated ingress path was not exercised): `/teams` names neither
  `Scheduled job` nor `move_apps_to`, its Delete form says each app must name another team first, and `/new`
  offers three types, its team hint naming `swhurl-v2 edit --set team=`. Over the ingress, `/teams` and `/new`
  answer `301` on http and `302` to Google sign-in on https. `make app-status APP=demo-orders ENV=prod` is
  Healthy at that revision.
- **Not exercised:** a real `team-edit`/`team-remove` run against the tree (both write, and no team moved); either
  page in a signed-in browser, which is also what would show the Delete button disabled for a team with apps.

## The interface catalogue checks the templates and v2's tree (2 November 2026)

- **What changed:** `make check-templates` scans every app type's rendered template for `SWHURL_*` and
  `platform.swhurl.com/*` names and fails on one `interface.py` does not list; `make check` does the same to v2's
  compiled tree (`v2-apps/instances`), the names the platform actually gives apps, instead of only the v1 renderer's
  test. One primitive, `interface.unlisted`, decides both, and counts the service-variable family and its bare prefix
  (`SWHURL_SERVICE_`, which the readers complete at run time) as listed. The catalogue and
  [its table](apps.md#platform-provided-interface) gained `SWHURL_TOKENS_DIR` and `SWHURL_EVENTS_FILE`, the two reader
  overrides both pinned templates accept; they are `env override` rows, so nothing renders them.
- **Checked:** `make check-templates` passes at the pinned revisions and, with those two rows removed, fails every app
  type of both stacks naming them and the file that reads them; the tree check passes on all 128 compiled files, the
  backup job's own `platform.swhurl.com/backup` label excepted by name.
- **Not exercised:** nothing on the cluster; the v1 renderer's interface tests stay with the v1 model, which is
  bounded until its importers are ported ([remaining Python](v2-status.md#remaining-python)).

## One progress page, and the plan pruned (2 November 2026)

- **What changed:** `docs/v2-status.md` was rewritten in place as v2's one progress page — the goal, one row per
  capability with one evidence link, the remaining Python, the ordered remaining work, the deferred features and the
  durable decisions — replacing 71 `## Slice record` sections whose facts already sat in those rows and here.
  `iteration-2-plan.md` lost the delivered-slice narratives: sections 5 and 6 are now a pointer, and sections 8 to 10
  keep only the cutover, create and declaration contracts. `check-docs` now fails a page that appends a slice record,
  states a capability without `done` or `partial`, links evidence that does not resolve, leaves a deferred row without
  what reopens it, or exceeds 250 lines.
- **What it makes explicit:** the goal is one Go implementation and no Python, which the docs implied but did not state,
  with the remaining Python surfaces and their state on one table. M14 is re-scoped to the four leftovers that exist —
  the interface scan, one S3 location, the team commands' v1 model, and Renovate recorded as nothing to change — and
  the ownership milestone, not "done", is what follows it.
- **Checked:** `make check` (its link check found the anchors the rewrite deleted, now repointed), `make check-docs`,
  and `docs/v2-status.md` at 158 lines, under the cap the check enforces.
- **Not exercised:** nothing on the cluster; this slice changed documentation and one check.

## A rollback, exercised live (2 November 2026)

- **What changed:** three commits on `main`: `6a549014` made `swhurl-try-30` staging select the release built from
  `9e2b082` instead of the newest `26-fd0b84a`, `a0195302` promoted it to production (the rollback), and `916522f7`
  returned both to the newest image. The subject is a throwaway worker with production and no database, so no
  migration, no volume and no data were involved.
- **Where the older release came from:** tag `25-9e2b082`'s `linux/amd64` manifest is `sha256:7772200b…`, read
  anonymously from GHCR. The image's own declaration is label **version 1** (`swhurl-v2 declaration` refuses it: only
  version 2 is supported) and the record it was first selected with (`1d041e97`) states `offers`, which the release
  decoder refuses, so the record was the `57c76acb` translation of that one: same source commit, digest, description,
  publications and `documents` roles. Its `release-id` reproduced the ID `57c76acb` computed
  (`rel-sha256:8ce8ff7f…`), so the older release was stated byte for byte rather than invented.
- **Checked live:** `swhurl-v2 select-release --expect inst-sha256:7a32eaf6…` moved only staging's `release`;
  `make v2-render` wrote one compiled file and the offers annotation. After `make flux-reconcile` the staging pod ran
  `ghcr.io/samclement/swhurl-try-30@sha256:7772200b…` and was Ready. `swhurl-v2 promote --expect
  inst-sha256:23d6ca1e…` (production's own instance revision) printed `prod: sha256:10d2131f… -> sha256:7772200b… at
  9e2b0820b543` and wrote production's record pair and compiled file; after the reconcile the production pod ran the
  older digest and was Ready. `make v2-deploy` then moved staging back to `26-fd0b84a`, one more promotion carried
  production back, and both pods ran `sha256:10d2131f…` Ready.
- **What the command decided and what it did not:** staging's release reached production with production's
  configuration, grants, calls, storage and broker identity unchanged; the direction is a person's reading, because a
  release states no build order.
- **Two defects the proof found:** (1) a rollback to an image built before declaration label
  version 2 needs its release record hand-written in the current shape, since neither the image's label nor the
  record that first selected it decodes today, and every app's previous image is version 1; (2) `promote --egress`
  compiled production with the whole allocation while `render` and `deploy` pass it only when the allocation records a
  grant (`allocatedFor`), so it put this worker behind the proxy — proxy variables and a NetworkPolicy rule — which
  `make v2-render` then removed; the documented invocation omitted `--egress`. (2) is **fixed the same day** in
  `orchestration.egressOf`;
  (1) is closed by a one-way conversion of the old record, not a reader ([the rule](v2-status.md#durable-decisions)).
- **Not exercised:** a rollback of production that retains data across the boundary (this instance has no database),
  the console's promotion path for a rollback (the CLI ran it, so the held-PR rule was not seen in a browser), and a
  rollback to an image that states declaration label version 2 (no app has published a second such image yet).

## The console's New app is v2's, live (1 November 2026)

- **What changed:** `830c6f20` moved the console's **New app** form onto `swhurl-v2 create` (then an `edit` per
  further choice and `render`) and deleted `make app-new` with its generator, flags, fixtures and check path. The
  console image Validate built from it is `src-6d4fe4ee62d4bd45`, pinned in `4f47097f`.
- **Checked live:** `make flux-reconcile` rolled the console; `bin/agent-cli console` reports the running image equal
  to the pinned one with the deployment rolled out and one pod Ready with no restarts, and the dashboard and
  notification-checker jobs ran on the new image (`src-6d4fe4ee62d4bd45`) instead of the previous one. Inside the
  running pod, `merge.ACTIONS['new']` is `gated=False`, its first command is `create`, and `v2.available(...)` is
  `True`, so the form's job has the binary it calls. `https://console.homelab.swhurl.com/new` answers **302** to the
  Google sign-in when signed out, as every signed-in route does. `make verify-platform` passed with no warning and
  `make app-status` listed the ten instances, all v2-owned.
- **Checked offline:** `make check` green (716 Python tests, including the form's route, the interrupted-job resume
  asserting the `create` arguments and a held pull request, and `app-repo`'s printed `create` line);
  `make check-templates` 0 problems and 2 warnings, the `job` kind v2 does not model.
- **Not exercised:** a signed-in load of the live form and a creation through it — both create a real public GitHub
  repository, so they are the operator's, with a `swhurl-try-<n>` name so it can be removed with its repository and
  package. A created app with a database, a promotion and a rollback are likewise unexercised.

## A new app created from its own image, live (1 November 2026)

- **What changed:** `swhurl-try-33`, made by `make app-repo NAME=swhurl-try-33 TYPE=web-app` from the TypeScript
  template at `v0.2.25`, became the first instance a new app got from v2 alone: `swhurl-v2 create` resolved
  `ghcr.io/samclement/swhurl-try-33:4-84ca549`, read the image's version 2 declaration (128 MiB, web runtime,
  `events` and `flags` documents, the app's description), checked the revision label against the tag, minted its
  broker identity and wrote six record files with the documents byte for byte. `make v2-render` wrote the compiled
  instance, its unit and its proxy port; the unit's line in `clusters/home/kustomization.yaml` was the reviewed edit.

- **Checked live:** the image's own config blob (read anonymously from GHCR) states
  `schemaVersion 2, memoryMiB 128, documents [events, flags]`. After `make flux-reconcile`, the pod ran `1/1` and
  `make app-status` reported `Healthy`, Git desired and applied at the same revision, the running image equal to the
  record's digest `sha256:b51d3e0f…`, and team `demo`. `swhurl-v2 observe` returned **`verdict: running`**, with
  `unit`, `unit.revision`, `release`, `workload`, `image`, `ready` and `replicas` all as intended, and the backup
  block `stale/no_runs` as expected for an instance that has not run a backup. The HelmRelease carried the offers
  annotation `84ca549` and the description the image states.
- **Checked offline, against the live records:** the console's own catalogue reader, given the rendered folder,
  returned no problem, one event parsed from `asyncapi.yaml` and the `shout` flag from `flags.json` — no
  `source.yaml` exists to read.
- **Then removed:** `swhurl-v2 remove`, `make v2-render`, and the namespace, HelmRelease and unit were gone after the
  reconcile; the repository and its GHCR package were deleted with the tokens in `secrets/`, each delete confirmed
  and a follow-up read returning `gone`.
- **Two defects the proof found and fixed:** the template's rendered `container.yml` still named the previous
  release's reusable workflow, so the first app made from `v0.2.24` built a version 1 label and `create` refused it
  (TypeScript `v0.2.25` and Kotlin `v0.2.24` point a new app at their own release); and the migration acceptance
  test demanded a frozen predecessor for every committed instance, which a created app never has.
- **Not exercised:** a created app with a database (this one is web with a volume and a backup CronJob, but no
  backup run), a created app's promotion (this throwaway had no production), and a created app's rollback.

## Every image states its documents, and the productions follow (1 November 2026)

- **What changed:** both stack templates pin the platform at the commit whose build writes declaration label version
  2 (TypeScript `v0.2.24`, Kotlin `v0.2.23`). The six app repositories with instances took the template and published
  images whose labels carry their OpenAPI, AsyncAPI and flags; `swhurl-v2 deploy --calls … --egress …` moved every
  staging instance to its newest image, and one reviewed `swhurl-v2 promote` each moved `demo-orders`, `demo-shop`,
  `swhurl-try-10` and `swhurl-try-30` production to its staging's release. The three throwaways without production
  (`swhurl-try-13`, `-31`, `-32`) were removed with `swhurl-v2 remove`; none kept a volume, so no data was deleted.
- **Checked live:** `make flux-reconcile` applied the new HelmReleases; `make verify-platform` reported **93 OK, 0
  warnings**; `make app-status`-equivalent inventory shows **10 instances**, all v2-owned, each running the digest
  its record states, and the four productions running exactly their staging's commit and digest (`demo-orders`
  `e4e9a39f`/`573d39f88232`, `demo-shop` `3bf4f9cf`/`663a105fd982`, `swhurl-try-10` `f3065a3e`/`dbf85b168a8d`,
  `swhurl-try-30` `fd0b84a0`/`10d2131f021d`). The offers annotations now name those commits, and `demo-orders/prod`
  still states its API path. The namespaces and HelmReleases of the three removed throwaways are gone.
- **What the deploy proved:** `deploy` decodes the label before writing anything, so every one of the six images was
  read as a version 2 declaration — the first run refused the three database instances until `--egress` named the
  allocation, which is the model working rather than a bypass. The documents in `v2-records/…/offers/` are the
  images' own bytes, not a predecessor's copy.
- **Checked offline after the change:** `make v2-render`, `make check-v2` (**194 files, 0 differ**), `make check`,
  `make check-templates` (7 app types, 0 problems, 2 warnings for the job kind) and `make check-docs`.
- **Removed with the throwaways:** the three repositories and their GHCR container packages, deleted with the tokens
  in `secrets/` (verified present before use; every delete answered `deleted` and a follow-up read answered `gone`).
- **Not exercised:** no image built from the updated template has been *created* (`swhurl-v2 create`) on the cluster,
  so the create path is still proved offline only; the console's app page has not been reloaded in a signed-in
  browser since the records changed; and a rollback (a promotion of an older release) is still unperformed.

## The declaration travels with the image, offline half (1 November 2026)

- **What changed:** the label an image build writes is **version 2** and carries the app's documents — its OpenAPI,
  AsyncAPI and flags — beside the facts version 1 already stated; `memoryMiB` is required, the documents' roles are
  fixed (`api` → `openapi.json`, `events` → `asyncapi.yaml`, `flags` → `flags.json`), and version 1 is refused by
  name. A release states `documents` (the roles it carries) where it used to state the commit its documents were read
  at, so rendering decides whether to write the offers annotation from the record alone; the annotation renders the
  image's own `source.commit`. `create` and `deploy` write the image's documents into `offers/` byte for byte;
  `migrate` takes the roles from a predecessor's folder; the console reads a role by its fixed name with no
  `source.yaml` and no v1 record branch; and `check-templates` runs the producer and `swhurl-v2 declaration` instead
  of `app-new` ([contract](iteration-2-plan.md#10-the-declaration-travels-with-the-image-approved-1-november-2026)).
- **Checked offline:** `cd v2 && go test ./...` (every package), `make check-v2` (208 files compared, 0 differ),
  `make check` (764 tests, 0 failures; `check-docs` 0 errors), and `make check-templates` with the built binary —
  **7 app types, 0 problems, 2 warnings**, the warnings being the `job` kind v2 does not model yet. A version 1
  label run through `swhurl-v2 declaration` is refused by name: `unsupported: schemaVersion: only version 2 is
  supported`.
- **Identities re-derived once, deliberately:** 13 release records (new `documents` roles and `releaseId`), their
  instances' `release` fields, `v2-records/calls.json`, the egress allocation's revision and every compiled file and
  instance unit under `v2-apps/` were re-rendered; the kernel's goldens, the legacy fixtures and `archtest/api.txt`
  were updated by their own `-update` paths, not by hand.
- **After the push, `7b2f0cd8`:** Validate, Render and the pages build passed (4 runs, 0 failed). `make
  flux-reconcile` applied the re-rendered HelmReleases, and `make verify-platform` reported **93 OK, 0 warnings**;
  the live annotation now names each release's own source commit — `demo-notifier` staging `bd44c68` (it had
  rendered the documents' separate commit before) and `demo-orders` production `868c731`. Nothing restarted: the
  annotation is metadata, and the only other changed field is a release identity no pod reads.
- **Not exercised:** no image carries a version 2 label yet, so nothing has been created or deployed from one on the
  cluster. The nine app repositories are still at template pins that write version 1, and §10's live half — the
  repositories at a new tag, `deploy` over `v2-records`, one promotion for each of the four apps with production,
  then `observe` on a running instance — is the gate. `make app-new` and the console's New app form are unchanged.

## `create`: a new app's records come from its image (1 November 2026)

- **What changed:** `swhurl-v2 create` states a new app's staging records from the image its repository publishes —
  the image's own declaration label, its revision label checked against the tag, and the `linux/amd64` manifest's
  digest — mints its broker identity (the seed encrypted through `sops`, written before the record that names the
  key), and writes records only. The allocation, the compiled files and the unit are the whole tree's, so the next
  `make v2-render` writes them ([contract](iteration-2-plan.md#9-the-create-path-implemented-1-november-2026)).
- **Checked offline, against the real registry:** `swhurl-v2 create --image ghcr.io/samclement/demo-orders:73-7fd0704`
  wrote four records into a temporary tree, stating digest `sha256:f41173699743…`, commit `7fd0704d1e0b…`, `sqlite`
  and `publishes: [created]`, and refused the first time without `--memory-mib`, because that image's declaration
  states no memory floor. In a detached worktree holding those records, `swhurl-v2 render --records v2-records --out .
  --revision HEAD` exited 0, wrote the instance's files and unit and gave it proxy port `30106` with the backup host;
  `render --check` then compared with no differences, and `make check-apps` passed — and failed on its team rule once
  the record's team was changed to an unregistered name.
- **Checked offline:** `go test ./...` in `v2/` (new tests for the reference split, the creation's rules, the use case
  and the command), `make check-v2` (208 files compared, 0 differ) and `make check` (98 and 758 tests, 0 failures;
  `check-docs` 0 errors, 0 warnings).
- **After the push, `8c0d10e1`:** Validate, Render and the pages build all passed, `make flux-reconcile` moved nothing
  (the commit changes Go source and docs, no manifest) and `make verify-platform` reported **93 OK, 0 warnings**.
- **The one live effect of the change, `56ece454`:** because `v2/` is part of the console image's hash, Validate's
  console-image job built and pinned `src-e2b013c6dbe29121`; Flux rolled it out (`1/1`, no restarts) and both checker
  jobs ran on it (`console-dashboards` and `console-notifications` at 15:08, each `ok` on that image). `make
  verify-platform` on the final head, `bc3108dc`, is **93 OK, 0 warnings**.
- **Not exercised:** no instance was created on the cluster, so nothing here is live readiness: `observe` has not
  said `running` for a created instance, `make app-new` and the console's New app still write v1 records, and the
  conversion of a whole template-rendered app (its documents, its first promotion) is untested end to end.

## Phase 5 is void: no app repository has a v1 Deploy workflow (1 November 2026)

- **What changed:** the deletion plan's phase 5 was "remove the eight app repositories' v1 `deploy.yml`". Verified
  on GitHub: no app repository has `.github/workflows/deploy.yml`, and none ever had one on `main`. The nine
  repositories with records (`demo-orders`, `demo-shop`, `demo-shopper`, `demo-notifier`, `swhurl-try-10`, `-13`,
  `-30`, `-31`, `-32`), the three older public ones (`hello-ts`, `swhurl-try-19`, `swhurl-try-20`), and both stack
  templates at their pins in `tools/swhurl/apps/contract.py` carry only `container.yml` → `app.yml` (a template
  has `app.yml` and `template.yml`). `container.yml` has `contents: read, packages: write`; none writes platform
  Git. The only v1 Deploy workflow was this repository's, started by Flux's image dispatch and deleted on
  1 November (`f6ba34a8`). **Phase 5 is closed with no external change, and the deletion plan's phases 0–5 are
  done.**
- **What is actually left:** a new app's create. `make app-new` still writes `apps/<app>/<env>/` and its unit, and
  the console kept its own v1 record reader until v2 had `create` (that reader is deleted by
  [§21](iteration-2-plan.md#21-the-apps-inventory-and-connections-in-go-approved-8-november-2026)); `swhurl-v2`
  has no create command. The next gate is a decision brief for it, not an external repository edit.
- **Docs corrected in the same change:** the gate in [v2 status](v2-status.md), the deletion plan's status, phase 5,
  decision 3 and new-session prompt, the registry row in [workstreams](workstreams.md), the stale "one live" rows
  for selective replacement (all 13 instances are v2's), the gap row that still said `make app-sync` writes the
  proxy, and two hand-written comments (`platform/egress/helmrelease.yaml`, `platform/console/nats.sops.yaml`).
- **Checked, offline:** `make check-docs`, `make check-v2`, `make check-apps`, `make check-repo`,
  `make check-lint` and `make check`; no cluster action, and the two comments change no object's values.
- **Not exercised:** a private app repository (none is documented; app repositories are public) was not readable
  anonymously and is not claimed to be checked. The generated headers in `platform/notify/routes.yaml` and the 13
  `offers/source.yaml` still name deleted commands: changing them means re-running their writers, and for
  `routes.yaml` that is a `tools/` change and therefore a console rebuild; left for the create slice.

## Every page and message names a command that exists (1 November 2026)

- **What changed:** the v1 edit commands went in phase 3, but the pages, the console's pages and the strings the
  tooling prints still named them. `docs/apps.md`, `console.md`, `services.md`, `architecture.md`,
  `contributing.md`, `operations.md`, `README.md`, `GLOSSARY.md` and `apps/README.md` now name what v2 does
  (`swhurl-v2 edit --set …`, `promote`, `remove`, `make -s v2-render`) or say that nothing does it yet (a Secret's
  value, an alert setting, a first production, an egress grant). So do `app-new`'s help and refusals, `app-status`'s
  hints, `policy.py`'s rules, notify's BAD line, `declaration.py`'s refusal for a grant field, and the console's
  `/new`, `/teams`, egress and catalogue pages. Record paths follow the cutover: an instance is
  `v2-records/<app>/<env>/` and what it compiles to in `v2-apps/instances/<app>/<env>/`. `609f40d5`.
- **Checked, offline:** `make check` (758 tests, 0 failures), `make check-lint`, `make check-repo`,
  `make check-apps`. Validate run `41291867891` passed every job and Render `41291867807` passed.
- **Found: the v1 Deploy workflow was failing hourly.** Its one step was `swhurl bot-deploy`, deleted with phase
  4's command sweep, so run `41292067360` (09:12) ended on `unknown command: bot-deploy`. Every instance is v2's, so
  it had nothing left to deploy: `f6ba34a8` deletes `.github/workflows/deploy.yml`; `deploy-v2.yml` already takes
  the same `repository_dispatch`, hourly schedule and manual run. The comments that named it follow (the
  image-dispatch Alert, Render's header, `bots.py`, the architecture/services/README pages, the deletion plan).
  Validate `41293851156` and Render `41293851236` passed; Validate pinned console image
  `src-314d91fa8c3b13f6` (`e18a3f38`).
- **Live:** `make flux-reconcile` applied `f6ba34a8`; `make verify-platform` **93 OK, no BAD or WARN** — every one
  of the 13 Flux units Ready, `13 instance(s) each have a port of their own`, `13 declared stream(s) and
  consumer(s)`, the profile's one signing key, and the console running `src-314d91fa8c3b13f6`, built from the
  current tooling. A manual [Deploy v2 run](https://github.com/samclement/swhurl-platform/actions/runs/41294180019)
  after the deletion succeeded with `0 changed, 9 unchanged, 0 refused, 0 failed` and `Nothing changed.`, so the
  dispatch, schedule and manual paths all reach the workflow that remains.
- **Not exercised:** the console's changed page text in a signed-in browser (the image carries it; the pages are
  unit-tested). Two generated files still say the old names inside their own header —
  `platform/notify/routes.yaml` ("make app-sync") and `v2-records/<app>/<env>/offers/source.yaml` ("make
  app-offers") — because their bytes are written by writers this change did not re-run; changing the header means
  regenerating them. The eight app repositories' v1 `deploy.yml` remains phase 5, outside this repository.

## The checks read v2's tree (31 October 2026)

- **What changed:** `make check-apps` no longer renders the `apps/` instances: it runs v2's own
  `render --check` — every `v2-records` instance compiled and compared with the files Git holds, the same
  comparison `make check-v2` makes — then checks that each app record states a team registered in
  `apps/teams.yaml`, that the notify routes are that registry's, and that the three template fixtures still pass
  the Helm policy. `make verify-platform` reads `v2-apps/instances/`: the isolation check compares the namespace
  labels, quota and NetworkPolicy each instance declares with the live objects (only the labels Git states), the
  events check the declared streams and consumers with NATS, and the egress check
  `platform/egress/allocation.json`. Its v1 branch, its "0 instance(s)" path, `check_secrets` and v1's
  `egress.problems` are deleted. The Image Automation check, the backup's expected releases and notify's channel
  ownership read `v2-records/` now, and `apps/signing-keys.json` is deleted: `verify` compares the profile's
  `auth.keys` and `auth.issuer` with the cluster, and `platform/auth/` is rendered from the same block.
- **Checked, offline:** `make check` (759 tests, 35 render entrypoints, 0 errors, 0 warnings), `make check-apps`
  (3 fixture instances, the render check, every record's team), `make check-v2` and `REQUIRE_HELM=1 make check-v2`
  (208 files, 0 differ), `make check-repo`, `make check-lint`. `check-apps` needs Go now — Validate's `apps` job
  and Deploy install it — and still renders the fixtures with Helm, so the chart cache stays.
- **Checked, live (`make verify-platform`, exit 0, 93 OK, no warning):** the console image caught up along the
  way — Validate's deploy job pinned `src-50207ca800b0ebef` on `e57d1348`, Flux applied it, and the check reports
  it "built from the current tooling" (`253c0b7d`). The app checks named **13 instances from v2's tree**: "13 app
  namespace(s) have a registered team, the platform quota and a NetworkPolicy", "13 declared stream(s) and
  consumer(s) exist in NATS", "13 instance(s) each have a port of their own", and "v2/testdata/profile.json states
  the cluster's 1 signing key(s)". The first two runs reported all 13 namespaces as differing, because the cluster
  adds `kubernetes.io/metadata.name` and Flux's two labels to the namespace it applies; the check now compares only
  the labels Git states.
- **What the first Validate run caught (and the second one fixed):** the console-deploy job's pin still ran `make app-sync` (deleted in
  phase 3), so the pin step failed before the checks — the Render workflow's own step and `bots.render` called it
  too. All three run `make v2-render` now: v2's whole-tree render, writing only when the tree disagrees with the
  records. That run's other jobs, `check-apps` included, passed.
- **Not exercised:** `check-apps` on a tree whose records and compiled files disagree (the render check owns that
  and its output is passed through), a live namespace whose label Git also states with another value (only the
  positive path ran), and the `app-new` create path's v1 rendering, which still needs Helm — phase 5's templates.

## The first live console edit, and the frozen fixture it found (31 October 2026)

- **The console opened the change.** After the image carrying the binary rolled out (`0a814aec`, image
  `src-e6fafbc902b0f451`), job #40 ran the app page's **Scale** form for `swhurl-try-10/staging` with memory
  **128 → 192 MiB**. It wrote `v2-records/swhurl-try-10/staging/instance.json`, the compiled HelmRelease, and the
  revision lines in `v2-records/calls.json` and `platform/egress/allocation.json`, and opened **PR #100** without an
  `auto-merge` label. The PR was **closed unmerged**: Validate failed.
- **What CI found was v2's test input, not the edit.** `make check-v2` runs `TestMigrateReproducesCommittedInstances`,
  whose predecessor snapshot read the **live** `v2-apps/.../helmrelease.json` while its expected records are the
  frozen migration. The PR's compiled HelmRelease states 192 MiB, so migrating the same frozen v1 records produced
  192 MiB against the committed 128 MiB. Any instance edit would have failed the test this way. The test now reads
  only `v2/testdata/legacy/<app>/<env>/helmrelease.json`; the eleven instances that lacked a frozen copy gained one
  from the compiled set, whose replicas, memory and claim match their migrated records. No record or rendered file
  changed in the fix.
- **Verified:** the focused Go test passes, and `make check-v2` passes with `render --check` at **208 files,
  0 differ**.
- **The change and its revert are live.** The repeat opened **PR #101** (job #41); it merged as `83705c4d` after
  Validate passed. Flux applied it, `swhurl-try-10/staging` reached **Healthy** with Helm release v47, the Deployment
  stated **192Mi** request and limit, and its pod was ready with no restarts. The console then opened **PR #102**
  (job #42, memory **192 → 128**); it merged as `ffc3e2cc`, Flux applied it, the instance reached **Healthy** with
  Helm release v48, the Deployment stated **128Mi** again, and its pod was ready with no restarts. `make
  verify-platform` passed after both merges.
- **Not exercised:** a v2 promotion through the console. The live edit proves `edit` and `render`; a promotion also
  needs a staging release that already exists in production, and the operator has not asked for one.

## The console writes v2's records, offline (31 October 2026)

- **What changed:** the app page's forms run v2's binary. `tools/swhurl/console/v2.py` is the one adapter — the argv,
  `v2-records`, the profile, the `@base` revision filled at the PR head and v2's refusal verbatim — and
  `merge.py` gained seven actions, each `edit`/`remove`/`promote` followed by `render`: **v2-scale** (replicas and
  memory MiB), **v2-expose**, **v2-connect**, **v2-disconnect**, **v2-allow**, **v2-remove** and **v2-promote**.
  `proposal.py` runs them in the temporary checkout and never auto-merges one; `routes/instance.py` builds them from
  the forms (whole-list connections and allowed callers, no host), and `review_promotion` shows the v2 review.
  The banner that said a v2 instance's records were not writable is gone. `routes/new_app.py` is disabled: `/new` names
  `make app-repo`, `make app-new`, `swhurl-v2 migrate` and deleting the v1 records/unit, and `POST /new/repo`
  answers **409** with the same pointer. Its resume route remains, because `make app-new` is the kept v1 create path.
- **The operator's option 1:** every v2 PR is held. None of the seven v2 actions has an automatic rule; the gate's
  v1 read, judge and merge-time `app-sync` are untouched until phase 3 deletes them. A console image without the
  binary answers the phase-1 fallback (**409**, naming the command to run in your own terminal) instead of failing a
  job. The console parses no v2 record and writes no `apps/` v1 record for a v2 instance.
- **Verified offline, on this tree:** `PYTHONPATH=$PWD/tools uv run --frozen python tests/run.py -k console` —
  **257 tests OK**, including `test_console_v2` (**16**): the v2 page's forms, all six change routes, the argv, the
  refusal and the no-binary fallback, the PR carrying only `v2-*` paths and **no** `apps/` record, and a review page
  that says the PR needs manual review. `make check` — **1028 tests OK**; `make check-v2` — every Go package and
  `render --check` **208 files, 0 differ**; `make check-docs` — 0 errors, 0 warnings; `uvx ruff@0.16.9 check tools
  tests devtools bin/agent-cli` — all checks passed.
- **Tests changed, and why:** `NewRepoRouteTests` was deleted because the form it tested is gone; `NewAppRouteTests`
  became three assertions (the disabled page names the route, `POST /new/repo` is **409**, a cross-site POST is
  **403**); `WriteRefusalTests` now exercises the no-binary fallback; `ActionTableTests` includes every v2 kind and
  checks a v2 action owns its records and rendered files but never a v1 record. `NewAppRouteTests`' old form
  expectations could not describe a page that no longer creates an app.
- **Nothing live changed.** No cluster read or write was made for this change, no pull request was opened, and no
  branch or image was pushed. The only effect reaching the cluster is the normal console image rebuild when this
  reaches `main`; it now carries the built `swhurl-v2`.
- **Not exercised:** the first live edit (a throwaway instance, its change and revert, waiting for the operator's
  confirmation); a real console PR opened, validated and merged by hand; a signed-in browser clicking a v2 form;
  the resume route against a real interrupted creation; and a deployed console image actually running the binary.
  **Activity's progress after a v2 PR merges is now read from v2's tree** (phase 3): `stages.render_targets` reads
  `v2-records/` and `v2-apps/`, and `progress` treats the record pair as the render because v2 commits records and
  manifests together. It is tested offline against v2 targets; no live PR has been watched through it yet.

## The derived tree comes from v2's own records (31 October 2026)

- **What changed:** `swhurl-v2 render` (commit `404b0bdd`) derives the resolution, every instance's compiled folder
  and unit, the egress allocation and the proxy's files, and the auth/users/reloader documents from `v2-records/`
  alone, and `--check` compares all of it with what Git holds. `v2/check-rendered.sh` is that one call, so
  `make check-v2` and CI now compare `v2-apps/` and the `clusters/home/app-*.json` units too. The console image
  builds the binary from a pinned Go stage and hashes `v2/` (`e9ad42de`).
- **Nothing live changed, and nothing was applied.** The only live effect is the console image rebuilding with the
  binary inside when this reaches `main`; Validate's deploy job pins it as usual. No cluster read was made for this
  change and no manifest differs.
- **Verified offline, on this tree at `9616bf06`:** `render --check` reports **208 files checked, 0 differ** with
  `git status` unchanged, with and without `--revision`; a one-field change to
  `v2-records/demo-shopper/staging/instance.json` exits 1 naming
  `v2-apps/instances/demo-shopper/staging/helmrelease.json`, writes nothing, and was reverted; `make check-v2`
  (gofmt, vet, 20 packages, `check-rendered.sh`) and `make check` (1031 tests, `K` unset) are green.
- **Not exercised:** the image build itself (no container build was run here) and the live console rollout of an
  image carrying the binary; `render`'s write path against this repository (only `--check` ran); the doc/assets a
  write would prune, which `--check` cannot see; and a render interrupted part-way, which can leave earlier files
  written.

## The console reads v2 and writes nothing (31 October 2026)

- **What changed:** the console's one Git reader reads `v2-records/<app>/{app.json,<env>/instance.json,release.json}`
  and composes the declared connections with what runs; a v2 instance's page offers no change form and names
  `swhurl-v2 edit`, `promote` and `remove` instead, and the two POST paths refuse in the same words (deletion plan,
  phase 1). The egress and schedule forms went with the two facts v2 does not model.
- **Two live reads were wrong, and the fix is what the pages now show.** A v2 instance's Ingress and its
  `<app>-callers` allow-list are objects of their own, so the live reader had been seeing neither: every app page
  and the Deployments list had no web address, no API URL and no "called by". The console lists ingresses now; the
  allow-list is derived from the callers' own rendered `SWHURL_SERVICE_<APP>_URL`, which v2 writes for a *resolved*
  pair. Checked against the live ConfigMaps: `demo-shop/staging` is called by `demo-shopper`, `demo-orders` by
  `demo-shop`; the catalogue names `demo-shopper` as `demo-orders`' consumer.
- **The first deploy broke every instance page, and the second fixed it.** The console image deployed at
  `f3271a02` listed ConfigMaps cluster-wide, which `platform/console/rbac.yaml` does not allow: `/apps`, `/catalogue`,
  `/egress` and every app page answered `502` with `configmaps is forbidden`. The read was reverted (`e2555e7c`) and
  replaced by the derivation (`1942e141`), so the console's RBAC is unchanged and it still reads no ConfigMap outside
  its own namespace.
- **Applied live (`77b283ba`, image `src-ef5da49e447a3c90`):** the console rolled out, and through a port-forward with
  the identity header these answer `200`: `/`, `/apps`, `/catalogue?env=staging`, `/egress`, `/platform`, and the
  pages of `demo-shop/staging`, `demo-orders/staging`, `demo-shopper/staging`, `demo-notifier/staging`,
  `swhurl-try-10/staging`, `swhurl-try-13/staging`, `swhurl-try-30/staging`, `swhurl-try-31/staging` and
  `swhurl-try-32/staging`. `demo-shop/staging` renders its host, its `team:demo` grant, its three declared
  connections, the v2 banner naming the three commands, and **no** `<form class="wizard">`; `demo-orders/staging` and
  `swhurl-try-13/staging` likewise.
- **Checks:** `make check` (1023 tests) and `make check-v2` after each commit; `make verify-platform` reports the
  console image built from the current tooling, **94 OK, 0 WARN**, and the GitHub tokens accepted.
- **Not exercised:** a signed-in browser behind the real oauth2-proxy (the header was set by hand); the promotion
  review page's refusal for a v2 instance (unit-tested only, and its page is now unreachable from the app page); a
  v1-owned instance's page (there is none — the `app-new` path is unit-tested with fixtures).

## The production cutover: four instances (31 October 2026)

- **What changed:** `demo-orders` and `demo-shop` production are v2's. `swhurl-v2 migrate` read their v1 records
  from a snapshot at `ff467306`, resolved each record's index digest to the platform manifest through the registry
  (`demo-orders` `sha256:d86ea1…` → `sha256:6e7fbd…`, `demo-shop` `sha256:e7e516…` → `sha256:a4b652…`), and wrote
  the pairs, seeds and offered documents under `v2-records/<app>/prod/`, the compiled files under
  `v2-apps/instances/<app>/prod/`, and the units as `clusters/home/app-<app>-prod.json`; v1's prod records and
  unit YAMLs are deleted, so each instance keeps one writer. The two move together because `demo-shop` calls
  `demo-orders`, and v1 cannot render a caller's call variables from a callee it no longer owns.
- **The remaining two (`9e099150`):** `swhurl-try-10` (`sha256:47c6f4c7…` → `sha256:b0b406cd…`) and
  `swhurl-try-30` (`sha256:b9dc9318…` → `sha256:d6b10b8a…`) followed in their own commit. Neither calls or is
  called; `swhurl-try-10` is the third SQLite instance and adopts its claim, `swhurl-try-30` is a worker with an
  events key and no storage. With them `apps/` holds no instance record, and v1's last database test went with
  the last v1 database instance.
- **The first production migration found a defect, fixed in the same change:** v2 derived every route host as
  `<environment>-<app>.<domain>`, which would have moved production from `demo-orders.homelab.swhurl.com` to
  `prod-demo-orders.homelab.swhurl.com`. Production now renders the bare app name, as v1 did; staging is unchanged
  and a kernel test pins both.
- **A live defect the same migration exposed, fixed:** the production images predate the `_FILE` variables, so
  `demo-orders` refused `demo-shop`'s first call with `401 this app is not configured to verify tokens`; a callee
  now also names its auth and callers ConfigMaps through `envFrom`, which an image built before the files reads
  from its environment, while an image that reads the files still prefers them and no value enters the template.
- **Checked offline:** `make check-v2` (all packages; `check-rendered.sh` finds `platform/` unchanged),
  `REQUIRE_HELM=1 make check-v2`, and `make check` after the change. The two frozen predecessors
  (`v2/testdata/legacy/{demo-orders,demo-shop}/prod/`) make `TestMigrateReproducesCommittedInstances` replay both.
- **Applied live (`d4e68b75`, then `5fe6b5e8`):** all 34 Flux units `Ready` at each revision. Each deployment
  runs the manifest digest its record states (`demo-orders` `sha256:6e7fbd…`, `demo-shop` `sha256:a4b652…`),
  `1/1` ready, one rolling restart as the pin moved from the index to the manifest and one more for the envFrom
  fix. The PVCs are the same volumes — `demo-orders` `pvc-9f7bac9d…` created 12 October, `demo-shop`
  `pvc-a205a858…` created 19 October — and `GET /` on `demo-orders` returns the order it held before the
  migration (`at 2026-10-19T07:56:11.743Z`), so the app reads its existing data back.
- **The first call exposed the file-variable defect, and the fix is proved by the call:** before `5fe6b5e8`,
  `demo-shop`'s `/api/shop` got `401 this app is not configured to verify tokens`; after the rollout the same
  request returns its `latestOrders` and `demo-orders` logs `GET /orders 200 caller.type=app caller.id=demo-shop`.
- **Checks:** `make verify-platform` reports **94 OK, 0 WARN** — all nine staging Image Automation checks are
  `deployed`, and the six SQLite backups include the two migrated production instances (their releases are read
  from `v2-records/`). `swhurl-v2 observe` says `running` with backup `current` for both, `make app-status`
  reports Healthy with the running digest matching the desired one, and the production and staging hosts return
  `302` signed out. The graph still works: `demo-shopper` `work done`, `demo-shop` `request handled`,
  `demo-orders` `request handled` (including `caller.id=demo-shop`), and `demo-notifier` `event received:
  demo-orders.created …`.
- **The last two, live (`52f257bc`):** all 34 units `Ready`; `swhurl-try-10` runs `sha256:b0b406cd…` on the same
  PVC `swhurl-try-10` (`pvc-7fcdc65c…`, created 11 October) and its host returns `302` signed out;
  `swhurl-try-30` runs `sha256:d6b10b8a…` and logs `work done` every minute. `observe` says `running` for both
  (try-10's backup `current`, try-30's `not_applicable`), and `verify-platform` passes with no warning. Its count
  is one lower because v1's branch now sees no v1 instance; that branch is the deletion's job.
- **The facts that branch no longer checks, checked directly:** all four production namespaces carry their team
  label (`demo` twice, `payments`, `insights`), a ResourceQuota and their policy (`<app>`, plus `<app>-backup`
  where the instance has a database); each port is in the allocation (`demo-orders` 30111, `demo-shop` 30112,
  `swhurl-try-10` 30113, `swhurl-try-30` 30110).
- **Not exercised:** `verify-platform`'s v1 branch, the `app-*` commands and v1's readers still exist (and check
  nothing for an app now), and v1's repository writer is still present. The deletion is the next gate.
- **Not exercised:** `swhurl-try-10` and `swhurl-try-30` production, and the v1 deletion.

## A migrated record states the platform's digest (31 October 2026)

- **What was wrong:** five `make verify-platform` warnings after the staging cutover, one per migrated instance whose
  record stated the **index** digest v1's image automation had selected (`sha256:ce86ab…` for `demo-orders`) where the
  register names the image by its `linux/amd64` manifest (`sha256:a030c3…`). The image was the same bytes; the record
  was not. `migrate` copied the predecessor's digest and asserted the manifest media type over it, so nothing in v2
  could have caught the mismatch — the assertion was never read.
- **What changed:** `orchestration.Migrate` asks the registry, through the reader the command builds for the image the
  release names, about the digest the record states, and states the digest and media type the registry answers with.
  The read happens before anything is written, so a registry it cannot read fails the migration rather than recording
  an unverified claim. `adapters/registry.Describe` now takes a *reference* — a tag, or an image digest, as the
  registry's own API does — and obtains its own token: until then only a caller that had listed tags first could read,
  which `deploy` did and a migration holding a record's digest does not (a fresh reader got `unavailable: registry:
  forbidden`). `registrytest`'s scenario keys one reference by its digest, so both readers prove the widening.
- **The records were re-run, not patched:** all nine migrated staging instances' pairs and compiled files were produced
  again by `swhurl-v2 migrate` from the revision their v1 records last existed at, and the frozen predecessor
  fixtures under `v2/testdata/legacy/*/*/migrated/` with them. The only differences are the artifact digest, the
  release and instance identities that hash it, and the compiled HelmRelease that pins it; the instance's other
  facts, its seed, its offered documents and the unit are byte-identical, so nothing else was rewritten.
- **Checked offline:** `make check-v2` (gofmt, `go vet`, every package's tests, the archtest baselines updated for the
  widened `Describe` and `Migrate` signatures, and `check-rendered.sh` reporting `platform/` unchanged) and
  `make check` (1034 tests) with the documentation checks after this record. New tests: the digest reference in the
  shared registry contract, a fresh reader authorizing its own `Describe`, a migration stating the resolved manifest,
  a registry that cannot be read writing nothing, and the one-line summary naming the resolution.
- **Verified live (31 October 2026, `897675a5`):** pushed and `make flux-reconcile` — all **34 Flux units** `Ready` on
  that revision. Each of the seven re-rendered deployments runs the manifest digest its record states (`demo-orders`
  `sha256:a030c3…`, `swhurl-try-31` `sha256:c54029…`), `1/1` ready, one rolling restart as the pin moved from the
  index to the manifest; nothing else moved — the staging namespaces keep their 11–20 October creation timestamps and
  the `demo-orders` and `demo-shop` PVCs are still Bound to the same 18- and 12-day-old volumes. `make
  verify-platform` reports **90 OK, 1 WARN**: the Image Automation check names all nine staging instances `deployed`
  with no digest warning, and the one warning is the console image being older than `tools/`, which this commit does
  not touch (its inputs last changed at `d3ae58ab`). The graph works across the restarts: `swhurl-try-30`, `-31` and
  `-32` log `WORK DONE`, `demo-shopper` `work done`, `demo-shop` and `demo-orders` `request handled`, `demo-notifier`
  `event received: demo-orders.created …`, and `swhurl-try-13` logs no `Permissions Violation`;
  `https://staging-demo-shop.…` and `https://staging-demo-orders.…` return 302 signed out; and `make app-status
  APP=demo-orders ENV=staging` says `Healthy` with the image desired and running equal. `make v2-deploy` then
  reports all nine `unchanged`, so the hourly Deploy workflow has no digest to rewrite. Validate, which runs
  `REQUIRE_HELM=1 make check-v2`, had been red since `ce9e717c`: moving demo-orders/staging to v2 removed
  `apps/demo-orders/staging/backup.yaml`, which `TestBackupMatchesTheCommittedJob` reads, and without that
  variable the test skips locally. The document is frozen at `913046e5` in
  `v2/testdata/v1-demo-orders-staging-backup.yaml` and the skip guard is gone; Validate passes at `a3e1b056`,
  and after its deploy job committed the console image (`29101901`, all 34 units `Ready` on it)
  `make verify-platform` reports **91 OK, 0 WARN**.
- **Not exercised:** the four production instances (1b), and a delivery through the hourly Deploy workflow to a record
  this migration wrote.

## The cutover reaches the cluster (31 October 2026)

- **The whole staging fleet is v2's: nine instances.** `swhurl-try-30` (`bb7ae079`), then `swhurl-try-13`,
  `swhurl-try-31`, `swhurl-try-32`, then `demo-shopper`, `demo-shop` and `demo-orders` (with their volume), were migrated with `swhurl-v2 migrate` from a snapshot pinned at HEAD, their v1
  staging records and unit YAMLs deleted in the same commit, and their units switched to
  `clusters/home/app-<app>-staging.json`. Pushed, then `make flux-reconcile`: all four units `Ready`, each on the
  commit that carried its switch.
- **Identity held.** Every migrated namespace kept its own creation timestamp (no namespace was recreated), the
  streams kept their names (`staging-swhurl-try-30`, …) and `Ready`, the NATS users kept their keys (the pinned
  `platform/nats/users.json` and `platform/reloader/values.json` re-rendered byte-identical), and the deployments
  kept their digests. `swhurl-try-30`'s pod logs `worker started`, then `WORK DONE`, with no permission or proxy
  error.
- **What changed, as predicted before the commit** (the `kubectl kustomize` comparison of each v1 folder against
  v2's, run first): the image is pinned by digest with no tag, the memory request rises from 32Mi to 128Mi,
  `replicas: 1` is stated, v1's `platform.swhurl.com/render` annotation is gone, and the egress proxy variables are
  gone because v2 grants the proxy only to an instance that needs one. Each policy became deny-by-default egress
  with the peers its instance uses (cluster DNS, the collector's node address, NATS). No other object differed.
- **The demo graph works end to end.** `demo-shopper` logs `work done`, `demo-shop` `request handled`, and
  `demo-notifier` logs `received: demo-orders.created <id>` — the event whose publisher became v2's. `demo-shop`
  and `demo-orders` kept their PVCs (`demo-shop` → `pvc-f1ac6772…`, `demo-orders` → `pvc-af7da97f…`, both Bound)
  and their namespaces (created 12 October). Signed out, `https://staging-demo-shop.…` and
  `https://staging-demo-orders.…` return **302**.
- **A second defect, found and fixed the same hour:** with `demo-orders` v2-owned, `users` still built the events
  facts with the old "a v2 instance cannot state its publications" rule while `resolve` connected the pair, so the
  broker refused `demo-notifier`'s `MSG.NEXT` and `swhurl-try-13`'s `CONSUMER.INFO` (`Permissions Violation` in
  both logs). `users` now reads `resolve`'s one builder (`8333a842`); after the ConfigMap reached the broker
  (about a minute), the violations stopped and the notifier logged `received: demo-orders.created` again.
  `swhurl-try-13`'s retry loop ended at 10:56:07 and its consumer `swhurl-try-10-visited` is `Ready` — the first
  time its subscription has ever connected.
- **Open, from the same hour, then closed the same day:** `make verify-platform` reported **83 OK, 5 WARN** — each a
  migrated instance whose record stated the **index** digest v1 recorded (`sha256:ce86ab…`) rather than the platform
  manifest the register names (`sha256:a030c3…`). The deployment was unaffected (both reference the same image), and
  the decision — teach `migrate` to resolve the digest through the registry, rather than correct the records once or
  leave them to the hourly Deploy — was taken and implemented; see
  [the fix](current-state.md#a-migrated-record-states-the-platforms-digest-31-october-2026).
- **Not exercised:** 1b's four production instances, and a delivery (`make v2-deploy`) to any migrated instance.

## The cutover's write primitives, offline (31 October 2026)

- **What changed.** `v2/` gained the operator's write surface: `swhurl-v2 edit` (one named change to one instance's
  record, compiled and written with its files in one effect), `swhurl-v2 remove` (an instance's records, compiled
  folder, unit and auth object deleted, with both registrations edited and the app record dropped with its last
  environment), and a `files.Writer.Prune` that removes the files a compilation no longer renders. **Nothing was
  applied**: no record, unit, namespace or cluster object changed, and v1's staging writer is intact.
- **Checked locally:** `make check-v2` — gofmt, `go vet`, `go test ./...` in `v2/` (kernel, `adapters/files` and its
  fake against their shared contract, orchestration with fakes, the CLI's own tests, and the archtest layering and
  public-API rules) and `check-rendered.sh`, which recompiles the records in the working tree and finds `platform/`
  unchanged. The `api.txt` baseline carries the new exports (`kernel.WithReplicas`…`WithTeam`, `InstanceFolder`,
  `UnitPath`, `Rendered`, `WithoutEntry`, `WithoutResource`, `AuthFileName`, `files.Prune`/`Remove`/`Removed`,
  `orchestration.Edit`/`SetTeam`/`Remove`), and the diff is only those.
- **Exercised on a copy of the tree** (`v2-records/`, `clusters/` and `platform/auth/` copied into a temp directory;
  the checkout was not written to): `edit --set memoryMiB=192` on `swhurl-try-10` staging wrote its record, its
  compiled files and nothing else, keeping its seed and `offers/`; `--set replicas=2` on that sqlite instance was
  refused (`a database admits one writer`); `--set exposure=authenticated-web` on worker `demo-notifier` staging was
  refused; `--set team=payments` rewrote `v2-records/demo-notifier/app.json` and re-rendered both of its
  environments; `remove` of `demo-notifier` staging deleted 18 files (`v2-records/demo-notifier/`, the compiled
  folder, `clusters/home/app-demo-notifier-staging.yaml`, the app record), dropped its entries from
  `clusters/home/kustomization.yaml` and `platform/auth/kustomization.yaml` and deleted
  `platform/auth/swhurl-auth-demo-notifier-staging.json`, while `swhurl-try-10` staging stayed as it was.
- **Not exercised:** a removal on a connected pair (covered by tests, both refusals), the live fleet migration, and
  any Flux apply — all of that is 1a's live half.

## Image Automation reads a v2-owned instance's record (31 October 2026)

- **What was wrong.** `make verify-platform`'s Image Automation check compared the tag an app's `ImagePolicy` picked with
  v1's `apps/<app>/staging/release.yaml`, and warned when that record was missing: `swhurl-try-10-staging`,
  `demo-notifier-staging` and, before its removal, `swhurl-try-11-staging` — every v2-owned instance.
- **What it does now.** `apps.checks.judge_staging` reads v1's record when there is one (unchanged) and otherwise
  `v2-records/<app>/staging/release.json`. A v2 record states the digest of the tag's **linux/amd64** manifest
  (`artifact.digest` with `artifact.platform`), so the tag the policy picked is resolved through its index — an
  anonymous pull token on the image the record names, no credential — and that entry compared. `images.platform_digest`
  does the resolving: a tag that names one manifest is its own digest, and an index without the platform is refused
  rather than guessed, as v2's own adapter does. Equal ⇒ `deployed`; a different digest ⇒ a warning naming both and
  `make v2-deploy`; an unreadable registry, or a record that states no image or no platform manifest ⇒ a warning saying
  what is unchecked; no record of either kind ⇒ a warning naming both paths.
- **Checked.** `make check` passes 1034 tests, five of them new: the match (with the anonymous read asserted), a stale
  digest still warning, an index with no `linux/amd64` manifest, a plain-manifest tag, and an instance with no record
  of either kind. `make verify-platform` on the live cluster reports all nine staging instances deployed, including
  `swhurl-try-10-staging` (`78-364c0f9` → `sha256:8ff7d4a1…`) and `demo-notifier-staging` (`58-bd44c68` →
  `sha256:a9f32b16…`), which were the two warnings left.
- **The console carries the change.** `tools/` is console input, so Validate rebuilt and deployed the console image
  (`src-aee24288efd60aac`, bot commit `4a65f5fa`) and `make verify-platform` reports it current. The console never runs
  this check — it runs only the `cluster` checks — so no pod reads the registry on its behalf.
- **A false alarm on the way.** The first version compared the digest of the tag's whole body and reported both stale
  while their pods ran exactly the recorded digests: the templates' builds publish an OCI **index** (the platform
  manifest plus a provenance entry), and the record's `artifact.digest` is the platform entry, not the index.

## Two throwaway apps removed, and Node.js 26 (31 October 2026)

- **Node.js 26 in all eight TypeScript apps.** Each built on `node:24-bookworm-slim` with `@types/node ^25.8.0`.
  A reviewed PR per repository (branch `node-26`) moved the image to `node:26-bookworm-slim`, `@types/node` to
  `^26.0.0`, regenerated the lockfile, and merged once its Container run was green: `demo-orders` `b8d5223`,
  `demo-shop` `bf6a217`, `demo-shopper` `51519ea`, `swhurl-try-10` `364c0f9`, `swhurl-try-13` `900f5e5`,
  `swhurl-try-30` `b32c6a0`, `swhurl-try-31` `ab1f593`, `swhurl-try-32` `545c2c7`. `swhurl-try-32`'s older
  Renovate PR for the same bump was closed as superseded. No app repository has an open pull request.
- **Every staging instance runs it.** The Deploy workflow pinned each v1 staging instance to its new tag —
  `71-b8d5223`, `90-bf6a217`, `80-51519ea`, `73-900f5e5`, `23-b32c6a0`, `26-ab1f593`, `23-545c2c7` — and the pods
  run those digests (checked directly for `demo-orders`, `swhurl-try-13` and `swhurl-try-30`). The two v2-owned
  staging records moved too: `swhurl-try-10` to `sha256:8ff7d4a1…` (v2 Deploy `e85373b0`) and `demo-notifier` to
  `sha256:a9f32b16…` (was `962f228e…`).
- **Why `swhurl-try-11` and `swhurl-try-12` went.** Both record `kind=web database=none`, which the templates no
  longer accept, so neither could take a template update and they were the only two repositories left granting
  `actions: read`. They are throwaways, so the operator had them removed rather than given a database.
- **The relationships came out first.** `make app-events APP=swhurl-try-13 ENV=staging
  --remove-subscribe=swhurl-try-12.visited`, `make app-allows APP=swhurl-try-10 ENV=prod
  --remove=swhurl-try-11,swhurl-try-12`, and the same for the v2 record's `allows` (`swhurl-try-10` staging), then
  `make app-sync`. `swhurl-try-13` still subscribes to `swhurl-try-10.visited`, which that release does not publish:
  the resolution reports it as waiting, as before.
- **Then the instances.** `make app-remove APP=swhurl-try-12 ENV=staging` and `ENV=prod` (v1: 15 files, the
  kustomization, the app record, its offers and its release); `swhurl-try-11` was v2-owned, so its leaves were
  `v2-records/swhurl-try-11/`, `v2-apps/instances/swhurl-try-11/` and the four `clusters/home` units. Neither app
  appears in `apps/`, `clusters/home/kustomization.yaml`, `platform/auth/kustomization.yaml` or `v2-records/` now.
- **The documents v2 renders were re-rendered from the records, not hand-edited.** `swhurl-v2 resolve` (9 connected
  pairs → 3, 2 subscriptions → 1, and the resolution no longer names either app), `compile` for `swhurl-try-10`
  staging (its `allows` is empty, so the HelmRelease's call variables and token audience and the policy's caller
  rules are gone), `auth` (`platform/auth` lost four files, `kustomization.yaml` re-rendered), `users` (15 users),
  `reloader` (16 namespaces) and `egress`. The allocation **keeps** the removed instances' ports with no grants,
  which is `Allocate`'s stated behaviour (a port is not taken from an instance the platform still owns), so
  `platform/egress/{configmap,networkpolicy}.json` did not change and only the allocation's `revision` did.
- **One test witness moved.** `v2/kernel`'s `TestEventPolicyMatchesTheCommittedManifest` compared the consumer
  policy constants with `apps/swhurl-try-13/staging/events.yaml`; with `swhurl-try-12` gone no v1 instance has a
  consumer, so the consumer v1 rendered there was captured to `v2/testdata/v1-consumer.yaml` and the stream half
  still reads `apps/demo-orders/staging/events.yaml`.
- **Checked.** `make check` (1029 tests) and `make check-v2` green, including the recompilation of every
  v2-owned instance from Git and the render checks of `platform/egress`, `platform/auth`, `platform/nats` and
  `platform/reloader`.
- **The live side (`e89de851`, pushed 31 October 2026).** `make flux-reconcile` pruned the four Flux units
  (`app-swhurl-try-11-staging`, `-prod`, `app-swhurl-try-12-staging`, `-prod`) with their namespaces: no
  `swhurl-try-1[12]` namespace, HelmRelease or PersistentVolume remains, and neither had a database, so no volume was
  left behind. `make verify-platform` passes — the platform units apply `e89de851`, the image webhooks name exactly
  the seven v1 apps that still have one (the two throwaways' entries went with their units), the notification checker
  and the console's own checks are green — and `make check-apps` reports **14 instances** (was 18).
- **What the running instances show.** `swhurl-try-10` staging runs the digest the v2 Deploy workflow selected
  (`sha256:8ff7d4a1…`, from `e85373b0`): its policy admits only Traefik, its callers ConfigMap is gone (so is
  `SWHURL_ALLOWED_CALLERS_FILE`), and `swhurl-auth` keeps the issuer and keys. `swhurl-try-13` staging's deployment
  names no `SWHURL_SERVICE_*` variable any more, and `demo-notifier` staging is Ready. The rebase brought the two
  files both sides had touched together: `make app-sync` re-rendered `swhurl-try-13`'s HelmRelease from the merged
  records and `compile` re-rendered `swhurl-try-10` staging's, so no rendered file is a hand-merged copy.
- **One file needed deleting by hand.** `compile` writes the files an instance's records render, but does not
  remove a file they no longer render: with `allows` empty, `v2-apps/instances/swhurl-try-10/staging/callers.json`
  (still naming `swhurl-try-11` and `swhurl-try-12`) stayed behind, out of the folder's kustomization and so not
  applied, and was deleted here. A writer that prunes is a v2 gap, not this change's — flagged, not fixed.
- **The egress proxy keeps their ports.** `platform/egress/configmap.json` still opens 30107, 30114 and 30115 for
  them, with no `acl` and so no grant: `Allocate` keeps a removed instance's port on purpose, and the proxy renders
  one port per allocation entry. The cluster applies it and every request on those ports is refused as ungranted
  (`granted=-`). Rendering a port only where an instance still needs egress is a smaller document and an option,
  not something this change decided.
- **The repositories and packages are gone.** Deleted with the tokens in the gitignored `secrets/`:
  `secrets/github-packages.sops.yaml` (a classic token with `delete:packages`) removed both GHCR packages, and
  `secrets/github-cleanup.sops.yaml` (fine-grained, `administration: write`) removed both repositories. Both
  repositories and both packages answer 404 now. The `gh` login itself could not: it has no `read:packages`, and
  the classic token has no `delete_repo`, which is why the cleanup file exists.

## The tested-PR-image reuse machinery is gone (31 October 2026)

- **Templates.** `typescript` **v0.2.23** (`e69a67d`) and `kotlin` **v0.2.22** (`d0a29bf`) drop the
  `reuse-pr-image` input and every step behind it: the build-input fingerprint, the OCI export and its proof, the
  one-day artifact, the "publish the image already tested on the PR" copy, the `actions: read` grant the artifacts
  needed, and the `.github/fixtures/oci-proof-state.json` the template's own CI compared against. The build step now
  always loads the image it just built, which is the image the smoke test runs. Each template's rendered caller pins
  its new release.
- **Platform.** `STACK_REVISIONS` names the two new commits, and `tools/swhurl/apps/build_image.py`, its 259-line
  test and the internal `app-build-image` command are deleted: nothing could reach them once no app passed the input,
  and the docs no longer describe a reuse path. What stays is `image-declaration`, the reader that writes the label
  every image carries, so the templates still check the platform's `tools` out (pinned) on each build.
- **Checked.** `make check-templates` renders every app type from both new pins and `make check` passes (1029
  tests). The templates' own Template workflow is the live check — it renders each app type and builds and
  smoke-tests its image. Both new releases are green (typescript `e69a67d` and kotlin `d0a29bf`, Template
  workflow 00:23 UTC), and so are their rendered caller pins.
- **The removal also fixed the templates' own CI.** The two releases before it were red: typescript v0.2.22
  (`3619c3e`) and kotlin v0.2.21 (`8113914`) both failed their Template workflow at `app-build-image load` in the
  export-proof path (`##[error]Process completed with exit code 1`), so the first matrix entry — the API app type,
  the one that exercised the OCI export — was never smoke-tested at those releases. That step is gone, which is why
  the same matrix passes now.
- **The apps took the new template (31 October 2026, 00:55 to 01:14 UTC).** A reviewed `copier update` to
  `typescript` v0.2.23 / `kotlin` v0.2.22 landed in nine repositories — `demo-orders`, `demo-shop`,
  `demo-shopper`, `swhurl-try-10`, `swhurl-try-13`, `swhurl-try-30`, `swhurl-try-31`, `swhurl-try-32` and
  `demo-notifier` — each a PR whose Container run was green before merge, with no conflict markers in the result.
  Renovate's own copier branches could not do this: their branches were generated before the retirement commit, so
  each tried to re-add the line and left copier's markers in `container.yml` — GitHub then refused to load the
  workflow and reported the run by its path. Those PRs are closed; the apps' answers now name the newest release,
  which is what Renovate watches.
- **What the updates brought.** The answers and the workflow pin move together, the unused `actions: read` grant
  goes (the shared workflow no longer downloads artifacts), and the apps take the template's own changes since the
  commit they recorded: the call material read from files under `/var/run/swhurl`, so a rotated key or a newly
  allowed caller takes effect without a restart, and the OpenTelemetry dependency bumps for the TypeScript ones.
  Each merge published an image whose `org.opencontainers.image.revision` is its tag's commit — `69-be8372e`,
  `88-b8e4fb3`, `78-7c7da86`, `71-a7e4a5f`, `21-2f237f7`, `23-9f374a5`, `21-2b53284` (TypeScript) and `58-bd44c68`
  (Kotlin) — and the Deploy workflow pinned the seven v1 staging instances to them (`33dd4adc`, `d775c5fc`).
  `swhurl-try-10`'s v2 record moved to the new digest (`4f0c02e9…`) in `185c5b3a`, and later to `8ff7d4a1…` with
  the Node.js 26 image; `demo-notifier`'s moved to `a9f32b16…` on its next v2 Deploy run.
- **Two throwaways could not.** `swhurl-try-11` and `swhurl-try-12` record `kind=web database=none`, which no
  longer names an app type (a web app needs `database=sqlite`), so `copier update` refuses them by design and they
  keep their current pins — and the unused `actions: read` grant, the only two repositories that still have it.
  Taking the update would give them a database; they are throwaways, so that is the operator's call, not this
  change's — the operator had both removed on 31 October 2026 (above).
- **No instance's behaviour changes.** Apps publish images built exactly as they were after 30 October 2026: no
  repository ever set the input the templates no longer offer, and the images in the cluster were built by the
  step-reduced workflow already.

## Tested-PR-image reuse retired in the eight v1 app repositories (30 October 2026)

- **What changed.** `demo-orders`, `demo-shop`, `demo-shopper`, `swhurl-try-12`, `swhurl-try-13`, `swhurl-try-30`,
  `swhurl-try-31` and `swhurl-try-32` each lost `reuse-pr-image: true` from
  `.github/workflows/container.yml`, committed "Stop reusing a tested PR image" and pushed to `main`
  (`312b8b3`, `0061677`, `5f446fe`, `d1dfe08`, `370b772`, `3e2096c`, `ed0b7f2`, `e27a973`). `swhurl-try-12`'s `with:`
  block held only that input, so it went too. Their `actions: read` grant stays: removing it belongs to removing the
  machinery ([what a release states about its image](apps.md#deploy-a-new-image)).
- **Checked.** All eight Container runs on `main` finished green between 23:36 and 23:42 UTC, and each new tag's
  `org.opencontainers.image.revision` label was read from GHCR's config blob: `66-312b8b3` states `312b8b3d…`,
  `83-0061677` states `00616775…`, `73-5f446fe` states `5f446fe7…`, `68-370b772` states `370b772f…`, `20-ed0b7f2`
  states `ed0b7f2d…` — each the merged commit the tag names. An untouched tag shows the defect that was retired:
  `62-ea1c8b3` states `7cbb4665…`, its PR's merge ref.
- **The three that needed a pin, 23:58 UTC.** `swhurl-try-12` (`kotlin` v0.2.18), `swhurl-try-30` and
  `swhurl-try-32` (`typescript` v0.2.18) pinned a template older than the release that writes the label (`kotlin`
  v0.2.20, `typescript` v0.2.21), so their first new tags (`73-d1dfe08`, `7-3e2096c`, `6-e27a973`) carried no
  `org.opencontainers.image.revision` at all — v2 would have refused them for naming no revision rather than a wrong
  one. Their reviewed Renovate template-update PRs were merged (one line each: PR#24 to `kotlin` v0.2.21, PR#5 and
  PR#5 to `typescript` v0.2.22) as `581936b`, `eb925a7` and `b1b9fd7`; their Container runs went green at 00:02 and
  the labels are right: `77-581936b` states `581936b6…`, `12-eb925a7` states `eb925a79…`, `11-b1b9fd7` states
  `b1b9fd73…`. No app repository now pins a template older than that release, so every tag names the commit its image
  states.

## A reused PR image could not be deployed (30 October 2026)

`Deploy v2` failed five times between 15:45 and 18:08, every time for one reason, and it was not this session's
changes: `demo-notifier/staging: refused invalid: source.revision: the tag's suffix does not abbreviate the
revision`. `swhurl-try-10` and `swhurl-try-11` staging reported `unchanged` in the same runs, and no other workflow
failed.

- **What the policy picked and what the image said.** The newest tag was `demo-notifier:41-66520d2`; its config
  label states `org.opencontainers.image.revision=3c25ed7b…`, a **temporary PR merge ref**, not a commit on `main`.
  `3c25ed7b` and the merged commit `66520d2` have the **same tree** (`69e36cedba`), so the image content was right:
  it was Renovate PR #15's tested image, published unchanged by the merge.
- **Why.** The app's `container.yml` passed `reuse-pr-image: true`, so the templates' shared `app.yml` copied the
  PR's retained OCI image to GHCR under the main run's tag (`skopeo copy --preserve-digests`, with
  `app-build-image publish` asserting the digest was unchanged). A copied image keeps its labels, so the tag named
  the merged commit and the label named the PR's. v2 requires the tag's suffix to abbreviate the stated revision
  ([what a release states](apps.md#deploy-a-new-image)), refused the tag, and the app stayed on
  `36-bf1c7df` (its record's digest `6f1c2f21…`). v1 never read that label, which is why nothing noticed while
  `demo-notifier` was v1's — the failure appeared when the first v2-owned app merged a PR.
- **The fix, in the order it landed.** Kotlin template **v0.2.21** (`8113914`) and TypeScript **v0.2.22**
  (`3619c3e`) stop the rendered caller passing `reuse-pr-image` (and drop the `actions: read` grant only that path
  needed); `STACK_REVISIONS` here pins both. The three v2-owned apps stop opting in: `demo-notifier` (`2c47027`),
  `swhurl-try-10` (`de0ff0c`), `swhurl-try-11` (`4722d96`). Every `main` merge now builds and smoke-tests its own
  image, so the tag and the revision label name the same commit.
- **Checked.** `make check-templates` renders both templates at the new pins and every app type still passes the
  app policy; `make check` passes. At the time, the other eight app repositories still passed
  `reuse-pr-image: true` — v1-owned, where the label is not read, so they carried the defect latently until they
  updated from their template; they were retired the same evening ([above](#tested-pr-image-reuse-retired-in-the-eight-v1-app-repositories-30-october-2026)).

## What an app offers, carried and rendered (30 October 2026)

Pushed as `f903a461` and `4ae07bc9`, applied by `make flux-reconcile`, and verified in the cluster the same evening;
the console image `src-91290cae3e0958a5` was deployed by Validate (`0882727a`) and is the one running. The bullets
below were checked in the tree before the push and are kept as the offline record.

- **What changed.** A release states `description`, `apiPath` (web only) and `offers` — the commit its offered
  documents were read at — and an instance renders `SWHURL_DESCRIPTION` and the two HelmRelease annotations
  (`api-description`, `offers`). The documents themselves are declared inputs: `migrate --offers DIR` copies them to
  `v2-records/<app>/<env>/offers/`, `compile --offers DIR` writes them to `v2-apps/instances/<app>/<env>/offers/`, and
  the console reads that folder when v1's `apps/<app>/<env>/offers/` is absent. No adapter was added: v2 fetches and
  generates nothing.
- **Every release identity moved, deliberately.** The release canonical form gained three positional facts, so the
  three fixtures, both goldens, the pinned escaping vector and the four v2-owned records changed with it. The four
  records now name `rel-sha256:3e28b916…` (`swhurl-try-11` staging), `70b1be9d…` (its production), `1dbd670d…`
  (`swhurl-try-10` staging) and `8b4cf156…` (`demo-notifier` staging), and their instance revisions moved with them.
  `v2/testdata/identities.json` was recomputed **independently in Python** from the documented positional encoding and
  agrees with Go on the release canonical, the release ID, the instance canonical and the instance revision.
- **The documents are the ones the platform had already read.** They were taken from the commits the four predecessors
  recorded: `d771828acf7b…`, `4390f2534c2d…`, `e01ce488e4e9…` and `eab35a3b0a16…`. Each copied `source.yaml` states the
  same seven characters the new annotation renders (`d771828`, `4390f25`, `e01ce48`, `eab35a3`), so the console's
  commit check matches and the documents are not claimed at a commit they were not read at. `swhurl-try-11` staging
  and production and `swhurl-try-10` staging also render `platform.swhurl.com/api-description: /openapi.json`;
  `demo-notifier` staging is a worker and renders none.
- **Recompiling changed the HelmRelease and nothing else.** All four instances were recompiled from their record
  folders: each wrote only its `helmrelease.json` (the variable and the annotations) and its `offers/` files; every
  namespace, quota, policy, ingress, stream, consumer, backup object, unit file and kustomization is byte-identical, so
  the egress rules and the pods' templates do not move with this slice.
- **Checked.** `make check-v2` passes (gofmt, vet, every package, the chart render, and `platform/egress`,
  `platform/auth`, `platform/nats` and `platform/reloader` still render from the records: 16 instance ports, 17 auth
  namespaces, 19 broker users, 20 watched namespaces). `make check` passes (`Ran 1042 tests in 83.5s with 4
  workers`), and `make -s check-docs` reports 0 errors. The acceptance run migrated each frozen predecessor with `--offers` (4 of 4 exit 0, 14, 14, 23 and
  16 files) and reproduced the paused pairs frozen beside them.
- **Live, and what it showed.** All four HelmReleases carry the annotations the records render:
  `swhurl-try-11` staging `api-description: /openapi.json` and `offers: d771828`, its production the same path and
  `4390f25`, `swhurl-try-10` staging the path with `e01ce48` (and its egress annotation beside them, one map), and
  `demo-notifier` staging `offers: eab35a3` with no `api-description`, because a worker serves none. The two
  instances whose release states a description restarted onto it — `swhurl-try-10` staging and `demo-notifier`
  staging, both new pods at 17:42 with `SWHURL_DESCRIPTION` in the pod spec. `swhurl-try-11` staging and production
  **did not restart** (their pod is from 11:51): an annotation is metadata, not a pod template change, which is the
  property the platform relies on. `make app-status` reports all four **Healthy** on their pinned digests,
  `make flux-reconcile` re-applied the console image, `make verify-platform` passed, and the console runs the new
  image with no warning about it.
- **The console reads them.** `make console-dev` served `/apps/swhurl-try-10/staging` from the checkout as the fixed
  dev identity: it linked the app's repository at
  `e01ce48`, its API description at
  `http://swhurl-try-10.swhurl-try-10-staging.svc.cluster.local:8080/openapi.json`, and its description, all read from
  `v2-apps/instances/swhurl-try-10/staging/offers/` — a folder the old console never looked at, since
  `apps/swhurl-try-10/` does not exist. `/catalogue` links the same document. `demo-orders/staging`, whose documents
  are v1's, renders unchanged. The signed-in deployed console has not been opened: that needs a browser session, so
  the deployed page is the operator's to confirm.
- **The first deploy after this slice dropped them, found and fixed the same evening.** The image automation deploy
  (`0034d16e`, 19:42) brought all three staging instances to the images the reuse fix published, and rebuilt each
  release from the image's **declaration** label — which states the runtime's needs and not what the app offers. So
  `description`, `apiPath` and `offers` went with it: the three HelmReleases lost their annotations
  (`platform.swhurl.com/offers`, `api-description`) and the pods that rolled at 19:42 came up without
  `SWHURL_DESCRIPTION` for `demo-notifier` and `swhurl-try-10`. `deploy` now keeps those three facts from the release
  it replaces and recomputes the identity it asserts (`carryingOffered`), held by
  `TestDeployKeepsWhatTheImageCannotRestate`; the three records were repaired from the deployed releases and
  recompiled, so the annotations and the description are back with **the same images** and every other rendered file
  unchanged (`f83a29ae`; the three pods that carry a description rolled once more at 19:55, `swhurl-try-11`'s did
  not).
- **The fix proved itself on the next real deploy.** `demo-notifier` then moved to the image its Copier update built
  (`50-8cf2d30`, tag and revision label agreeing, which is what the reuse retirement bought) and the bot's commit
  (`edf9f2d4`) kept `description` and `offers`: the HelmRelease still carries
  `platform.swhurl.com/offers: eab35a3` and the pod that rolled at 20:02 has `SWHURL_DESCRIPTION`. `make app-status`
  reports it Healthy on `sha256:fbc4ebc9…`.
- **A new image does not bring new documents — the gap this slice leaves.** `swhurl-v2 deploy` refreshes the image and
  leaves the documents as they are, and the annotation keeps saying which commit they came from, until v2 can read an
  app's repository. A v2-owned instance that no migration created has no documents at all, and `migrate` now refuses a
  predecessor that states `offers` without them (and one that supplies them without a commit).
- **An unrelated warning this made visible.** `make verify-platform` now reports three WARNs,
  `swhurl-try-11-staging`, `swhurl-try-10-staging` and `demo-notifier-staging`: "newest image …, but this checkout has
  no apps/<app>/<env>/release.yaml". That check compares image automation's newest tag with **v1's** record, and these
  instances have none, so it cannot tell whether their image moved ahead of Git. It is a v1/v2 seam the first v2-owned
  instances opened; it now reads the v2 record
  ([below](#image-automation-reads-a-v2-owned-instances-record-31-october-2026)).

## Team grants carry from a predecessor's records (30 October 2026)

Offline only: nothing was applied and no instance migrated. An instance's `allows` may now state a team grant
beside app names, and `resolve` matches it against each caller's **own** `app.json` team.

- **Why it was blocked.** `orchestration.migrate` refused any `allows` entry starting with `team:`
  (`allows: teams_are_not_modelled`) and the kernel's grammar accepted app names only — although `v2/calls` had
  consented by team since the calls slice, and the resolution already carried each caller's team from its app
  record.
- **The acceptance run.** From a snapshot of `HEAD` (`git stash create`, so the working tree), the binary built
  from the working tree migrated each of the five v1 instances that declare a grant into a throwaway
  destination: `demo-orders/staging` and `demo-orders/prod` (`allows: ["team:demo"]`),
  `demo-shop/staging` (`["team:demo"]`), `swhurl-try-12/staging` and `swhurl-try-12/prod`
  (`["team:insights"]`). All five exited 0 and wrote 14–19 files each; the run supplied the app's own
  `offers/source.yaml` commit as the full source commit and a placeholder ciphertext for the events seed,
  which v2 copies and never reads. Before the change each refused with `allows: teams_are_not_modelled`.
- **Nothing else moved.** No record in `v2-records/`, no golden, no rendered platform file and no identity
  changed: `allows` already participated in an instance's identity, and no v2-owned record states a grant.
- **Proved offline, not live.** That the grant connects the right caller is a command test: a v2-record pair
  where the caller's `app.json` names the granted team resolves to one pair and the callee renders
  `SWHURL_ALLOWED_CALLERS=shop`; the same caller on another team waits `no_consent`.
- **Not exercised:** a migrated callee whose grant admits a caller that is *live* today, a team rename across a
  v2-owned record (nothing rewrites the grant), and a grant naming a team no app declares (an unused grant, by
  decision, not an error).
- **Delivered (`3d5eb38b`, 30 October 2026).** Pushed to `main`; Validate green (manifest, documentation and
  schema validation, tooling tests, the templates' app-type check, the instance policy check, both image builds,
  the console deploy job — which found nothing to deploy). `make flux-reconcile` reported every platform unit
  `OK` and applied nothing new, because this change touches no manifest. `make verify-platform` printed
  `Validation passed.`, and `make app-status` for `swhurl-try-11` prod and `swhurl-try-10` staging shows both
  unchanged and `TLS: True`. `make -s check-docs` passed on the committed tree.

## The first live promotion: swhurl-try-11 production moves to v2 (30 October 2026)

`swhurl-try-11` production left v1 and then followed its staging release: the first app whose **production** v2
owns, and the first promotion between two v2-owned instances.

- **The orphan (`178ebb24`).** v1's unit was made `deletionPolicy: Orphan` through a kustomize patch, because the
  Render workflow rewrites generated unit files and dropped the same field when it was edited into the file. After
  `make flux-reconcile` the live object read `Orphan` and `Ready=True` at `main@178ebb24…`.
- **The migration (`ea0d6f32`).** v1's production records and unit were removed and the v2 unit at
  `./v2-apps/instances/swhurl-try-11/prod` took the same namespace and HelmRelease; the orphaned unit was removed
  without pruning. The pod kept the v1 digest `sha256:99696c15…`, `make app-status` reported Healthy, and
  `swhurl-v2 observe` said `running`. TLS was `False` for one issuance and then `True`; signed out, HTTPS
  answered `302` to the shared sign-in and HTTP `301`.
- **The promotion (`3515ae99`).** `swhurl-v2 promote` moved production from `rel-sha256:bc8e…` /
  `sha256:99696c15…` to staging's `rel-sha256:8263…` / `sha256:a23497c7…`, with production's configuration,
  grants, calls, storage and broker identity unchanged. Flux applied `Helm upgrade … v7`; `make app-status`
  reported Healthy, `1/1` ready on the new digest and TLS `True`, and `swhurl-v2 observe` said `running`. A second
  `promote` with the new revision printed `changed: false` and wrote no file. Signed out, HTTPS answered `302`
  and HTTP `301` as before.
- **The seed fix.** The migration now writes an instance's encrypted `events.sops.yaml` beside its record as well
  as beside its manifests, before the record that names the public key. `v2-records/swhurl-try-11/prod` and
  `v2-apps/instances/swhurl-try-11/prod` hold the same ciphertext, and the record folder recompiles from Git.
- **The cost at the v1 callees.** Moving production out of v1 removed it from v1's graph: v1's app-sync render
  deleted `apps/swhurl-try-11/app.yaml` and removed `swhurl-try-11` from `SWHURL_ALLOWED_CALLERS` in
  `apps/swhurl-try-10/prod` and `apps/swhurl-try-12/prod` (`ea0d6f32`). The v2 caller still renders its addresses
  and tokens, but those v1 callees no longer accept its identity, so its calls to them are expected to fail until
  the callees migrate or v1 reads v2's records. The separate v1-caller/v2-callee gap is unchanged.
- **Not exercised:** a call from production to either v1 callee (expected refused), a rollback, a first promotion
  that creates production, and the cutover's failure paths (interrupted between orphan and adoption, or a failed
  promotion).

## The first image delivered by v2 (30 October 2026)

The templates' release (TypeScript `v0.2.21`, Kotlin `v0.2.20`), the catalogue pin (`ef27e4a6`) and a rebuild of
each app's image gave the three v2-owned staging instances an image that states what it needs **and** the commit it
was built from: `swhurl-try-11` `60-8811403` (revision `8811403f…`), `swhurl-try-10` `66-034b52d`
(`034b52da…`, `database: sqlite`, publishes `visited`) and `demo-notifier` `36-bf1c7df` (`bf1c7df4…`, worker,
`memoryMiB: 192`). Both labels were read back from GHCR anonymously before the delivery.

- **Two dispatches failed first, each for a real reason, and neither wrote** (nothing was pushed from a failed
  run): the first with `invalid: source.commit` for all three — the tag carries seven characters of the commit
  and a release states forty, so the images now also state `org.opencontainers.image.revision` (`ef27e4a6`); the
  second with the run's own check: `platform/nats/users.json` was not what the new records render, because
  `swhurl-try-10`'s migrated release stated no `publishes` and its new one states `visited`, which the broker's
  user list carries (`04274fa0` renders both platform files the records decide, in the same commit).
- **The dispatch path is Flux's**: the Alert fired three times on its own as the three repositories published
  (11:36 and 11:38), which is how the two defects were found; the two later runs were started by hand because
  the automatic dispatch for those images had already failed.
- **The delivery** ([run](https://github.com/samclement/swhurl-platform/actions/runs/41050264601)):
  `3 changed, 0 unchanged, 0 refused, 0 failed`, and the commit `160f4eb6` — three record pairs, four compiled
  files and `platform/nats/users.json`. The `swhurl-try-10` folder gained `stream.json`, because the release's
  publications are a fact of the image and its migrated release stated none: the Stream `staging-swhurl-try-10`
  was created (Ready, subjects `staging.swhurl-try-10.>`), and the broker's user gained the publish permission
  `staging.swhurl-try-10.>` it did not have. No pod restarted: `nats-0` is 19 days old with no restarts.
- **Flux applied it**: `make flux-reconcile` reached `160f4eb6` on every unit that holds these instances, and then
  `c06bd971` (Validate's console pin); each Deployment is `1/1 ready` and `make app-status` reports
  `running: matches desired` for the delivered digest (`…a23497c7…`, `…827f8705…`, `…6f1c2f21…`). While the
  broker's ConfigMap reloaded, the units that depend on `platform-nats` reported not-ready for about a minute and
  `verify-platform` failed; it passed on the next run, and the pods were never restarted.
- **v2 observed its own instance**: `swhurl-v2 observe` for `swhurl-try-11` at the unit's applied revision
  `c06bd971` returns **`running`** — unit reconciled and at the intended revision, release settled, workload
  present, image running, ready, replicas as intended. A first run passed `160f4eb6` and correctly reported
  `not_running: unit.revision different`, because the unit had already moved to the console's pin.
- **A repeated run is a no-op**: a manual run after the delivery reported `0 changed, 3 unchanged, 0 refused,
  0 failed` and pushed nothing.

**What this proves:** a v2-owned staging instance follows the images its own repository publishes, end to end:
the image's own declaration and revision, the platform's tag policy and digest, v2's records and files, the
broker's stream and permission, one commit, Flux, the pod. **Not exercised:** an automatic dispatch since the fix
(the three that fired did so before it; the Alert and the hourly run are enabled, and the next one finds three
unchanged), a refused image on this path live (the unit tests hold the refusals), a promotion of a v2-owned
instance to production (v1 owns promotion and cannot read v2 records), and a lost push during a delivery.
`make verify-platform` still builds its Image Automation list from `apps/`, so it warns that these three have no v1
release record; v2's own `observe` is what reads them.

## The three v2-owned staging instances report their images (30 October 2026)

`6a3715cd` recompiled their units with the `ImageRepository`/`ImagePolicy` pair and the
`platform-image-automation` dependency. After the push and `make flux-reconcile`:

- every unit is Ready at `main@sha1:6a3715cd`; the three repositories scanned successfully (7, 19 and 16 tags)
  and their policies are Ready, each naming the newest tag and the tag's manifest digest: `demo-notifier`
  `21-eab35a3` / `578f4aa7…`, `swhurl-try-10` `60-0c4462b` / `2b0ce8ab…`, `swhurl-try-11` `55-067f9ca` /
  `748075aa…`;
- no pod restarted: the three pods were created at `22:26`–`22:44Z` on 29 October, before the units applied at
  `05:46Z`; the repositories already hold the Flux image webhook (`flux-webhook.homelab.swhurl.com`);
- `make verify-platform` passed, including the image webhooks, the console image and every source.

The v1 Deploy workflow did what the slice predicted: the Alert dispatched it for the three reports (runs
`41010302796`, `41010304493`, `41010313652`; 16–20 s, all successful), its first step found no
`apps/<app>/staging` record, and the run ended `Nothing changed.` — no v1 app moved.

`swhurl-v2 deploy` was then run against the real registry, with the records and profile as Git holds them and a
temporary `--out`, so nothing in the checkout was written:

- `swhurl-try-10` staging: exit 0, `changed: false`. Tag `60-0c4462b`'s index resolved to the platform manifest
  `sha256:9ae24d58…`, exactly the digest its release selects. The policy reports the index (`2b0ce8ab…`), as Flux
  records it; v2 resolves the manifest.
- `demo-notifier` and `swhurl-try-11` staging: exit 2, `refused: declaration: absent`. Their newest images were
  built before the declaration label existed, so the path refused rather than guessing. Nothing was written.

**What this proves:** the pair is live and reporting, the v1 dispatch is harmless, and the registry adapter's
index → platform-manifest resolution matches the real registry. **Not yet true:** the deployed images carry no
declaration, so the delivery path cannot select them until a template release writes the label and an image is
rebuilt; and no workflow calls `deploy` yet.

## The three v2-owned instances export telemetry (29 October 2026)

The slice (`09571ebb`) added the missing rule: a reporting image's policy admits `telemetry.nodeCIDR` on the
endpoint's port, and the profile states `192.168.1.200/32`. `make flux-reconcile` updated the three
NetworkPolicies at `23:19:18Z`; nothing else changed and no pod restarted (a policy change affects running pods).

**Before and after, from the platform's own data:**

- `demo-notifier` staging's exporter logged `Failed to connect to /192.168.1.200:4318` every period from its
  v2-owned pod's start (`20:35:28Z`) — the last failure at `23:19:15Z`, none since. Its **traces stop at
  `20:35:18Z`** (the last one the old v1-owned pod sent) and **resume at `23:19Z`**: 5 in that minute, then 8 a
  minute, while before the fix there were none in the preceding 25 minutes.
- `swhurl-try-10` and `swhurl-try-11` staging had **no gauge points at all** in the 25 minutes before `23:19Z`
  and about **154 and 153 a minute** after it.
- From a debug container sharing `demo-notifier`'s pod network namespace — so its policy applies exactly as to
  the app — `http://192.168.1.200:4318/v1/metrics` answered **200**, where the app's own exporter had been
  refused; a request *through* the egress proxy from the same namespace still fails, because this instance has
  no allocation and the policy admits no proxy.
- `make verify-platform` passed.

**What this proves:** the endpoint an instance is given and the way out of its pod come from the platform's
facts, and all three v2-owned instances now deliver metrics (and `demo-notifier` traces) to ClickStack.
**Not measured:** a cluster with several nodes (the profile states a single node's address here), and whether
`swhurl-try-10`/`-11` traces resume on their next request (neither has had one since; their metrics flow).

## demo-notifier staging's broker identity was rotated live (29 October 2026)

The operator asked for a live rotation, the first v2 has performed on a real identity. `066ba96a` replaced
`demo-notifier` staging's key: `UCWLMGY4…` left the user list, `UCAE4LER…` joined it, and the instance's record,
its seed (beside the record and copied beside the manifests) and the HelmRelease's `SWHURL_EVENTS_NKEY` changed
with it. The user list still holds 19 users; NATS's own consumer `demo-orders-created` stayed Ready throughout.

- `22:44:04Z` pushed and reconciled; the pod rolled to `demo-notifier-688bd7bd56-zwsdp` at `22:44:51Z` (0
  restarts).
- `22:45:13Z` one `Authorization Violation` on connection 184555, with a client `TimeoutException`: the server
  had not yet refreshed its mounted user list, so it still knew only the old key. The app retried.
- By `22:45:21Z` events were arriving again; **8 `event received: demo-orders.created`** lines followed, and no
  other authorisation line appeared in the server's log. `make verify-platform` passed.

**What this proves:** the rotation path works end to end on a live subscriber — a new pair, its ciphertext, the
record, the compiled files, the user list and the pod's restart in one commit. **What it did not measure:** the
exact reconnect gap, and whether the messages published in that ~1 minute were replayed to the durable consumer
(the consumer's own state would answer that). The gap is what [services](services.md#nats) promises: one-step
replacement, no overlap, no immediate revocation of an existing connection.

## A v2-owned instance cannot reach the node collector (29 October 2026)

Found while checking the rotation. `demo-notifier` staging's log carries repeated
`Exporter failed … Failed to connect to /192.168.1.200:4318` (its OTel metric exporter), while a throwaway pod in
`default` got **HTTP 200** from the same address. The node collector is healthy: the host-network DaemonSet runs
with `hostPort: 4318`. The difference is the **policy**: a v2-rendered instance's NetworkPolicy states
`policyTypes: [Ingress, Egress]` and admits only DNS, its broker and its callers (v1's apps state `Ingress` only,
so they can egress). So the always-on telemetry surface renders an endpoint the same instance's policy denies —
the "not exercised" item in the [always-on entry](#the-always-on-instance-surface-is-live-29-october-2026) is now
an observed defect, and the same is true of the two newly keyed instances. Fixed the same day: the
profile states the block and a reporting instance's policy admits it. [The evidence](#the-three-v2-owned-instances-export-telemetry-29-october-2026).

## v2 minted a broker identity for both keyless instances (29 October 2026)

`swhurl-try-10` and `swhurl-try-11` staging lost their NATS pair with their v1 units, so neither could read its
feature-flag overrides. `swhurl-v2 mint` (`b59f1420`) created one each: the seed encrypted to the profile's
`sops.recipient`, the record stating the public key (`UDCH7SX2…` and `UAE2GWUCE…`), the seed beside the record
and a copy beside the manifests. `make v2-users` then had **19 users** and the Reloader list **20 namespaces**,
and each instance's compiled files gained its events env pair, `envFrom`, reload annotation, the broker's egress
rule, `events.sops.yaml`, and the unit's `platform-nats` dependency and `decryption`.

After `make flux-reconcile` (22:25Z) both instances upgraded and rolled once, each on its previous image.
`swhurl-try-11` was `1/1` at once; `swhurl-try-10` read `0/1` on the first `app-status` and `1/1` twenty seconds
later, its readiness inside the 120 s startup window, with no error or restart in its log.

- **The ciphertext decrypts:** Flux created `swhurl-try-10-events` and `swhurl-try-11-events`, each with one key
  (80 base64 characters — the seed's own length), so the recipient v2 encrypted to is the one Flux holds. A
  wrong recipient would have failed the unit instead.
- **The server accepts the keys:** `users.json` carries both public keys, the NATS pod reloaded with no
  `Authorization Violation` or `error` line in the ten minutes after, and both apps started with
  `SWHURL_EVENTS_NKEY`/`SWHURL_EVENTS_URL` and `envFrom` of their Secret.
- **Reloader now watches both:** a Role and RoleBinding appeared in each namespace (99 s), and the controller
  logged both in `Watching scoped namespaces` at `22:25:53Z`.
- `make verify-platform` passed after the reconcile.

**What this proves:** v2 minted a pair, encrypted it to the platform's key, stated it in the record, and the
platform serves it. **Not exercised:** a *sign-in* by these two clients — neither image logs a NATS connection
until it reads a flag or publishes, so their acceptance rests on the decrypted Secret and the user list, not on a
positive sign-in line (the [`demo-notifier` migration](current-state.md#v2-owns-natss-user-list-and-its-first-event-subscriber-is-live-29-october-2026)
is the positive case). **A rotation of a live pair was not run:** `--rotate` is tested offline, and the operator's
confirmation is the stop line for replacing a real identity.

**CI found one thing:** Validate failed on `b59f1420` because the runner has no `sops` and the adapter contract
requires the real command (`REQUIRE_SOPS=1`). The tooling job now installs the pinned `sops` 3.12.1 release and
checks its published SHA-256 before the check runs; the run on the fix is the evidence.

## v2 renders Reloader's watch list, and a migrated instance is watched again (29 October 2026)

**The cutover (`57d1c8e9`).** `platform/reloader/values.json` is the ConfigMap the Reloader HelmRelease now
merges as values (`spec.valuesFrom`); the `namespaces` list is gone from the HelmRelease. v1's writer is deleted
and the Render workflow regenerates the file (`make v2-reloader`), so the list is derived from the records. It
holds **18 namespaces** — `ingress`, `logging`, `console` from the profile, and 15 instances: the same 14 v1
namespaces v1's own predicate produced before the switch, plus **`demo-notifier-staging`** (its broker key is the
Secret) — and not `swhurl-try-10-staging` or `swhurl-try-11-staging`, which declare no Secret.

After `make flux-reconcile`, the Reloader HelmRelease is Ready (chart 2.2.18, generation 53/53) and its
Deployment (revision 53, `1/1`) runs with
`--namespaces=console,demo-notifier-staging,…,swhurl-try-32-staging` — exactly the rendered list, plus
`platform-system`, which the chart always adds for itself. A Role and RoleBinding appeared in
`demo-notifier-staging` as the release upgraded (28 s), and none exists in `swhurl-try-10-staging` or
`swhurl-try-11-staging`. The controller logged
`Watching scoped namespaces: …` at `22:04:37Z` and a `Starting Controller … in namespace: <ns>` line for each.
**Zero** lines matching `error` or `forbidden` in the following ten minutes, and `make verify-platform` passed.

**What this proves live:** the watch list the platform serves is v2's document, a migrated instance with a
Secret is watched again, and an instance with none is not. **Not exercised:** a changed Secret in
`demo-notifier-staging` restarting its pod (that needs a live Secret edited; the mechanism is covered by
`make live-test-reloader` in its own namespaces), and a v1 Secret file whose names its release has not declared
yet — v2 reads declarations, so that namespace is not watched until the release declares the name.

## v2 owns NATS's user list, and its first event subscriber is live (29 October 2026)

**The cutover (`e4ac053f`).** `platform/nats/users.yaml` became `platform/nats/users.json`, rendered by
`swhurl-v2 users`; v1's generator was deleted and the Render workflow regenerates the file. Before the switch the
two documents were compared (same users, same keys, same order, same permissions); afterwards the ConfigMap the
broker's HelmRelease reads is v2's file, JSON values included. NATS reloaded with the same 17 users, **no instance
namespace logged an authorisation failure** in the following 20 minutes, and `make verify-platform` passed.

**The migration (`1d0b9a17`, policy rule `51ce10ce`).** `demo-notifier` staging — a Kotlin worker that receives
`demo-orders.created` — became v2-owned: its records, its compiled files (including its `events.sops.yaml`, copied
byte for byte) and its unit replaced the v1 ones, which Flux pruned. The pod kept its image
(`sha256:578f4aa7…`, 0 restarts), NATS accepted its key, the consumer `demo-orders-created` is Ready, and the app
logged **22 `event received: demo-orders.created … from demo-orders`** in 30 minutes — an event crossing the two
owners, since the publisher is still v1's. `swhurl-v2 observe --revision 51ce10ce… ` reported `running` with
`unit`, `unit.revision`, `release`, `workload`, `image`, `ready` and `replicas` all positive: the first worker v2
has observed.

**Two defects the live run found, both fixed with tests.** A migrated instance's own `events` block was invisible to
the resolver and to the user list (they read a predecessor's `subscriptions`/`allocations.eventsKey` only), so its
subscription dropped out of the resolution; and v2's policy denies egress by default and admitted no broker, so the
pod could not connect (`UnknownHostException`, then "Unable to connect to NATS servers") until the profile stated
the broker's port and pods and the policy admitted exactly those. **One gap is now visible rather than silent:**
the Reloader namespace list is v1's output from `apps/`, so a migrated instance leaves it — as the first two
migrations did unnoticed — and image automation is lost the same way. Rendering the list from v2 is the next slice.

## The always-on instance surface is live (29 October 2026)

`1bca7990` reached `main` and Flux applied it to both v2-owned staging instances. `make app-status` read **Healthy** at that revision for `swhurl-try-10` and `swhurl-try-11`; both Helm releases upgraded and their pods are `1/1` ready.

- **`swhurl-try-10` staging (callee, team `payments`)**: the live Deployment now has `HOST_IP` from `status.hostIP`, `OTEL_EXPORTER_OTLP_ENDPOINT=http://$(HOST_IP):4318`, `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, `OTEL_SERVICE_NAME=swhurl-try-10` and `SWHURL_NOTIFY_URL=http://notify.notify.svc.cluster.local:8080`. It keeps its egress proxy variables, `DATABASE_PATH`, the auth and caller **file** variables, and a projected token for the `notify` audience only. Its namespace carries `platform.swhurl.com/team=payments`; its caller allow-list file reads `swhurl-try-11,swhurl-try-12`.
- **`swhurl-try-11` staging (caller, team `insights`)**: the same telemetry and notify variables, its two `SWHURL_SERVICE_…_URL` addresses, and a projected token volume with the audiences `swhurl-try-10`, `swhurl-try-12` and `notify`. Its namespace carries `platform.swhurl.com/team=insights`.
- **Platform**: `make verify-platform` passed after the console image deploy (`07608438`, a bot commit from Validate) was pulled and reconciled. The console warning cleared; no Secret value was read.

**What this proves live:** the two v2-owned instances run the new env, token and team-label surface, and the app-status team column reads the label. **Not exercised:** a query showing the new traces/metrics arriving in ClickStack with `serviceName` and `swhurl.team`, an app-originated notify message, and the same surface on a v1-owned instance.

## A rotation and a new caller with no restart (29 October 2026)

`e3d59ab9` retired the env forms and the `auth-revision` annotation for v2-rendered callees; `swhurl-try-10`
staging rolled once to pod `swhurl-try-10-97f7d4db5-st2nv` (`07:24:19Z`), whose Deployment then had no
`SWHURL_ALLOWED_CALLERS`, no `envFrom` and no pod annotations. The same pod, never restarted, then answered:

- `07:25:35` try-11's minted token 200, try-13's 401 "not allowed";
- `571a263e`/`78e913dc` (try-13 calls, try-10 allows, the resolution re-read; only `callers.json` moved): `07:29:35`
  try-13 200;
- `abeb7780`/`c9ab9109` (reverted): `07:32:00` try-13 401;
- `555c0b87` (a proof key added to `platform/auth`): `07:32:31` 401 "unknown key" before, `07:34:43` 200 after;
- `8e2ef093` (removed): `07:36:58` 401 "unknown key"; the private key was deleted.

Afterwards `make verify-platform` passed with no warning, and `swhurl-try-10`, `-11` and `-13` staging read
`running: matches desired`. The probe's debug container in `swhurl-try-11`'s pod ends by itself at `11:25Z`.

**Still unexercised:** a rotation of the cluster's own signing key, and a Kotlin callee on v2.

## `swhurl-try-10` staging runs its `v0.2.19` image, selected by v2 (29 October 2026)

`swhurl-try-10` merged Renovate's template update (#18, `9710b8f`, the Copier update to `v0.2.19`) and its workflow
pin (#19, `0c4462b`), both squash-merged after their checks; Container run `40791226852` built and smoke-tested
`ghcr.io/samclement/swhurl-try-10:60-0c4462b`. The tag's digest (`sha256:2b0ce8ab…`) is an OCI index holding one
`linux/amd64` manifest, `sha256:9ae24d58…`, and an attestation; the release names the manifest, whose content type
and bytes were checked against GHCR anonymously.

`b2383f18` selected the release (`rel-sha256:2672110c…`) and recompiled the HelmRelease, whose only change was the
digest. After `make flux-reconcile` the Deployment rolled once: pod `swhurl-try-10-6dc95c664c-bls5r`, created
`00:09:52Z`, 0 restarts, `imageID …@sha256:9ae24d58…`. `observe` at `b2383f18`: `running`, backup `current`.

**Still unexercised:** the image reads the auth files, but the `auth-revision` annotation still rolls the pod on
any change to the keys or callers, so the no-restart path has not been shown live.

## Validate green again; the backup host is the platform's grant (28 October 2026)

Validate had failed on every push since `4bfc82ac` (the egress freshness check), so no console deploy ran.
`955f5d80` makes the platform grant a database instance's backup host from the profile; the allocation rendered
from the records equals the committed one, and `platform/egress` did not change, so the proxy was not restarted.
Validate passed on `955f5d80`, including **Deploy the console**: the bot commit `ae7a8c0c` pinned
`src-426f89cfcbbf693d`, which also carries the template re-pin (`3f30dece`).

**Verified after `make flux-reconcile`:** `make verify-platform` passed (97 checks, no warning, so the new console
image is the one running); the console pod runs `src-426f89cfcbbf693d` with no restarts, and both checker jobs
(`console-dashboards`, `console-notifications`) ran on it at `22:22Z`; `make app-status` read `running: matches
desired` for `swhurl-try-10` and `swhurl-try-11` staging.

**Still unexercised:** the next nightly upload of `swhurl-try-10` staging after this change (the grant is the same
bytes as before, so no difference is expected), and a v2-owned instance that declares an outside host of its own.

## The templates read the auth files, released and pinned (28 October 2026)

**Released:** TypeScript `v0.2.19` (`ad8078e`) and Kotlin `v0.2.18` (`a291cae`) prefer the mounted auth files over
the environment. Each tag sits on a commit whose Template workflow passed on `main` — TypeScript run
`40705961703`, Kotlin run `40759306848`, every app type built and smoke-tested — and `STACK_REVISIONS` pins both,
with `make check-templates` passing every type. A new app records `_commit: v0.2.18` (Kotlin) or `v0.2.19`.

**Still unexercised:** no running app is built from them, so a rotation and a new caller still roll the callee
through the `auth-revision` annotation; `swhurl-try-10` (TypeScript, `v0.2.18`) has not taken the update.

## The egress proxy's logs are structured in ClickStack (28 October 2026)

`cf5074f2` was pushed and reconciled, and the node collector restarted with the proxy's two formats. An access line
is now `log.parser=squid-access` with `instance`, `granted`, `client`, `method`, `host`, `status`, `bytes` and
`duration_ms` and a one-line body; the proxy's own `cache_log` lines are `squid-log` with their timestamp and
message, both INFO.

**Proved live:** a probe from `swhurl-try-10-staging` through its own port (`30105`) to an ungranted host got
`403/TCP_DENIED`, and ClickStack read `parser=squid-access, granted=-, status=403/TCP_DENIED, body="swhurl-try-10-staging CONNECT example.com:443 403/TCP_DENIED"`.
The three fixtures in `tests/fixtures/logs.json` run through the same collector version, so a collector upgrade
that changed the match fails `make check-otel` rather than silently reverting to plain text.

**The start-up transient, again:** the probe's first request from a brand-new pod was refused (`curl (7)`), and the
same request succeeded after eight seconds — the gap the backup tool retries through. Anyone testing the proxy by
hand should expect it.

## One rendered source for the keys, live — and the first nightly on the Go image (28 October 2026)

**The keys are the platform's object now.** `9dd0e035` was pushed and reconciled: the `platform-auth` unit
applied **17 `swhurl-auth` ConfigMaps**, one per managed namespace, all identical and rendered from
`platform/auth/`. `swhurl-try-10-staging`'s Deployment now consumes `swhurl-auth` (`envFrom`) and mounts it as the
`auth` volume, rolled once (a new pod at `08:15:18Z`, no restarts), and Flux pruned its old
`swhurl-try-10-auth` object (`NotFound`). The `auth-revision` annotation did not change, as it should not: the
material is the same. `observe` immediately after: `running`, all seven findings, `unit.revision applied` at
`9dd0e035`.

**The first nightly on the Go image succeeded, for every job.** At their own schedule minutes on 28 October each of
the six SQLite instances published a complete archive and metadata pair — `demo-orders-prod` `03:42:06Z`,
`demo-orders-staging` `04:13:07Z`, `demo-shop-prod` `03:40:07Z`, `demo-shop-staging` `03:45:07Z`,
`swhurl-try-10-prod` `04:07:07Z` and `try-10` staging `03:58:07Z` — and the MongoDB job published
`clickstack-mongodb-20261028T033000Z.archive.gz.age` (1.45 MB, 14 collections, MongoDB 5.0.32). The metadata are
the Go tool's own shape, so the scheduled runs, not just the manual ones, went through the retry and the proxy.
`try-10` staging's newest plaintext hash is `18ae3078…`, not the `1b20b6d7…` of the 27 October archive: the app
has written since the restore, as it should.

**What this closes:** the start-up transient is fixed on the schedule; and a rotation of the platform's keys now
touches one rendered folder (`platform/auth`) instead of every instance's compilation.

**Still unexercised:** a real key rotation end to end (the files are mounted, but no app image reads them yet, so
the annotation still rolls the apps), an added caller without a restart (same reason), and the template releases
that retire the env forms.

## A key rotation rolls the callee: the auth revision on the pod template (27 October 2026)

`d64fc10e` was pushed and reconciled: `app-swhurl-try-10-staging` applied it and Helm rolled the Deployment, and
no other app restarted because no other compiled file changed. The pod template now carries
`platform.swhurl.com/auth-revision: auth-sha256:3bb7e3f7…` — the digest of the platform's issuer and keys and
this instance's two callers — and that annotation is what makes a rotation of `apps/signing-keys.json` reach a
running callee: v2 injects those keys with `envFrom` a ConfigMap, which a running pod never re-reads, and
Reloader ignores ConfigMaps. v1 never had the gap because it inlined the keys in the HelmRelease env.

**Evidence.** `kubectl rollout status` succeeded; the replacement pod was created at `23:37:43Z` with no restarts;
`observe` immediately after read `running` with all seven findings positive and `unit.revision applied` at
`d64fc10e`. The change was the annotation alone — the same image digest, the same data volume, the same two
tables.

**Not exercised:** an actual rotation of `apps/signing-keys.json` (the digest is what would change, and the same
annotation would roll the apps), and a caller-only app, which must *not* roll because it holds no verification
keys — try-11 received no change, which is consistent but not a test of a caller's rotation.

## The first content-changing restore: `swhurl-try-10` staging moved back a day (27 October 2026)

The restore above put back the *newest* archive, so it could not show a content change. This one deliberately
chose an older point in time: `--from app-sqlite/swhurl-try-10-staging/sqlite-20261026T082103Z.db.age` with
`--max-age 72h`, because the archive is 37 hours old and the plan's own threshold would otherwise refuse it.
`21:31:02Z → 21:31:31Z`, **29 seconds**, all thirteen steps `done`, `restore: restored; app running`.

**The three hashes that make it a proof.** These are SHA-256 of the database file itself, taken from outside v2
with a read-only one-shot pod:

| File | SHA-256 | What it is |
| --- | --- | --- |
| `/data/app.db` after the run | `e89ff542…` | exactly the 26 Oct archive's recorded `plain_sha256` |
| `/data/before-restore-20261027T213113Z/app.db` | `4e0e65fb…` | what was live before: **neither** archive's plaintext |
| the 08:59 archive's plaintext | `1b20b6d7…` | what the previous run put there |

So the restore replaced a database the app had since written to (`4e0e65fb…` is not the archive it came from)
with the older archive's bytes, verified by the tool against that archive's metadata before the swap — the
content changed, and the evidence does not depend on trusting the tool's prose. The kept file also proves the
app had written between the 21:09 restore and this one, which is the "write, then restore an older archive and
see the write gone" case in substance.

**State afterwards.** `observe` at `21:31:56Z`: `verdict running`, all seven findings positive, backup
`current`. The instance is now on a day-old database by design; the live content from before this run is in
`/data/before-restore-20261027T213113Z/`, and four `before-restore-*` folders now sit on the claim
(`17:52`, `18:19`, `21:09`, `21:31`), all of them the operator's to prune.

**Not exercised yet:** another instance's archive, MongoDB, and any failure path live.

## The first restore v2 performs: `swhurl-try-10` staging, newest archive over itself (27 October 2026)

`swhurl-v2 restore --confirm swhurl-try-10/staging` performed the whole restore at `21:09:45Z` and finished at
`21:10:15Z` — **30 seconds**, exit 0, `restore: restored; app running`. Every step was `done`: suspend, scale
down, pods gone, the Secret, the Job, the wait, the log, the Job's own result, delete the Job, delete the
Secret, scale back, resume, available.

**What it restored.** The plan was `ready` from `app-sqlite/swhurl-try-10-staging/sqlite-20261027T085907Z.db.age`
(16,584 bytes, 12h8m old at 21:07Z, inside the 26h default). Its metadata: archive sha256 `71ad3cd9…`,
plaintext `1b20b6d7…`, 2 tables, `source` `swhurl-try-10-staging/swhurl-try-10`. The Job
`swhurl-try-10-restore-20261027t210945z` completed, and the log read:

`[OK] Restored the archive into /data/app.db (2 tables, integrity ok); the replaced files are in /data/before-restore-20261027T210953Z`

**The credentials, as designed.** The bucket was listed and that one archive read with the operator's own
environment credentials; the pod held a **presigned read of that one object** and the age identity from
`./age.agekey`, both in a Secret the run created and deleted. Nothing of either reached the document, the
diagnostic or Git, and no standing bucket credential was created.

**What the run proves, and what it does not.** The archive's and the plaintext's checksums, `integrity_check`
and the recorded table count passed *before* the swap, and the app is back at one replica on the restored file
with its release resumed. It does **not** prove the rows are the point in time wanted, nor that they differ
from what the app had written after 08:59Z: the pre-restore database and its `-wal`/`-shm` were kept in
`/data/before-restore-20261027T210953Z/` for exactly that comparison.

**A post-restore observation, `21:15:39Z` (read-only).** `verdict running` with all seven findings positive —
unit reconciled, `unit.revision applied` at `f2bafc01`, release settled, workload present, the compiled digest
(`sha256:9c48c58a…`) running, ready, replicas as intended. The backup is `current` with newest run
`swhurl-try-10-backup-manual-20261027t085837z` (complete `08:59:16Z`) — **the 08:59 archive came from a manual
run**, not the schedule — and the archive is `not_assessed/not_read` because `--archive` was not passed. Two
facts in that report are worth keeping: the backup target's selector is now the live
`platform.swhurl.com/backup=true,!platform.swhurl.com/restore`, so the restore pod was not read as a backup run;
and `lastScheduledAt` `03:58Z`. The bucket corrects a first reading of that: the 03:58 run **did** publish
(`sqlite-20261027T035801Z.db.age` and its metadata, plaintext `16073814…`), on the image pinned before the Go
roll-out, so the CronJob's `lastSuccessfulTime` names the manual run only because that Job is owned by the
CronJob and is the newest success. The first nightly on the Go image is 28 October's.

**What is actually on the claim, `21:25Z` (read-only, one-shot pod).** `app.db` (16,384 bytes), its `-shm` and
`-wal`, all written at `21:10Z` — the restored file — beside **three** `before-restore-*` folders:

```
before-restore-20261027T175241Z   (17:52Z)
before-restore-20261027T181947Z   (18:19Z)
before-restore-20261027T210953Z   (21:09Z)  ← this run
```

The first two are from the restores recorded in the backup image's live night earlier today, not from this run:
the instance's data has now been replaced three times in a day, and each run kept what was there. Deleting them
is the operator's, not the tool's.

**`kubectl exec` cannot inspect a claim here.** The app image has no `ls` and no `sh` (`exec: "ls": executable
file not found`), and the namespace's ResourceQuota refuses a pod without `requests.cpu`, `requests.memory` and
`limits.memory` (`failed quota: … must specify …`). The listing above came from a one-shot `busybox` pod with the
claim mounted read-only and the backup job's own resource numbers; `operations.md` carries the command.

**A second observation, `21:26Z` (read-only).** The same seven findings, `running`, backup `current` with the
manual run as its newest, and the archive `not_assessed/not_read` without `--archive`.

**What was left behind, deliberately:** that folder on the claim, for the operator to delete once satisfied.
Nothing else — the Job, its pod and the Secret were deleted by the run, in that order, and `delete-job` waits
for the pod before the app is scaled back up.

**Residual risk, now closed in code (offline-tested, not in this live run):** a nightly backup could start inside
that 30-second window; the restore now suspends the instance's backup schedule for it, and this live run
predates that change. An already-running backup is still left alone — it only reads the database.

**Not exercised here:** a restore whose content differs by design — done in the section above — and still open:
another instance's archive, MongoDB, and any failure path live (the offline suite covers each undo).

## The backup image's first live night: a start-up transient, and the retry that fixes it (27 October 2026)

The Go backup image (`src-caf51b4f61fadd4a`, 48.1 MB) was rolled out by `make flux-reconcile` at `08:38Z`: the
five v1-rendered backup CronJobs, `observability/backup-mongodb` and `try-10` staging's CronJob all named
`sha256:49474ad9…`, and `try-10`'s unit was at `main@4243ec5b`.

**What worked.** `make backup-mongodb` published `clickstack-mongodb-20261027T083920Z.archive.gz.age` through
the Go binary — 14 collections, MongoDB 5.0.32, metadata keys identical to the Python job's, 1.38 MB archive.

**What failed, and why.** `make backup-sqlite` then ran all six SQLite jobs (the five v1 instances and
`try-10` staging); **every one failed** with `cannot publish sqlite-….db.age: the upload did not complete`.
Evidence, in order:

- the egress proxy logged **no CONNECT** from any job pod, so the request never reached it;
- a probe pod in the instance's namespace with the backup label reached the proxy and tunnelled to the bucket
  (`granted=yes … 200/TCP_TUNNEL`), so policy, DNS and the proxy were sound;
- the **same image's binary**, run by hand in the same namespace, uploaded and published successfully — three
  times;
- a job that ran the binary **immediately** at pod start failed, the same job with a 45-second pause succeeded;
- `GODEBUG=netdns=go+2` in a job pod showed the resolver looking up the proxy's name before the failure.

So a brand-new pod's first requests cannot reach the proxy's ClusterIP for some seconds. The Python image never
showed it because the **AWS CLI retries by default**; the Go tool did not.

**The fix.** A transport failure is retried five times, five seconds apart, in both the upload and the restore's
download; the final error names the cause (`dns`, `refused`, `timeout`, `tls`, `dial`) and the attempt count, and
a status the server answers (403, 412) is never retried. That is a new image, so the digest moves once more.

**The fixed image, live (08:58Z).** The retry's image, `src-05b9898196028050@sha256:bfe284ed…`, was pinned in
Git (`addd7600`), reconciled, and every backup CronJob (the five v1 instances, MongoDB and `try-10` staging) then
named it. `make backup-sqlite` ran all six jobs **and every one published**: `demo-orders-staging` (3 tables),
`demo-shop-prod` (3), `demo-shop-staging` (3), `try-10-prod` (2), `try-10-staging` (2) and the sixth v1 instance,
each with its metadata, e.g. `app-sqlite/swhurl-try-10-staging/sqlite-20261027T085907Z.db.age` (16,584 bytes) and
its `.json` (387). `make backup-mongodb` published `clickstack-mongodb-20261027T085928Z.archive.gz.age`
(14 collections) through the same image. The pods' first requests hit the same start-up transient, and the retry
turned it into a successful upload — which is the live proof the offline test predicted.

**The first restore attempt, and the defect it found (17:52Z).** A hand-made Job ran `restore-job-sqlite` on
`try-10` staging against the newest archive, with the age key as a short-lived Secret and a presigned read. It
failed at the **last step**: `cannot put the restored database in place: rename /scratch/restored.db /data/app.db:
invalid cross-device link` — the decrypted copy was staged on the scratch `emptyDir` and renamed into the
claim, which are different filesystems. By then the live database had been moved into
`before-restore-20261027T175241Z/`, as designed. **Recovered** by copying that file back into place (`/data/app.db`,
16,384 bytes), scaling the Deployment to 1 and resuming the HelmRelease; the pod came up `1/1` on the same
digest. The fix: the copy is staged **beside the database** (`/data/app.db.restore`), so the swap is a rename
inside the claim's own filesystem, as the operator's procedure does — a test pins the staging path, and the
live re-run is below.

**What it proves:** the Go restore command works in the cluster with no standing bucket credential (a presigned
read for one object), a key Secret that exists only for the restore, the app stopped and resumed, and v2's own
observation of the result. **Not exercised:** a restore that changes content (rows written after the archive),
restoring another instance, and the nightly schedule's own run on the fixed image.

## The first restore plan for a v2-owned instance: `swhurl-try-10` staging (26 October 2026)

v2 planned, and verified, the restore of the migrated stateful instance — **read-only**, at `22:33:28Z`, against the API server and the bucket, at `origin/main` `12f21f6b`:

- **`plan.state: ready`** — the newest archive `app-sqlite/swhurl-try-10-staging/sqlite-20261026T082103Z.db.age`, written `08:21:10Z`, fourteen hours old against the 26h threshold, and the record the backup job published beside it: **sha256 `85c53132…`, 2 tables, `source: swhurl-try-10-staging/swhurl-try-10`**.
- **The instance's own facts**: claim `swhurl-try-10`, mount `/data`, database `/data/app.db`, uid `65532` — the same four the application runs with.
- **The observation it was decided from**: `verdict running`, `backup current`, `archive current`.
- **The command it hands over**: `make restore-sqlite APP=swhurl-try-10 ENV=staging CONFIRM=swhurl-try-10/staging` with `AGE_KEY_FILE=./age.agekey`.

**What the live read caught.** The first plan said `incomplete/metadata_names_another_instance`: the backup job records the instance as `<namespace>/<application>`, and v2 compared the whole string with the namespace alone. The check now compares it with `<namespace>/<application>`, and the same archive is `ready`. This is why the plan reads the metadata rather than naming the archive and trusting it.

**Not exercised:** the restore itself. `make restore-sqlite` has not been run against a v2-owned instance; the plan's `ready` says the archive verifies, not that the data is wanted or that a restore succeeds. The next step is a throwaway database instance (write a row, force a backup, write another, restore, compare) before `try-10` is touched.

## The first backup observation of a v2-owned instance: `swhurl-try-10` staging (26 October 2026)

v2 observed the migrated stateful instance's protection itself, **read-only**, at `21:07:48Z` against the API server its kubeconfig names (context `default`), at `origin/main` `78e09494`:

- **Verdict `running`**, all seven facts positive: unit reconciled, `unit.revision applied` (the unit's applied revision is `78e09494`, the pushed commit), release settled, workload present, the compiled digest `sha256:9c48c58a…` running, ready, replicas as intended.
- **Backup `current`**: schedule `58 3 * * *`, last scheduled `2026-10-26T03:58:00Z`, last successful `2026-10-26T08:21:21Z`, threshold 26h. The newest run is `swhurl-try-10-backup-manual-20261026t082054z` — created `08:20:55Z`, completed `08:21:21Z`, **complete** — the manual run taken during the stateful handover, not the `03:58` scheduled one.

**What that proves.** The observation reaches a CronJob, the pods its runs create and the newest run's Job through the pod's owner reference, and judges the age against the threshold the caller states — for a v2-owned instance that `verify-platform` cannot see at all. It read five objects (the unit, HelmRelease, Deployment, CronJob and the run's Job) and two pod lists (the instance's and the backup job's), and wrote nothing.

**The archive, read from the object store (21:12Z, `--archive`).** The same observation then listed the instance's own prefix, `s3://swhurl-platform-backups-110927251694/app-sqlite/swhurl-try-10-staging/`, with the operator's own credentials from the environment for that one process (never written down or printed, removed with the kubeconfig afterwards). It reported **`archive current`**: the newest key `sqlite-20261026T082103Z.db.age`, `LastModified 08:21:10Z`, thirteen hours old against the 26h threshold — written *eleven seconds before* the run that uploaded it completed at `08:21:21Z`, so the job's answer and the bucket's agree. `notCovered` now names only `backup_restore`. The request is SigV4-signed by v2 itself, and the signer reproduces AWS's published test vector in `adapters/s3`.

**What it does not prove.** That a restore works, or that the **next scheduled** run succeeds: the newest run observed is still the manual one, so the `27 October 03:58 UTC` run is the first scheduled run to re-observe. Nothing about the job's own configuration or the bucket was changed by these reads.

## The first call between two v2-owned instances (26 October 2026)

`swhurl-try-11` calls `swhurl-try-10` and it answers: the callee logs `status: 200, caller.type: app, caller.id: swhurl-try-11`. The pair renders on both sides — the caller's address and audience token, the callee's `SWHURL_ALLOWED_CALLERS=swhurl-try-11,swhurl-try-12`, its `swhurl-try-10-auth` key set and ingress on its port — and the call is proved with a probe pod in the caller's namespace carrying an audience `swhurl-try-10` projected token.

**Two things had to be right, and both were found by measurement, not by reading the render.**

*The network.* This cluster's policy controller (`v1.34.4+k3s1`) honours `ipBlock` peers and **ignores `namespaceSelector`/`podSelector` peers** — for ingress; egress selector peers do work, which is why DNS and the proxy path always functioned. Bisected live, from a refused probe to a working one:

| Callee ingress rule (caller's egress allowed outright) | Result |
| --- | --- |
| the app's own rule, naming the caller's namespace and instance label | refused |
| a temporary namespace-only rule for the caller's namespace | refused |
| a temporary rule with no peer (`ingress: [{}]`) | connected, app answered |
| a temporary `ipBlock: 10.42.0.0/16` peer on the port | connected, app answered |

That also explains the older puzzles: isolation looked proven because the *denial* half works; the ingress controller reaches apps because it runs on the host network; and the proxy's own namespace peers were never exercised — the backup pod needed only its own egress rule. So the call's rules now state `PlatformProfile.network.podCIDR`, the **port is the network boundary** and the **token is the identity** ([the rule](v2-status.md#durable-decisions)).

*The token's subject.* With the network fixed, the callee answered `401` with `"token is not from an app in this environment"`. Its source states the contract exactly: `sub` must be `system:serviceaccount:<app>-<env>:<app>`, i.e. **the caller's pod must run as the service account named after the app**. The app does, by the chart's default; the first probe did not (it used `default`), which is why it was refused. The same probe run with `serviceAccountName: swhurl-try-11` is the one that succeeded. A caller that is not the app — a probe, a job — is not a caller by this contract.

**Not exercised:** a call from the app's own code path through the browser (the probe used the app's service account and token instead), a call into a v1-owned callee, and any call with a token the callee should reject (the refusal path was exercised only by the wrong service account).

## The first stateful migration: `swhurl-try-10` staging keeps its volume (26 October 2026)

`swhurl-try-10` staging is the first database instance v2 owns. The handover (commit `6651aee7`) removed v1's records, rendered manifests, events identity, image automation and unit, and v2's compiled instance took the same namespace and host name.

**The volume is the same bytes.** The claim was **adopted** rather than created (`storage.claimName`): the PVC is still `swhurl-try-10` and still bound to the **same** PV, `pvc-b26d3380-ff7e-4b62-b13e-c3f0a486087b`, 1Gi on `local-path-retain`. Had v1's HelmRelease been re-created without that, Helm would have failed on the existing name and the instance would not have started.

**Verified live:**

- Unit `app-swhurl-try-10-staging` `Ready=True` at `main@6651aee7`; pod `1/1 Running`; the Deployment runs the same digest v1 ran (`sha256:9c48c58a…`), `Recreate`, mounting claim `swhurl-try-10` at `/data` with `DATABASE_PATH=/data/app.db`.
- The env is v2's: `HTTP(S)_PROXY` at the allocation's port 30105 — the port survived the deletion of the instance's records, because the allocation outlived them. No `SWHURL_ALLOWED_CALLERS`: no call resolves into this instance (see below).
- The route is v2's own: `staging-swhurl-try-10.homelab.swhurl.com`, TLS secret `swhurl-try-10-tls` `Ready=True` from **`letsencrypt-prod`**, and a signed-out `GET /` is a `302` to the shared Google sign-in.
- The backup job renders at v1's slot for this namespace (`58 3 * * *`), and a run **now** published from the adopted volume through the enforced proxy: `sqlite-20261026T082103Z.db.age` (2 tables, integrity ok), `granted=yes … 200/TCP_TUNNEL`.
- v2's own `observe` (given the allocation, which it now accepts): **`verdict running`** — unit reconciled, revision applied, release settled, workload present, the intended digest running, ready, replicas as intended.

**What the handover cost, from v1's render afterwards.** v1 derives relationships from v1 instances, so moving this one out of v1's graph removed it from v1's pairs: `swhurl-try-12` lost its call to it (`SWHURL_SERVICE_SWHURL_TRY_10_URL` and its token) and `swhurl-try-13` lost its subscription to its `visited` event (its consumer object and permission are gone), and the instance no longer publishes at all — v2 renders no NATS identity. Its own caller, v2-owned `swhurl-try-11`, still cannot reach it: a snapshot sees neither instance, so no resolution exists for the pair.

**Not exercised:** a call into the migrated instance; a restore; the rollback of a stateful migration (the volume is adopted, so reverting to v1 means giving the claim back to v1's HelmRelease, which recreates nothing); and its prod instance, which stays with v1.

## The egress cutover: v2 renders the proxy, and grants are enforced (26 October 2026)

The platform's egress proxy now runs **v2's** configuration (`platform/egress/{allocation,configmap,networkpolicy}.json`, commit `a41f9027`) instead of v1's generated `proxy.yaml`. Grants are enforced: an instance reaches the hosts and ports its own grants name, and nothing else.

**The precondition, from the proxy's own logs (read before the switch):** the retained week held exactly one kind of request and no other — the six SQLite backup jobs, two runs each, every one to `swhurl-platform-backups-110927251694.s3.eu-west-2.amazonaws.com:443`, and every one `granted=-`. The six instances were granted that host first (commit `c37c61cf`), which v1 logged `granted=yes` under its still-permissive configuration.

**Verified live after the push and `make flux-reconcile`:**

- `platform-egress` reconciled `[OK]` and the `egress` Deployment rolled out (2/2) with the chart's checksum annotation changed, so the new configuration is what runs.
- The served ConfigMap (`egress/egress`) carries the enforced configuration: one `http_port` per instance, six `http_access allow <instance> <instance>-443 port-443` lines, then `http_access deny all`.
- The live NetworkPolicy is `policyTypes: [Ingress]` with 16 rules, selecting `app.kubernetes.io/name: egress` (the profile's labels), one namespace-and-port pair per instance — the same 16 pairs v1 served.
- **The allowed path, with real data:** `make backup-sqlite` ran all six jobs; each published its archive and metadata to S3 (`sqlite-2026102…db.age`, integrity ok), and the proxy logged `instance=<ns> granted=yes method=CONNECT host=…s3.eu-west-2.amazonaws.com:443 status=200/TCP_TUNNEL`.
- **The refused path:** a throwaway probe pod in `demo-orders-staging`, labelled as the platform's backup, asked the proxy (port 30102) for `example.com:443` — `403/TCP_DENIED`, logged `instance=demo-orders-staging granted=-`, so the caller is identified by its port and refused. The same pod's request to the granted bucket host completed a tunnel (`200/TCP_TUNNEL`). The probe pod was deleted; the ResourceQuota refused a run without resources, so the namespace's quota is enforced too.
- `make verify-platform` passed, including the egress check (`2 replicas`, `16 instance(s) each have a port of their own`).

**Not exercised:** a real app (not a backup job) reaching outside the cluster — none declares a grant yet, so any such request would be refused; `--egress` is now usable for a v2 instance; and the rollback path (revert plus reconcile) is stated but untried.

## SQLite storage proved live (25 October 2026)

`swhurl-try-v2-4` staging was compiled by v2 with `database: sqlite`, a 1 GiB volume and the `demo-orders` image — the same image that crash-looped without storage in the first live test, so a running pod is evidence that the volume answers at `DATABASE_PATH`.

**Verified live:** the PVC is `Bound` (`1Gi`, `RWO`, `local-path-retain`); the pod is `1/1 Running`; v2's `observe` reports `verdict running`. Deleting the pod brought a replacement `1/1` on the **same** volume (`pvc-468ac831…`), so a restart does not lose the data. Then the instance's files and unit were deleted and pushed: Flux **left the namespace** (its `prune: disabled` annotation) and the PVC and PV stayed `Bound`.

That is the deliberate shape: removing a database instance does not delete its data. Deleting the namespace, and with it the claim and the volume, is a separate action that needs the operator's word — `make destroy-data` in v1, a namespace deletion here.

**Not exercised:** reading data back through the app's API (the image has no shell), backup and restore (they wait on the egress proxy, which is what a backup needs to leave the cluster), and resizing a volume.

## First migration: `swhurl-try-11` staging is owned by v2 (25 October 2026)

The first existing app moved from v1 ownership to v2, at the operator's confirmation, in two pushes: v1's records, rendered manifests and unit were removed and Flux pruned the namespace (`581a53e22`-era commit), then v2's compiled output took the same namespace and host name (`e5adf24e`, rebased over a Render-workflow commit).

**Verified live afterwards:** the unit is Ready in 25 s; the pod is `1/1 Running` on `ghcr.io/samclement/swhurl-try-11@sha256:63a4e954…`; the Deployment is `1/1` available; the Ingress carries the derived host `staging-swhurl-try-11.homelab.swhurl.com`; the certificate is `Ready=True` from **`letsencrypt-prod`** (v2's route with a trusted issuer, unlike the earlier throwaway); signed-out `GET /` is a `302` to the shared sign-in; and v2's own `observe` reports **`verdict running`** for the migrated instance. v2 rendered its two calls: addresses for `swhurl-try-10` and `swhurl-try-12`, audience-scoped projected tokens, and egress admitted only to those two.

**The finding this migration produced — a caller cannot move alone.** v1 derives a callee's consent and policy from *v1* instances, so when `swhurl-try-11/staging` left v1, the Render workflow rewrote `swhurl-try-10` and `swhurl-try-12` without admitting it: try-10's policy peers are now `kube-system` (traefik) and `swhurl-try-12-staging`, and try-12's are `kube-system` only. The migrated instance's two outbound calls are therefore **blocked at the callee**, even though its own egress, address and token are correct. Migrating a caller and its callees together is what keeps consent working; the rule belongs in [apps](apps.md#calling-another-app) when v2 owns more than one instance in a chain.

**Why the pair cannot be completed yet (checked before doing it):** the two callees need domains v2 does not have. `swhurl-try-10` keeps `database: sqlite`, and v2 renders no storage; `swhurl-try-12` publishes the `visited` event, and v2 renders no NATS user, stream or consumer. Migrating either as it stands would trade one broken behaviour for another, so the caller's two calls stay blocked until storage and events exist — a phase-7 domain slice each, not a step of this migration.

**Not exercised:** an actual call from the migrated app (the callee's policy denies it), and its prod instance, which stays with v1.

## First v2 route live: signed-in exposure (25 October 2026)

`swhurl-try-v2-3` in staging is compiled output only, exposed as `authenticated-web`, with a throwaway profile that pins **`letsencrypt-staging`** so the first route test does not consume production issuance. Pushed `ec48f21`-era output; `make flux-reconcile` made the unit Ready in 22 s.

**Verified on the live cluster:**

- The derived host `staging-swhurl-try-v2-3.homelab.swhurl.com` resolves and answers over TLS/HTTP2.
- cert-manager issued the certificate through the route: `Certificate swhurl-try-v2-3-tls` `Ready=True`, issuer `CN=(STAGING) Dastardly Durum YR1` — so the HTTP-01 flow, the Ingress and the policy cooperating all work. A staging certificate is untrusted by design; `curl -k` is needed and a browser will warn.
- **Signed-out access is refused, not served:** `GET /` returns `302` to `accounts.google.com` with `redirect_uri=https://oauth.homelab.swhurl.com/oauth2/callback` and a per-host `state`, from the shared `ingress-oauth-auth-shared` middleware — the route is behind the platform's sign-in, not open.
- The Service has the pod as an endpoint on 8080, and the app answers `200 {"ok":true}` on `/healthz` (checked through `kubectl port-forward`, which bypasses the NetworkPolicy; the policy itself was applied exactly as compiled — traefik-only ingress on 8080, egress denied).
- v2's own `observe`, with the throwaway descriptors and the pushed revision: **`verdict running`** — unit reconciled, revision applied, release settled, workload present, image running, ready, replicas as intended. Observation does not check routes, so the route facts above are the host's evidence, not v2's.

**The signed-in hop, confirmed by the operator in a browser:** after Google sign-in the app answered with its own JSON, reporting `"caller":{"type":"user","id":"<the operator's identity>"}` — so the middleware authenticated the request, forwarded the identity header, and the app read it. The full chain is proven: DNS, certificate, ingress, shared sign-in, application.

**Removed the same day:** deleting the six compiled files and the unit's registration and pushing was the whole removal. `make flux-reconcile` completed; the namespace `swhurl-try-v2-3-staging`, its Ingress, Certificate, HelmRelease, quota, policy and unit are gone; managed namespaces are back to 28, the units to 37 with every one Ready, `demo-orders/staging` still runs its own digest, and `make verify-platform` passed.

**Not verified:** ingress from a sibling pod was not re-tested (the applied policy is traefik-only; the earlier isolation test covers the same compiled shape), and no production-issued certificate has been exercised.

## Third v2-owned instance, observed by v2 itself (25 October 2026)

`swhurl-try-v2-2` in staging: compiled output only (five files under `v2-apps/`, the unit `cluster-stack` lists, no v1 record), pinned to `ghcr.io/samclement/swhurl-try-11@sha256:63a4e954464150c9574981bd54900b46872f9e98ba0fb0a535702662462ccc5d` — a web app with no database, the image the first live test proved runs. Pushed `a5a43291`; `make flux-reconcile` applied it, and the unit reached `True` at that revision with the pod `1/1 Running` and the HelmRelease `True` (`Helm install succeeded`, app-template 5.2.1).

**Observed with v2's own command**, not by hand: `swhurl-v2 observe --instance … --release … --profile … --revision <pushed commit> --kubeconfig …` (the descriptors live outside the repository) reported, on the first attempt:

```text
verdict running
  unit reconciled
  unit.revision applied
  release settled
  workload present
  image running          (the compiled digest)
  ready ready
  replicas as_intended
```

So the phase-5 contract holds end to end against a real API server for an instance v2 itself owns: Flux applied the pushed commit, Helm settled the release, the pod runs the pinned digest, and every fact is positive. Isolation was not re-tested: the compiled NetworkPolicy has the same shape as the one demonstrated on 25 October (both policy types, no rules), and the egress timing caveat from that record still applies.

The v1 units were untouched (39 units Ready during the wait). Not exercised here: an unavailable or absent read, and anything about pods beyond the running image.

**Removed the same day:** deleting its five compiled files, its unit and the unit's registration and pushing was the whole removal. `make flux-reconcile` completed with every unit Ready; Flux pruned the namespace `swhurl-try-v2-2-staging` and everything in it. Afterwards no object anywhere carries the name, managed namespaces are 28 (back from 29) and the units are 37 (from 38); all 37 are Ready; `demo-orders/staging` still runs its own newer digest `sha256:e2a5b5cf…`, so no v1 instance moved; `make verify-platform` passed.

## First v2 observation of a live instance (25 October 2026)

Read-only, from the host, with the operator's kubeconfig in its JSON form (`kubectl config view --raw -o json`) and the built `swhurl-v2 observe` from `bd5f2455`. Both reads exited 0 (a report was produced) and reported `source default`:

- `demo-orders`/prod, against `v2/testdata/prod.json` + `r41.json` + `profile.json` and the pushed revision: `unit reconciled`, `unit.revision applied`, `release settled`, `workload present`, `ready ready`, `replicas as_intended`; **verdict `not_running`**, `image different/digest`. The HelmRelease is Ready and the Deployment Available, and the artifact still is not the one v2's descriptor pins: the fixture's digest is synthetic, so the only negative fact is the honest one. This is the phase-5 question answered by v2 itself, and it shows why readiness alone is not the answer.
- `demo-orders`/staging: the same, plus `replicas different/available_replicas` (two intended, one available). Nothing about v1 is claimed as parity.

Not exercised: a live unavailable read (no failure was manufactured), and anything about pods beyond the running image. Nothing was written, and no credential material or kubeconfig content is recorded here.

## Latest verification (10 October 2026)

At `eac686d` (repository blueprint rebuilt with the `repository-blueprint` skill's renderer), `make flux-reconcile` fetched and applied the revision; all 22 Flux Kustomizations reached Ready at that revision. `make verify-platform` passed. `make app-status APP=hello-ts ENV=staging` showed a Ready HelmRelease, the desired image running, 1/1 replicas Ready and a Ready TLS certificate. This was a documentation-only commit. The blueprint was checked in headless Chromium against a local file server, not served by the cluster: all 286 evidence links resolve, drill-down and Back restore level, scope and camera, a card is selectable from the keyboard, and 390 px and 820 px viewports (the first with reduced motion) show no horizontal scroll.

## Earlier cluster baseline (29 September 2026)

Checked read-only on 29 September 2026 at `c8723e2`:

- Host: Arch Linux x86-64; one Ready node, `arch` at `192.168.1.200`, k3s `v1.34.4+k3s1`, containerd `2.1.5-k3s1`; 31 GiB RAM (21 GiB available); root filesystem 239 GiB, 47 GiB used.
- Flux `v2.8.1`; all 13 Kustomizations Ready: the two roots (`cluster-sources`, `cluster-stack`), `infra-base`, `infra-cert-manager`, `infra-issuers`, `infra-traefik`, `platform-oauth2-proxy`, `platform-clickstack-operators`, `platform-clickstack`, `platform-otel`, `platform-reloader`, `app-hello-staging` and `app-hello-prod`.
- Nine HelmReleases Ready: cert-manager `v1.21.2`, oauth2-proxy-shared `10.7.0`, clickstack-operators `1.1.0`, ClickStack `3.4.0` (HyperDX 2.39.1, MongoDB 5.0.32, ClickHouse 25.7), both OTel collectors `0.173.1`, Reloader `2.2.17`, and both `hello` instances on app-template `5.2.1`.
- Four Certificates Ready: `hello` (staging and prod), oauth2-proxy and ClickStack. ClickStack redirects to Google sign-in.
- Host systemd timers, both running as `sam` with output in `/var/log/swhurl-platform/` and ClickStack: `aws-dns-updater` (every 10 minutes) and `swhurl-backup-mongodb` (daily 03:30, backups to S3).
- Four volumes, all created by the ClickStack operators: MongoDB data (10 GiB, `local-path-retain`, `Retain`), MongoDB logs (2 GB), ClickHouse (20 GiB) and Keeper (5 GiB), the last three `local-path` with `Delete`.

## Baseline and immediate repairs (P0)

The first inventory, on 27 September 2026 at revision `91e88935` (PR01 then landed as `2bae8d0`), found six Flux Kustomizations, all four volumes with `Delete` reclaim, no host backup jobs, NetworkPolicies only in `flux-system`, and four faults. Each is fixed:

- **P0a teardown:** `make teardown` deleted both root Flux units, whose pruning could cascade through namespaces, Helm releases and `Delete` volumes, and removed the GitRepository the reinstall needed. Both were then made to refuse before any cluster command, and later removed (`c27bc8e`).
- **P0b age key:** the key existed only on the host. An encrypted copy is on USB, and a controlled recovery from it decrypted all three Secrets tracked at the time.
- **P0c ingestion key:** `logging/hyperdx-secret.HYPERDX_API_KEY` was 48 bytes after one decode; decoding again gave the 36-byte team key, and both collectors logged repeated HTTP 401 errors. The verifier decoded twice and could print keys on mismatch. The SOPS source now holds one base64 layer and the verifier compares bytes once without printing. Verified live on 27 September 2026: after `make runtime-inputs-refresh-otel`, no 401 errors, fresh logs and metrics in ClickHouse, and `make verify-platform` passed.
- **P0d sign-in:** oauth2-proxy admitted any Google account (`email-domain: "*"`) with the cookie on `.homelab.swhurl.com`. It now admits only an authenticated-emails list (`sam@swhurl.com`) and overrides the chart default `email_domains = ["*"]`; deployed 27 September 2026. The approved account signs in (proxy `AuthSuccess`). A non-approved account was refused, but the proxy logged no callback for it, so the refusal probably came from Google (for example, consent-screen test-user limits) rather than the list. The list is enforced by the rendered chart arguments and `make test-safety`.

## Recovery (PR08a)

Checked 27 September 2026:

- No host backup jobs exist (only the dynamic DNS and keyring timers). k3s runs without `/etc/rancher/k3s/config.yaml`; its datastore was not inspected (needs root).
- All four PVs are `local-path` on the root disk (`/var/lib/rancher/k3s/storage`) with `Delete` reclaim.
- Classification: ClickStack MongoDB `hyperdx` is irreplaceable configuration (1 team holding the ingestion key, 1 user, 1 connection, 4 sources; other collections empty). ClickHouse is expendable telemetry. MinIO holds no buckets, so it is currently expendable.
- `make backup-clickstack-mongodb` produced an age-encrypted archive, and `make restore-test-clickstack-mongodb` restored it into a disposable namespace: checksum, collection counts, and the restored team ingestion key matched the restored Git Secret. Negative checks (altered counts, corrupted archive) failed as expected. Live workloads were unchanged.
- Not yet done: an off-host destination (backups are manual and local only by decision; each run prunes to 7 daily + 4 weekly), a backup schedule, restore on a separate machine, and running HyperDX against restored data.
- ClickHouse system log tables had no TTL and held about 18 GiB since March 2026 (`trace_log` 6.3 GiB, `metric_log` and `query_log` 3.4 GiB each); local-path does not enforce the 20 Gi claim.
- PR02a applied 27 September 2026 at `28723fe`: after the ClickHouse restart all ten system log tables carry a 7-day TTL; the renamed `*_0` tables (about 18 GiB) were dropped, and root-disk use fell from 58 GiB to 40 GiB. The MongoDB PV (`pvc-cf0665d9-…`) was patched to `Retain`; all three ClickStack PVCs carry `helm.sh/resource-policy: keep`; `local-path-retain` exists. `make verify-platform` passes, including the new retention checks, and telemetry kept flowing with no collector export errors.

## Lifecycle (PR02b)

Applied 27 September 2026 at `d3658b4`. The five shared Flux units report `deletionPolicy: Orphan` (the two roots were re-applied with `kubectl apply -f clusters/home/flux-system/kustomizations.yaml`); `homelab-app-example` keeps `MirrorPrune`; `observability` carries `kustomize.toolkit.fluxcd.io/prune: disabled`. All units returned to Ready.

`make lifecycle-test` passed on the disposable fixture: suspend kept the workload running and resume reconciled; deleting the app unit pruned the workload but kept the prune-protected namespace, claim and data; `destroy-data` refused without `CONFIRM`, then removed the claim and PV, and the local-path provisioner logged deletion of the host directory; deleting an `Orphan` unit left its workload running. A first run caught `destroy-data` correctly refusing while the uninstalled pod was still terminating; the test now waits for it. A dry-run `destroy-data` against `observability/clickstack-mongodb` refuses because the claim is mounted. Deleting a real shared unit was not exercised.

## PR03 capability split

Cut over 27 September 2026 at `2f50de1`. `homelab-infrastructure` and `homelab-platform` (both `Orphan`, suspended first) were replaced by `homelab-cluster-base`, `-cert-manager`, `-issuers`, `-traefik`, `-minio`, `-auth`, `-clickstack` and `-otel`. Before the cutover, the new unit paths rendered exactly the old units' 22 inventory entries with no resource in two units.

Before/after comparison: the six Helm release revisions, 13 platform/app pod UIDs, 4 PVs and 13 namespaces were identical (nothing upgraded, uninstalled, restarted or recreated); the only inventory change was the unit objects themselves. Resources now carry their new owner (for example `observability/clickstack` → `homelab-clickstack`, `observability` namespace → `homelab-cluster-base`). All 12 units were Ready; `make verify-platform` passed; `hello` still redirected to sign-in, ClickStack served, and telemetry kept arriving. The unused `infrastructure/overlays/home` and `platform-services/overlays/home` were deleted in a follow-up commit.

Not exercised live: a fresh bootstrap (issuer ordering is by construction and checked by `make test`) and an app deploy during a real ClickStack/MinIO outage (the example app has no dependency path to them).

## Reloader (PR07a)

Deployed 28 September 2026 at `9c719fe` as `platform-system/reloader` (chart 2.2.17). It logs watching only `ingress`, `logging` and its own `platform-system`; no ClusterRole or ClusterRoleBinding exists. Adding the opt-in annotations upgraded the oauth2-proxy and OTel releases without restarting any pod.

- `make reloader-test` passed: an opted-in workload in `logging` restarted after its Secret changed; an identical unannotated workload and an opted-in workload in an unwatched namespace did not.
- Real Secret check without changing credentials: adding and then removing a dummy key on `logging/hyperdx-secret` made Reloader restart both OTel collectors (logged for each change); `oauth2-proxy-shared` was not restarted. Afterwards the Secret held only `HYPERDX_API_KEY`, collectors showed no 401/export errors, ClickHouse received fresh logs, `homelab-otel` reconciled cleanly and `make verify-platform` passed.
- Not exercised: a real credential rotation of `oauth2-proxy-shared-secret` or the ingestion key. The manual fallback is now a `kubectl rollout restart` ([operations](operations.md#secrets)).

## App contract (PR04)

Shipped 28 September 2026 at `21d4e50`: HelmRepository `bjw-s` (Ready), `make app-new`, `make app-policy` and three generated fixtures. CI ran all 22 tests with Helm (none skipped) and `make app-policy` passed for the 3 fixtures.

`make app-template-test` passed on the cluster: all three fixture units reached Ready through Flux; the worker had no Service or Ingress; the web app's SOPS Secret was decrypted by its own app unit and injected into the container; the web pod ran non-root without a service-account token; `https://smoke-web.homelab.swhurl.com` redirected to Google sign-in; the prod fixture's claim bound on `local-path-retain`, data was written, and its image was digest-pinned. Cleanup removed all fixture units, namespaces and PVs.

Not yet exercised: a public-exposure instance on a domain outside `homelab.swhurl.com`, and Reloader restarting a generated app (fixtures skip the Reloader watch-list edit; Reloader itself is covered by `make reloader-test`).

## Example app migration (PR05)

28 September 2026, commits `0c219bf` → `2f6eb31`:

1. `hello-staging` and `hello-prod` were generated (unprivileged nginx 1.27 pinned by digest, UID 101, port 8080, no service-account token, read-only root) and deployed beside the old example on `staging-hello-next` / `hello-next`. Both redirected to sign-in and served a page byte-identical (SHA-256) to the old `nginx:1.25` page.
2. Staging cutover (`1b8ae28`): one commit pruned the old staging resources and moved `staging-hello` to the new instance. A 2-second probe loop saw one failed request (Traefik default certificate) at 07:35:39 between the old and new Let's Encrypt certificates; all other requests got the sign-in redirect.
3. Production cutover (`9b47d28`): the same for `hello`; two failed probes (about 4 s) at 07:40:13.
4. Retirement (`2f6eb31`): `homelab-app-example` and `homelab-tenants` removed; the orphaned `apps-staging`/`apps-prod` namespaces, which held only the old certificate Secrets, were deleted by hand.

Isolation check: a throwaway instance with a non-existent image tag stayed failing (`make app-status` reported `ImagePullBackOff … not found`) while both `hello` units reconciled the latest revision, stayed 1/1 ready and kept serving. Deleting that broken instance waited for its in-flight Helm install to hit the 5-minute timeout before the HelmRelease finalizer released the namespace.

A signed-in browser session on both instances was checked later the same day by the operator over HTTPS; over plain HTTP it failed until the redirect fix below.

## HTTP to HTTPS redirect

Found 28 September 2026: plain-HTTP requests were never redirected (signing in over `http://` returned 403 because oauth2-proxy's cookies are `Secure`). k3s runs Traefik 3.6.7 / chart 38.0.2, which ignores the `ports.web.redirectTo` key added in May. Fixed at `094d21a` with `ports.web.redirections.entryPoint`; Traefik now renders `--entryPoints.web.http.redirections.entryPoint.{to=:443,scheme=https,permanent=true}`. `http://hello`, `http://staging-hello` and `http://clickstack` return 301 to the same HTTPS URL with path and query kept. A throwaway `letsencrypt-staging` Certificate for `acme-check.homelab.swhurl.com` was issued through the redirect (HTTP-01 still works). `make verify-platform` now checks the redirect.

## Secret conventions (PR07b)

28 September 2026: `make secrets-check` decrypted all four tracked SOPS Secrets locally with no errors and one warning: `observability/clickstack-runtime-inputs.CLICKSTACK_API_KEY` is double base64-encoded. In-memory comparison (no values printed) showed the live `clickstack-app-secrets.api-key` equals the once-decoded 48-byte text and that the MongoDB team key equals neither form, so the bootstrap key is independent of ingestion and nothing is currently broken. Left unchanged pending a planned ClickStack restart. The other Secrets are single-encoded (`HYPERDX_API_KEY` 36 bytes; oauth2-proxy keys) or `stringData` (fixture).

## Operator tooling in Python (phases 0–6)

28 September 2026: `make verify-platform`, `make verify-config` and `make app-status|app-logs|app-reconcile|app-check` now run from the `tools/swhurl` package; the bash scripts were deleted. On the live cluster the Python output was byte-identical to the bash output for `verify-platform`, `app-status` (both `hello` instances) and `app-logs`, with exit codes matching. Failure paths are covered offline: 18 verifier failure cases and the app commands via `FakeRunner`, plus the end-to-end secrecy contract test through fake `kubectl`; deliberately broken versions of the verifier (accepting a doubly encoded key, ignoring not-Ready units, printing the key) each failed the tests.

Phase 2 (same day): `platform-certs-*` now edits `platform-settings` through `swhurl platform-certs` (only issuers defined in Git; the one line is changed and the file re-parsed before writing) and `wait-runtime-inputs-otel` through `swhurl wait-secret-key`. Their messages matched the old recipes; a staging/prod round trip left the file byte-identical to Git. `install`, the teardown refusal, the collector restart and `host-dns` were rewritten as one- or two-line recipes with identical dry-run and refusal output; the Makefile has no shell loops, `if` blocks, `sed`, `grep` or `jq` left. Live: `make install` ran verify-config → flux-reconcile → verify-platform and passed; `make runtime-inputs-refresh-otel` waited for the Secret, restarted both collectors and passed verification; `wait-secret-key` timed out after 3 s on a missing Secret without printing any value.

Phase 3 (same day): `make backup-clickstack-mongodb` and `make restore-test-clickstack-mongodb` run from `swhurl.recovery`; `mongodump | age` and `age -d | mongorestore` stream through `Runner.pipe`. On the live cluster their output matched the bash scripts (timestamps and prune counts aside), files stayed `600` in a `700` directory, no `.partial` remained, the metadata checksum matched, and the restore test passed on both a new Python-made backup and an older bash-made one. It refused a pre-existing unlabelled `recovery-test` namespace without touching it. Offline tests cover failure cleanup, private permissions, that the dump never reaches disk or output, and restore mismatches; removing permissions, partial cleanup or namespace cleanup from the code each failed them.

Phase 4 (same day): `make suspend|resume|destroy-data` run from `swhurl.lifecycle` (no more `jq`). Against the live cluster its output and exit codes matched the bash script for dry-run suspend/resume, the mounted-claim refusal and every malformed target; two differences are deliberate (kubectl's raw `NotFound` line is no longer echoed, and a missing PV is a clean exit-2 refusal). `make lifecycle-test`, pointed at the new implementation, passed including a confirmed `destroy-data`. Removing the mounted-pod check, the `CONFIRM` check or the reclaim-policy step each failed the unit tests.

Phases 5–6 (same day): `make lifecycle-test`, `reloader-test` and `app-template-test` run from `swhurl/livetests` with cleanup guaranteed by an exit stack and namespace deletion guarded by labels (the app-template cleanup now requires the fixture's `platform.swhurl.com/app` label; the bash version deleted unconditionally). All three passed live with the same check lines as before, and afterwards no test namespaces, units, PVs or labelled objects remained and every Flux unit was Ready. The remaining bash is `shellcheck`-clean (0.11.0) and linted in CI.

## Cleanup step 1

28 September 2026: tooling-only cleanup (plan section 0, step 1). No deployed manifest changed. Offline: 124 unit tests pass, `validate-repo` passes (links and 14 render paths), `app-policy` passes for all five instances including the new `env-drift` comparison of `hello` staging/prod, ruff and shellcheck are clean. The drift tests show that allowed differences (replicas, image tag/digest, resources, issuer) pass and that removing sign-in, changing the image repository, adding an ingress path, enabling the service-account token or adding a file each fail. Live: `make verify-platform`, `app-status`/`app-check` for both `hello` instances, `make app-template-test` and `make lifecycle-test` passed with no leftovers; `make install` and `make wait-runtime-inputs-otel` passed through the rewritten Makefile, and `TIMEOUT_SECS=2` on a missing Secret exited 1 after 2 s. Commit `db8b68d` contained only the `config.env` deletion, so `main` failed CI for one run until `ebfa7a6`.

## Base domain setting (cleanup #1)

28 September 2026, commits `add1da4` (settings only, reconciled first so no unit could substitute an empty value) and `9949eb2`. Platform manifests now take every hostname, the cookie domain and the redirect allowlist from `BASE_DOMAIN`; `OAUTH_HOST` was removed. Before pushing, every unit's rendered output with emulated Flux substitution was byte-identical to the previous revision. Live after reconciling `homelab-auth`, `-clickstack` and `-minio` at `9949eb2`: Helm revisions unchanged (oauth2-proxy-shared 4, clickstack 3, minio 1) and the same oauth2-proxy pod, so nothing upgraded or restarted; oauth2-proxy still runs with `--cookie-domain=.homelab.swhurl.com`, `--whitelist-domain=.homelab.swhurl.com` and the same redirect URL; `https://hello` returned 302 to sign-in and `https://clickstack` 200; `make verify-platform` passed. A test mutation writing a ClickStack host literally failed `make test-safety`.

## MinIO removal (cleanup #12)

28 September 2026, commits `62f0e7c` and `9c2c018`. Before push 1 the MinIO volume held only `.minio.sys` (120 KiB). After `62f0e7c` (unit emptied) Flux uninstalled the release: its pods, claim, 20 GiB `Delete` volume, both ingresses and Certificates were gone, leaving only the two TLS Secrets. After `9c2c018` the `storage` namespace (with those Secrets), the `homelab-minio` unit and the `minio` HelmRepository were gone; 12 Kustomizations, 8 HelmReleases and 4 Certificates Ready, 3 volumes. `make verify-platform` passed, both `hello` instances Ready with valid TLS, and `https://minio.homelab.swhurl.com` now gets Traefik's default certificate and 404.

## Names and layout (cleanup step 4)

28 September 2026. Verbs and file moves (`129b980`) changed no manifest. Canary: `homelab-reloader` was suspended through Git (`9d9c7bb`), which held `homelab-flux-stack` in its health check until the 20-minute timeout: the unit was suspended while waiting for `homelab-cluster-base` to reach the new revision, so its status froze at Ready False ("dependency ... revision is not up to date"); `81b6ccf` then replaced it with `platform-reloader` at `platform/reloader`, which adopted the HelmRelease. Main cutover: `44ddd85` made the two `hello` units `Orphan` (app units otherwise uninstall when deleted), then `73f9a39` replaced the other nine non-root units with `infra-base`, `infra-cert-manager`, `infra-issuers`, `infra-traefik`, `platform-oauth2-proxy`, `platform-clickstack`, `platform-otel`, `app-hello-staging` and `app-hello-prod`, and moved their paths under `infra/`, `platform/` and `apps/`. Before pushing, each new path rendered byte-identically to its old path, and a MongoDB backup was taken. Live afterwards: all 12 units Ready at `73f9a39`; the 10 non-root units hold the same 25 objects as before, none in two units; Helm revisions, all pod UIDs and all volume UIDs unchanged, so nothing was recreated or restarted; namespaces carry the new unit labels; `make verify-platform` passed, both `hello` instances Ready with valid TLS, `https://hello` returned 302 to sign-in and `https://clickstack` 200.

Roots (`82ff1fb`): `make flux-bootstrap` created `cluster-sources` and `cluster-stack` beside the old roots; once Ready their inventories matched the old ones exactly (8 and 10 objects). The old `homelab-flux-sources` and `homelab-flux-stack` (confirmed `Orphan` live) were then deleted with `kubectl delete`. Afterwards the 10 child units kept their UIDs and carry the `cluster-stack` label, the Git and Helm sources the `cluster-sources` label; Helm revisions and pod and volume UIDs unchanged; `make flux-reconcile` and `make verify-platform` passed; both `hello` hosts returned 302 to sign-in and ClickStack 200. This also exercised deleting real shared Flux units.

Suspension and the stack health check, 17:37: `make suspend TARGET=kustomization/platform-reloader` on the Ready unit raised its generation to 3 and the controller still recorded `observedGeneration` 3; a forced `cluster-stack` reconcile then passed its health check in 42 ms, and the stack's apply left `suspend: true` in place. So a unit suspended while Ready does not block the stack; the canary stall came from suspending a unit that was not Ready. `make resume` restored it; all 12 units Ready afterwards. Not tested: suspending a unit that is failing.

## Simplification

28 September 2026, commits `9a233ff` (docs only) and `c27bc8e`. `make reconcile UNIT=platform-otel` applied `c27bc8e` on the live cluster, `make verify-platform` passed and all 12 units stayed Ready. The removed OTel refresh targets were a fallback for Reloader, which restarted the collectors in the dummy-key test; a real credential rotation through Reloader is still unexercised.

Live tests after the renames and simplification, 28 September 2026 at `550b2b3`: `make live-test-app-template` (three generated fixtures deployed through `app-*` units, Secret decrypted by the app's own unit, sign-in redirect, digest-pinned prod, `local-path-retain` claim written), `make live-test-lifecycle` (suspend/resume, uninstall keeping protected data, `destroy-data` refusal then deletion, `Orphan` deletion), `make live-test-reloader` and `make live-test-restore-mongodb` (backup `20260928T172127Z`: counts and ingestion key match) all passed; `make verify-platform` passed, all 12 units Ready, no test namespaces, units or volumes left behind.

## Bootstrap rehearsal

28 September 2026, on a throwaway k3d cluster (k3s `v1.34.4+k3s1`, the live version) on the same host, rootful Podman, API bound to `127.0.0.1`, its own kubeconfig. It pulled branch `rehearsal/bootstrap` (`d9238d3`): `main` at `67bf465` except that the Git source points at the branch, every certificate uses `selfsigned` and the Let's Encrypt issuers are left out, so nothing contacted Let's Encrypt. Following `docs/bootstrap.md`: step 1 checks passed; `flux install` (Flux `v2.8.1`), the `sops-age` Secret and `make flux-bootstrap` created the roots; all 12 units and 8 HelmReleases were Ready about 3 minutes later in dependency order (issuers after cert-manager, apps after `infra-base`); `make install` then failed exactly as documented, on the ingestion key (no team yet) and the MongoDB volume's reclaim policy. Instead of a first login, the backup `20260928T172127Z` was restored with the procedure in `docs/operations.md` (first run): 8 documents, matching the metadata; after the `Retain` patch `make verify-platform` passed, the collectors logged one HTTP 401 while the app restarted and none afterwards, and ClickHouse received current logs and metrics. Through Traefik: both `hello` hosts redirected to Google sign-in, ClickStack returned 200, HTTP redirected to HTTPS, and all four Certificates were Ready. Not rehearsed: DNS, router forwarding, Let's Encrypt, a first login without a backup.

## Renovate chart updates (PR06, first step)

28 September 2026: `renovate.json` added. A local dry run (`npx renovate --platform=local --dry-run=lookup`) resolved every HelmRelease chart through its HelmRepository and proposed cert-manager `v1.21.2`, ClickStack `1.1.2` and `3.4.0` (major, separate PR), oauth2-proxy `10.7.0` and opentelemetry-collector `0.173.1` (both OTel releases); app-template `5.2.1` and Reloader `2.2.17` were current. The `hello` image was reported as disabled.

Live, 28 September 2026: the Mend-hosted Renovate App ran first in `silent` mode (a portal setting; it extracted 9 files and 11 dependencies but opened nothing); after switching it to Interactive it opened the Dependency Dashboard (#4) and PRs #2 (ClickStack `1.1.2`) and #3 (cert-manager `v1.21.2`), each changing one `version:` line, with the rest rate-limited. #2 was merged as `8fda4da` after `make backup-mongodb` (`20260928T210656Z`), because the chart's `appVersion` moved from 2.8.0 to 2.19.0 and the HyperDX app and ClickStack collector images follow it. After `make flux-reconcile`: release `clickstack` revision 4 with chart 1.1.2; `clickstack-app` and `clickstack-otel-collector` run 2.19.0, MongoDB and ClickHouse pods unchanged; the platform collectors logged connection refused for under a minute during the collector swap and nothing after; ClickHouse had logs and metrics within seconds; MongoDB counts matched the backup (2.19.0 added an empty `presetdashboardfilters`); `https://clickstack` returned 200 and both `hello` hosts 302 to sign-in; all 12 units and 8 HelmReleases Ready; `make verify-platform` passed.

PR #3 (cert-manager `v1.19.3 → v1.21.2`) was merged as `aaae60c` on 28 September 2026 after checking the 1.20 and 1.21 release notes and a chart diff: values only gained keys, CRD API versions were unchanged, and the one removed object is the `cert-manager-tokenrequest` Role/RoleBinding, which nothing here uses (the issuers are HTTP-01 with no `serviceAccountRef`, and no Certificate sets `renewal.policy`). After `make flux-reconcile`: release revision 2 with chart v1.21.2; controller, webhook and cainjector on v1.21.2 with no restarts; CRDs labelled v1.21.2; a server-side dry-run Certificate passed the webhook; all three ClusterIssuers and all four Certificates Ready; HTTPS on `clickstack`, both `hello` hosts and `oauth` served valid certificates; all units and HelmReleases Ready; `make verify-platform` passed. The cainjector logged one error per watched kind at startup for two orphaned Secrets from March, `ingress/oauth2-proxy-tls` and `ingress/oauth2-proxy-hello-tls`, whose Certificates no longer existed. Neither was in Git, owned, mounted or referenced by an Ingress; both were deleted the same day, and after a cainjector restart it logged no errors, `oauth` sign-in and `hello` still redirected over valid TLS, and `make verify-platform` passed. The previous cainjector pod had 751 restarts; its logs went with it, so the cause is unknown.
PR #5 (oauth2-proxy chart `10.1.3 → 10.7.0`, app v7.14.2 → v7.15.3) was opened by ticking its Dashboard entry and merged as `bc07f42` on 28 September 2026. v7.15.2 fixes critical authentication bypasses, including `X-Forwarded-Uri` spoofing; the 7.15 notes list no breaking changes. Rendered with our values, the only differences were the image and a leading blank line in the config file, which still holds `email_domains = []`. After `make flux-reconcile`: release revision 5; one pod on v7.15.3 with no restarts and the same arguments and authenticated-emails file; unauthenticated requests to both `hello` hosts returned 302 to Google with the original URL (including path and query) in `state`; an invalid session cookie was rejected; `make verify-platform` passed. The proxy logs two warnings: no `--trusted-proxy-ip` (every connecting IP may set `X-Forwarded-*`) and no PKCE `--code-challenge-method`. Not exercised: a completed browser sign-in on v7.15.3.

Both warnings were fixed the same day in `ede9ac8` (`trusted-proxy-ip: 10.42.0.0/16`, the k3s pod CIDR where Traefik runs, and `code-challenge-method: S256`; a policy test rejects `--trusted-ip`, which would skip sign-in). Before the change, `X-Forwarded-Uri` and `X-Forwarded-Host` sent from outside were already dropped by Traefik's entrypoints. After `make reconcile UNIT=platform-oauth2-proxy` the pod started with neither warning; unauthenticated requests still returned 302 with the original URL (path and query) in `state` and now carry `code_challenge_method=S256`; spoofed `X-Forwarded-Uri`/`-Host` from outside had no effect; a pod in `hello-staging` calling the proxy directly could still set `X-Forwarded-Host`, as expected for a pod-CIDR allowlist. `infra-issuers` briefly waited on `infra-cert-manager` while all units re-reconciled; then all were Ready and `make verify-platform` passed.

PR #6 (opentelemetry-collector chart `0.145.0 → 0.173.1` for both releases, collector image `otel/opentelemetry-collector-k8s` 0.145.0 → 0.160.0) was merged as `6caec6a` on 28 September 2026. The new chart renames components (`otlphttp` → `otlp_http`, `k8sattributes` → `k8s_attributes`, `filelog` → `file_log`) and maps the old names in our values onto them; the merged configs kept our exporter endpoint, `authorization` header and kubelet endpoint. Both rendered configs passed `validate` on the 0.160.0 image as far as the in-cluster service-account step, where the running 0.145.0 configs also stop outside a pod. After `make flux-reconcile`: both releases on 0.173.1, both pods on 0.160.0 with no restarts, no errors or HTTP 401; every telemetry source seen before the upgrade kept arriving at the same rate (container logs from the same namespaces, Kubernetes events, kubelet, cluster and host metrics). One intended upstream change (collector 0.157.0): `system.cpu.time` is now summed across CPUs instead of one series per core, and `system.cpu.logical.count` is new. The collectors log deprecation warnings for the `kubeletstats`, `hostmetrics` and `k8sobjects` names and the chart's inline `service.telemetry.resource` format. `make verify-platform` passed; all units Ready.

## ClickStack 3.4.0 fresh install

29 September 2026, replacing chart 1.1.2 rather than upgrading it: upstream's 1.x to 2.x upgrade deletes the MongoDB and ClickHouse Deployments and does not reuse their volumes. The installation was unused, so it was removed and reinstalled.

- **Uninstall** (`5b047ae`): after a final `make backup-mongodb` (`20260929T060452Z`, since pruned by the daily retention; `20260928T210656Z` of the old install remains), the HelmRelease and the ClickHouse log-TTL ConfigMap left Git and Flux uninstalled the release. `make destroy-data` then deleted `clickstack-mongodb`, `clickstack-clickhouse-data` and `clickstack-clickhouse-logs` and their volumes, each after a passing dry run.
- **Secrets** (`6a90bed`): new random `stringData` values: `CLICKSTACK_INGESTION_KEY` in both `platform/clickstack` and `platform/otel` (now `logging/clickstack-ingestion-key`), the admin login, and the MongoDB and ClickHouse passwords that replace the chart's public defaults. `CLICKSTACK_API_KEY` and its double encoding are gone. `make check-secrets` passed with the two copies identical; the collectors restarted on the renamed Secret.
- **Install** (`8a70fd3`): `platform-clickstack-operators` (chart 1.1.0) and ClickStack 3.4.0 installed at once; `MongoDBCommunity` Running, `ClickHouseCluster` and `KeeperCluster` Ready after about 10 minutes, ClickHouse and the ClickStack collector restarting a few times while they waited for each other. The Ingress took the Google sign-in middleware from the start.
- **What went wrong:** the Ingress was live before the bootstrap command existed, so the operator could reach HyperDX (through Google sign-in) and registered `sam@swhurl.com` by hand. That team got a random ingestion key, and the collectors' Git key was rejected (48 `Unauthenticated` export errors in 5 minutes). At the operator's choice, the 8 documents that sign-up created (team, user, session, connection, 4 sources) were deleted so the account comes from SOPS.
- **Bootstrap** (`c8723e2`): `make clickstack-bootstrap DRY_RUN=true` reported the planned key change; the real run registered `sam@swhurl.com`, HyperDX recreated the default connection and 4 sources, and the team key was set to `CLICKSTACK_INGESTION_KEY`. A second run changed nothing. Within 90 seconds both collectors logged no authentication errors and ClickHouse received container logs, Kubernetes events, HyperDX's own logs, and `container.*`, `k8s.*` and `system.*` metrics.
- **Checks:** `make verify-platform` passed on the new layout (all 13 units Ready, ingestion key matches by bytes, registration closed, 10 telemetry tables at 30 days, system logs at 7 days, MongoDB data volume `Retain`). `make backup-mongodb` (`20260929T063928Z`, connection string passed to `mongodump` on stdin) and `make live-test-restore-mongodb` passed.
- **Sign-in:** the operator signed in through Google sign-in and HyperDX as `sam@swhurl.com` with the SOPS password and saw telemetry in the UI.
- **Restore exercise:** the documented procedure restored a fresh backup (`20260929T065017Z`, 9 documents) into the live MongoDB: `mongorestore` reported 9 restored and 0 failed, the login file was removed afterwards, the app was back after 14 seconds, and the live collection counts then matched the backup exactly. `make clickstack-bootstrap` found the team key already matching, `make verify-platform` passed, and the collectors logged no authentication errors. It exposed a gap: `scale --replicas=0` returns before HyperDX stops (about 40 seconds), so the old pod could still serve during `mongorestore`; the procedure now waits for `app=clickstack` pods to be deleted.
- **Not exercised:** a key rotation through SOPS.

## Off-host backups (PR08a)

29 September 2026, commit `a022fda`. Bucket `swhurl-platform-backups-110927251694` (`eu-west-2`) created with the AWS CLI as IAM user `sam`: public access blocked (all four settings), versioning enabled, SSE-S3 default encryption, lifecycle `expire-backups` on `clickstack-mongodb/` (current objects 90 days, noncurrent 30, incomplete uploads 7). `make backup-mongodb` uploaded the three retained backups and their metadata (6 files); the next run uploaded only its 2 new files and found 4 present. `make host-backup` installed `swhurl-backup-mongodb.timer` (next run 03:35 BST); starting the service by hand ran backup, prune and upload under systemd (`Result=success`). `make verify-platform` then reported the newest backup 0.0 h old locally and in S3. Offline tests cover the upload (only missing files, archive before metadata, failure keeps the local copy, dry run lists nothing) and the staleness rules; making the upload copy everything, or the check ignore age, each failed them.

The same day both host timers became system units (`97644eb`, fixes `11ae589`, `a093e39`; the first CI run failed on a shellcheck directive the second fixed). The operator ran `make host-backup` and `make host-dns` in a terminal; `sudo` from Claude Code's `!` prefix cannot prompt, and the installers now stop early saying so instead of carrying on after a failed write (nothing had been installed). Checked afterwards: `swhurl-backup-mongodb.timer` and `aws-dns-updater.timer` enabled, both services `User=sam` with `Result=success`; a manual `systemctl start` of the backup logged backup, prune and an upload of 2 new files (4 present) in the system journal; the DNS unit now matches Git (it had predated `EnvironmentFile`); `make verify-platform` passed with both backups 0.0 h old. The DNS updater logs `*.homelab.swhurl.com from <none>` on every run, before and after the change: Route 53 returns the name as `\052.homelab.swhurl.com`, so the script did not match it and re-sent an identical record every 10 minutes. Both A records hold the current address. Fixed in the next commit: names are normalised (`\052` to `*`) before comparing; run from the repo, the updater then reported `IP unchanged` for both records and made no change. After `make host-dns` installed it (the helper in `~/.local/scripts` matches Git), the 08:40 timer run logged `IP unchanged` too.

k3s datastore, checked by the operator with `sudo ls -la /var/lib/rancher/k3s/server/db` the same day: SQLite through kine (`state.db` 30 MB plus a 10 MB write-ahead log, written that minute); the `etcd` directory is unchanged since the March 2026 install. Classified reconstructible: a new cluster gets its state from Git through Flux, so the datastore is not backed up.

Not exercised: a scheduled (03:30) run and a restore from S3 on another machine.

## Host timer logs in ClickStack

29 September 2026, commits `343fdec` (DaemonSet `file_log/host-timers` receiver; unit output to `/var/log/swhurl-platform/<unit>.log`) and `bcfc416` (rotation before each run past 5 MiB, since systemd rotates only the journal and logrotate is not installed). The receiver was first run in the 0.160.0 collector image against sample lines: `service.name` came from the file name, `[OK]`→Info, `[ERROR]`→Error, `[HOST][WARN]`→Warn, unprefixed lines unset. The rotation command, unescaped as systemd runs it, was tested in fresh scratch directories: a small file stayed, a 5.3 MB file replaced `.log.1`, a missing file was a no-op; `systemd-analyze verify` accepted both units. After the operator ran `make host-backup`, `make host-dns` and started one backup: `/var/log/swhurl-platform/` holds `swhurl-backup-mongodb.log` and `aws-dns-updater.log` (root, 0644); both installed units carry `StandardOutput=append:` and the `ExecStartPre=+` rotation; both runs `Result=success` at 08:54 BST. ClickHouse received every line within seconds: `aws-dns-updater` 2 lines, `swhurl-backup-mongodb` 6 (4 `[OK]`, 2 `[INFO]`), with only `log.file.name` left as an attribute. ClickStack's collector gives unprefixed lines the text `info`.

Not exercised: a real rotation (about months away at current volume) and a HyperDX alert on Error-severity timer lines.

## Consolidation (29 September 2026)

- **OTel without Flux substitution** (`a67ecbf`): `platform-otel` dropped `postBuild`, and the collectors' header is written as `${env:CLICKSTACK_INGESTION_KEY}`. `kubectl kustomize platform/otel` with Flux's `$${`→`${` emulated before the change was byte-identical to the new output. After reconciling, both collector HelmReleases kept their revisions (4 and 5), neither pod restarted, and there were no authentication errors. `check-repo` now substitutes only in units that do, so an unescaped `${env:...}` in a substituting unit fails with an escaping hint; reverting that change failed the new test.
- **One way to run MongoDB scripts** (`85d87aa`): every script is in `clickstack.py` and prints one `RESULT` line; the restore test's throwaway pod uses the same helper. Live: `make backup-mongodb` (`20260929T112850Z`; retention pruned the local `20260929T075452Z`, whose S3 copy remains), `make live-test-restore-mongodb` and `make verify-platform` passed.
- **One host timer installer** (`d7686de`): `host/install-timer.sh dns|backup` replaced `dynamic-dns.sh`, `backup-timer.sh` and `lib.sh`. After the operator ran `make host-dns` and `make host-backup`: both units come from the new templates, are `oneshot` and `static` (timer-only), the DNS service has no `multi-user.target` link any more, and `/etc/swhurl-platform/dynamic-dns.env` and `~/.local/scripts/aws-dns-updater.sh` are gone. The first run of the new DNS unit (12:45 BST) ran `host/aws-dns-updater.sh` from the checkout with `host/dns.env`, logged `IP unchanged` for both records, and reached ClickStack as `aws-dns-updater`; `make verify-platform` passed. CI failed on `d7686de` (ShellCheck SC2015 in the new script): local `make check` had passed because `check-lint` read only tracked files and the script was not yet added. Fixed in the next commit, and `check-lint` now includes untracked shell files, as the syntax check already did.

## Console phase 1 (29 September 2026)

Tooling only (`e180ff2`; plan section 7). After reconciling `e180ff2`, `make app-status APP=hello ENV=prod` printed the same lines as before the change (the offline test pins them), and `make verify-platform` passed with all 13 units Ready and the same sections. Run with `allowed={'cluster'}` as the console will, `verify_platform` reported only Flux and Ingress, made no Secret read or exec call, and named the four skipped checks. `Runner.stream()` read two live lines of `kubectl logs --follow` from `hello-prod` and stopped the command when closed.

## Console phase 2 (29 September 2026)

Local only (`884f050`); nothing deployed. `make console-dev PORT=8765` against the live cluster: `/`, `/units`, `/platform` and `/apps/hello/prod` answered 200 and `/apps/hello/dev` 404. The platform page listed all 13 units Ready and the Traefik redirect, and named the four skipped checks; the offline tests prove it makes no Secret read or exec call. CI run 36569764386 passed with the new uv setup (`make test` now runs in `uv run --frozen`). The page layout was not checked in a browser (no browser available to the session).

## Console phase 3 (29 September 2026)

`b63d2af` built locally with podman (469 MB) and ran as UID 65532 with a read-only root and only `/tmp` writable: `kubectl` 1.34.4, `helm` 3.19.0, `flux` 2.8.1, `sops` 3.12.1, `git`; `/healthz` 200, pages 401 without the identity header and 200 with it, reading the live cluster through a mounted kubeconfig. After Validate passed, publish run 36571595603 pushed `ghcr.io/samclement/swhurl-console:b63d2aff9dfd4cf9df0307e382038dcbd15e29ed`, index digest `sha256:22c069a6a2eeb12b6741429fb86c9f77e8c7b15db5192a14553ae9cc6fcc01f7` (amd64 image `sha256:91cf7546…` plus a build attestation). The package is public: an anonymous pull (empty auth file) succeeded, and the pulled image is labelled with revision `b63d2af`. Pin the index digest.

## Console phase 4 (29 September 2026)

Deployed read-only (`79c07f3`, fix `516c196`, image bump `eff3814`); 14 units Ready.

- **Before deploying**, in a throwaway namespace (`platform.swhurl.com/console-test=true`, deleted): the published image pulled cold on the cluster, ran with the app hardening and became Ready with 0 restarts under a Traefik-only NetworkPolicy, so kubelet probes pass it; a curl pod could not connect (exit 7) with the policy and got 200 without it.
- **First deploy:** `console-tls` stayed pending: the HTTP-01 challenge got a 502 because the namespace-wide policy (`podSelector: {}`) also blocked cert-manager's solver pod on port 8089. Fixed by selecting only the console's pods (`516c196`, with a test and an `AGENTS.md` lesson); the Let's Encrypt certificate was then issued (issuer YR1, expires 28 December 2026).
- **From outside:** `http://console.homelab.swhurl.com/` 301 to HTTPS; `https://` signed out 302 to Google sign-in, also with a forged `X-Auth-Request-Email` header; `/healthz` is behind sign-in too.
- **Inside the cluster:** the same forged header from a throwaway pod straight to `console.console.svc:8080` could not connect (exit 7). `kubectl auth can-i --as=system:serviceaccount:console:console`: yes to list Kustomizations and get pods and Certificates; no to get or list Secrets, `pods/exec`, patch Kustomizations or HelmReleases, delete pods, create Deployments.
- **The pod's own account:** through `kubectl port-forward` with the header, `/`, `/units` (14 cards), `/platform` (passing, `platform-console` OK) and `/apps/hello/prod` answered 200; no forbidden or error lines in its logs.
- **Update path:** `make verify-platform` passed with `[WARN] tooling changed since console image b63d2af` (this phase changed `verify.py`). The `79c07f3` publish run built `sha256:6938c2e8…` (matched by an anonymous registry lookup; the `516c196` run skipped, inputs unchanged); after pinning it, the rollout used that digest and the check reported `[OK] console image 79c07f3 is built from the current tooling`.
- **Signed in (operator, browser):** the first attempt answered `sign-in required: no identity from oauth2-proxy`: oauth2-proxy returned no `X-Auth-Request-Email` because `set-xauthrequest` was off, which the hand-set header in the checks above could not reveal. After `edd4f44` (flag on, oauth2-proxy rolled out, signed-out requests still 302) the operator's signed-in browser showed the console working.

## Console phase 5 (29 September 2026)

Reconcile, suspend and resume (`bf63344`, image deployed in `89d8b4c`; `make verify-platform` passed with the console image current).

- **Locally first** (`make console-dev`-style run, admin kubeconfig): a POST without `Origin` got 403; reconcile of `app-hello-staging` ran as job 1, streamed flux's own progress lines (on stderr, now merged into the stream) and succeeded, with two `[AUDIT]` lines.
- **Deployed account** (`kubectl auth can-i --as=system:serviceaccount:console:console`): yes to patch Kustomizations and GitRepositories in `flux-system`; no to delete or create Kustomizations, patch Kustomizations outside `flux-system`, patch HelmReleases, get or patch Secrets, `pods/exec`.
- **Deployed actions** (through `kubectl port-forward` with the identity and `Origin` headers set by hand): on `app-hello-staging`, reconcile (job 1, applied `89d8b4c`), suspend (job 2; `flux get`: suspended True) and resume (job 3; suspended False, Ready True) all succeeded; suspending `cluster-stack` got 409. Pod logs held one `[AUDIT] sam@swhurl.com …: started` and one `…: succeeded` line per job, and all six were in ClickStack (`default.otel_logs`) within minutes.
- **Not yet checked:** the buttons in a signed-in browser (operator), which is also the real test of the `Origin` check behind Traefik.

## Console phase 6 (29 September 2026)

New-app PRs (`9364c77`, image deployed in `f09b449`).

- **Offline and dry run:** a local dry run cloned `main` from GitHub, ran the clone's `app-new` (SOPS-encrypted a Secret stub, passed the Helm policy check) and committed; push and PR were only planned. The tests caught a push error that would have echoed the token; `open_pr` now registers the token for redaction itself.
- **Token:** the operator created a fine-grained token and set it with `sops`. Before committing: `make check-secrets` passed (not the placeholder), GitHub answered 200 for this repository and reported push access, and there is no expiry date. The token's own repository restriction could not be confirmed read-only (GitHub's `permissions` field also said push on another of the operator's repositories, which may describe the account rather than the token); the operator is to confirm "1 repository" on GitHub.
- **Deployed:** `make verify-platform`: `[OK] GitHub accepts the console token (no expiry date)`, console image current; the pod reads the token through `envFrom`.
- **PR from the deployed console** (through `kubectl port-forward` with the identity and `Origin` headers): job 1 cloned `main` at `f09b449`, the clone's `app-new` wrote `console-smoke/staging` and passed the app policy, and it pushed `console/new-console-smoke-staging-f09b449` and opened [#8](https://github.com/samclement/swhurl-platform/pull/8), `[console] apps: add console-smoke staging`, commit author `swhurl console`, `Requested-by: sam@swhurl.com`, body with the equivalent `make app-new` command. The audit line carried the PR URL. CI passed on the PR.
- **Merged with the operator's approval** (`e7e257a`, branch deleted): `app-console-smoke-staging` Ready, Helm install succeeded, the pinned digest running 1/1, `console-smoke-tls` issued by Let's Encrypt; HTTP 301 to HTTPS and HTTPS signed out 302 to Google sign-in (one request right after issuance got no reply, then consistently 302). The console's Apps page listed the instance.
- **Removed** through Git (`c1a4b6f`): the unit and namespace were deleted, no `console/*` branches remain, 14 units, `make verify-platform` passed with no warnings.
- **Pushing:** the session's SSH agent became unavailable mid-phase (`Permission denied (publickey)`); pushes from then on used HTTPS with the operator's `gh` credentials. One push got a transient GitHub 500 and succeeded on retry.

## Console phase 7 (29 September 2026)

Promote, scale and uninstall (`0acb567`, image deployed in `979692f`; `make verify-platform` passed).

- **Commands, in this checkout then reverted:** `make app-scale APP=hello ENV=staging ARGS='--replicas 2 --memory-limit 192Mi'` changed three lines and passed the Helm app-policy check; `make app-promote APP=hello` refused (`hello/prod already runs 1.27-alpine@sha256:65e3e85d…`); `make app-remove APP=hello ENV=staging` removed the instance, its unit file and its registration. The offline tests pin the exact changed lines and the refusal of hand-edited HelmReleases.
- **Deployed console:** `hello/staging` showed the scale form with the current values (1, 10m, 32Mi, 128Mi). Scale to 2 replicas opened [#11](https://github.com/samclement/swhurl-platform/pull/11) (one line, `replicas: 2`; CI passed). Promote ran the clone's `app-promote`, which refused as above; the job failed and nothing was pushed.
- **Scale end to end** (operator approved): [#11](https://github.com/samclement/swhurl-platform/pull/11) merged (`c6e8b07`): Helm upgrade to `hello.v3`, `hello-staging` 2/2 ready. A second console scale PR, [#12](https://github.com/samclement/swhurl-platform/pull/12) (form showed replicas 2), merged (`daa0bcb`): back to 1/1. `apps/hello/staging/helmrelease.yaml` now says `replicas: 1` explicitly, which behaves the same as before.
- **Promote test fixture:** `promote-test` staging on nginx-unprivileged `1.28-alpine@sha256:7377697a…` and prod on `1.27-alpine@sha256:65e3e85d…` (`1ca0fd3`, private, both 1/1), for the operator to promote from the console.
- **`make console-image` instead of Renovate digest updates** (`af2b11d`): Renovate cannot update SHA-tagged images (they never move). The command hashes the image's inputs at `HEAD` as the workflow does; for `1ca0fd3` it computed `src-6fb6f2d67262ea9d`, which GHCR resolved to the deployed `sha256:2189aa67…`. After the `af2b11d` publish run it pinned `src-2a5af15faa99bdb5@sha256:044d6a12…` (`8a3a9f2`); the pod runs that digest, `make verify-platform` reported the image current, and a second run said "already pinned".
- **Promote end to end** (operator clicked Promote on `promote-test/staging`): [#13](https://github.com/samclement/swhurl-platform/pull/13) changed exactly the prod tag and digest lines (`1.27-alpine@65e3e85d…` to `1.28-alpine@7377697a…`), author `swhurl console`, body `make app-promote APP=promote-test`; CI passed. Merged with approval (`edf1c17`): Helm upgrade to `promote-test.v2`, prod running `sha256:7377697a…`, 1/1.
- **Uninstall end to end:** the console opened [#14](https://github.com/samclement/swhurl-platform/pull/14) (staging) and [#15](https://github.com/samclement/swhurl-platform/pull/15) (prod), each removing its three files, unit file and registration line; CI passed on both. After #14 merged (`138d6b1`), #15 conflicted (adjacent lines in `clusters/home/kustomization.yaml`), so it was closed and the console opened [#16](https://github.com/samclement/swhurl-platform/pull/16) against the new `main`, merged as `7470b5e`. Both namespaces were deleted, 14 units, no `console/*` branches left, `make verify-platform` passed with no warnings.

## OTel collector chart 0.174.0 (29 September 2026)

Renovate [#9](https://github.com/samclement/swhurl-platform/pull/9), merged as `86627ee`. Between charts 0.173.1 and 0.174.0 only `Chart.yaml` differs: `appVersion` 0.160.0 to 0.161.0, and the image is unpinned, so both collectors move to `otel/opentelemetry-collector-k8s:0.161.0`. The 0.161.0 release notes (core and contrib) break nothing we configure; `k8s_attributes` is promoted to stable, and `kubelet_stats` enables `receiver.kubeletstats.cpuUsageScrapeBased` by default (CPU usage computed from the difference between scrapes). No `platform/otel` change on `main` since the PR branched; CI passed. After reconcile: both collectors 0.161.0 with 0 restarts, no error lines, `make verify-platform` passed (ingestion key matches by bytes); in the next two minutes ClickHouse received 12,074 log records, 9,836 gauge and 9,508 sum points, including 129 `k8s.pod.cpu.usage` points. New in 0.161.0 (none before, per the collectors' own logs in ClickStack): deprecation warnings for the `hostmetrics` and `kubeletstats` aliases (`host_metrics`, `kubelet_stats`) and the legacy `service.telemetry.resource` map format. Follow-up in `docs/plan.md`.

## App OTLP metrics and traces (29 September 2026)

At `8ab5f2c` (after `a2f3e9a`, which renamed `otlphttp` and `filelog` with byte-identical render): the node collector's metrics pipeline now includes `otlp`, and traces go to ClickStack instead of `debug`. A throwaway namespace `otlp-test` ran `telemetrygen` 0.140.0 Jobs sending to `$(HOST_IP):4318` over OTLP HTTP for 20 seconds each: ClickHouse held 101 gauge points (`otel_metrics_gauge`) and 102 spans (`otel_traces`) under their service names, and every span plus 97 of the gauge points carried `k8s.namespace.name=otlp-test` and the pod name. The 4 points without them were the first export, sent in the pod's first second. No collector errors after the rollout; `make verify-platform` passed (its only warning: the console image predates the latest tooling commits); `hello` prod Ready with TLS. Not exercised: gRPC on 4317, a real app SDK, HyperDX dashboards on app metrics.

## OTel config validation (29 September 2026)

- **`k8sattributes` to `k8s_attributes` in our pipelines** (`6f9662a`): both collectors' rendered output (899 lines) was byte-identical before and after, since the chart's preset already rewrote the name; chart PR #2429 would drop that rewrite. After reconciling, Helm revisions went up by one (values text changed) but neither collector pod restarted (unchanged ConfigMap); `make verify-platform` passed.
- **`make check-otel`** (`56a7aff`, in `make check` and CI): renders both HelmReleases and validates them with `otelcol-k8s` 0.161.0, downloaded and SHA-256-checked from the collector releases. Pod-only inputs are stubbed: `/hostfs` (host metrics), the service-account CA (`kubeletstats`), and environment variables (literal values from the pod spec, a placeholder for `valueFrom`; a first attempt with a placeholder for `GOMEMLIMIT` crashed the collector's Go runtime). Both configs pass; it warns on `k8sobjects`, `hostmetrics` and `kubeletstats`, the aliases the live collectors log. With one pipeline edited to name `k8s_attributez` it failed with the collector's own `references processor "k8s_attributez" which is not configured`.
- **Pushing:** GitHub refused `56a7aff` over HTTPS because the `gh` login lacks the `workflow` scope; another session working in the same checkout then pushed it with its own commits (`a2f3e9a`, `8ab5f2c`, `bfc1c74`) over SSH. CI passed on all of them, including the new "Validate OTel collector config" step, and `make check-otel` on `bfc1c74` still passed with the same three warnings. The console image with this tooling was deployed with `make console-image` (`d82e522`, `src-f41a0465ad37188b`); `make verify-platform` passed with no warnings.

## Faster checks and CI (29 September 2026)

- **`make test`** (`4bd61a4`) runs `tests/run.py`, one test class per worker process, and the verifier's eight scenarios run together: 21s to 12s locally (4 CPUs, shared with k3s). A per-method split was slower because `PolicyTests.setUpClass` then ran for every method. With a deliberately failing test, or a test module that fails to import, it exits non-zero and prints the failure.
- **`make check`** runs its five targets with `make -j5 --output-sync=target`: 30s to 19s; a failing test still fails it.
- **CI** downloads the `flux-schema` 0.9.0 release binary, SHA-256-checked, instead of `go install`: installing dependencies went from 40s to 2s, and the whole Validate job from 65–125s to 24s (`a8106cf`).
- **Race found by CI:** with an empty chart cache, two processes pulled `app-template` at once and the second rename failed (`Directory not empty`); it passed locally only because the chart was already cached. `policy.chart_dir` now accepts a chart another process cached first (`a8106cf`, with a test); `make check` with an empty chart cache passed three times.
- **`make flux-reconcile`** fetches Git once (no `--with-source` on the two Kustomization reconciles): 45s on `a8106cf`, almost all of it `cluster-stack` waiting for every child unit; all 14 Kustomizations Ready. The console image with the chart cache fix was deployed with `make console-image` (`640b2fc`, `src-fbc6aa87b619b848`); `make verify-platform` passed with no warnings.

## cluster-stack without wait (29 September 2026)

- **`cluster-stack` `wait: false`, timeout 5m** (`9bce4a7`), applied with `make flux-bootstrap`; `kubectl diff` beforehand showed only those two fields. A slow or failing unit no longer holds new or changed unit definitions behind the root's health check.
- **`make flux-reconcile` waits with `swhurl flux-wait`**: on `9bce4a7` it took 64s and all 14 units reached Ready at the revision in three waves, 5s (`cluster-*`, `infra-base`, `infra-traefik`), 28s (units that depend on `infra-base`) and 53s (units that depend on a unit in the second wave). The gaps match kustomize-controller's 30s dependency requeue (`--requeue-dependency`, default), which is now the main cost of a reconcile. Not yet exercised live: a unit failing at the new revision (unit-tested with `FakeRunner`).

## ClickHouse metric_log merges (29 September 2026)

Symptom: ClickHouse used about 0.75 cores (node 2.55 of 4) while queries and inserts used about 0.01. One merge of `system.metric_log` (1,349 columns; 8 compact parts, about 48k rows, into a Wide part) failed with code 241 (total memory limit 3.6 GiB) and retried about once a second since the 06:16 restart; each failure logged a stack trace that the collectors shipped back into `otel_logs` (ClickHouse's own lines went from 110k to 265k an hour). The overcommit tracker also cancelled HyperDX queries and merges of `otel_logs`, `otel_metrics_*` and `otel_traces` (18 failures in the hour before the fix). Reproduced offline on `clickhouse-server:25.7.8.71-alpine` with a 4 GiB limit: the same 8×7,000-row merge fails horizontally with the same error and completes vertically (Wide part, 88 s). The same test showed 25.7 supports `schema_type: transposed_with_wide_view` (a narrow `transposed_metric_log` behind a `metric_log` view that HyperDX's ClickHouse-page queries still read); not adopted.

Applied at `3a63d3b`: the operator restarted ClickHouse (20:27:31 UTC); `metric_log` carries `vertical_merge_algorithm_min_rows_to_activate = 1` and the old table became `metric_log_0` (9 parts, 51k rows), given the same setting with `ALTER TABLE … MODIFY SETTING` (no data dropped; it expires on its 7-day TTL); it merged to 2 parts. Ten minutes later: no failed merge since 20:27:22, ClickHouse 100m CPU (node 0.53 cores), its own log lines 2 a minute. `make verify-platform`'s new merge check reported the 18 pre-fix failures as BAD, as intended, until they leave its one-hour window. Printing the live `ClickHouseCluster` spec during diagnosis showed the `app` user's password field in the session transcript (the limitation in services.md); not rotated.

## Flux controllers from make flux-install (29 September 2026)

- **`make flux-install`** (`33fb42e`): `DRY_RUN=true` rendered `flux install --export` at 2.8.1 with the Git patches, and its live `kubectl diff` showed one change: `--requeue-dependency=5s` on kustomize-controller (so the rest matched the hand-run install exactly). Applied server-side as the `flux` field manager; only kustomize-controller rolled out (new pod, the other three kept theirs).
- **Effect:** `make flux-reconcile` on `33fb42e` took 17s, down from 64s on `9bce4a7`; the dependency waves reached Ready at 0s, 2s and 7s, not 5s, 28s and 53s.
- **`make verify-platform`** has a Flux Controllers section: `[OK] kustomize-controller v2.8.1 with the settings in Git`. Not exercised live: the warning after a plain `flux install` (unit-tested), and a Flux upgrade through `make flux-install`.

## Console image without flux, git and curl (29 September 2026)

The published image went from 470 MB (`src-6ab0c453…`) to 308 MB (`src-084ffd01…`, about 98 MB gzip-compressed), deployed at `f42e68d`. `ed223f5` replaced the `flux` CLI (73 MB) with the patches it makes (`spec.suspend`; `reconcile.fluxcd.io/requestedAt`, source first for reconcile, then a poll of `lastHandledReconcileAt` and Ready); the Flux pin moved from the Dockerfile to `FLUX_VERSION` in `tools/swhurl/flux.py`. `b5a6945` replaced `git` clone/push and `curl` (with Perl, 87 MB) with GitHub's API over `httpx`: tarball of `main`, the tree's own tooling, then blobs, tree, commit, ref and PR.

- **Dry run in the built image against GitHub:** `main` at `ed223f5` downloaded; its `app-new` wrote `console-smoke/staging`, SOPS-encrypted the Secret stub and passed the Helm policy check; 7 files listed (5 `A`, 2 `M`); nothing written.
- **Deployed console** (port-forward with the identity and `Origin` headers), on `app-hello-staging`: reconcile annotated the GitRepository then the unit and reported `applied revision main@sha1:f42e68d…`; suspend set `spec.suspend=true`; resume set it back and waited to Ready. A scale of `hello/staging` to 2 replicas opened [#17](https://github.com/samclement/swhurl-platform/pull/17): one file, `replicas: 1` → `2`, author `swhurl console`, branch `console/scale-hello-staging-f42e68d`; closed unmerged and its branch deleted.
- **Alpine runtime** (`5fe74d5`, deployed `src-55cae17d…`): `python:3.12-alpine` for the deps and runtime stages took the image to 229 MB (about 70 MB gzip). In the built image the static `kubectl`, `helm` and `sops` ran, PyYAML kept its C extension and the dry-run PR listed the same 7 files. Deployed: 0 restarts; `/`, `/units`, `/platform`, `/apps/hello/prod` and `/new` 200 with the identity header; reconcile of `app-hello-prod` succeeded; through Traefik, HTTP 301 to HTTPS and signed-out HTTPS 302 to Google; `make verify-platform` console checks pass.

## Push webhook (29 September 2026)

- **`platform-flux-webhook`** (`cfb5daf`): unit Ready; the `Receiver` initialised with its `resourceFilter` accepted; Let's Encrypt issued `flux-webhook-tls` over HTTP-01 through the new NetworkPolicy, which also shows port 80 reaches the cluster from the internet. Over the public address (`86.136.203.126`, port 443) the host serves that certificate; `/hook/<unknown>` returns the receiver's 404.
- **GitHub hook** created with `gh api` (id `689037444`, push events, JSON, token fed on stdin and never printed); GitHub's ping was answered 200 in 0.49s and the notification-controller logged `handling GitHub event: ping`.

- **Push to fetch:** a push to `main` at 21:41:01 was fetched at 21:41:03 (webhook delivered 200, receiver annotated the `GitRepository`). Pushing and deleting a throwaway branch (`webhook-filter-test`) produced two deliveries answered 200 and no fetch, so the `resourceFilter` holds back non-`main` pushes. The receiver's log lines are in ClickStack (`otel_logs`, `k8s.deployment.name = notification-controller`).

## Console deploys itself (29 September 2026)

- **`0503987`** changed `tools/` and the publish workflow, and exercised the chain with no manual step: pushed 21:45:12; fetched 21:45:13; Validate passed 21:45:49; the publish run pinned `src-68a511fc56439e7a` on the latest `main` and pushed `d51f232` as `github-actions[bot]` at 21:46:27; Flux fetched it at 21:46:30 (webhook); the new console pod started at 21:46:37. 85 seconds, where this took `make console-image`, a commit and a reconcile before.
- **`make verify-platform`** passed with no warnings, including the new Push Webhook section (receiver Ready; GitHub's latest delivery 200) and `console image src-68a511fc56439e7a is built from the current tooling`.
- Not exercised live: the skip when `main` has moved to other image inputs, and the rebase-and-retry after a rejected push (both unit-tested with `FakeRunner`).

## app-new --otlp (30 September 2026)

- **`d01453d`**: `make app-new … --otlp` and the console's **Sends OpenTelemetry** box write the cluster OTLP default; `check-apps` rule `otlp-host-ip`. The publish run deployed the console on its own (`ec418c4`).
- **`make live-test-app-template`** passed with the `smoke-web` fixture generated with `--otlp`: inside its pod `OTEL_EXPORTER_OTLP_ENDPOINT=http://192.168.1.200:4318` (the node's InternalIP), `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, `OTEL_SERVICE_NAME=smoke-web`; the test cleaned up its instances. Delivery from an SDK to that endpoint was shown on 29 September ([App OTLP metrics and traces](#app-otlp-metrics-and-traces-29-september-2026)); nginx has no SDK, so this run shows the configuration, not new telemetry.

## Presets, template and automatic staging deploys (30 September 2026)

- **Presets** (`0b665db`): `make app-new --preset swhurl-web|swhurl-worker`; the console's New app opens on the web preset. The console redeployed itself after each tooling commit.
- **Image automation** (`438512a`): `make flux-install DRY_RUN=true` showed only additions (two controllers, their service accounts, three image CRDs); applied, all six controllers at 2.8.1. `platform-image-automation` Ready; its write `GitRepository` fetched over SSH with the new deploy key (GitHub deploy key `flux-image-automation`, write, id 164964286; the private key exists only in SOPS). The first real instance exposed a missing `interval` on the ImagePolicy (flux-schema CEL rule in `make check-repo`), fixed in `f866f70`.
- **Template repo**: `samclement/swhurl-platform-typescript-app-example` renamed `swhurl-app-template-typescript` and marked as a template (`4f51b6f`): port 8080, OpenTelemetry enabled in the image, `k8s/` removed, tags `<run>-<sha>` with image@digest in the job summary, Renovate. Its images, and those of `hello-ts` created from it, were readable anonymously from GHCR without changing package visibility.
- **End to end with `samclement/hello-ts`** (created from the template): `make app-new --preset swhurl-web` in staging (`1fdf25a`) ran `2-6ed3253`. A push to `hello-ts` at 17:45:01 built `3-06c524d`; the policy picked it at 17:46:20, `fluxcdbot` committed the tag and digest (`ac27c99`, only the two marked lines) at 17:46:27, and the new pod ran at 17:47:12. No step by hand.
- **Traces were missing** in that run (metrics and logs arrived; every request logged `trace_id: null`): the template is an ES module and `auto-instrumentations-node/register` never registers the loader hook, with `--require` or `--import`. Shown locally with a console span exporter; fixed in the template by `src/instrumentation.ts` (registers `@opentelemetry/instrumentation/hook.mjs`, then starts the SDK) and copied into `hello-ts`. That push (17:50:14) deployed `4-19fd686` automatically by 17:52:14, and ClickStack then held `hello-ts` spans (`GET`, `k8s.namespace.name = hello-ts-staging`).
- **Production**: `hello-ts/prod` created on `3-06c524d` (no automation file, no markers; env-drift passes), then `make app-promote` moved it to `4-19fd686` (`8f4b4f7`). `make verify-platform` passed with no warnings, including Image Automation (`hello-ts-staging: newest image 4-19fd686`). Not exercised: the console's New app form end to end with a preset (its form tests pass; the PR path was exercised on 29 September), and rotating the deploy key.

## Faster feedback and console builds (30 September 2026)

Baseline, `b12b325`: push to Ready console pod about 88 s (Validate 33 s, Publish job 44 s with a 21 s image build, pin commit, webhook, apply about 9 s); no-op `make flux-reconcile` 6.6 s, `make check` 21 s.

- **Layer cache** (`66b760d`): `cache-from/to: type=gha,mode=max` and the revision `ARG`/`LABEL`/`ENV` moved after the `COPY` layers. The first (cold) build took 55 s while writing the cache; the next, for a `tools/` change (`3e24261`), built in 7 s and its Publish job ran 22 s (was 44 s); that run also waited about 40 s for a GitHub-hosted runner. The published image's revision label and `SWHURL_SOURCE_REVISION` matched the commit (BuildKit; local Podman builds reuse those layers across revisions).
- **App instances fail fast** (`3e24261`): `FAIL_AFTER = 3m` is the app unit's `timeout` and the HelmRelease's `spec.timeout`, with one remediation retry. Throwaway namespace `timing-test` (deleted), two HelmReleases of the hello values with a missing image tag: old settings (Helm default 5 m, 3 retries) first reported `InstallFailed` at 299 s and were still retrying; new settings at 176 s, and `Stalled` (gave up) at 372 s. The unit's own timeout went from 10 to 3 minutes. After reconcile, all four hello instances carry the new settings, Ready, with their pods not recreated.

## New app form redesign (30 September 2026)

`19b09fe`, deployed by the publish workflow as `src-493a0c44…` (`4d6c56a`). Before: opening **Advanced** widened the label column to about 630 px (the `details` element spanned the form's grid and its nested grid was wider than the outer columns). After, in headless Chromium against `make console-dev` and the deployed console (port-forward with the identity header): one column, grouped fields, exposure as three described choices; opening Advanced leaves every field above it where it was; at 390 px wide the form is one column with no overflow. The live summary gave `weather-prod`, `https://weather.homelab.swhurl.com (signed in)` for prod signed-in, "a host outside homelab.swhurl.com is required" for public, "none (a worker has no web address)" for a worker, and showed the digest warning for a prod image without `@sha256:`. The app page (scale and expose forms, unchanged styles) returned 200. Not exercised: opening a real PR from the new form (the request it sends is unchanged apart from always naming `--exposure`).

Follow-up `50c7d6e` (deployed `src-457f9838…`): the app page's Scale and Who can reach it forms use the same panels and shared macros (`templates/_form.html`), with the current exposure marked "(now)"; "Secret keys" became "Secret environment variables" with a names-only hint, a Secrets row in the summary, and a PR description that gives the `sops` command. Checked in headless Chromium against `make console-dev` and on the deployed console (both forms and the renamed field served).

## Console redesign step 1: navigation by task (1 October 2026)

`1a71d76`, deployed by the publish workflow (`3392930`). Navigation is Overview · Apps · Platform · Activity with **+ New app**; Platform merges the units and checks pages, each unit has its own page with its actions, Activity lists open console PRs. On the deployed console (port-forward with the identity and `Origin` headers): `/`, `/apps`, `/platform`, `/units/app-hello-staging`, `/activity`, `/new` and `/apps/hello/staging` 200; `/units` and `/jobs` 301 to `/platform#units` and `/activity`; Overview said "Everything is healthy" and listed open console PRs from GitHub without error (none open). A reconcile of `app-hello-staging` from its unit page showed "1 running" in the header, succeeded, and then appeared on Activity, Overview's recent activity and the unit's page, with the job page linking back to the unit. Through Traefik: HTTP 301 to HTTPS; signed-out HTTPS 302 to Google, including `/units/infra-base`.

## Console redesign step 2: apps by app (1 October 2026)

`a9b5a90`, deployed by the publish workflow (`c7f5485`). Read-only checks on the deployed console (port-forward, identity `claude-live-test (port-forward)`; no jobs started): `/apps`, all four app pages, `/`, `/platform` and `/activity` 200; each app page had one verdict, the staging/prod switch and the Uninstall section apart. During the check Flux image automation deployed `hello-ts` `6-e7270fa` to staging (`6c12ad5`); while units applied the new revision the pages showed **Updating**, then **Healthy**. Afterwards Apps showed `hello` "Same image in both" and `hello-ts` "Staging is ahead of prod" (`6-e7270fa` against `4-19fd686`) with **Promote to prod**, also offered on `hello-ts/staging` (not pressed). Platform's Apps group shows each unit's `<app>/<env>` name beside it.

## App dependency updates through Renovate (1 October 2026)

- **Registration**: with the Renovate GitHub App on all repositories, `swhurl-app-template-typescript` and `hello-ts` (created from it) got Dependency Dashboards and update pull requests without any per-repository step, and Renovate applied the shared preset (the OpenTelemetry packages appear as one grouped update).
- **Checks** (template PR #1, `hello-ts` PR #4): pull requests run type-check, `npm test` (`test/healthz.test.mjs`), an image build and a smoke test of the image with a read-only root filesystem; only `main` pushes. Both configs passed `renovate-config-validator --strict`. A throwaway pull request that broke the OpenTelemetry preload path passed the unit tests and failed the smoke test with `ERR_MODULE_NOT_FOUND` (closed, branch deleted). Merging `hello-ts` PR #4 at 07:06:42 deployed `6-e7270fa` to staging on its own.
- **Automerge, end to end**: Renovate rebased its four open pull requests onto the new checks (all passed by 07:15). It merges only when it runs; after the dashboard's "run again" box was ticked at 07:57 it merged `hello-ts` #1 (`@types/node`) at 08:04:19. That push built `11-e8db915`, the ImagePolicy picked it at 08:06:15, `fluxcdbot` committed the pin (`d0c6560`) and staging ran it, with no step by hand. GitHub's "Allow auto-merge" stays off in both repositories (without branch protection it would not wait for checks; Renovate's own automerge does).
- Not exercised: an app without tests (`"automerge": false`, documented), and a failing Renovate update reaching staging.

## Console redesign step 3: one status vocabulary (1 October 2026)

`aed774c`, deployed by the publish workflow (`faa891e`); `6646e0f` before it made PR titles name instances `<app>/<env>`. Read-only checks on the deployed console (port-forward, identity `claude-live-test (port-forward)`): all pages 200, a missing job 404 with the new error page; 21 Healthy and 1 Updating state labels and none of the old wording (Ready / Not ready / Not healthy). Right after the console's own deploy commit, Overview and Platform showed an **Updating** verdict (one unit still applying it), not "things need attention", and about 30 seconds later "Everything is healthy". Earlier the same day, merging a promote had made every app show a red "Not ready" for about 10 seconds (`DependencyNotReady` while `platform-oauth2-proxy` re-checked); that case is now Updating, "waiting for platform-oauth2-proxy" (unit test).

## Console redesign step 4: polish (1 October 2026)

`560d9c7` failed CI (import order in `server.py`: it was committed without a passing `make check`); `6fd74e8` fixed it and the publish workflow deployed both (`afb992e`). Read-only checks on the deployed console (identity `claude-live-test (port-forward)`): header "Updated 18:51 · ↻ Refresh"; on `hello-ts/staging` five revisions and digests shortened to 12 characters with the full value on hover and no full-length SHA outside hover text; the New app breadcrumb; `/`, `/apps`, `/platform`, `/activity` 200. That completes the console redesign (plan item 11).

Found during the check, not yet fixed: `hello-ts/staging` shows **Updating** ("different image") although the rollout finished. The pod's spec names the desired digest (`sha256:1cafaf63…`, run 15) but the node reports `sha256:09432ab7…`, another image index (likely run 16) wrapping the same amd64 image (`062fec38…`; only the attestation differs), because containerd records the first digest it pulled that image under. `ops.image_state` (also `make app-status`) compares the node's ID with Git's digest, so identical content published twice reads as different.

Fixed the same day in `724f902` (deployed `907f9a4`): the running image is read from the pod's spec when it pins a digest, the node's ID otherwise. `make app-status APP=hello-ts ENV=staging` went from `different image` (before, on `main`) to `running: matches desired`; on the deployed console `hello-ts/staging`, `hello-ts/prod` and `hello/staging` read Healthy and Overview "Everything is healthy".

## Shared app workflow, failure hints and alerts (1 October 2026)

- **Shared app workflow** (template PRs #6, #8; `hello-ts` PR #7): the checks and image build moved to the template's reusable `app.yml`, which each app's `container.yml` calls at `@main`. Pull requests ran it as `app / Check, build and smoke-test`; the template's `main` published `22-68f1e7e` under its own name, and `hello-ts`'s merge published `20-2ccbad1`, which image automation deployed to staging (19:10:03). Future CI fixes reach apps without copying.
- **Failure hints** (`122d88d`, CI fix `eb23e58`): `make app-status` and the app page add a fix line for out of memory (read from the previous exit), image pull errors, missing Secret values, crash loops and failing readiness checks; `make app-logs PREVIOUS=true` passes `--previous` to kubectl (shown against a healthy pod, which has no previous container). `122d88d` failed CI for one run (an f-string valid only on Python 3.12+); no console image was published from it.
- **Alerts** (`d1a9c32`): `platform-alerts` Ready; `make verify-platform` shows both alerts pointing at their providers. A push to `hello-ts` at 19:17:47 UTC produced a "Staging deploy" ntfy message at 19:19:06 ("pushed commit '4961b90' to branch 'main'", priority 3, rocket tag), read back from the topic. The failure template rendered correctly from a sample Flux event posted straight to ntfy; a real Flux failure event has not been sent yet.

## SQLite capability and the single-writer rule (1 October 2026)

`073c8a0` (CI passed on `985dbd6`, which contains it). `make live-test-app-template` passed: the `smoke-data-prod` fixture, now generated with `--database sqlite --database-size 64Mi`, became Ready through its own Flux unit with its claim bound on `local-path-retain`, data written to `/data`, `DATABASE_PATH=/data/app.db` in the container, one replica and `strategy: Recreate`; the other two fixtures passed as before and all test instances were removed. app-template 5.2.1 already defaults Deployments to `Recreate` (all live apps run with it); the generator now states it, and the `single-writer` policy rule refuses more than one replica or a rolling update on an instance that mounts a ReadWriteOnce claim (unit tests). Not exercised: an app that actually uses SQLite; backups of SQLite databases (not built yet).

## App SQLite backups (2 October 2026)

`make backup-sqlite` tried against a throwaway namespace `sqlite-test` (labelled, deleted afterwards): a Deployment running as UID 65532 with `DATABASE_PATH=/data/app.db` on a `local-path` claim, holding a WAL-mode database with one table and two rows, kept running throughout. With `BACKUP_DIR` in a scratch directory and the S3 upload off, the backup pod ran as the app's user, the copy passed `integrity_check`, and the run wrote `sqlite-<UTC>.db.age` and its metadata (source, table count, checksum), both mode 600, then deleted the pod. Decrypted with the age key, the copy passed `integrity_check` and held both rows. `make verify-platform` with the same `BACKUP_DIR` reported the backup fresh under "App SQLite backups". Not exercised: the S3 upload to `app-sqlite/<namespace>/` (the shared upload code is unit-tested and live for MongoDB); the systemd timer running it (needs `make host-backup`); a restore into a running app.

## App SQLite restore (2 October 2026)

`make restore-sqlite` and `make live-test-restore-sqlite` (plan section 8, phase 1). The live test creates namespace `sqlite-restore-test` (labelled) with a throwaway app-template HelmRelease holding a WAL-mode database (rows one, two), backs it up with `backup-sqlite`'s code to a scratch directory, changes the live rows to two, three, then restores. Three consecutive runs passed: HelmRelease suspended, app scaled to 0, the copy received and checked (plaintext SHA-256, `integrity_check`, table count), rows one, two after the restore, the replaced database in `/data/before-restore-<UTC>/` still reading two, three, HelmRelease resumed and Ready; namespace and volume deleted.

An earlier run (before the plaintext size and SHA-256 checks existed) received an empty copy: the checks then present (integrity and table count) refused it, the live database was untouched, and the app was scaled back and its HelmRelease resumed, as designed. The cause was not found: 20 repeated transfers of the same size through `kubectl exec -i` all arrived whole. An empty stream on the backup side would also have passed the old backup check (an age file of nothing still has a header), so backups now record the plaintext size and SHA-256 measured in the pod and fail when the archive is smaller than the plaintext; the restore compares the received file's SHA-256 with it. No real app had a SQLite backup yet, so no existing backup was affected. Not exercised: restoring a real app instance (none has a database), and restoring from S3 on another machine.

## swhurl.yaml and app-new --from-repo (2 October 2026)

`aa0c06a` (plan section 8, phase 2). `swhurl.yaml` (version 1) was added to the template (`samclement/swhurl-app-template-typescript`) and to `hello-ts`, each with a README paragraph. With no `GITHUB_TOKEN`, `app-new hello-ts --from-repo samclement/hello-ts --env staging|prod` (images as pinned in Git) read the file through GitHub's API and wrote both instances, unit files included, byte-identical to `apps/hello-ts/` and `clusters/home/`, and both passed the app policy; `--from-repo` on the template rendered a staging instance too. The `hello-ts` push published `25-01edf61`, which image automation deployed to staging (`a57c7d0`): `make app-status APP=hello-ts ENV=staging` shows `running: matches desired`, 1/1 ready; `make verify-platform` passed. Not exercised: a private repository (`GITHUB_TOKEN`) and the console's New app (still uses presets; phase 4).

## Copier template and make app-repo (2 October 2026)

Plan section 8, phase 3. The TypeScript template became a Copier template (app under `template/`; template PR #11): its new Template workflow renders it and runs the shared `app.yml` on the result (checks, image build, smoke test, nothing published), green on the PR and on `main`. Its **Use this template** setting was turned off (that layout no longer builds as a GitHub template). `hello-ts`, which calls `app.yml@main`, built and published `26-01edf61` with the changed workflow, and image automation deployed it to staging (running: matches desired).

`make app-repo NAME=swhurl-try-1` (`1edda4a`) created the public repository `samclement/swhurl-try-1` from the template, pushed over SSH, waited for run 1 and printed `ghcr.io/samclement/swhurl-try-1:1-8f926e0@sha256:a92d1745…` (digest read anonymously from GHCR) in 1 minute 57 seconds. The printed `app-new --from-repo` line generated `swhurl-try-1/staging`, which passed the app policy, became Ready through Flux in 19 seconds (`e7566a2`) and answered unauthenticated HTTPS with a 302 to Google sign-in; then `make app-remove` (`b10142b`) uninstalled it and its namespace is gone.

Found during the test: `make app-status` showed the instance as public (no sign-in) with its route listed twice while the certificate was issued, because it counted cert-manager's HTTP-01 challenge Ingress; fixed in `f861132`. Adding and removing the app also sent two failure notifications from its ImagePolicy ("no tags in database" before the first scan; "referenced ImageRepository does not exist" during removal); both messages are now excluded from the failures alert. The operator deleted the repository `samclement/swhurl-try-1` and its GHCR package afterwards; both were confirmed gone (GitHub cannot resolve the repository, the package page returns 404).

## Console New app and repository (2 October 2026)

Plan section 8, phase 4 (`7a72d6c`, fix `6546879`). The console's second token (`APP_REPOS_TOKEN`) and a rotated `GITHUB_TOKEN` went in with `29d0860`: the previous `GITHUB_TOKEN` value had been exposed in a chat transcript, was revoked by the operator (GitHub answered 401 for it before the swap), and `make verify-platform` then reported GitHub accepting both new tokens.

- **First run** (`swhurl-try-2`): rendered the template and created the repository, then GitHub refused the first blob (403 "Resource not accessible by personal access token"): the token had Contents read-only. Reads of the new repository worked and the blob was still refused minutes later, so it was the permission, not a delay. The job stopped with nothing else written and no PR; `6546879` makes such a 403 name the permission to check. The operator set Contents and Workflows to read and write (same token value).
- **Second run** (`swhurl-try-3`, from the deployed console through a port-forward with identity `claude-live-test (port-forward)`): form to open PR in 2 minutes 10 seconds. Rendered 14 files, created `samclement/swhurl-try-3`, pushed `d4ea2ee` on top of GitHub's initial commit, waited for run 1 (success), read `ghcr.io/samclement/swhurl-try-3:1-d4ea2ee@sha256:3e7685350f4d…` from GHCR, ran `app-new --from-repo` in `main` (policy passed) and opened PR #23 (CI passed). The repository's `.copier-answers.yml` records template commit `7cb4a72`.
- **Merged** (`060d825`): `app-swhurl-try-3-staging` Ready in 15 seconds, `make app-status` running: matches desired and signed-in while the certificate was issued (the `f861132` fix); HTTP 301 to HTTPS, HTTPS (Let's Encrypt YR2) 302 to Google sign-in when signed out. Removed with `make app-remove` (`6c2b66d`): namespace and image automation objects gone. The failures and deploys ntfy topics received nothing during the test (the `1117048` exclusions). `make verify-platform` passed.

Not exercised: a stack other than `typescript`; a public or private exposure from this form. The operator then deleted the repositories `samclement/swhurl-try-2` and `samclement/swhurl-try-3` and the package `swhurl-try-3`; all three confirmed gone (GitHub cannot resolve either repository; the package page returns 404).

## Template features: worker and SQLite (2 October 2026)

Plan section 8, phase 5. Template PR #13 (merged): Copier questions `kind` (web, worker) and `database` (none, sqlite on `node:sqlite`, migrations at startup); the Template workflow rendered all four combinations and each passed type-check, tests, image build and the smoke test, which now reads `swhurl.yaml` (logs: "smoke test passed (web)", "(web, sqlite)", "(worker)", "(worker, sqlite)"). `hello-ts`, which has no SIGTERM handler or database, built with the changed `app.yml` and deployed to staging. Platform `6bd7c7c`: the console and `make app-repo ANSWERS=` read the questions from the template's `copier.yml`.

- **Console** (`claude-live-test (port-forward)`): the deployed form showed Kind and Database from the template. **web + sqlite** `swhurl-try-4`: 2 minutes 31 seconds to PR #24, whose instance has the retained 1Gi claim, `DATABASE_PATH=/data/app.db`, one replica and Recreate.
- **CI caught a bug before merge:** the form's question cache treated "never read" as "read at monotonic time 0", so on a host up for under five minutes (a fresh runner) it showed no features; fixed in `0d05cc7` with a test that pins the clock. `b7ddf60` makes the console tests read the questions from a fixture.
- **Merged** (`3c8fd32`): Ready in 15 seconds, running: matches desired, claim Bound on `local-path-retain`. Through a port-forward to its Service: visits 1, 2, 3; after `rollout restart` (new pod) 4; no ExperimentalWarning in the logs. `backup-sqlite` (scratch `BACKUP_DIR`, no S3 upload) found it and recorded 2 tables, integrity ok, 16384 bytes and the plaintext SHA-256; one more visit made 5; `make restore-sqlite APP=swhurl-try-4 ENV=staging` suspended the HelmRelease, stopped the app, restored and resumed it, and the next visit was 5 again (the post-backup write rolled back): the first restore of a real app instance.
- **Removed** (`ec7c072`): Helm uninstalled the app; its namespace and claim stay, as for any app with a volume.

Not exercised live: a worker instance (CI smoke tests only).

## The Kotlin stack (2 October 2026)

Plan section 8, phase 6. New template `samclement/swhurl-app-template-kotlin` (Micronaut 5.2, Kotlin 2.3, Java 25): its Template workflow passed all four combinations of `kind` and `database` on GitHub, smoke tests included. Local measurements (podman): images 151 MB (web + SQLite) and 133 MB (worker), a `jlink` runtime on `distroless/cc` with the OpenTelemetry agent; ready in 12.7 s on half a CPU without the agent, 52.7 s with it, 15.6-19.7 s with it and `-XX:TieredStopAtLevel=1`, 120 s on a tenth of a CPU. Hence `startupSeconds` (`da05f41`): a startup probe, 24 × 5 s.

Found on the way: Docker mounts `--tmpfs /tmp` noexec, so the SQLite driver could not load the native library it unpacks there (podman's tmpfs allows it, so local runs passed); the worker variant still passed CI because the database only opened on first use and the failure was logged. The image now ships the library unpacked (`-Dorg.sqlite.lib.path`), and the database opens at startup (`@Context`), so a broken database stops the app. The second CI run passed with `noexec` in place.

- **Console** (`claude-live-test (port-forward)`): stack **kotlin**, web + SQLite, `swhurl-try-5`: 6 minutes 31 seconds to PR #27 (the first Gradle build downloads everything; the job waits up to 10 minutes). The instance had 100m CPU, 192Mi (limit 384Mi), the startup probe and the retained claim.
- **Merged**: container started to Ready in 9.0 s on the cluster, no restarts; `make app-status` running: matches desired. Visits 1, 2, 3, then 4 after `rollout restart`; 156Mi memory. `backup-sqlite` (scratch, no upload) backed up its database (2 tables, integrity ok). In ClickStack: traces as `swhurl-try-5` (HTTP `GET`, SQLite `SELECT`/`INSERT` including `schema_migrations`), logs as JSON with `mdc.trace_id` attributes, `jvm.gc.duration`. Removed (`f30acfc`); its namespace and claim stay.

Not working yet: the agent's other JVM metrics (`jvm.memory.*`, `jvm.thread.*`) did not reach ClickStack (container CPU and memory come from the node collector); and no app's logs fill the `TraceId` column (hello-ts: 0 of 24 rows), because the log pipeline does not promote a trace id from the JSON body. Both recorded in the plan.

## Observability fixes (2 October 2026)

Plan item 13. `0712a16`: the node collector's `transform/trace-context` and `filter/kube-probes`, accepted by `make check-otel` (otelcol-k8s 0.161.0); the DaemonSet pod restarted at 15:05:00 with no errors. Template PRs: TypeScript #14 (local resource detectors only), Kotlin #4 (health check without a database query); all four combinations of each passed CI and both merged. `hello-ts` got the same detector line by hand (`e34293b`, deployed as `28-e34293b`).

- **Logs linked to traces:** three requests to `hello-ts` (`/obs-test-1..3`, through a port-forward): each log row in ClickStack had the request's `TraceId` and `SpanId`, and each trace existed. After the new image, a request log and its `GET` span share a trace id. Before: 0 of 24 `hello-ts` log rows in a day had a `TraceId`.
- **Probe spans dropped:** 318 `kube-probe/1.34` spans from `hello-ts` and `swhurl-try-5` in the 15 minutes before; the last at 15:04:53, none in the 100 seconds after the collector started (probes every 10 s); requests from curl still traced.
- **No cloud lookups:** the `hello-ts` pod running `28-e34293b` logged no `MetadataLookupWarning` and no error-level lines; its traces keep 13 host, process and container resource attributes.

Still wrong (known, not fixed): the request log above has severity `trace`, guessed from its text.

## Test leftovers removed (2 October 2026)

The operator deleted the repositories and packages `swhurl-try-4` and `swhurl-try-5`; `make destroy-data` then deleted both claims and their volumes (`pvc-6c37f25d…`, `pvc-95176ef0…`) and the two namespaces were deleted. No `swhurl-try-*` namespace or volume remains.

## Dependency update PRs (2 October 2026)

- **OpenTelemetry collector chart 0.175.0** (#22): chart templates only (same collector 0.161.0); after a rebase onto the log and probe processors `make check-otel` accepted both configs. Merged; both HelmReleases Ready at 0.175.0, collector pods not restarted (unchanged rendered config); in the next 3 minutes 1,490 log rows (35 linked to traces) and no probe spans; `make verify-platform` passed.
- **TypeScript 7 in `hello-ts`** (#6): the template has run TypeScript 7 since the operator merged it (template #9); `hello-ts` CI passed, the merge deployed `29-843055a` to staging (running: matches desired) and it answered `/` and `/healthz`.
- **Kotlin template**: template PR #7 first (the Kotlin standard library and `kotlin-reflect` take the Kotlin plugin's version instead of `kotlinVersion` from `gradle.properties.jinja`, which Renovate cannot see, and a regex manager in the preset updates `micronautVersion`), then KSP 2.3.12, Gradle 9.8.0, Shadow 9.6.1 and Kotlin 2.4.20. A bug in the merge script let three of them merge without waiting for CI on the updated branch; every resulting `main` run, the last with all updates together, passed all four combinations.

## Console follow-ups (2 October 2026)

Plan item 14, steps 1 to 3; CI and the console publish run passed for each, and `make verify-platform` passed after the last. Checked through a port-forward to the live console with an identity header (not a real signed-in browser):

- **New app links** (`8e77604`): `/apps/hello-ts/staging` 200; `/apps/nope-x/staging` 404 "No such app instance". **Not exercised:** the **Not created yet** page needs a real New app job or an open `console/new-*` PR (covered offline only).
- **Secret names** (`7574584`): `hello-ts/staging` Details shows **Provided by the platform** `HOST_IP` (from the pod), `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_PROTOCOL`, `OTEL_SERVICE_NAME` and **Your secrets** none. No app in Git had a Secret, so nothing used a reserved name.
- **New app by scenario** (`8e9ffec`): `/new` and `/new?preset=from-repo` both 200 with the two choices; the swhurl.yaml tab's exposure starts on **As its swhurl.yaml says**. **Not exercised:** opening a PR from that tab.

## Auto-merge, template checks and app dashboards (2 October 2026)

Plan item 14, steps 4 to 6; CI passed for each and `make verify-platform` passed after the last.

- **Auto-merge** (`40d6d17`): two Scale PRs from the live console (through a port-forward, identity `claude-autotest@localhost`): #28 set `hello-ts/staging` CPU request 10m → 15m, #29 set it back. Each was labelled by the console (the existing `GITHUB_TOKEN` may label), merged by `github-actions` after Validate (#28 opened 16:43:21, merged 16:44:32 UTC; #29 in 76 s), branch deleted, and applied by Flux (HelmRelease 15m, then 10m; release v17 Ready, 1/1). Guard: #30, a labelled `console/*` branch changing `docs/plan.md`, was refused ("changes files outside apps/<app>/<env>/ …"; an earlier run also refused it before Validate had passed) and closed. A push to `main` runs the workflow as skipped. **Not exercised:** Promote with the box ticked, a new app merging itself.
- **check-templates** (`5179aed`): all eight combinations (two stacks × kind × database) pass locally (17 s) and in CI (12 s). Template PRs kotlin #8 and typescript #15 give each combination its own build cache: re-runs took 1 min 20 s to 1 min 32 s per Kotlin job (about 4 min 20 s before, when the Gradle dependency layer rebuilt each time) and 41 to 54 s per TypeScript job; both merged.
- **Dashboards** (`0b5e92b`): `make clickstack-dashboards` created `App: hello` and `App: hello-ts` (both web); the definitions passed HyperDX's `/api/v2/dashboards/validate` first; a second run reported both up to date. The tiles' SQL returns data for logs (720 lines an hour in each `hello` environment); `hello-ts` had no server spans in that hour, so its trace tiles are empty until it has traffic.

## Still to verify before live changes

- A restore on a separate machine.
- Router forwarding and public DNS records (not inspected; external reachability is shown only by the operator's own browser use).
- Workloads outside Git, image publication workflows, and the Mac model service and its network path.

## Structured logs across the cluster (2 October 2026)

Phase 1 (`cf3df0c`): node collector release 12 and cluster collector release 10 Ready, both without restarts after rollout. `make check` passed (358 tests, 54 node-log and 6 event fixtures through otelcol-k8s 0.161.0, including CRI partial-line reassembly and Docker framing); the required shell syntax and CI dry runs passed. All 19 Flux units Ready at that revision; `make verify-platform` passed (console publish initially pending) and `make app-status APP=hello-ts ENV=staging` reported running: matches desired.

Fresh ClickHouse records verified for Flux JSON, MongoDB JSON, ClickHouse/Keeper text, ClickHouse operator tab-separated output, nginx requests, oauth2-proxy requests/application lines, CoreDNS, HyperDX prefixed JSON and Kubernetes events (the live receiver wraps them in `object`, covered by fixtures). Their changed bodies carry `log.record.original`; request fields and event metadata are searchable. Requests to hello-ts prod and staging through their Services returned 200 and produced INFO (number 9) JSON records with trace/span IDs and retained originals. Node agent: 31m CPU, 71Mi memory; cluster collector: 3m CPU, 46Mi; no observed parsing failures. Quiet service formats are covered offline, not claimed live.

HyperDX's separate direct OTLP stream (`node-logger`, service `hdx-oss-api`) already carries nested request fields flattened by its SDK and trace context, but no SDK severity. It bypasses the node collector; the coverage tool identifies it separately. No routing or schema changes were made. Native JSON settings and the console logger are phase 2.


Phase 2 (`498310b`, console image commit `2c4665b`): native JSON enabled for cert-manager's three components, Traefik, Reloader and both platform collectors; console application, request and audit logs now use JSON. Traefik access logging retains its existing enablement. `make check` passed with 362 tests and 64 actual-collector fixtures (58 node logs, 6 events); shell syntax and all required CI dry runs passed. GitHub Validate and console publication passed for both implementation commits. All 19 Flux units Ready at `2c4665b`; `make verify-platform` passed without warnings, both hello-ts environments matched their desired images and all 32 running containers were ready.

Fresh records confirmed the native JSON settings and console request fields in ClickHouse. Requests to staging and production hello-ts returned 200; their logs had INFO severity, method GET, original lines and trace IDs. HyperDX's nested request fields, original lines and trace IDs matched existing spans. HTTP entry points redirected to HTTPS; signed-out HTTPS app/console/ClickStack entry points redirected to Google. The OAuth root returned its expected 404. No completed Google sign-in was exercised. ClickStack's own login through temporary forwards succeeded and its search API requests returned 200, but headless browser DOM/screenshot inspection stalled: visual field expansion, filters and trace navigation remain unexercised. No authentication settings changed.

`make verify-logs MINUTES=15` covered every actively logging container, cluster events and the DNS updater. Local-path provisioner, metrics-server, Traefik service-LB shell sidecars, MongoDB agent and MongoDB operator were quiet during this window; their applicable formats are covered by fixtures, not claimed live. Generic startup/plain lines remain intact; the daily backup timer was not observed in this window. HyperDX's direct SDK stream still supplies no severity (as noted above). No new sources, duplicate-routing changes or historical rewrites were introduced. Node collector measured 28m CPU/70Mi, cluster collector 3m/41Mi; no parsing failures or node pressure observed.


## Automatic app dashboards (2 October 2026)

`d5c0f87`, image pin `688f3b7` (`src-9257229d1008ac04`): the console HelmRelease runs `console-dashboards` every minute with the separate `dashboard-sync` account. It discovers only generated Flux-managed app HelmReleases, creates missing dashboards, adds production on first promotion and retries failures on the next schedule. It never prunes dashboards; the explicit Git-based command retains removal behaviour. The console Deployment's name and selector remain unchanged. The shared image anchor was updated by the existing publication workflow.

`make check` passed (368 tests, 64 collector fixtures); shell syntax and CI dry runs passed. GitHub Validate and Publish succeeded. All 20 Flux units Ready at `688f3b7`; `make verify-platform` passed without warnings, including the new five-minute dashboard freshness check. `test-2/staging` and `hello-ts/prod` were Ready with matching desired images and TLS. Job `console-dashboards-29849463` succeeded at 19:03:05 UTC in about five seconds and reported `App: hello`, `App: hello-ts` and `App: test-2` up to date; the manual dry-run independently agreed. Its stdout reached ClickStack (plain and prefix-parsed records). Initial jobs during publication used the old image; no failed jobs remained active after rollout.

Live RBAC checks: the dashboard account can read the two ClickStack input/connection Secrets, cannot read the console GitHub Secret or unrelated Secrets, and cannot patch app HelmReleases. The console account can read the CronJob health but retains no Secret/exec access. Jobs receive no GitHub tokens, retain one success/one failure and time out after 50 seconds. Existing MongoDB backup and telemetry retention cover the dashboard data and job logs; no new data volume, credentials or backup destination.

Creation and first promotion were exercised offline through `FakeRunner` discovery and API calls: missing staging dashboard POST, existing dashboard PUT with both staging and prod namespaces, shared-service/mismatched-unit exclusion, failed discovery without writes and empty discovery without deletion. Live scheduled reconciliation was verified against the existing apps; creating another repository or promoting an operator app solely for this test was not exercised.


## Console correctness (2 October 2026)

Implementation `b3dd939`; automatic publish pin `4119157`, console image `src-1779ea5f9e75a58f`. The running console reports source revision `b3dd9395717770d275d3823fb18b844aae3e866b`. Review findings 1–3 are addressed: [review policy and status](console.md#use-it), [promotion](apps.md#promote-to-production).

- `make check` passed: 380 tests, 21 render entrypoints, all eight stack combinations, app policy, lint and actual-collector fixtures. Bash syntax checks and every dry run in Validate passed; GitHub Validate `37056275013` and Publish console image `37056399451` both succeeded.
- `make flux-reconcile` brought all 20 units to `4119157`; `make verify-platform` passed, including the console image matching the current tooling. `make app-status` passed for all five instances (`hello` and `hello-ts` in both environments, `test-2/staging`): image matches, one ready replica, ready release and TLS. A read of a deliberately nonexistent app returns absence.
- The real CLI `make app-promote APP=hello-ts ARGS="--expect-image=review-stale-image"` refused; a SHA-256 comparison proved the production HelmRelease was unchanged.
- After rollout, HTTP `/` and `/apps/hello-ts/staging` returned 301 to HTTPS; signed-out HTTPS returned 302 to Google. A client-supplied identity header still received 302.
- A temporary port-forward to the deployed console confirmed `/healthz` returns 200 without identity, app pages return 401 without identity, and Overview, Apps, Platform and the existing app detail pages return 200 with a synthetic operator identity. The deployed promotion endpoint rejected both missing and stale review fields with 400 before starting a job. No PR or app change was made by these checks.
- Regression tests cover read failures versus absence, missing health evidence, stopped and suspended instances, manual scale review (including replicas zero and an unsolicited auto-merge field), the exact image/revision submitted by the form, unhealthy or changed staging, a change before the background job starts, and the Git source changing after review without touching production.

Not exercised in a real signed-in browser: the updated scale and promotion flows. All existing staging/prod pairs currently use the same image, so a live promotion form is absent; its fields and disabled state are covered by rendered-page tests. Port-forward checks used a synthetic identity and do not prove Google's ForwardAuth identity propagation. No deliberately failing workload or scaled-to-zero live instance was created; those verdicts were tested offline.


## App validation and YAML editing (2 October 2026)

Implementation `6bac215`; automatic publish pin `42eebe5`, console image `src-ded797aec824cbae`. The deployed console reports source revision `6bac21517c06f786b76e64e8363dc91403b54560` and contains ruamel.yaml 0.19.1. Review finding 4 and finding 5 option 2 are complete; [behaviour, editing boundaries and formatting trade-offs](apps.md#operate-an-instance).

- `make check` passed: 388 tests, 21 render entrypoints, all eight stack combinations, app policy, lint and actual-collector fixtures. Bash syntax checks and every Validate dry run passed. GitHub Validate `37058876665` and Publish console image `37058986115` succeeded.
- `make flux-reconcile` applied `42eebe5` to all 20 Flux units, all Ready. `make verify-platform` passed after rollout, without warnings; the initial check overlapped the console reconciliation and was repeated after it completed. `make app-status` passed for all five app instances: matching desired/running images, one ready replica, Ready release and TLS.
- Inside the running console container, temporary copies of the `hello` YAML proved scale retains a handwritten header, quoted memory value, inline comment and every unrelated line; promotion changes only the image tag; and exposure retains Namespace and Flux comments. No app manifests or live workloads were changed by these exercises, and the temporary files were deleted.
- The same deployed code returned 1 when its Runner could not find kubectl and when a real `kubectl kustomize` failed on a directory without a kustomization. Neither case reported successful validation or suggested committing. CLI-written files remain for review after validation failure; console temporary checkouts are discarded without opening a PR.
- Regression tests cover comments, quoting, flow collections, four-space mappings, Flux image markers, unrelated annotations/middleware/TLS secret names/dependencies, malformed YAML, duplicate keys, multiple documents, shared target mappings, private exposure with extra routes, explicit generation opt-out and failed validation preventing GitHub writes.
- HTTP `/` returned 301 to HTTPS; signed-out HTTPS returned 302 to Google. No Google-signed-in browser change job or live scale/promotion/exposure was performed for this change; YAML edits were exercised in temporary files, and PR failure handling through FakeRunner/GitHub tests.

## Validation performance (2 October 2026)

`cdecaed` starts the OTel fixture collector through `Runner` and stops it after all expected records arrive; the eight-second limit is now only a failure deadline. Local `make check-otel` completed in 1.71 seconds with all 64 fixture events and node metrics validated. GitHub Validate `37061173801` passed with the collector check in its own parallel job. Publish `37061273451` succeeded; Flux applied image pin `f605711` to all 20 units, `make verify-platform` passed, and `make app-status` showed all five managed app instances matching their desired image with one ready replica and valid TLS.

Commit `e55dba8` splits the four long checks into independent GitHub jobs, caches the checksum-verified OTel binaries, and enables setup-uv's cache for Copier's `uvx` environment. The shallow clone (`git clone --depth 1`) was already in place. On GitHub Validate `37063718831`, the first run finished in 42 seconds (the repo/schema job took 42s); a rerun with both caches warm finished in 33 seconds. The collector job used the cached binary on the rerun and completed in 13 seconds; all five jobs passed. Flux applied `e55dba8` to all 20 units, `make verify-platform` passed, and `make app-status` showed all five instances matching their desired images, one ready replica and valid TLS.

The Kotlin template's single Gradle invocation (checks and packaging together) merged as `21c1b2f` from [PR #9](https://github.com/samclement/swhurl-app-template-kotlin/pull/9). All four template combinations passed PR CI `37062927534` and main CI `37064383313`. The Docker build copies SQLite migrations before running tests and directs SQLite's test-only native-library extraction to `build/sqlite-tmp`, which is executable when Docker mounts `/tmp` as noexec. Template validation does not publish an application image.

## ClickHouse load: baseline (2 October 2026)

Measured over the preceding 60 minutes (21:18 UTC) with read-only queries on `system.metric_log`, `system.part_log` and the `otel_*` tables, before the telemetry noise work in [plan](plan.md) item 17. A 24-hour history shows the same shape every hour (average 0.12 to 0.35 cores, 10-second peaks 0.3 to 1.8 cores), so the spikes seen in `top` are the normal background merging, not an event.

| Measure | Baseline |
| --- | --- |
| Server CPU | 0.21 cores average, 1.22 cores peak (10-second windows); merge threads about 91% of CPU time |
| New parts and merge seconds per hour | traces 403 and 99 s; metrics sum 591 and 83 s; metrics gauge 638 and 68 s; metrics histogram 300 and 44 s; logs 720 and 28 s |
| Log lines per hour | 26,352, of which 20,319 (77%) from the `observability` namespace and 300 mislabelled `fatal` (HyperDX's `[ALERT-TASK]` lines are info) |
| `observability` warn and error lines | 6 warn, 4 error in the hour (must not fall) |
| HyperDX's own spans per hour | 12,866 (about 610 of them health checks); `otel_traces` holds nothing else of note |
| Metric rows per hour | about 753,000 (hostmetrics every 10 s, kubeletstats every 20 s) |

### Step 1: log noise (`1fa822d`, rolled out 21:24 UTC)

`make check-otel` passed all 70 node fixtures through the real collector (14 new: seven that must be dropped, six that must be kept, the `[ALERT-TASK]` case); removing the filter from the pipeline made the seven dropped cases fail ("expected the record to be dropped, got 1"). `make verify-platform` passed after the DaemonSet rolled. Measured over 21:27 to 21:37 UTC, against the baseline:

| Measure | Baseline | After |
| --- | --- | --- |
| `observability` log lines per hour | 20,319 | 3,462 (-83%); all lines 26,352 to 8,460 (-68%) |
| Lines labelled `fatal` per hour | 300 | 0 (805 in the 3 hours before the rollout, none since) |
| `otel_logs` new parts and merge seconds per hour | 720 and 28 s | 714 and 8 s |
| Warn and error from the filtered pods | none in the raw container logs of Keeper or MongoDB over the same period either | none lost |

The part count did not fall: inserts are driven by the collectors' flush cadence, not by volume, so fewer rows cut merge time for logs (-71%) but not the number of merges. That is why steps 2 and 3 target traces and metrics. Server CPU in the 10-minute window was 0.14 cores average and 0.26 peak, too short to compare with the hourly peaks (they recur about hourly); the final comparison uses 60-minute windows.

### Steps 2 and 3, and the final comparison

- **Step 2** (`4074d6a`, HyperDX restarted 21:43 UTC): `OTEL_TRACES_SAMPLER=parentbased_traceidratio`, `OTEL_TRACES_SAMPLER_ARG=0.1` in `hyperdx.config`, and a pod annotation to roll the app (the chart does not restart it when the ConfigMap changes). HyperDX's own spans fell from 12,866 to 1,146 an hour in the first 10 minutes, `otel_traces` new parts from 403 to 60 an hour and its merge time to about 0. `make verify-platform` passed; the dashboard sync kept succeeding.
- **Step 3** (`008c5d5`, DaemonSet rolled 22:04): hostmetrics 30 s, kubeletstats 60 s. Metric rows per hour fell from 741,000 to 556,000 (-25%): they were only about 17% of the rows. The rest was the cluster collector's `k8s_cluster` receiver (about a third, 10 s from the chart preset) and ClickStack's own scrape of ClickHouse's `:9363` metrics (about half). `6cdfe3f` set `k8s_cluster` to 60 s (22:28).
- **Tried and reverted** (`cc8e497`, `e8140d8`): the chart's `global.otelCollector.customConfig` to scrape ClickHouse's metrics every 2 minutes. The collector restarted and mounted the file, but the effective config (`/etc/otel/supervisor-data/effective.yaml`) kept `scrape_interval: 30s` and the scrape cadence stayed at 4 distinct seconds a minute: the remote configuration HyperDX pushes over OpAMP wins for any receiver it defines.

Final window: 40 minutes to 23:17 UTC, all changes in place, rates per hour, against the baseline:

| Measure | Baseline | Final |
| --- | --- | --- |
| Server CPU, average / 10-second peak | 0.21 / 1.22 cores | 0.22 / 0.46 cores (no hourly peak fell inside this window; earlier hours peaked at 1.0 to 1.8) |
| Merge-thread seconds | 697 | 715 |
| New parts, `default.otel_*` (traces, sum, gauge, histogram, logs) | 403, 591, 638, 300, 720 (2,652) | 75, 420, 420, 300, 720 (1,935, -27%) |
| Merge seconds, same tables | 99, 83, 68, 44, 28 (322) | 1, 237, 45, 154, 55 (492) |
| Log lines, all / `observability` / `fatal` | 26,352 / 20,319 / 300 | 8,780 / 3,477 / 0 |
| HyperDX spans | 12,866 | 1,362 |
| Metric rows | 752,944 | 420,234 |

**Reading it.** Rows and parts fell, CPU did not. Merge seconds in a single window are not comparable: the 26-hour history shows `otel_metrics_sum` merge time rising for three to four hours and then resetting (32, 110, 195 s, then 51, 125, 214, 285 s, then 41 s), which looks like TTL merges, so the baseline hour caught a low point and the final window a rising one. The merges themselves rewrite far more than they receive: the histogram table holds 349,000 rows (2 MiB) and each merge of a roughly 100-row part rewrites about 100,000 rows. One change is not explained by volume: from 21:40 to 21:50 UTC, when HyperDX restarted, `otel_metrics_histogram` went from 10 merges per 50 new parts (10 minutes) to one merge per part, and has stayed there (60 to 300 merges an hour for 300 parts; about +100 s of merge time an hour, around 0.03 cores). The restart is the only event in that bucket; the cause is not established. Server memory and the dashboards were unaffected; `make verify-platform` passed after each step.

## One start-up allowance for every web app (3 October 2026)

`startupSeconds` and `--startup-seconds` are gone; every web app gets the same startup probe, 24 × 5 s = 120 s, a minute inside Helm's 3-minute wait ([apps](apps.md#what-create-writes)). Template PRs (merged): TypeScript #17, Kotlin #10, where Kotlin's `swhurl.yaml` drops the field and both smoke tests wait up to 120 s and print the start time. On GitHub's runners all eight combinations passed, with web apps answering after 4 s (Kotlin) and 1 s (TypeScript). Platform `0441a0b`: `make check` passed (all eight rendered combinations pass the app policy). On the cluster at `90acea2` (the console publish commit on top), the five existing web instances (`hello`, `hello-ts` staging and prod, `test-2` staging) rolled out with the 24 × 5 s probe at 02:32–02:33 UTC, all Ready with no restarts. Each host answers http with 301 and https with 302 to sign-in when signed out. `make verify-platform` and `make app-status` passed for each.

Found on the way: `make flux-reconcile` waited out its 20-minute timeout, because `flux-wait` waited for `0441a0b` after the publish bot's `90acea2` had replaced it. It now follows the source to its newest revision and checks every unit again there.

## Deployment and promotion plan (3 October 2026)

Documentation-only plan `06018f7`: [the proposed promotion workflow](plan.md#9-predictable-app-deployment-and-promotion) covers first production, subsequent image updates, default auto-merge, pending PRs, secret setup and template test scaling. Implementation awaits outline approval; no deployment manifest or app image changed in this commit.

`make check` passed (393 tests, eight app/fixture instances and eight template combinations). After push, `make flux-reconcile` brought all 20 Flux units to `06018f7`; `make verify-platform` passed. `make app-status` passed for all five Git app instances: each release Ready, 1/1 replicas, TLS certificate Ready and running the desired digest. `hello-ts` staging runs `31-5c2abb6`, production `29-843055a`; `test-2` has staging only (`1-e6a9dab`). These are existing examples of later and first promotion respectively; the proposed button behaviour has not been implemented or exercised.

## Staging-only creation and production conversion (3 October 2026)

Approved plan section 9, phases 1–2: `3455292`, console pin `6aa39a6`. `app-new` creates staging only; `app-promote` checks live staging readiness, creates missing production from bounded reviewed settings, or updates only an existing production image. Equal digests refuse redundant edits. Git target existence, review/configuration hashes and independent encrypted Secret generation share a tested model. Unsupported YAML, policy failure and failed encryption leave no production target. Unit tests cover web, worker, SQLite, image rollback and Secret isolation; all eight template combinations render staging and pass the production conversion and policy.

`make check` passed (401 tests), shell syntax and all CI dry runs passed; GitHub Validate `37092963414` passed every job. Publish `37092990123` deployed `src-deeee76b01214af2`. After pulling the bot pin and reconciling, all 20 units were Ready, `make verify-platform` passed, and `make app-status` passed for the five existing instances (`hello`, `hello-ts`, and staging-only `test-2`): Ready releases, 1/1 replicas, matching digests and Ready TLS. No app instance or data was changed. An earlier verification ran during the publish-triggered reconciliation and saw dependency waits; the settled recheck passed.

Not exercised yet: first production on the cluster, the new console confirmation and merge gate (phase 3), or a real signed-in browser promotion. Existing app images and data remain unchanged.

### Promotion review deployment (3 October 2026)

- Commit `96deedc` passed Validate run `37095480207`; publish run `37095510061` pinned console image `src-5afce159c49768c5` in `8c96a4e`. Reconciled and `make verify-platform` passed. Local Chromium tested first-production, later-image and same-image review screens at 1280 and 390 px without overflow; anonymous HTTP redirected 301 and HTTPS redirected 302. Real signed-in proof is pending.
- Live console-generated PR #33 froze hello-ts staging build 31. Its Validate passed, but merge run `37095697270` refused it before any push: fetching main and the PR together made `FETCH_HEAD` resolve main. Fetches are now separate, with a regression assertion. The failed PR retained its image and was labelled `promotion-review-required`; production remained build 29. A fresh review is required after this tooling fix.

### Successful reviewed promotion and fixed template checks (3 October 2026)

- Fetch fix `f492a7a` passed Validate `37095837340`; published console `src-96f889193460112d` in `b8e85d0`. Fresh console PR #34 passed Validate and the exact merged-result `make check`, then fast-forwarded main to `80abaef` and deleted its branch. After reconcile, `make verify-platform` passed; hello-ts/prod release v6 is Ready, 1/1 on reviewed build `31-5c2abb6`, matching staging. PR #33 was explicitly closed after its failed gate.
- Template releases `v0.1.0` are TypeScript `443924f1d067707b44a52f4bcd370fee92cfa7a9` and Kotlin `8504a48dd5ce7b21d977812e49bc54e6187df1d6`. Template runs `37095916023` and `37095917963` passed all four combinations each. SQLite images apply migrations, write events, restart with the same bind-mounted data and preserve the old rows while writing new ones; snapshots include WAL files and do not alter original database permissions. Earlier test-harness failures were fixed before tagging.
- Fixed-pin platform rendering passed all eight combinations; 21.7 s cold uv dependency cache and 26.1 s warm on this host. Both still fetch Git/charts; this pair shows network variance rather than a warm-cache improvement. Warm Template jobs: TypeScript 42–75 s; Kotlin 28–62 s. Compiler/build work remains in template repos.
- Disposable private SQLite worker `samclement/swhurl-try-6` was created from the pinned TypeScript commit. Its Copier answers record `v0.1.0`, Container run `37096134487` passed including SQLite persistence, and public image `1-6d23334` has digest `849c8af3b7cef9ba567bfe66b408eff1af9174e8164afc3d34541e06695d748a`. Staging files are generated with the managed promotion-test label and an independent retained 1Gi claim. Repository/package deletion is an operator action; no existing app, data or credential was removed.

- Phase 4 staging reconciled at console pin `b8e0237` (`src-de8b334efd20cc79`); the private worker is Ready, 1/1, with its retained claim. `make backup-sqlite` enrolled its database in the existing encrypted local/S3 destination (2 tables, integrity ok; no destination change). First-production browser submission refused before opening a PR because a quoted custom Namespace label retained ruamel's scalar type during PyYAML serialization. Namespace metadata is now normalized with the same plain-value conversion as release settings, and regression coverage checks quoted labels and annotations on web, worker and SQLite shapes. No partial production files or live target were created.

### First production, hold/resume and template-update proof (3 October 2026)

- Quoted-metadata fix `72dd65e` passed Validate `37096995126`; console pin `70bfa03` runs `src-ea2b5995d45d0329`. First-production console PR #35 froze worker build `2-375da38`. Two browser submissions returned the same PR. Validate `37097106594` and exact merged-result verification passed; main merge `86c9fe6` created production. Source image automation advanced staging independently. Production release v1 became Ready, 1/1, on the reviewed build 2, with a new independent retained 1Gi claim and its own migration/event history.
- App-owned operating instructions were committed in `swhurl-try-6` before template updates. Copier 9.18.2 preserved this README paragraph while updating to `v0.1.1`; a separate scratch branch changed the same paragraph as the template and produced an unmerged README with `<<<<<<<`/`=======`/`>>>>>>>` markers. App PR #2 changed only answers, workflow pin and promotion wording. Its Container checks passed before merge.
- Native Renovate 44.132.1 local lookup found the versioned template update; its full dry run invoked `copier update --skip-answered --defaults --answers-file .copier-answers.yml --vcs-ref v0.1.1` and generated all three files. The CLI OAuth token could not push a workflow change (missing `workflow` scope); GitHub refused before branch creation, so PR #2 used the normal SSH Git route. No credential or permission was changed. Installed Renovate App workflow permission is demonstrated by template PR #12 (`.github/workflows/app.yml`).
- Template `v0.1.2` contains database rollback guidance and reuses workflow `v0.1.1` because its checks are unchanged. Native Renovate then created real app PR #3, changing answers and README while preserving app-owned edits; auto-merge was disabled. Container run `37097222888` passed and explicitly skipped Login/Push to GHCR on the PR. Only after reviewed merge `32cb5c1` did main run `37097369358` publish worker build `6-32cb5c1`, digest `d83b06b9beb036b74d885d7ad2c2c3196663b6305b7e8fdb85102344cd5ef38c`. Staging deployed it automatically. This trial uses the native manager without a scheduled updater or new credential; the hosted App's next unattended Copier run remains unobserved.
- Later console PR #36 froze build 6 with **Hold for manual review**. Duplicate submissions reused it. Validate `37097575751` passed with the PR still open and no auto-merge label. Browser **Request auto-merge** added the label; merge run `37097651218` checked the actual merged tree and pushed `3cc5851`. Production release v2 is Ready on build 6.
- Database proof compared migration history and hashes of every old row before/after the image update: staging 18 → 25 rows, production 3 → 10. Both continued writing, retained their original distinct claim/volume UIDs, and production had a new pod. Backups of both databases are encrypted locally and uploaded to the existing S3 destination (2 tables, integrity ok). `make verify-platform` and both `make app-status` checks passed. No data, namespace or real credential was deleted/rotated.
- Final review also corrected image status to compare the main controller/container rather than unrelated sidecar/controller digests; a regression test still detects an old main pod during rollout. Successful Hold/Resume jobs now report their outcome instead of showing a waiting-for-output message.
- **Not exercised:** real Google signed-in submission; restoring these particular proof volumes; the installed Renovate App's next scheduled Copier PR. **Left in place:** `samclement/swhurl-try-6`, its public GHCR package, two namespaces and retained volumes/backups. Operator confirmation is needed for live cleanup; only the operator can delete the repository/package. Existing `hello`, `hello-ts` and `test-2` deployments remain intact.

### Final deployment verification (3 October 2026)

- `a93b5d7` passed `make check` (414 tests, all eight pinned template combinations, lint, schemas, app policy and collector fixtures) and GitHub Validate `37098365603`. Publish `37098395221` pinned `src-2b8fac28f7315d2e` / digest `df15c7631ca0edfb60d9acb87327ec0ef3bf0a9ae2a0c16cf9f681958f378c9d` in `fb100dd`. Reconciled; `make verify-platform` passed with that image, and all seven app instances report matching desired images and 1/1 Ready.
- Catalogue pins now describe tested `v0.1.2` commits: TypeScript `89dcee20d282e343462cf6fbf82575b04f190702`, Kotlin `f2d757984eaed43eb35967c22d365921e470f8e5`; release Template runs `37097077513` and `37097079210` passed all four combinations per stack. Questions, generation and platform contract checks use these exact revisions.
- ClickStack aggregate proof for the last hour: worker production/staging have 60/108 log rows, 24/38 trace rows and 525/831 sum-metric rows with their own namespace attributes. Only aggregates were read; no bodies or credential values were printed. The installed Renovate App created the proof app's Dependency Dashboard, confirming enrolment; its next scheduled Copier update remains unobserved.

### App-named promotion notifications (3 October 2026)

- The deploy topic previously watched only ImageUpdateAutomation push events, so changing a production HelmRelease through promotion had no success alert. Staging now has one ImageUpdateAutomation per app (titled by its `<app>-staging` object name); successful production Helm installs/upgrades have an app-scoped Alert using the HelmRelease name. Failure titles already included the Flux object's name. Existing production apps, including the concurrently promoted `test-2`, have the alert resource.
- Commits `10d8bac` and `1778a73` passed `make check` (414 tests, all eight template combinations and schema/policy checks); GitHub Validate `37106375994` passed. Publish `37106402514` pinned `src-2b352cdcf2154808` in `141e332`. Reconciliation applied `141e3329d41b11791cbd460aad610e1d573e5efb`; the old shared `apps-staging` automation is absent, and the three current per-app staging automations (`hello-ts`, `swhurl-try-6`, `test-2`) are Ready. `make verify-platform` passed with the current console image. `make app-status APP=test-2 ENV=prod` reports the new release Ready and 1/1.
- The notification configuration is live. Delivery of a real post-change production upgrade message has not yet been observed; no synthetic notification was posted to the private ntfy topic.

### Notification coverage review (3 October 2026)

- Reviewed `a17cfc9` and the notification implementation in `10d8bac`/`1778a73`. Documentation commit `a62ac92` records the [exact filters, timing and coverage gaps](services.md#alerts), links the console deployment checks and tracks follow-up in plan section 0. The production `.*succeeded.*` filter admits rollback, uninstall and test messages as well as install/upgrade; the earlier description of install/upgrade-only alerts was too narrow. Notification behavior is unchanged by this review.
- `make check` passed before `a62ac92`; pushed and `make flux-reconcile` completed. Afterwards `make verify-platform` passed and `make app-status` for all eight staging/production instances reported applied revision `a62ac92d7e3f766ab59cfc47d5c61839d9486962`, matching running/desired images and 1/1 Ready.
- Read the six live Alert specs: two shared alerts and four app production alerts, with the filters described in services. No console HelmRelease success/error Alert exists. Notification-controller has no rate-limit override (the default duplicate window is 5 minutes). Console Helm release `console/console.v70` reports `UpgradeSucceeded` at `2026-10-03T07:28:30Z`; Deployment `console` is 1/1 Ready, running `src-2b352cdcf2154808` / digest `60312f98c90df2863e4e4529c7d8326c424bd68455a418fcb597388320450d4a`, with zero container restarts.
- No test notification was sent and no failure was induced. Real post-change production delivery, rollback notification delivery, console HTTP/job error notifications and independent availability monitoring remain unexercised or absent as detailed in the coverage page. These checks establish configuration and health, not end-to-end notification delivery.

### Standard notification expectations (3 October 2026)

- `14b0094` defines the [target notification contract](services.md#notification-expectations) for staging, production and console: readiness-confirmed deployment, explicit Helm rollback, completed uninstall, failed/stalled deployment, prolonged unhealthy state and recovery. Proposed timing and noise rules are recorded separately from current live behavior; implementation remains pending the platform-checker/ClickStack ownership choice in plan section 0. App-specific ClickStack rules remain the operator's responsibility.
- `make check` passed (414 tests, eight template combinations, lint, schemas, app policy and collector fixtures), followed by another `make check-repo` after updating the app-page link. Pushed `14b0094`; `make flux-reconcile` completed, `make verify-platform` passed, and `make app-status APP=test-2 ENV=prod` reported its image matching desired and 1/1 Ready. Documentation only: no new component, credential, lifecycle Alert, health evaluator or notification test was introduced.


### Standard notification implementation (3 October 2026)

- `d1883fa` implements the [notification contract](services.md#notification-expectations): actual Helm lifecycle success, explicit rollback and completed uninstall, action failure, continuous unhealthy/stalled state (5 minutes for apps, 10 for console), 2-minute stable recovery and hourly incident reminders. Git image-push notifications and broad production success filters are removed; infrastructure/source failure alerts remain native Flux notifications. App-specific ClickStack rules remain separate.
- `make check` passed with 440 tests, eight template combinations, collector fixtures and rendered schema/policy checks. Shell syntax and CI DRY_RUN variants passed for the implementation; `make check-secrets` passed without exposing values. Validate runs `37109569589` and `37110080266` passed.
- Live checks discovered that default Flux apply discarded the checkpoint and explicit kubectl request-timeout flags broke in-cluster authentication. Correction `2d49f36` uses Flux `ssa: Merge`, a dedicated patch field manager and the job's existing 50-second process timeout. A baseline of nine instances was written through the checker service account; another platform-console reconciliation preserved its original start timestamp (`1791016404.8226876`). RBAC permits discovery and the named state patch; Secret reads, pod exec and workload writes were denied.
- Publish `37110111856` succeeded and bot pin `f823b88` deployed `src-f857cbc48fce9243` / digest `da5a8733db37b2a4bf286983792afd46595c4e1838c6e3dc645cac09dab484a4`. Scheduled Job `console-notifications-29850275` completed at 08:35 UTC, discovered nine instances, delivered `console deployed` and left zero pending messages. A private ntfy readback confirmed that title at Unix time `1791016507`, normal priority 3; no topic URL or credential was printed. The original baseline timestamp survived the image update. `make flux-reconcile`, `make verify-platform` and `make app-status APP=test-2 ENV=prod` passed with the corrected image.
- Live induced unhealthy/recovery, explicit rollback, failed uninstall and fixture removal have not been exercised in this change; offline tests cover those branches. No application data or real credentials were changed. A checker that cannot read its state or reach ntfy cannot deliver its own failure; independent monitoring remains a documented gap.

### Label-selected infrastructure failure notifications (3 October 2026)

- Commit `953bfcd` selects Flux Kustomization error events with `platform.swhurl.com/alert: failures`. The Flux 2.8.1 bundled notification-controller CRD supports v1beta3 `eventSources[].matchLabels` with `name: '*'`; the app and console checker remains the owner for those units.
- `make check` passed (440 tests). Validate run `37112672883` passed. The root manifests were applied with `make flux-bootstrap`, then `make flux-reconcile` applied revision `953bfcd18429aada753a9f3feb3de3d1182b6268`; every unit was Ready. `make verify-platform` passed. The live Alert shows one label-selected Kustomization source; 14 infrastructure units carry the label, while `platform-console` and sampled app units have none.

### Notification boundaries and heartbeat (3 October 2026)

- Commits `c695daa` and `61346e6` split notification state/evaluation/delivery and unify ntfy destination checks; `953bfcd` selects infrastructure failure sources by label. `862b360` adds the heartbeat checker and `d809189` its five-minute systemd timer. `700e065` adds a host-scoped `make verify-platform` check and includes `~/.local/bin` in the service PATH because this host's `uv` is installed there. Validate `37114868631` and console publish `37114898968` passed; image pin `1f1693c` deployed console image `src-b0856add3441f46c`.
- After reinstalling the timer, the service succeeded at 11:03 BST. `make flux-reconcile` applied revision `1f1693c0795356f94db71236ac3dbef21c968c78`; all 23 Flux units were Ready. `make verify-platform` passed, including the heartbeat timer/service check and current console image check. `make app-status` reported all eight staging/production instances on that revision, with running images matching desired and 1/1 replicas Ready.
- A forced stale evaluation (`make notifications-heartbeat ARGS="--max-age 1s"`) and the subsequent recovery evaluation each received HTTP 200 from ntfy. Between them, `console-notifications-29850364` completed successfully at 10:04:05 UTC. The operator confirmed both messages arrived. No credential values or topic details were recorded.
- Offline tests and CI cover lifecycle success, rollback, uninstall, failed actions, unhealthy/recovery transitions, incident reminders and host heartbeat health. Live rollback/uninstall and timed app/console unhealthy transitions remain unexercised. The checker/heartbeat still cannot notify through a simultaneous loss of its node, Kubernetes API or ntfy access.

### Console job output over SSE (3 October 2026)

- Commit `06f552a` adds `GET /jobs/<id>/events`, reconnect offsets, escaped/shortened output, completion events and a no-JavaScript refresh fallback. `make check` passed (453 tests and eight template combinations); the shell syntax loop passed. Validate `37116629680` and publish `37116691007` passed. Publish deployed `src-ed23097b51859746` in bot commit `1fffec2`.
- `make flux-reconcile` applied `1fffec2462c9ba99988eef50e871c47723038af1`; all 23 units became Ready. `make verify-platform` passed, including the current console tooling image check, and `make app-status APP=hello ENV=staging` reported Ready, 1/1 replicas and the applied Git revision. Anonymous HTTP returned 301 to HTTPS; anonymous HTTPS returned 302 to sign-in.
- The operator confirmed that SSE output was working in the signed-in browser; the end-of-stream page reload prompted the follow-up below. Reconnect behavior and proxy buffering remain to be checked after that update.

### In-place job completion (3 October 2026)

- Follow-up `62fd518` adds the final state, finish time and PR link to the `done` event and updates the page in place. Completion no longer reloads the page. `make check` passed (453 tests and eight template combinations); Validate `37129163573` and publish `37129195987` passed.
- Publish deployed `src-4d4742644ea3464b` in bot commit `d4566c9`. `make flux-reconcile` applied `d4566c90317283937cfb1a5977635bc507bd2846`; all 23 units became Ready. `make verify-platform` passed, as did `make app-status APP=hello ENV=staging`. Anonymous HTTP returned 301 to HTTPS and anonymous HTTPS returned 302 to sign-in.
- The signed-in browser check of completion without reload, scroll/selection retention and reconnect behavior remains open.

### First build of a new TypeScript app (3 October 2026)

- Measured on `swhurl-try-6` (before): the first build took 145 s (37 s from job start to first step, `Build the image` 49 s against 9 to 14 s warm); warm builds took 54 to 73 s. The cause of the 37 s start was not found and did not recur.
- Template `v0.1.3` (PR #22; catalogue pin `7971009`) makes every build read a shared registry cache, `ghcr.io/samclement/swhurl-app-template-typescript-cache:<kind>-<database>`, written by the template's own runs on `main` (public, since a package pushed from a public repository's workflow is). An app no longer writes its own Actions cache: exporting every layer took 29 s of a 37 s first build. A missing cache is a warning, and writing it needs a GHCR login before the build.
- Measured on the throwaway `swhurl-try-7` with an empty Actions cache: 71 s end to end (`Build the image` 16 s, smoke test 12 s, push 5 s), every dependency layer `CACHED`. Not measured: the whole console flow after this change, Kotlin (no cache for it yet), and what a changed `package-lock.json` costs (dependency layers miss until the template's next push to `main`).
- Template `v0.1.4` (PR #25; catalogue pin `63b807f`) replaces the smoke test's fixed 10 s wait (twice for SQLite) with a 4 s poll that fails the moment the container stops. Template CI, smoke-test step: 5 s for web and worker without a database (11 to 21 s before), 9 to 11 s with SQLite. The poll was checked locally against a container that keeps running (passes after 4 s) and one that exits after 2 s (fails at 2 s). A failure that appears later than 4 s after a healthy first response (a worker's first tick fails after the 60 s default interval) is no longer caught here.
- End to end, terminal path, TypeScript web app without a database (`swhurl-try-8`, template `v0.1.4`), seconds from `make app-repo`: repo created and first image published 60 (one run, no queue wait); `make app-new` done 64; pushed 72 (manual steps); Flux unit created 81; HelmRelease Ready 96; Certificate Ready and `https://staging-swhurl-try-8.homelab.swhurl.com/` answering 302 (sign-in) 115. Against 2 to 2.5 minutes reported before, mostly the first build (145 s). Not included: the console's own job overhead and the add-to-staging PR's `validate` check (about 32 s before auto-merge, from earlier PRs). Left running for the operator to remove (`make app-remove`, then delete the repository and package).
- Kotlin template `v0.1.3` (PR #12; catalogue pin `e2546da`) gets the same shared registry cache (`ghcr.io/samclement/swhurl-app-template-kotlin-cache:<kind>-<database>`, public, all four tags written by the template's run on `main`). Throwaway `swhurl-try-9` (web, no database, empty Actions cache): first build 91 s end to end (`Build the image` 51 s, smoke test 13 s, push 6 s), against 6 min 31 s through the console earlier (the first Gradle build). The dependency layer is pulled from the registry (about 277 MB) and `check shadowJar` still runs for every app, since the application name is in the source. Not measured: Kotlin through the console end to end, or a SQLite or worker combination cold. The Kotlin smoke test was not shortened (only TypeScript has the 4 s poll). Left for the operator to delete: repositories `swhurl-try-7` and `swhurl-try-9`, the live instance `swhurl-try-8/staging` with its repository, and the ghcr packages `swhurl-try-*`, `swhurl-visibility-test-b` and `-c1`.


### App-only validation fast path (4 October 2026)

- Commit `d83f126` adds change classification to Validate. App-instance-only pull requests skip template and OTel checks; the tooling job is also skipped except when `apps/hello/` changes. App policy and manifest/schema validation remain required. Mixed or unclassifiable changes and pushes to `main` run the full workflow. `make check` passed locally (457 tests, app policy, templates, OTel, schemas and lint); the script syntax and CI dry-run commands passed.
- `make flux-reconcile` applied `d83f1267966f500c9892627d8b74222d438b6697`; all 23 Flux units were Ready. `make app-status` reported all eight instances at that revision, with images matching desired and workloads 1/1 Ready. The console publish subsequently deployed image `src-152fac12701808d4`, which `make verify-platform` confirms matches current tooling.
- Reconciled again at documentation revision `7961af6b77082695bc1ac6a5f75a9659501f7bf4`; all 23 units were Ready and `app-status` succeeded for all eight instances. `make verify-platform` still exits 1 because the newly added `test-3` SQLite instances have no local or S3 backups. No backup or app data was changed for this validation workflow update.

### Offline AI incident review prototype (5 October 2026)

- Commit `4aa8c9f` adds the fixture-only `make incident-review-dry-run` command, deterministic evidence redaction/fingerprinting and schema checks, and static repository/path/size/base-revision policy for a proposed patch. Seven focused tests cover redaction, bounds, dedupe, missing evidence and refusals. `make check` passed (464 tests, app policy, all eight template combinations, OTel validation, schemas and lint); the shell syntax loop passed. The dry run with `DRY_RUN=true` emitted `external_calls: 0`.
- Validate run `37250274497` passed. Publish run `37250313158` built and pinned console image `src-789e2aef284eb560` in bot commit `c7b3961`. `make flux-reconcile` applied that revision; all 23 Flux units were Ready. `make app-status APP=hello ENV=staging` reported 1/1 replicas Ready and the desired image running.
- `make verify-platform` exits 1 for the existing absence of local and S3 SQLite backups for `test-3` staging and production (four checks). Its other checks passed, including current console tooling image, Flux, secrets, ingress, ClickStack retention, MongoDB backups, alerts, webhook, dashboards and notification heartbeat. No backup, app data or credential was changed.
- Not exercised: live telemetry collection, provider access, notifications, model-authored patches, GitHub writes, PR creation, or any incident reviewer deployment. The Stage 1 policy prototype has no live integrations.

- Offline Stage 1 follow-up (5 October 2026): the candidate patch now targets `samclement/hello-ts` base `5c2abb6b47158f2409e6bcf8c7fe94f579984b5e`; `check_patch_applies` passed against a clean clone at that exact SHA. Codex CLI final-message parsing rejects nonzero exit, empty output, malformed JSON, non-object JSON and oversized output; `diagnosis.schema.json` defines the structured result. The query policy exposes ClickHouse `max_result_bytes` and `max_result_rows` settings, and its streaming reader rejects responses above 64 KB before returning any data. The server byte setting is best-effort and may exceed its threshold by one result block; the local stream reader enforces the hard limit. `make check` passes (473 tests, app policy, all eight template combinations, OTel validation, repo checks and lint). `make incident-review-dry-run` reports zero external calls, five pre-filter cases, two coverage rows and the query limits. Stage 1 remains offline and incomplete: the fakeable model and GitHub adapter interfaces remain to be defined; no provider credential, model request or GitHub write was used.
- Live follow-up (5 October 2026): commits `74fa536` and `e09d437` were pushed; the console publish workflow created pin commit `91a18bc` for image `src-e0af08dce9407b95`. `make flux-reconcile` applied revision `91a18bc` and all 23 Flux units became Ready. `make verify-platform` passed, including Secrets, backups, webhook, notifications and current console image. `make app-status APP=hello-ts ENV=staging` confirmed its desired image running, 1/1 replicas Ready, and signed-in HTTPS route/TLS ready. No incident-review live integration was added or exercised.
- The two-record OTel fixture failure was in the test harness: a one-second timeout could occur after the collector accepted a large OTLP batch, and retrying the POST duplicated every record. The harness now probes readiness with GET and submits the non-idempotent batch once, failing on an ambiguous response. The regression test confirms no POST retry. `make check-otel` passes all 6 event and 70 node fixtures. Full `make check` passes (468 tests, app policy, all eight template combinations, OTel validation and lint); the existing deprecation warnings remain.

### OTel fixture retry fix — live verification (5 October 2026)

- Fix commit `24b0b5a` passed hosted Validate run `37253187682`; the OTel job passed all fixtures. Publish run `37253304201` built and pinned console image `src-73f165ee88b1d255` in bot commit `49b33be`.
- `make flux-reconcile` applied `49b33be`; all 23 Flux units were Ready, including `platform-console` at that revision. `make app-status APP=hello-ts ENV=staging` reported the desired image running, 1/1 replicas Ready, and its signed-in route and TLS ready.
- `make verify-platform` confirmed Flux, controller versions, Secrets, ingress, image automation, alerts, telemetry retention, MongoDB backups, webhook, dashboards, notification heartbeat and current console image. It exits 1 on the existing four missing local/S3 SQLite backup checks for `test-3` staging and production; no backup or app data was changed.

### Offline incident review Stage 1 bounds — live verification (5 October 2026)

- Commit `d976f37` adds structured Codex output validation, the diagnosis schema, exact 64 KB streamed query-response bounds and row limits, plus an applicability check for the candidate patch against `hello-ts` base `5c2abb6`. `make check` passed (473 tests, app policy, all eight template combinations, OTel validation, repo checks and lint); `make incident-review-dry-run` reported zero external calls. GitHub Validate run `37257044596` passed.
- Publish run `37257089017` succeeded and created bot pin commit `a5b8957` for console image `src-783cba31fd67860d`. `make flux-reconcile` applied revision `a5b8957e7cd331f29d2117a7b3b533e52db9f696`; all 23 Flux units became Ready. `make verify-platform` passed, including current console image and backup checks. `make app-status APP=hello-ts ENV=staging` confirmed the desired image running, 1/1 replicas Ready, and signed-in HTTPS route/TLS ready.
- The change remained offline: no provider credential, model request, telemetry query or GitHub write was used. Adapter contracts and the completed offline gate are recorded below.

### Offline incident review adapter contracts (5 October 2026)

- `ModelAdapter` and `GitHubAdapter` protocols now define injected diagnosis, patch proposal and draft-PR operations. Validation wrappers reject unsupported diagnoses, no-change patch requests, policy-invalid patches and malformed PR references before accepting results. Unit tests use local fakes to exercise these boundaries; no network adapters or external calls were added.
- `make check` passed with 475 tests, all eight template combinations, OTel fixtures, app policy, repo checks and lint. `make incident-review-dry-run` still reports zero external calls and emits the bounded fixture report.
- Commit `3b3accd` passed hosted Validate run `37258280492`; Publish run `37258328242` built and pinned console image `src-be25663071e094c3` in bot commit `1235408`. `make flux-reconcile` applied revision `12354081c6582930210b31f127b707e96ecbc9dd`; all 23 Flux units became Ready. `make verify-platform` passed. `make app-status APP=hello-ts ENV=staging` confirmed the desired image running, 1/1 replicas Ready and signed-in HTTPS route/TLS ready.
- Offline Stage 1 is complete. Stage 2a preparation still needs a state-store choice and separate credential-provisioning approval; source-code sharing remains unapproved for Stage 3. No credentials were created and no provider request or GitHub write was made.

### Incident review Stage 0 data decisions (5 October 2026)

- The operator approved the `hello-ts` pilot for the generic service-name fallback (`OTEL_SERVICE_NAME` absent, application reports `swhurl-app`), confirmed the pilot has no real user data and redaction removes personal data, approved redacted telemetry for Stage 2, and approved limits of $0.50/5 minutes per run and $20/month with new runs refused at $16. Source-code sharing remains unapproved.
- Retention is limited to incident fingerprint, timestamps, model/CLI version, status, notification/PR links and check result; prompts and raw evidence are not retained. No API project, credential or Secret was created. Before the first provider request, pin the CLI/model and confirm the project's data-use setting. The live signal for the selected incident class remains to be verified.
- Commit `0425261` passed `make check` (475 tests) and hosted Validate run `37259325286`. `make flux-reconcile` applied revision `04252619307398a28b006e159df2fb82d04f74af`; all 23 Flux units became Ready. `make verify-platform` passed and `make app-status APP=hello-ts ENV=staging` reported 1/1 replicas Ready with the desired image and route/TLS.

### Incident review state and key storage decisions (6 October 2026)

- The operator selected a reviewer-owned ConfigMap for bounded deduplication/coverage metadata and authorized dedicated OpenAI project credential provisioning. The plan names the SOPS file `platform/incident-review/secret.sops.yaml`, Kubernetes Secret `incident-review-openai` in namespace `incident-review`, and field `stringData.OPENAI_API_KEY`. Its read-only key file is mounted only in the analysis worker; it is not a console credential. No key material was added to Git or the cluster.
- Plan review (6 October 2026): section 14 was rewritten as an implementation contract with an ordered Stage 2a task list; the operator confirmed one pod with three sequential containers. Nothing was deployed. Read-only live checks behind the contract: ClickHouse user `app` has `SHOW` on everything and `SELECT` on `default.*` and `system.*`; `otel_logs` has `ServiceName`, `SeverityText`, `SeverityNumber`, `Body`, `ResourceAttributes` and `LogAttributes` (no `app`, `service` or `exception_type` column); error logs appear with `SeverityNumber` 17 and 0; app spans and metric points carry `k8s.namespace.name`. The approved pilot class has no live signal: `hello-ts` sets `OTEL_SERVICE_NAME: hello-ts`, no `swhurl-app` service appeared in 7 days, and `hello-ts` shows only occasional app logs and no spans after 3 October (it logs per request and has little traffic) while its metrics continue.
- Operator decisions (6 October 2026): the collector reuses the ClickHouse `app` account; diagnoses go to a new ntfy topic; the extra numeric state fields and pod-wide TCP 443 egress for Stage 2a are approved. The pilot incident class, the thresholds and the model remain open. No Secret, topic or workload was created.
- Pilot failure (7 October 2026): the operator chose a planted, caught failure in `hello-ts` instead of the service-name fallback. Draft PR `samclement/hello-ts#11` adds `GET /repeat`; locally `npm run check`, `npm run build` and `npm test` (2 tests) passed, `times=3` returned 200 and `times=-1` returned 500 with one `error` log line of type `RangeError`. Not merged, not deployed. Rows without a service name in app namespaces are Kubernetes events (`k8s.event.*` attributes), not app output.

### Incident review Stage 2a offline tasks (7 October 2026)

- Pilot failure live: `samclement/hello-ts#11` was merged and image `35-54d7918` rolled out to `hello-ts-staging`. Through a port-forward, `/repeat?times=3` returned 200 and six requests to `/repeat?times=-1` returned 500. ClickHouse then held six `error` logs with `LogAttributes['err.type']` `RangeError` and six server spans with `StatusCode` `Error` and status 500 for the namespace. Production was not promoted.
- Commits `7756e54` to `194275f` deliver tasks 1 to 7 of plan section 14: the allowlist and loader, reviewer state with a window-free fingerprint, the collector and ClickHouse HTTP adapter, the decide step, the `incident-review-collect` and `incident-review-decide` commands with a whole-pipeline `make incident-review-dry-run`, the worker image, and the heartbeat's watched-jobs table. `make check` passed before each commit (520 tests at the last) and hosted Validate passed on `194275f`, including the new job that builds and smoke-tests the worker image.
- Collector against live data, read-only: with the ClickHouse `app` account over a port-forward to port 8123, one sweep of the hour containing the induced failure returned `fired` with counts error-logs 6, error-spans 6, unexpected-service 0 and 336 metric points, and a 7.4 KB bundle of 6 log and 6 span records holding only the approved fields. A wrong password, a 500-row result and an `INSERT` each failed closed as `query`. No state was written and no model, ntfy or GitHub call was made.
- Worker image, local only (`podman`, read-only root, no capabilities, UID 65532): no bundle gave `skipped`, collect-only mode gave `disabled`, a bundle without a key gave `error`; the image has no `kubectl`, `git`, `python3` or `curl`. Codex CLI 0.160.1's help confirms every flag the wrapper uses. `codex sandbox` fails in that container (`bwrap: Can't mount proc`), so model-requested commands cannot run there. The image is not published and no provider request has been made.
- Heartbeat: `make notifications-heartbeat ARGS=--dry-run` reported the notification checker fresh with the new code; the host timer was not reinstalled.
- Console image `src-9bca39997a6d05a4` deployed by the publish workflow; `make flux-reconcile` passed. `make verify-platform` failed on one unrelated check: the newest SQLite backups for `test-3` staging and prod are 49 hours old, because the installed `swhurl-backup-mongodb.service` has only `ExecStart=/usr/bin/make backup-mongodb` while the template also runs `make backup-sqlite`. `make host-backup` (operator, `sudo`) reinstalls it.
- Not exercised: the reviewer in the cluster, the egress NetworkPolicy, a real model call, a diagnosis notification, the Codex output schema against the provider, and the ClickStack link template.

### Incident reviewer deployed, collect-only (8 October 2026)

- Operator decisions: model `gpt-6-luna`, thresholds as proposed, the three Secret names, and publishing the worker image as `ghcr.io/samclement/swhurl-incident-review-worker`. `incident-review-clickhouse` (copy of the `app` password) and `incident-review-ntfy` (new random topic) were created without printing values; `incident-review-openai` holds the `REPLACE_ME` placeholder, so `make check-secrets` reports one error until the operator sets the key. No OpenAI project exists yet and no provider request has been made.
- Commit `b0d96ac` passed `make check` (537 tests) and hosted Validate. Both publish workflows then ran: the worker image was published (`src-4e5792f7af1c810f`) and commits `d5d436e` and `ce7b526` pinned the reviewer's console and worker images automatically. `make flux-reconcile` passed with `platform-incident-review` Ready; the namespace held the suspended CronJob, the state ConfigMap, three Secrets, the NetworkPolicy and the ServiceAccount.
- A manual Job from the suspended CronJob completed in 22 seconds: `collect` reported `quiet` with one finding (1,260 metric points), `analyse` reported `skipped`, `decide` reported `quiet` and saved state (four baselines, no incidents, no spend, nothing pending). The pod spec showed the token mounted in `collect` and `main` only, the OpenAI Secret in `analyse` only, and each `envFrom` Secret in one container.
- Egress policy, from throwaway pods in `incident-review` (deleted afterwards): with the reviewer's labels and after 20 seconds, ClickHouse 8123, `api.openai.com:443` and the Kubernetes Service were reachable, and ClickHouse 9000, HyperDX 3000, `hello-ts` staging 8080 and `1.1.1.1:80` were blocked; an unlabelled control pod reached all of them. A connection made in the first second of the labelled pod's life reached ClickHouse 9000, so enforcement starts a few seconds after pod start. In the same locked-down pod `codex sandbox` failed at once (`error building bubblewrap command: Read-only file system`).
- `make verify-platform` passed after the operator refreshed the SQLite backups. The installed `swhurl-backup-mongodb.service` still has a single `ExecStart` (`make backup-mongodb`), so tonight's timer will not back up SQLite unless `make host-backup` reinstalls the unit.
- Not exercised: a fired finding inside the cluster, any model call, a diagnosis or failure notification, and the heartbeat watching the reviewer.
- Task 8 closed (8 October 2026): the operator created a dedicated OpenAI project and reported a $20 hard limit and API data not used for training (not independently checked), set the key, and subscribed to the diagnoses topic. Commit `b046434` carries the encrypted key; `make check-secrets` reported 0 errors and the cluster Secret `incident-review-openai` matched Git by hash. The key has not been used: the reviewer is in collect-only mode.
- Commits `169b1b2` and `d8500d6` unsuspended the CronJob in collect-only mode, added `make incident-review-status` and `make incident-review-bundle`, the reviewer's row in the heartbeat and its `verify-platform` check. On unsuspend the controller ran the missed 02:17 schedule at once; the Job completed `quiet` in 8 seconds. `make verify-platform` passed with `incident reviewer succeeded in the last 130 minutes`, and `make notifications-heartbeat ARGS=--dry-run` reported both watched jobs fresh.
- Privacy review (8 October 2026): the operator previewed the bundle for the hour of 7 October 02:00 UTC with `make incident-review-bundle ARGS="--hours-ago 23"` (6 log and 6 span records, 7.2 KB) and signed off its fields. Commits `00121f3` and `ba2d8ce` made the preview say which hours it can show and describe findings in plain words.
- Fired path in the cluster (8 October 2026, 03:17 UTC, scheduled run, image `src-3796409455f1a3bf`): after seven induced requests to `/repeat?times=-1` at about 02:20 UTC, `collect` reported `fired` with three findings and wrote a bundle, `analyse` reported `disabled`, and `decide` reported `collect-only` in an 8-second Job. State afterwards: error logs and error spans counted 7 for the hour, 1,260 metric points, no incident recorded, no spend, nothing pending; no model call and no message. Not yet seen: the same failure firing on a second consecutive sweep (the gate asks for two), a diagnosis, a failure message, or the heartbeat's stale alert for the reviewer.

### Incident review redesign (9 October 2026)

- Operator decisions: replace the model-analysis pipeline with design B (the reviewer opens one GitHub issue per distinct failure in the app's repository; a coding agent in GitHub proposes the fix), and publish only minimal evidence in those issues because app repositories are public (exception type, stack frame lines, counts, image tag and a sign-in-gated HyperDX link; never log message text or request paths). Plan section 14 was rewritten for it.
- Nothing changed in the cluster: the collect-only CronJob from 8 October keeps running until the plan's task 6. Checked the same day: `samclement/hello-ts` is public with issues enabled and `main` unprotected.
- Not exercised: every part of design B (issue writing, the `restarts` signal, the GitHub token, any agent). The model path of the earlier design was never enabled in the cluster.


### Private app repositories: decision and plan (9 October 2026)

- Operator decisions, later the same day: incident issues carry full evidence (stack trace, log message, request path), so app repositories and images become private first. The node pulls through a host `registries.yaml` (`make host-registry`), Flux scans with one `ghcr-pull` Secret in `flux-system`, and the credential is a classic `read:packages` token. `swhurl-platform`, the stack templates and the console image stay public. Plan section 4 holds the task list (stage A, then B); section 14 was amended and starts after it.
- Checked, read-only: every `swhurl-*` repository is public; `/etc/rancher/k3s/registries.yaml` does not exist; k3s is `v1.34.4+k3s1`; app units have no SOPS decryption or substitution; the console's `GITHUB_TOKEN` (this repository only) is what `app-new --from-repo` would use for a private `swhurl.yaml`.
- Nothing changed in the cluster or on GitHub. Not checked: the operator's GitHub plan, whether a package stays public when its repository goes private, and whether GHCR still refuses fine-grained tokens (plan tasks P0, P1 and P2).

### Incident reviewer rollback, pause (9 October 2026)

- Commit `82b9a8f` suspended the collect-only CronJob and removed the incident reviewer from the host heartbeat's watched jobs. The operator ran `make check`, committed and pushed the change, then reported that `make flux-reconcile` and `make verify-platform` passed. A live read returned `true` for `incident-review/incident-review`'s `spec.suspend`.
- The operator reported `make app-status APP=hello-ts ENV=staging` healthy: its desired and applied revisions matched, its deployment was 1/1 ready, and its signed-in route and TLS were ready. The reviewer resources and credentials still exist; no issue writer or private repository change has been deployed.

### Incident reviewer rollback, resource prune (9 October 2026)

- Commit `77f3b3b` removed the reviewer manifests and tooling and emptied its Flux unit. The operator ran `make check` before committing, then reported that `make flux-reconcile`, `make verify-platform`, and `make app-status APP=hello-ts ENV=staging` passed.
- Read-only cluster queries returned no reviewer HelmRelease, CronJob, state ConfigMap, three Secrets, NetworkPolicy, namespaced Role or RoleBinding, or cluster Role or RoleBinding. The `platform-incident-review` Flux inventory was empty. The empty Flux unit and `incident-review` namespace remained for separate cleanup.

### Incident reviewer rollback, empty unit removal (9 October 2026)

- Commit `b6debf6` removed the empty `platform-incident-review` Flux unit. The operator reported that `make flux-reconcile`, `make verify-platform`, and `make app-status APP=hello-ts ENV=staging` passed after the push.
- A read-only query returned no `flux-system/platform-incident-review` Kustomization; `kubectl get namespace incident-review -o name` returned `namespace/incident-review`. Namespace deletion, provider key revocation, worker package deletion and ntfy subscription removal remain separate decisions.

## Image webhook (9 October 2026)

Commit `c7f2bf5` added the `app-images` Receiver, its token, `make app-hooks`, the verify check, and set the scan and automation intervals to `1h`.

- `make flux-reconcile` passed; the Receiver is Ready and all four `ImageRepository` and `ImageUpdateAutomation` objects show `interval: 1h`. `make app-hooks` created the webhook on `hello-ts`, `test-2`, `test-3` and `test-4`; each ping returned 200.
- Live test: a one-line README push to `samclement/hello-ts` (`6ec5f63`, run 36), times in UTC:

  | Time | Event |
  | --- | --- |
  | 14:36:41 | push to the app repository |
  | 14:37:35.6 and 14:37:36.8 | GitHub delivered `registry_package` and `package` (published); both returned 200 |
  | 14:37:37 | `ImageRepository` scan; `ImagePolicy` picked `36-6ec5f63` |
  | 14:37:38 | `fluxcdbot` committed the pin (`59058dd`) |
  | 14:38:21 | new pod created; Ready at 14:38:26 |

  From published image to the pin commit took about 3 seconds with both intervals at one hour, so the scan, the policy and the automation all ran from the event. The 43 seconds between the pin and the pod were the app unit waiting behind the console image deploy (`2604f98`, 14:37:17) that this change's own publish run pushed 21 seconds earlier.
- `make verify-platform` passed with four `[OK]` lines under Image Webhooks; `make app-status APP=hello-ts ENV=staging` showed `36-6ec5f63` desired and running.
- Not exercised: the webhook created by `make app-repo` and by the console's **Start a new app** on a new repository (offline tests only; the console path also needs the Webhooks permission on `APP_REPOS_TOKEN`), and a token rotation followed by `make app-hooks`.

## Platform-generated apps only, phases A to C (9 October 2026)

Plan section 0, item 10. Commits `13c761c` (console and generator) and `2cbdd9f` (tests' own sample instance).

- Console image `src-79e05525c678bf77` rolled out. From inside the pod, `GET /new` and `GET /new?preset=swhurl-web` returned the **Start a new app** form with no existing-image text, and `POST /new` returned 405. From outside, `http://console.homelab.swhurl.com/new` returned 301 to https and https returned 302 to Google sign-in.
- In this checkout `make app-new NAME=zzz ARGS="--env staging --image docker.io/library/nginx:1.27 --kind worker"` and the same name with `--from-repo samclement/hello-ts` and its image were both refused with "--from-repo samclement/zzz is required"; nothing was written.
- `make verify-platform` passed after the rollout.
- With `apps/hello` and its two unit files moved aside, `make test`, `make check-repo` and `make check-apps` passed; the tree was restored.
- Not exercised: a new app through the console or `make app-repo` after this change (no repository was created), and a signed-in browser view of the new page.

## Platform-generated apps only, phase D: hello retired (9 October 2026)

Commit `131818a`, after the operator's "yes, retire hello".

- `make app-remove` for `hello/prod` and `hello/staging`, pushed; `make flux-reconcile` passed. Namespaces `hello-staging` and `hello-prod` and units `app-hello-staging` and `app-hello-prod` are gone (neither had a volume); `hello.homelab.swhurl.com` and `staging-hello.homelab.swhurl.com` no longer answer; `hello-ts.homelab.swhurl.com` still returns 302 to sign-in.
- The node collector restarted at 16:34:54 UTC with the nginx parsers removed and logged no errors; `make check-otel` passed its log fixtures through the real collector.
- `make check-apps` passed for the 10 remaining instances with the new `platform-image` rule; `make verify-platform` passed (one expected warning until the publish run deploys the console image built from this commit); `make app-status APP=hello-ts ENV=staging` showed "running: matches desired".
- Not exercised: the `platform-image` rule refusing a real hand-committed instance in CI or the console's merge gate (unit tests only).

### Incident reviewer namespace removed and existing-image wording cleaned (9 October 2026)

Commit `048dabf`, after the operator's "Remove reviewer namespace".

- Before removal, `incident-review` held only the default `kube-root-ca.crt` ConfigMap and `default` ServiceAccount. The commit removed it from `infra/base/namespaces.yaml`; `make flux-reconcile` passed and `kubectl get ns incident-review` returned NotFound.
- A repository scan found no other reviewer manifest, Secret, workflow, ClickStack, OpenTelemetry or certificate configuration. Docs and `app-new` messages no longer point at the removed **Deploy an existing image** route; the throwaway live tests remain the one place nginx and BusyBox images are deployed (operator decision).
- `make check` passed before the commit; `make verify-platform` passed (63 OK, one expected warning until the publish run deploys the console image built from this commit).
- Not done (operator's): revoking the unused OpenAI key and project, deleting the `swhurl-incident-review-worker` GHCR package and the diagnoses ntfy subscription.

## Dashboards deleted with their app (9 October 2026)

`6f49dfe`, image pin `b0dfdb8` (`src-41a13ff3969a30e0`): the `console-dashboards` job deletes a tagged dashboard named exactly `App: <app>` once the app has no HelmRelease on the cluster ([rules](apps.md#dashboards)).

- `make check` passed (469 tests); GitHub Validate and Publish succeeded; all Flux units Ready; `make verify-platform` passed with the new image running.
- Before the change, a Git dry run listed two orphans, `App: swhurl-try-6` and `App: swhurl-try-8`. After the new image ran, both were gone and `DRY_RUN=true make clickstack-dashboards` listed only the four apps as up to date. The deleting run's own log was not captured (the CronJob keeps one job).
- Probe through HyperDX's API with three empty dashboards: `App: swhurl-try-prune` (tagged) was deleted by the next scheduled runs within 100 seconds; `App: test-2 (copy)` (tagged) stayed, with `[INFO] left App: test-2 (copy): tagged swhurl-app but not named for an app` in the job log; `App: swhurl-try-keep` (untagged) stayed. The two survivors were then deleted by id. The four app dashboards were untouched throughout.
- Offline only (`FakeRunner`): removing one environment updates without deleting; no app release found deletes nothing; dry run writes nothing.
- Not exercised: a real `make app-remove` or console **Uninstall** followed by the automatic deletion; removing the last app on the cluster.

## ClickStack ntfy destination (10 October 2026)

Commits `ff80eb5` and `34583dd` added `make clickstack-ntfy-webhook` and its HyperDX JSON template. The `ntfy: failures` Generic webhook takes the topic from the live `console/notification-ntfy` Secret; no topic value is in Git or command output.

- `make check` passed before each commit (473 tests), as did the bash syntax and CI dry runs. A live `DRY_RUN=true` reported that it would create the webhook. The real command created it, updated the template after the ClickStack test exposed a Handlebars closing-brace parse error, and then reported it up to date on a repeat run.
- HyperDX's own Test Webhook endpoint returned 200 with the saved destination and template. Its `ClickStack: Test Webhook from HyperDX` message was read back from the failures ntfy topic. The MongoDB counts are one `ntfy: failures` webhook and zero alert rules, so no query will alert until one is saved and selects this destination.
- The console publish succeeded and pinned image `src-ec7ad4531097a128` in `cf9a339`. `make flux-reconcile` found every unit Ready at that revision. `make verify-platform` passed with the current console image, and `make app-status APP=hello-ts ENV=staging` showed matching desired/applied revision, 1/1 Ready and valid TLS.
- Not exercised: a real alert rule firing and recovering, or a signed-in browser view of the webhook selector.

## Team platform T0: call identity and network policy proofs (10 October 2026)

Two throwaway live tests for [plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), run at `12a86b5`. Neither changes an existing namespace; both left nothing behind (no test namespaces afterwards).

- `make live-test-network-policy` passed (8 checks). Before the policy a pod in another namespace reached the app and Traefik served `https://network-policy-test.homelab.swhurl.com` on its default certificate. With a policy selecting only the app's pods and admitting the Traefik pods on 8080: the other namespace was blocked and stayed blocked after 20 seconds, Traefik still returned 200, the app stayed Ready, and an unselected pod on 8089 in the same namespace stayed reachable. Deleting the policy let the other namespace in again. k3s enforces NetworkPolicies on app pods.
- `make live-test-call-identity` passed (8 checks, about 10 minutes). A callee with no API token accepted a caller's 600-second service-account token for audience `callee`, checking the signature against the cluster's public keys mounted as a ConfigMap; the token named `system:serviceaccount:call-identity-caller:caller`; the Kubernetes API answered 401 to it; a token for another audience and a request without a token were refused; the kubelet replaced the token file before expiry and the new token was accepted.
- First attempt, failed and changed: the test bound `system:service-account-issuer-discovery` to `system:unauthenticated` so the callee could fetch `/openid/v1/jwks` itself. The API server answered 401 with and without the binding: it refuses anonymous requests. The test's temporary ClusterRoleBinding was removed by its cleanup, and the design now hands the public keys to each app as a file (plan T2.1).
- Not exercised: a real HTTP-01 certificate issuance under a policy (an unselected pod on 8089 stood in for the solver); a same-namespace caller; rotation of the cluster's signing key.

## Team platform T1: teams and isolation (11 October 2026)

[Plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), task T1, verified at `3daf729`. `make check` passed before each commit (489 tests; `make check-apps` passes for 10 instances).

- **First instance, alone** (`e351e2c`): `test-4/staging` got the team label, quota and NetworkPolicy. A request from the Traefik pod to the app pod's `/healthz` answered `{"ok":true}`; the same request from a pod in `hello-ts-staging` timed out; that pod still reached `test-3-staging`, which had no policy yet (the control). `https://staging-test-4.homelab.swhurl.com` still redirected to Google sign-in and `make app-status` showed 1/1 Ready.
- **All seven instances** (`57f2a96`): `hello-ts`, `test-2`, `test-3` (staging and prod) and `test-4/staging` each have `resourcequota/<app>` and `networkpolicy/<app>`. For every one, the Traefik pod got `{"ok":true}` from the app pod and a pod in another namespace was blocked. A pod reaching its own address is not blocked, so `hello-ts-staging` was tested from the `hello-ts-prod` pod.
- **`make verify-platform`** passed with the new section: `7 app namespace(s) have a registered team, the platform quota and a NetworkPolicy`. Its first version flagged `test-1-staging` and `swhurl-try-6-staging`/`-prod`, namespaces kept for their data after their apps were removed; it now checks only instances that exist in Git (`eaca531`).
- **Telemetry** (`3daf729`): after the node collector restarted, logs and traces from `hello-ts-staging` and `test-4-staging` carried `swhurl.team = platform` in ClickHouse (`otel_logs`, `otel_traces`; three requests each).
- **Console** (`42c9478`, image `src-569919c48c77e1e3`): `kubectl auth can-i get namespaces` as `console/console` answered yes; `make app-status APP=hello-ts ENV=staging` prints `Team       platform`.
- `make live-test-app-template` passed (13 checks) with fixtures that now carry a quota and a NetworkPolicy, and removed them.
- Not exercised: the console's Team select and the team on an app page in a signed-in browser (unit-tested only); a new app created with a team other than `platform`; `make app-scale` refused by the quota on a real instance (unit-tested); a certificate issued for a new host under the policy (existing certificates were already issued; T0 used a stand-in).

## Team platform T2: calls and discovery (11 October 2026)

[Plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), task T2, verified at `a2867b7`. `make check` passed before each commit (497 tests; `make check-apps` passes for 13 instances). Both template repositories' Template workflows passed on the commits pinned in `STACK_REVISIONS` (`ea294aa` TypeScript, `e7dd18e` Kotlin; four combinations each).

- **Existing apps** (`19f6ac3`): all seven restarted once with `SWHURL_APP`, `SWHURL_ENV`, `SWHURL_AUTH_ISSUER` and `SWHURL_AUTH_KEYS`, and came back 1/1 Ready. `make verify-platform` passed, with the new "Call identity" section: `apps/signing-keys.json` holds the cluster's one signing key and the issuer matches.
- **Three throwaway apps**, each created with `make app-repo` and `make app-new`: `swhurl-try-10` (TypeScript, SQLite, team payments), `swhurl-try-11` (TypeScript, team insights, created with `--calls swhurl-try-10`) and `swhurl-try-12` (Kotlin, team insights). `make app-calls` then added try-12 → try-10 and try-11 → try-12.
- **A declared call works** (entered at the caller's example route from the Traefik pod, as a routed request arrives): try-11 → try-10 returned 200 with the callee reporting `caller: {type: app, id: swhurl-try-11}`. Across stacks: try-12 (Kotlin) → try-10 (TypeScript) and try-11 (TypeScript) → try-12 (Kotlin) both returned 200 with the right caller.
- **Undeclared and bad callers are refused at both layers.** Network: a pod of `hello-ts-staging` could not connect to try-10. App (requests sent from the Traefik pod, which the network admits, with real tokens minted by `kubectl create token` and never printed): a malformed token, a token for another audience, and a correctly addressed token from an app not on the allowed list each got 401 from try-10; the Kotlin app answered 401 to a malformed token and to a token from an app it does not allow. A correct token got 200; a request with no token got 200 as `anonymous`. An undeclared call from try-12 to try-11 failed in the caller: it has no address for it.
- **One trace, two apps, two teams** (ClickHouse): trace `879be7a3…` has try-11's server and client spans (`swhurl.team = insights`) and try-10's server span (`payments`, `caller.type = app`, `caller.id = swhurl-try-11`); both apps' log lines carry the trace and the caller. try-10 logged each refusal with its reason (`malformed token`, `token is for another app`, `hello-ts is not allowed to call swhurl-try-10`). The Kotlin caller's trace `78fa9057…` likewise spans try-12 and try-10.
- **One field name for both stacks** (`a2867b7`): logback writes the caller inside `mdc`; after the collector change, lines from all three apps carry `caller.type` and `caller.id`.
- **A certificate issued under a NetworkPolicy:** `swhurl-try-10-tls` became Ready about 30 seconds after the instance was created (ACME order `valid`), the real case T0 and T1 left unexercised.
- **Backup under a quota:** `make backup-sqlite` backed up try-10's database (its helper pod runs in the quota-limited namespace); `make verify-platform` then passed.
- Not exercised: the console's **Calls** form and a console-created app with `calls:` in its `swhurl.yaml` (unit-tested; needs a signed-in browser); a first promotion of an app with calls on the live cluster (unit-tested); `make app-remove` refused for a called app on the live tree (unit-tested); `make platform-signing-keys` after a real key change; the kubelet's token replacement inside a real app over more than ten minutes (proven for a plain pod in T0). `swhurl-try-12` runs the Kotlin template one commit before its log-message fix, so its "request handled" lines show `{}` placeholders.

## Team platform T3: Services page (11 October 2026)

[Plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), task T3, verified at `e88387d` with console image `src-2b7311f62c1333e9`. `make check` passed at `4d8baaf` (500 tests).

- **Deployed console, read through a port-forward** (so with its own service account): `/services` answered 401 without an identity header and 200 with one. It showed `swhurl-try-10` as team payments, called by `swhurl-try-11` and `swhurl-try-12`; `swhurl-try-11` as team insights calling both; `hello-ts` as team platform in staging and prod; each web instance with its address inside the cluster.
- **Layout** checked in headless Chromium against the console run locally with `--dev` on the live cluster, with the **Call this from my app** panel closed and open.
- **Refusals** (unit-tested): a console change the tooling refuses fails its job with the command's own message and opens no pull request, for an unknown callee, removing a called app and a scale beyond the quota.
- `make verify-platform` passed with the console image built from the current tooling.
- Mistake corrected: `db1c886` was pushed with a failing lint step (unsorted imports; the tests had passed). `4d8baaf` fixed it eight minutes later; CI on `db1c886` failed and on `4d8baaf` passed.
- Not exercised: the page in a signed-in browser through Traefik and oauth2-proxy; an app with `provides.api` (no deployed app declares one; the link is unit-tested).

## Team platform T4: events (11 October 2026)

[Plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), task T4, verified at `cf1ccc4`. `make check` passed before each commit (506 tests; `make check-apps` passes for 14 instances). Both template repositories' Template workflows passed on the pinned commits (`086161f` TypeScript, `81f7d8b` Kotlin).

- **The broker** (`1e714ac`): `platform-nats` became Ready in under a minute: `nats-0` 2/2 with JetStream (1 GB store on a 2Gi volume) and `nats-controller` 1/1. The controller signed in with its nkey, which also proves the pure-Python key encoding against a real server.
- **Declared through Git:** `make app-events` gave `swhurl-try-10` `--publish visited` and a new worker, `swhurl-try-13` (team payments), `--subscribe swhurl-try-10.visited`. After the push the controller created stream `staging-swhurl-try-10` and consumer `swhurl-try-13_visited` (both Ready), and NATS ran with three users.
- **Publish and receive:** a request to try-10 published `swhurl-try-10.visited` and try-13 logged `event received` with the same event id and the publisher's trace id. An event published while try-13 was down was delivered when it came back.
- **One trace through the broker** (ClickHouse): trace `4c514e0a…` has try-10's server span, its producer span `publish swhurl-try-10.visited` and try-13's consumer span `process swhurl-try-10.visited`.
- **Across stacks:** after `swhurl-try-12` (Kotlin) was updated from the template and given `--publish visited`, a request to it produced trace `c32536a2…`: its server and producer spans (team insights) and try-13's consumer span (team payments).
- **Permissions hold.** From inside try-13's pod with its own key, NATS refused: publishing try-10's event, publishing a production subject, reading a consumer it did not declare, and the JetStream API. Reading its own consumer was allowed. `make app-events` refused a subscription to an event nobody publishes.
- **Start-up race, found and fixed:** try-13 first started seconds before NATS had loaded its user, was refused ("Authorization Violation") and, with the first helper, never tried again. The helpers now retry every five seconds. Reproduced on purpose by removing and re-adding the subscription (`3247dad`, `418a502`): twelve refused tries over about a minute, then delivery. The delay is the kubelet refreshing NATS's mounted configuration.
- **Health and logs:** `make verify-platform` passed with its Events section (NATS running, controller running, declared streams and consumers exist). Logs from `nats-0` and the controller are in ClickStack under namespace `messaging`. `make check-secrets` passed for the four new Secrets.
- Not exercised: a Kotlin app subscribing on the live cluster (unit-tested and compiled; only Kotlin publishing was run live); events in production, and that staging cannot read production (no production instance declares events; the permission is by subject name, as tested for the `prod.` publish); a redelivery after a handler throws; a stream reaching its size or age limit; the controller restoring a stream deleted by hand; replacing a key; a NATS restart or data loss; an upgrade of either chart.

## Team platform T5: scenario and documentation (11 October 2026)

[Plan section 15](plan.md#15-team-platform--delivered-10-to-11-october-2026), task T5, on the cluster as of `cf61a4e`.

- **`make live-test-team-scenario CALLER=swhurl-try-11 CALLEE=swhurl-try-10 SUBSCRIBER=swhurl-try-13`** passed (8 checks). One request to try-11's `/call/swhurl-try-10`, sent from the Traefik pod with a trace id the test chose, returned 200. ClickStack then held one trace (`b2278d68…`, 5 spans) with spans from all three apps: try-10's server span named its caller (`app swhurl-try-11`), try-10's producer span and try-13's consumer span for `swhurl-try-10.visited` were in it, each app's spans carried its team (insights, payments, payments), and try-10's log line for the request named the caller.
- **With the Kotlin app as caller** (`CALLER=swhurl-try-12`) it passed the same 8 checks (trace `2ddf73aa…`).
- **It stops on bad input:** an unlinked pair (`CALLER=swhurl-try-10 CALLEE=swhurl-try-11`) exited 1 before sending anything, naming the `make app-calls` command that would link them; no names exited 1 with the usage.
- **Through the browser** (operator, signed in): opening `https://staging-swhurl-try-10.homelab.swhurl.com/` published `swhurl-try-10.visited` and try-13 logged `event received` for it, twice (the page and a second browser request).
- **Documentation:** the design brief's overview is now [architecture](architecture.md#how-apps-work-together), its limits are in [apps](apps.md#limits), and the brief is deleted. A block my T4 edit had duplicated in `docs/plan.md` (the recovery-drill tasks and section 14, repeated inside section 15 in `cf61a4e`) was removed after checking it was an exact copy of text that remains.
- Not exercised: the scenario in production (no production instance has calls or events); the trace viewed in HyperDX (operator); removal of the throwaway apps.

## Tooling vocabulary and console restructure (11 October 2026)

Verified at `77b4d01` with the console image the publish run built from it.

- **Tooling refactor** (`515559c`, `d4c7b40`, `ec7d549`, `4084b8f`): one reader for an instance's HelmRelease (`helmrelease.py`); `env` means an environment and a container's settings are variables; commands are verbs and policy rules `check_*`; `derive.py` and `calling.py` split out. `make check` passed before each commit (509 tests), `make app-sync` reported nothing to rewrite, so no generated file changed, and `make verify-platform` passed afterwards.
- **Console** (`77b4d01`; 513 tests): the Services tab is gone and `/services` redirects to the map. Through a port-forward to the deployed console (its own service account): `/apps`, `/apps?view=map`, `/apps?team=payments` and two app pages answered 200 with an identity and 401 without; the map drew five lines for the three calls and two event subscriptions among the throwaway apps; `swhurl-try-10/staging` showed its address, "Called by swhurl-try-11, swhurl-try-12", "Publishes swhurl-try-10.visited" and "Its subscribers swhurl-try-13". Layout checked in headless Chromium against the console run locally on the live cluster (list, map, app page).
- Not exercised: the pages in a signed-in browser through Traefik; the **Change events** form opening a real pull request (the route and its arguments are unit-tested); whether the **Logs and traces** link's search parameters select the app in HyperDX.

## New app connections and Teams page (11 October 2026)

Verified at `d6b846a` with the console image built from it; `make check` passed before each commit (525 tests) and `make verify-platform` afterwards.

- **New app form** (`6e100f4`): through a port-forward to the deployed console, the form offered the seven staging web apps to call and the two published events (`swhurl-try-10.visited`, `swhurl-try-12.visited`), the three registered teams, and the explanation of what a team is.
- **Teams** (`d6b846a`): the deployed `/teams` page answered 401 without an identity and, with one, listed `platform` (default) with `hello-ts`, `test-2`, `test-3` and `test-4`, `payments` with `swhurl-try-10` and `swhurl-try-13`, and `insights` with `swhurl-try-11` and `swhurl-try-12`, each with its description from `apps/teams.yaml`. It showed no unregistered apps, three edit forms and two delete forms (none for the default team).
- A local run without a GitHub token first flagged `payments` and `insights` as unregistered, because the registry could not be read; the page now says the registry is unreadable and raises no alarm (tested).
- Not exercised: any team change or new app with connections as a real pull request from the console (the commands and the routes' arguments are unit-tested; `make team-add`, `team-edit` and `team-remove` have not been run on the real tree); either page in a signed-in browser.

## Console look and interaction (11 October 2026)

At `dea9df3` (console image `src-8c80dbfd3496193e`, deployed by the publish workflow in `c30b328`): Validate and Publish console image passed; `make verify-platform` passed. Through a port-forward to the deployed console, `/`, `/apps`, the map, `/teams`, `/platform`, `/new`, `/activity`, `/static/console.css`, `/static/htmx.min.js` and a font returned 200 with an identity header and 401 without; `http://console.homelab.swhurl.com/` redirected to https and https redirected to Google sign-in, also for `/static/console.css`.

Before the push, a local `console --dev` against the live cluster was driven in headless Chromium (Playwright 1.58): the three IBM Plex faces loaded from `/static`; **Suspend** on `/units/platform-nats` opened the dialog with the unit's name, and Cancel and Esc sent no request; the team filter on Apps swapped the list without a page load; the Apps page re-read itself after 30 seconds; app, New app, Teams and Platform pages had no horizontal scroll at 390 px; light and dark were both read from screenshots.

The deploy made the console answer "no available server" for 15 seconds (old pod stopped 12:29:52 UTC, new pod Ready 12:30:07): one replica with the chart's default `Recreate` strategy.

Not exercised: the dialog's **Continue** path, any change form (the local console had no GitHub token), and the pages in a signed-in browser on the real host.

## Console list pages (11 October 2026)

At `6409ea0` (console image `src-f74903fd63b68621`, pinned by the publish workflow in `9f398fb`; steps in `d995913`, `57ac0a5`, `2db6790`, `1c75879`, `6409ea0`): Validate and Publish console image passed; `make flux-reconcile` and `make verify-platform` passed and the console Deployment rolled out on that digest. Through a port-forward to the deployed console with an identity header, `/`, `/apps`, `/teams`, `/platform` and `/activity` returned 200 and carried the new markup: **About this page** on each, the Promotion column on Apps, eight in-row team forms on Teams (replaced by cards later the same day, below), four layer groups in one units table "all at `9f398fb`" on Platform. `http://console.homelab.swhurl.com/apps` redirected to https and https to Google sign-in.

Before the pushes, a local `console --dev` against the live cluster was driven in headless Chromium (Playwright): on Platform, **Suspend** on `platform-nats` opened the dialog naming the unit and Cancel left the row unchanged; **Reconcile** on the same row answered in the row ("reconcile started · job #1") without leaving `/platform`, the page read itself again 10 seconds later with the units section still open, and the audit log recorded the job as succeeded; on Teams, opening Delete closed Edit (one form at a time). Apps showed 8 apps in about 330 px of rows (840 px before), and while a push was reconciling showed the Updating rows with their reason and no button. Apps and Teams were read at 500 px.

Found while reviewing and fixed in `2db6790`: Platform once listed a unit as failing ("Reconciliation in progress") beside a units summary saying all healthy, because the checks and the units list read the cluster a moment apart; what needs attention now comes from the units read alone (tested).

**Teams redesigned the same day** (`27d4383`, console image `src-36d9e5e2df992789`, pinned in `5f5602d`), after the operator found the rows cramped and the actions unclear: one card per team with its apps as a table (language, staging, prod), one **Edit** instead of Edit and Rename. Validate and Publish console image passed; `make flux-reconcile` and `make verify-platform` passed. Through a port-forward to the deployed console, `/teams` returned 200 with three cards (platform, payments, insights), eight language pills read from the apps' own repositories (seven TypeScript, one Kotlin) and three Edit forms; the first read took 1.4 s and the next 0.26 s (languages kept). In headless Chromium against a local `console --dev`: Edit on `payments` showed the description and the name filled in with `payments`; opening Delete closed Edit and the buttons did not move.

**Rows that open** (`7bce735`, console image `src-c1fa38f454acfb0d`, pinned in `f75df6c`): Apps, the Flux units on Platform and the jobs on Activity became lists whose rows open. Validate and Publish console image passed; `make flux-reconcile` and `make verify-platform` passed. Through a port-forward to the deployed console, `/apps` returned 200 with 8 rows that open, language pills (seven TypeScript, one Kotlin) and promotion labels (two staging ahead, one same image, five staging only); `/platform` returned 27 unit rows that open, 25 with **Reconcile now** (not the two root units); `/activity` and `/teams` returned 200; signed out, https redirected to Google sign-in. In headless Chromium against a local `console --dev` on the live cluster: an Apps row opened to both environments and stayed open when the page was re-read, with no horizontal scroll at 1280 px; on Platform, **Suspend** in the opened `platform-nats` row asked first and Cancel changed nothing, **Reconcile now** answered there ("reconcile started · job #1"), the row was still open after the page re-read itself and its buttons were back; on Activity that job opened to its output ("applied revision main@sha1:a0bb0c94621b…"). The in-row **Reconcile** on Apps and Platform superseded the per-row buttons recorded above.

**Promotion labels** (`05a1955`, console image `src-fb9f21c571bfa4b9`, pinned in `d9b30b1`): Validate, Publish console image, `make flux-reconcile` and `make verify-platform` passed; the deployed `/apps` showed two **Prod behind** (amber), one **In sync** (green) and five **Staging only** (grey), replacing the labels counted above. **Images differ** had no live case (tested offline).

**Dashboard links** (`6445fc8`, console image `src-625591e0005e3979`, pinned in `d6ad64c`): the dashboard job now records each app's HyperDX dashboard id in the `console/app-dashboards` ConfigMap and the console links it. Validate, Publish console image, `make flux-reconcile` and `make verify-platform` passed. Within a minute of the rollout the job logged "recorded 8 dashboard addresses for the console" and the ConfigMap held eight app-to-id entries (field managers `kustomize-controller` and `dashboard-sync`); a further `make flux-reconcile` left all eight in place. `kubectl auth can-i` as `dashboard-sync`: get and patch on `app-dashboards` yes; get `notification-state`, list ConfigMaps and get Secrets no. As `console`: get `app-dashboards` yes; patch it, get `notification-state`, list ConfigMaps and get Secrets no. From inside the HyperDX pod, `/dashboards/<hello-ts id>` returned 200 on the `dashboards/[dashboardId]` route and `/dashboardz/<id>` 404. Through a port-forward to the deployed console, `/apps` and `/teams` each carried eight distinct dashboard links and `/apps/hello-ts/staging` one. Not exercised: opening a link in a signed-in browser, and a new app's link appearing after its first deploy.

**App page** (`7c867fe`, console image `src-58e32e74b46868c2`, pinned in `2181f97`): the app page became a summary and one card per part (Use, Connect, Operate), sharing the card with Teams and the jobs list with Activity. Validate, Publish console image, `make flux-reconcile` and `make verify-platform` passed. Through a port-forward to the deployed console, `/apps/hello-ts/staging`, `/apps/hello-ts/prod` and `/apps/swhurl-try-13/staging` (a worker) returned 200 with the summary, five cards and four change forms each; `/teams` and `/activity` still returned 200. In headless Chromium against a local `console --dev` on the live cluster, on `/apps/test-3/staging`: opening **Scale** closed **Change calls** (one form at a time); **Reconcile** answered in the Operate card ("reconcile started · job #1") without leaving the page, and after the page re-read itself the job was listed under Jobs and opened to its output ("applied revision main@sha1:dfcb7e813deb…"); no horizontal scroll at 420 px. Not exercised: submitting a change form from a card (the forms post the same fields as before, tested), and a failing or suspended app's page on the live cluster.

Not exercised: the pull-request table and **Hold** / **Request auto-merge** on Activity against real open pull requests (rendered from made-up records; `merge_mode` is unit-tested), **Reconcile** and **Resume** in an opened Apps row (the same request as on Platform, which was exercised), a row opening by itself for a failing environment on the live cluster (tested offline), submitting a team form from the cards (the forms post the same fields as before, tested), and everything in a real signed-in browser session.

## One platform ntfy destination (11 October 2026)

Commit `1b5cb75` gave the Flux provider, the checker, the heartbeat and the ClickStack webhook one destination name (`ntfy-platform`, `NTFY_PLATFORM_URL`, `ntfy: platform`) and removed the unused `ntfy-deploys` provider and Secret. The topic is unchanged: the former failures and deploys values already held the same one (compared by hash, never printed).

- `make check` passed (539 tests) and `make check-secrets` reported the provider and checker copies equal. Validate and Publish console image passed; the bot pinned `src-24cb4d5641909040` in `9421e54`.
- After `make flux-reconcile`, `flux-system` holds one Provider (`ntfy-platform`), one ntfy Secret and the `failures` Alert pointing at it. The first checker Job on the new image, `console-notifications-29862194`, posted `console deployed` at 15:14:03 UTC and ntfy answered 200. `make notifications-heartbeat ARGS=--dry-run` reported the checker fresh.
- `make clickstack-ntfy-webhook` created `ntfy: platform`. The old `ntfy: failures` webhook was deleted through the HyperDX API after confirming no alert rule existed; one webhook remains.
- The checker Secret kept `NTFY_FAILURES_URL` and `NTFY_DEPLOYS_URL` until that Job succeeded; the follow-up commit removes them.
- Not exercised: a Flux `failures` Alert delivery through the renamed provider (no failure was induced), a heartbeat stale message, and a ClickStack alert rule firing.

## Notification channels, N1 (11 October 2026)

Commit `cd95356` added [notification channels](services.md#notification-channels): the `platform-notify` unit and `notify` namespace, `make channel-add` and `make channel-remove`, `make team-edit --notify`, the generated routes, the checker's copies to a team's channels and the `verify-platform` check `channels`. The console's channel forms followed in the next commit.

- `make check` passed (549 tests at `cd95356`); Validate and Publish console image passed; the bot pinned `src-7c3b0113aa2eae63` in `f6cbbd5`. After `make flux-reconcile`, `platform-notify` was Ready and `kubectl auth can-i` answered yes for the checker's service account listing Secrets in `notify`, and no in `console`.
- Live delivery (`f50942e`): `make channel-add NAME=payments-try` read a random topic from standard input (never printed), `make team-edit NAME=payments ARGS="--notify payments-try"` routed the team, and a memory-request change on `swhurl-try-13` (team payments) caused a Helm upgrade. The checker logged `Notification delivered: swhurl-try-13/staging deployed` and then the same with `(channel payments-try)`; the message was read back from the throwaway topic at 16:08:04 UTC with its title, normal priority and the app-page link. `make verify-platform` reported one team route matching Git and one channel Secret.
- Clean-up, in the commit that added the console forms: `make team-edit NAME=payments ARGS='--notify ""'` and `make channel-remove NAME=payments-try` removed the route, the Secret and the unit's decryption, and `swhurl-try-13` went back to 32Mi. No channel remains.
- Console forms: a local preview on made-up data showed the channel list, the team's ticked channels, and **New channel** with **Generate** filling the address and showing its subscribe link (headless Chromium screenshots). Offline tests cover that an address reaches only the command's standard input and is absent from job output, the pull request, the commit message and both pages.
- Deployed console (`a17773f`, image `src-3c2dd2497f8d9492` pinned in `2364712`): Validate and Publish passed, `make verify-platform` reported the image current and no channel, and through a port-forward `/teams` showed the Notification channels card with **New channel**, its Generate button and "No channels yet"; signed out, the public address answered 302.
- Not exercised: the channel forms and a team's channel ticks as real pull requests from the deployed console, in a signed-in browser; a channel that cannot be reached (retry, then given up after two hours); a second channel on one team; an unhealthy, recovery or rollback message on a channel (the same code path as `deployed`).

## Notify service, N2 (11 October 2026)

Commits `3bff453` (code), `a155a62` (manifests, the checker's token and URL) and `fa451ec` (fix) deployed the [notify service](services.md#notify-service); the publish run pinned `src-92a6070e1456125d` in both the console's and the service's HelmRelease (`777b35e`).

- `make check` passed (565 tests); Validate and Publish console image passed for each commit. `platform-notify` is Ready with one `notify` pod.
- Found live and fixed: every token was answered 503, because `kubectl create` validates on the client by listing CRDs, which the service's ServiceAccount may not do. `fa451ec` sends the TokenReview with `--validate=false`; the other reads and the outbox write were tried from inside the pod and worked.
- Who may send, through a port-forward with tokens made by `kubectl create token` (never printed): no token, a forged one, the checker's token for the audience `orders` and its API token each got 401; an app's token (`swhurl-try-13`) and the console's, both for the audience `notify`, got 403 and were logged as refused; the checker's token for `notify` got 202 with no channels; an unknown field got 400. From the console pod, the service's address did not answer (NetworkPolicy); only the checker's pods are admitted.
- Delivery (`0a33125`): with a throwaway channel on team payments, a memory change on `swhurl-try-13` produced `swhurl-try-13/staging deployed` on the platform topic, the checker logged its copy as delivered to the notify service, the service logged it accepted for one channel and delivered to `payments-try`, and the message was read back from the throwaway topic at 16:52:05 UTC with its priority and app-page link.
- When copies were first switched on, the checker also offered the service its copies of two `swhurl-try-13` deployments from the previous two hours (the platform topic had them already); no channel existed then, so nothing was delivered late. A team with a channel at that moment would have received them.
- `make verify-platform`: the notify service runs the console's image; the channel checks passed. The throwaway channel, its route and the memory change were then removed again.
- Not exercised: the notify service being down (the checker's retries, `notify service unreachable` and its recovery are unit-tested; inducing it would page the operator), a pod restart with entries in the outbox, a channel that cannot be reached, and a full outbox.

### One channel per team (11 October 2026)

Operator decision: a team has one notification channel. `make team-edit --notify` accepts one or none and `make check-apps` (rule `notify-channels`) refuses a second (`b9054b4`). The console then dropped its list of named channels: each team card has one **Channel** action (set, new address, remove) backed by `make team-channel`, and the New app form marks each team that has a channel. `make check` passed; the reworked card was seen in a local preview on made-up data (headless Chromium), with Generate filling the address. Offline only: no team has a channel at present, and the forms have not been used in a signed-in browser.

## Apps send notifications, N3 (11 October 2026)

Commit `21996f6` gave every instance `SWHURL_NOTIFY_URL` and a token for the audience `notify`, and made the [notify service](services.md#notify-service) accept an app's own token; the stack templates gained `notify()` (TypeScript `565d892`, Kotlin `0604668`, pinned in `e011762`). How to use it: [apps](apps.md#notifications).

- `make check` passed (568 tests, eight template combinations). Both template repositories' Template workflows passed on all four question combinations; the TypeScript helper's tests also ran locally (12 passing) and the Kotlin app built and tested in a local container.
- Rollout: `make app-sync` rewrote the eleven instances, staging and production; after `make flux-reconcile` all 22 HelmReleases were Ready and every app pod Running, each with the token volume and the variable (checked on `hello-ts/prod`).
- A new app, end to end (`385a0b5`): `make app-repo NAME=swhurl-try-14 STACK=typescript` and `make app-new ... --team payments` created an app with nothing notification-specific asked; `make team-channel NAME=payments` gave the team a throwaway channel. `POST /notify` on the app (the template's example route, through a port-forward) answered `{"sent": true}` and the message arrived on the team's topic as `swhurl-try-14/staging: Hello from the example route`; the app's `deployed` message arrived there too.
- Limits: with the app's own token, naming another app or `prod` got 403. Of 31 further calls, 29 were sent and 2 were not: the service answered 429 after 30 in the hour, the helper returned false and logged why, and the topic held exactly 30 of the app's messages.
- The throwaway channel was removed again with `make team-channel NAME=payments ARGS=--remove`. `swhurl-try-14` (repository, package and staging instance) is left for the operator to remove.
- Not exercised: the Kotlin helper on the cluster (its tests and build passed), a worker app sending, and the reworked Teams page forms in a signed-in browser.

## Default app alerts, N4 (11 October 2026)

Commit `f1a7278` gave every app two [default alerts](apps.md#alerts), kept by the dashboard job, and the notify service a `POST /v1/alert` for ClickStack's webhook; the publish run pinned `src-5884d1b541cab5c6` (`72186c1`).

- Spike first, with a throwaway alert and webhook that were deleted again: the HyperDX API created and deleted an alert on a dashboard tile; a webhook's `headers` were not stored; a fired alert sent its name as the title and a body with a `Group:` line naming the namespace, the value and the time range.
- `make check` passed (578 tests). After `make flux-reconcile`, `make clickstack-notify-webhook` created the `swhurl notify` webhook (the secret was never printed), and the next run of the dashboard job created 18 alerts, two for each of the nine apps; the run after reported `9 app(s) have their default alerts` and wrote nothing.
- Fired and recovered: with a throwaway channel on team payments, twelve failed requests to `swhurl-try-14` (`/call/nope`, HTTP 502) produced `swhurl-try-14/staging alert: failed requests or runs` on the team's topic at 18:10:02 UTC, high priority, with `12 meets or exceeds 5`, the time range and a link to the dashboard; `swhurl-try-14/staging recovered: failed requests or runs` followed at 18:15:01 with normal priority. The service logged the alert as accepted from ClickStack for one channel and delivered.
- The throwaway channel was removed afterwards; no team has a channel now, so the 18 alerts deliver to nobody until one is set.
- Not exercised: the `error-logs` preset firing (the same path), a wrong webhook secret from ClickStack itself (unit-tested; the live endpoint was reached only by the real webhook), an alert for a production instance, and alerts being removed with their app.

## Alert follow-ups and the removal of swhurl-try-14 (11 October 2026)

- `swhurl-try-14/staging` was removed with `make app-remove` (`165c4c5`): its namespace was gone within four minutes, and the next run of the dashboard job deleted its dashboard; its two alerts went with it (16 left for eight apps). Its GitHub repository and package remain for the operator to delete.
- Commit `36bb91a` (console image `src-5ba673358030a183`, pinned in `e1a9b7d`): `make app-alerts` and `alerts:` in `swhurl.yaml`, a `verify-platform` warning for each team that owns apps and has no channel, and a dashboard job that fails while the `swhurl notify` webhook is missing. `make check` passed (584 tests); Validate and Publish passed.
- Per-app settings, live: `make app-alerts APP=swhurl-try-13 ARGS="--error-logs 20 --errors none"` wrote the annotation; after the reconcile the job logged `replaced swhurl:swhurl-try-13:error-logs` and `deleted swhurl:swhurl-try-13:errors`, and HyperDX held that alert with threshold 20 (15 alerts in all). `--default` then put it back.
- `make verify-platform` named the teams that own apps and have no channel as warnings and reported the dashboard and alert sync as succeeding.
- Not exercised: the job failing for a missing webhook on the live cluster (unit-tested; deleting the webhook would stop every app's alerts), `alerts:` from a real app repository's `swhurl.yaml`, and the setting surviving a real promotion.
- Alert tags (`9144085`, console image pinned by the publish run): each default alert now carries its app's name as a tag beside `swhurl-app`, and a differing alert is updated in place. A throwaway alert first showed that the HyperDX API stores tags on create and on update. After the reconcile the dashboard job updated the existing alerts, all 16 read back with `['swhurl-app', '<app>']`, and the following run wrote nothing. Not exercised: filtering by the tag in the HyperDX alerts page in a browser.

## Promotion merge gate runs two checks (11 October 2026)

Commit `d7782fe` (console image `src-e188ff509a5edf6b`, pinned in `ccbc8db`) made the [auto-merge gate](console.md#review-and-merge) check a promotion's merge result with `make check-repo` and `make check-apps` only; a new app still gets all of `make check`.

- Why: promoting `test-3` to production at 19:45:17 UTC (`8f23bf8`) reached `main` at 19:46:20 and its `test-3/prod deployed` message at 19:48:05. The gate's merge step took 41 s of that, nearly all of it `make check`; Flux fetched the push in 2 s and Helm finished 21 s later.
- The checker's 19:47:06 pass sent nothing because an unrelated push to `main` (19:46:55) had the `app-test-3-prod` unit waiting on its dependencies between 19:46:59 and 19:47:10, and a "deployed" message needs the unit Ready; the next pass sent it.
- On this host the two checks take 10 s against 89 s for `make check` (585 tests passed). Validate and the publish run passed on `d7782fe`; after `make flux-reconcile`, `make verify-platform` passed with the new console image running.
- Not exercised: a real promotion through the narrowed gate (no staging build was waiting), so the saving on GitHub's runner, estimated at 30 s, is not measured.
- Checker follow-up (`130fefa`, console image `src-a09317bf38d4da41`, pinned in `56a32cf`): a "deployed" message no longer waits for the app's Flux unit, and a held one logs why ([expectations](services.md#notification-expectations)). `make check` passed (587 tests); Validate and the publish run passed; after `make flux-reconcile`, `make verify-platform` passed and the checker's jobs complete on the new image. Not exercised: a deployment finishing while another push to `main` is being applied (unit-tested).
- First real run of both changes: the first promotion of `swhurl-try-10` (PR #53, commit `06ab5c1` at 20:48:02 UTC) reached `main` at 20:49:33, Helm finished the install at 20:50:00 and `swhurl-try-10/prod deployed` was delivered at 20:50:05, 123 s after the commit (168 s for `test-3` earlier). The gate's merge step took 17 s (41 s before). The pull request ran the whole Validate workflow (44 s, against 19 s for an image-only promotion) because a first promotion registers its unit in `clusters/home/kustomization.yaml`; the Auto-merge run started by the label gave up at 20:48:25 ("Validate has not passed") and the one started by Validate's completion merged it. Still not exercised: a later, image-only promotion through the narrowed gate.
- Validate's fast path now covers the unit list ([validation](contributing.md)): a new app or a first promotion also changes `clusters/home/kustomization.yaml`, which used to send its pull request through the whole workflow. In a scratch worktree, a list entry for a missing unit file failed `make check-repo` only, and removing `platform.yaml` from the list passed `check-repo`, `check-apps` and all 587 tests: the jobs the fast path skips never read the list. Not exercised: a new app or first promotion on the fast path (expected Validate time 19 s, from 44 s).
- The Auto-merge run that the label starts now waits for Validate (`265f053`, console image `src-9c8ff365c3479fd2`, pinned in `f084c15`): every 5 s for up to two minutes, where it used to ask once and leave the merge to a second run. `make check` passed (590 tests), Validate and the publish run passed and the new console image is running. Not exercised: a console pull request merged by a run that waited.
- All four changes together: the first promotion of `test-4` (PR #54, commit `22e8c26` at 21:18:41 UTC) reached `main` at 21:19:18, Helm finished the install at 21:19:40 and `test-4/prod deployed` was delivered at 21:20:06, 85 s after the commit (123 s for `swhurl-try-10`, 168 s for `test-3`). Validate took the fast path (15 s; tooling, template and collector jobs skipped), the Auto-merge run started by the label did the merge (its step ran 21:19:04 to 21:19:18, starting as Validate's last job ended) and the second run had nothing to do (2 s step). The merge step prints nothing while it waits, so whether it waited is not shown. Still not exercised: an image-only promotion, and a new app.

## New app form as cards (11 October 2026)

Commit `74e0f30` (console image `src-e9e0d0fe12edd96d`, pinned in `7804a4b`) lays out [New app](console.md#use-it) as one card per step, like Teams and the app page.

- `make check` passed (590 tests), Validate and the publish run passed on `74e0f30`; after `make flux-reconcile`, `make verify-platform` passed and the running pod holds the new template.
- Seen in a local `console --dev` without tokens at 1280 and 500 pixels wide, with **Connections** closed and open. Not exercised: the page on the live host signed in (the pod answers 401 without the sign-in headers), and a submit from the new form.

## Connections as rows (12 October 2026)

Commit `69cab4d` (console image `src-1789b54424f538b3`, pinned in `264c060`) is stage 1 of [plan section 17](plan.md#17-connections-and-contracts--designed-12-october-2026): a connection is one row on the app page and the Apps list, and the Connect card adds from a picker and removes per row.

- `make check` passed (593 tests); Validate and the publish run passed on `69cab4d`; after `make flux-reconcile`, `make verify-platform` passed with the console on the new image.
- Through a port-forward to the live console with the sign-in header: `/apps/swhurl-try-12/staging` lists four connections (two with **Remove**) and neither old form; `/apps` shows the same table for four instances; without the header it answers 401; a removal of a connection another app declared is refused (400), and a POST without the console's `Origin` is refused (403).
- **Remove** on `swhurl-try-13/staging`'s subscription to `swhurl-try-12.visited` opened pull request #55 (`make app-events … --remove-subscribe=swhurl-try-12.visited`; the instance's `events.yaml` and HelmRelease, and `platform/nats/users.yaml`). It was closed unmerged and its branch deleted.
- Seen in a local `console --dev` at 1280 pixels: the table, and **Connect to an app** open for a worker.
- Not exercised: **Connect to an app** and **Publish an event** opening a real pull request (their arguments and routes are unit-tested); a merged connection change; the pages in a signed-in browser; a narrow screen.
- Stage 0 (the library and sync-trigger spike) deployed nothing; its findings are in the plan.

## API and event descriptions in the stack templates (12 October 2026)

Stage 2 of [plan section 17](plan.md#17-connections-and-contracts--designed-12-october-2026). Template releases `v0.2.0`: TypeScript `8e8e71fe6fdbaa9c6da4325eebff9b10eba1ea9a` (PR #29), Kotlin `aecf9a73876ec31ca691f550facab80b5b91f85a` (PR #21), pinned in `STACK_REVISIONS`. What the features give an app: [stacks and features](apps.md#stacks-and-features).

- Both Template workflows passed their seven sets of answers on the pull request and again on `main` (type-check or compile, tests, image build, smoke test).
- `make check-templates` passes all 32 combinations (two stacks × kind × database × api × events).
- Locally, the image with every feature on answered `/healthz`, `/` and its description (`/openapi.json` for TypeScript, `/openapi.yaml` for Kotlin) with 200 and an unknown path with 404, read-only with a writable `/tmp`.
- A description with quotes, `&` and `$` renders into valid documents and compiling code in both stacks.
- Not exercised: a new app created from the console or `make app-repo` with either feature; an event published to NATS by a `v0.2.0` app; Renovate's Copier update of an existing app; the New app form's two new rows in a browser.

## What an app offers: intake (12 October 2026)

Stage 3 of [plan section 17](plan.md#17-connections-and-contracts--designed-12-october-2026), commit `7e4b9d5` (console image `src-8a8270ed1e39074d`, pinned in `4cb6258`). How it works: [what an app offers](apps.md#what-an-app-offers). Template releases `v0.2.1` (TypeScript `f6733259e330106cbadb34e3f37cfed9c0a62698`, Kotlin `aaba44f91a67ccb3c3451675bae2ecabc7c2500e`) no longer list the example event in `swhurl.yaml`.

- `make check` passed (599 tests); Validate and the publish run passed; `make verify-platform` passed with the console on the new image.
- **NATS permission:** after the reconcile the server's configuration holds `staging.swhurl-try-10.>` and `staging.swhurl-try-12.>`. A request to `swhurl-try-10` (port-forward) published `swhurl-try-10.visited`, and `swhurl-try-13`'s log shows that event's id within five seconds.
- **`make app-offers ARGS="--all staging"`** against GitHub read all eight staging apps at their images' short commits; none names documents yet, so each "offers nothing (unchanged)". The Offers workflow (run by hand, `38220656216`) printed the same and committed nothing.
- **Found while releasing:** a TypeScript Template job on `main` hung for 30 minutes. Every app imported `ajv` and `yaml` at start-up, the worker test allowed one second for three runs, and on failure it left its child running. Fixed in template PR #32 (lazy import, a ten-second wait, the worker always stopped, a 20-minute job limit in the TypeScript `app.yml`); the Kotlin `app.yml` has no job limit.
- Not exercised: an app that names documents (none exists): creation with the features, the workflow after a real image commit, a new event stored before its document is read, a refused document, a promotion carrying offers through the auto-merge gate, and the app page's **Describes itself** line. Each is unit-tested.

## What an app offers, proved with swhurl-try-15, and the catalogue (12 October 2026)

Stages 3 and 4 of [plan section 17](plan.md#17-connections-and-contracts--designed-12-october-2026). The throwaway app `swhurl-try-15` (TypeScript, web, `api=openapi`, `events=asyncapi`; repository and package `samclement/swhurl-try-15`, the operator's to delete) was made with `make app-repo` and added in `0df531a`.

- **Creation:** `make app-new --from-repo` read `swhurl.yaml`, `openapi.json` and `asyncapi.yaml` at the image's commit `e740ab6`, wrote `apps/swhurl-try-15/staging/offers/`, set `SWHURL_EVENTS_PUBLISH: visited` from the document and created the NATS key. The instance passed the policy and runs 1/1.
- **A push with a new event:** commit `14f76f2` in the app added `greeted` to `asyncapi.yaml` and published it. Flux committed the new tag (`c0398d7`, 09:46:23 UTC); the Offers workflow committed `df7adbb` 21 seconds later (the kept `asyncapi.yaml`, `source.yaml`, the release's annotation and `SWHURL_EVENTS_PUBLISH: visited,greeted`), with nobody involved. A request to the new pod logged no "event not published".
- **Catalogue** (`af9a41b`, console image `src-66b016a93fde33d7`): through a port-forward to the live console with the sign-in header, `/catalogue` shows "8 APIs · 4 events · 3 described by their app", `swhurl-try-15`'s route and the description of `greeted`, read from Git through the console's token with no read failure; without the header it answers 401. Seen in a local `console --dev` at 1280 pixels with two rows open.
- **Use it from an app:** the catalogue's form for `swhurl-try-13` and `swhurl-try-15.greeted` opened pull request #56 (`make app-events … --add-subscribe=swhurl-try-15.greeted`). Merged after its checks passed (`f270e32`) and applied: `swhurl-try-13` was refused by NATS once (`CONNECTION_REFUSED`, the expected wait for its new permission), then logged two `swhurl-try-15.greeted` events: the one published before it subscribed and the one after.
- `make check` passed (603 tests) before each push; Validate and the publish run passed; `make verify-platform` passed on the new image.
- Not exercised: a promotion carrying offers (`swhurl-try-15` has no production instance); a refused document on a real app; a Kotlin app with the features; the catalogue and the Use dialog in a signed-in browser, and on a narrow screen.

## Existing apps onto the features: pull requests (12 October 2026)

Stage 5 of [plan section 17](plan.md#17-connections-and-contracts--designed-12-october-2026). Nothing is merged: each pull request is the operator's to review.

- `copier update --vcs-ref v0.2.1` applied without conflicts to `swhurl-try-10` (with `api=openapi events=asyncapi`), `swhurl-try-11` (`api=openapi`), `swhurl-try-13` (no feature: a worker that only receives) and the Kotlin `swhurl-try-12` (`api=openapi events=asyncapi`), each made from an untagged template commit. `hello-ts`, which had no Copier answers, was rendered from the template with `api=openapi` and its `/repeat` route ported as a described route.
- Locally the TypeScript apps type-check, build and pass their tests (17, 13, 11 and 14); `swhurl-try-12` passes `./gradlew check` in the JDK image (16 tests). Each pull request's Container check passed.
- The platform now sets `SWHURL_API_PATH` from `provides.api` when it reads an app's offers, so an app that starts describing its API later gets the console's link without `--api-path`.
- Not exercised: any of the five merged and deployed; the Offers workflow describing an app that existed before.

## Existing apps merged; two faults found (12 October 2026)

The operator merged four of the five stage 5 pull requests (`swhurl-try-10`, `-11`, `-13`, `hello-ts`); `swhurl-try-12` #4 is open. Each image deployed to staging by itself.

- **Fault: the Offers workflow failed five times** (11:08 to 11:14 UTC). `SWHURL_API_PATH`, set when offers are read (`9ef063a`), was not among the settings environments may differ in, so `env-drift` failed the policy for `hello-ts` and `swhurl-try-10`, which have production instances, and nothing was committed. The earlier proof used `swhurl-try-15`, which has none. Fixed in `92e1b01`; the next run committed `b615ca4` (offers for `hello-ts`, `swhurl-try-10` and `swhurl-try-11`). `make check-apps` passes for 17 instances and the live catalogue shows "8 APIs · 4 events · 7 described by their app", including `hello-ts`'s `/repeat`.
- **Fault: a promotion of `hello-ts` was refused** at 11:14:28 UTC with "staging must be healthy and running the reviewed digest". Staging was healthy: Flux's commit for `swhurl-try-12` had landed about four seconds earlier, so the latest commit on `main` was not yet applied to `hello-ts`. The refusal stands; it now says that Flux is still applying the latest commit and to try again (`92e1b01`, console image `src-947d4a352ffac475`).
- A trial `make app-promote APP=hello-ts` in the checkout (reverted, nothing committed) changed `apps/hello-ts/prod/helmrelease.yaml`, added `apps/hello-ts/prod/offers/` and passed the policy. Not exercised: that promotion made from the console and merged.

## A promotion carrying offers: hello-ts in production (12 October 2026)

- Pull request #57, made by the console's **Promote to production**, changed `apps/hello-ts/prod/helmrelease.yaml` (image `38-b4de9e0`, the offers annotation, `SWHURL_API_PATH`) and added `apps/hello-ts/prod/offers/`. The auto-merge gate held it for the `SWHURL_API_PATH` line, shown as a failed `merge` check; the operator merged it (`4fe52c3`). The gate accepts that line since `0796834`; a promotion merging itself with it is not exercised.
- After the reconcile `hello-ts/prod` runs that digest 1/1 and the app policy passes for 17 instances. Through a port-forward, production answers `/repeat?times=2` with `{"times":2,"text":"hello hello"}` and serves `/openapi.json` with the paths `/` and `/repeat`.
- The live catalogue for prod shows "5 APIs · 0 events · 1 described by their app": `hello-ts`, with its description, both routes, its served description at `https://hello-ts.homelab.swhurl.com/openapi.json` and "Described by hello-ts's repository at `b4de9e0`, the image prod runs".
- `make verify-platform` reported four app units "not Ready: dependency … is not ready" while the reconcile was still running, and passed once every unit was Ready.
- All five stage 5 pull requests are merged; `swhurl-try-12` (Kotlin) is described in staging (`7f2f3ae`).


## swhurl-try-15 removed (12 October 2026)

Commit `41ecd70`: `make app-events APP=swhurl-try-13 ENV=staging ARGS="--remove-subscribe swhurl-try-15.greeted"`, then `make app-remove APP=swhurl-try-15 ENV=staging`. After the reconcile its namespace, Flux unit and image automation are gone, `swhurl-try-13` runs 1/1 subscribed to `swhurl-try-10.visited` and `swhurl-try-12.visited`, and `make verify-platform` passes. Validate's first run failed in the OTel job on a chart download and passed when that job was run again. The GitHub repository and container package `samclement/swhurl-try-15` remain for the operator to delete.

## No default team (12 October 2026)

Step 1 of [plan section 18](plan.md#18-demo-team-and-apps--decided-12-october-2026), commit `99eb619` (console image `src-4f9a7e2f44b07611`, pinned in `6a500bc`).

- `make check` passed (603 tests); Validate and the publish run passed; `make verify-platform` passed on the new image.
- Through a port-forward to the live console with the sign-in header: New app offers `platform`, `payments`, `insights` and `demo` with none preselected and no "default" mark; Teams shows four cards, each with a delete form. A New app form posted without a team answered 400 with "choose the team that owns the app: one of platform, payments, insights, demo", and no repository was created.
- Nothing about the running apps changed: the four apps of `platform` keep their label, and `demo` owns nothing yet.
- Not exercised: the New app form in a browser (the radio group is `required`, so a browser stops the submit before the server does); a team renamed or removed that used to be the default.

## Demo apps (12 October 2026)

Step 2 of [plan section 18](plan.md#18-demo-team-and-apps--decided-12-october-2026). Four public repositories, made with `make app-repo` and all in team `demo`: `samclement/demo-orders`, `demo-shop`, `demo-shopper` (TypeScript) and `demo-notifier` (Kotlin). Platform commits `8978bdb`, `34abb24`, `b086699`.

- **Running:** each is 1/1 in staging on its own code; `demo-orders` is also in production (`b086699`, retained volume bound, certificate Ready), where `/` answers and `POST /orders` from a person answers 401.
- **Traffic:** `demo-shopper` visits every half minute. In one minute the shop's log shows three `POST /buy` (201) and three `GET /` from the app `demo-shopper`, and demo-orders' shows three `POST /orders` (201) and three `GET /orders` from the app `demo-shop`.
- **Events:** each order is published as `demo-orders.created` and `demo-notifier` logs it; none failed to publish. `demo-orders`' published list went from the template's `visited` to `created` through the Offers workflow, with nobody involved.
- **Telemetry in ClickStack, last ten minutes:** spans, logs and metrics for all four apps, every span carrying team `demo`; `demo-orders`' server spans name the caller (`app:demo-shop`); one trace runs `demo-shopper → demo-shop → demo-orders → demo-notifier`. A dashboard is recorded for each app.
- **Notification:** a purchase of 12 biscuits through the shop as a signed-in person (port-forward with the sign-in header) made `demo-notifier` log "team told about a big order: 12 biscuits, placed through demo-shop. (accepted: true)". That sent one real message to the `platform` channel. The steady traffic buys one to three and notifies nobody.
- **Catalogue:** for team `demo`, "2 APIs · 1 events · 3 described by their app", each with its repository's description.
- **Backups:** `make verify-platform` reported no SQLite backup for the two new `demo-orders` databases; `make backup-sqlite` made and uploaded one for each, and the check passes.

Faults found and fixed on the way:

- **The first Kotlin subscriber received nothing.** The Java NATS client reads the stream's description before binding to its consumer and was refused ("Permissions Violation for Publish to $JS.API.STREAM.INFO.staging-demo-orders"). A subscriber may now read the description of the streams it reads (`b46a563`); the refusals stopped once NATS loaded the list.
- **A first promotion of an app that describes itself was refused** ("the release is annotated … but the instance keeps no offers/"): production was made from staging's release, annotation included, before it had the documents (`b086699`).
- `app-promote` printed "Set production secrets" for an app whose only Secret is its events key (`b086699`).

Not exercised: the shop in a signed-in browser; the notification arriving on a phone (the service accepted it); `demo-shop`, `demo-shopper` and `demo-notifier` in production; a first promotion of a described app through the console and its merge gate.

## The old example apps removed (12 October 2026)

Step 4 of [plan section 18](plan.md#18-demo-team-and-apps--decided-12-october-2026), commit `ee8ad6d`: `make app-remove` for `hello-ts`, `test-2`, `test-3` and `test-4`, production first, then staging.

- After the reconcile the namespaces, Flux units and image automation of `hello-ts`, `test-2` and `test-4` are gone; `make verify-platform` passes.
- `test-3` kept its two namespaces and claims, as a retained volume does. On the operator's word, `make destroy-data TARGET=pvc/test-3-staging/test-3` and `…/test-3-prod/test-3` (each after its `DRY_RUN=true` checks passed) deleted both claims, their volumes (`pvc-7590c29e…`, `pvc-ed46d2b3…`) and host data. Each database was 16 KB with two tables; the encrypted backups of 12 October 13:03 UTC remain under `test-3-staging` and `test-3-prod`, locally and in S3, until retention prunes them.
- Two unit tests read this repository's own `apps/` and named `hello-ts`; they name `demo-shop` now.
- Left: the empty namespaces `test-3-staging` and `test-3-prod` (and `test-1-staging`, from before); the GitHub repositories and packages of the four apps.

## The platform team removed (12 October 2026)

Steps 5 and 6 of [plan section 18](plan.md#18-demo-team-and-apps--decided-12-october-2026).

- `make team-remove NAME=platform` removed the team, which owned nothing, and its route to the `platform` channel; the channel itself stays and `demo` notifies it. Three test fixtures that labelled a namespace with team `platform` are checked against this registry and name `demo` now.
- The Teams page and New app list teams in alphabetical order.
- The namespaces `test-3-staging` and `test-3-prod`, each holding only its leftover TLS Secret, were deleted with `kubectl delete ns` on the operator's word. `test-1-staging` was not: it holds a retained 1Gi claim (`pvc-0b74a34c…`) from an app removed on 2 October, with no backup.
- Later the same day, on the operator's word: `make destroy-data TARGET=pvc/test-1-staging/test-1` (after its `DRY_RUN=true` checks passed) deleted that claim, its volume and host data, and `kubectl delete ns test-1-staging` removed the namespace, which then held only a leftover TLS Secret. No namespace or volume of a removed app remains.

## Catalogue grouped by app (12 October 2026)

`eaff883`, console image `src-0d306200c6ff68b5` (deployed by the publish workflow as `97ead8d`). After `make flux-reconcile` the console rolled out and `make verify-platform` passed.

- **Staging catalogue, read through a port-forward with the identity header:** one heading per app (`demo-orders`, `demo-shop`, `swhurl-try-10` to `-12`), each heading with its team and what it uses (`demo-shop` uses API `demo-orders`); the three apps that only use (`demo-notifier`, `demo-shopper`, `swhurl-try-13`) listed last as offering nothing. `demo-orders.created` shows its payload as five field rows with the example beside it and the full JSON Schema closed; the code sample for `demo-orders` uses `/orders`. Each of the 8 offers has one **Add an app** form posting to `/catalogue/staging/use`.
- **Entry points:** signed out, `https://console.homelab.swhurl.com/catalogue` answers 302 and `http://` 301; a signed-out POST to `/catalogue/staging/use` answers 302; a POST without an `Origin` is refused with 403.
- **One card per app:** later the same day `e290cb4` (image `src-91197dbabe31c007`, deployed as `9559150`) replaced the shaded group headings with one card per app, as on Teams: 8 cards in staging (name, team, what it uses), the offers of each as a table of 8 rows in all that still open, and the three apps that only use as cards saying they offer nothing. `make verify-platform` passed.
- **Heading and label:** `cc8f62b` put a card's team and what it uses on one line; `b5f6f2d` (image `src-595c8f0cd55f9eea`, deployed as `c19f6f5`) shows the Apps list as **Apps/Services** in the console's navigation, headings and breadcrumbs. Routes and commands keep `apps`; the docs name the page the same way. Both read live through a port-forward; `make verify-platform` passed.
- **Not exercised:** a connection pull request opened from the new form in a real signed-in browser (the route is the app page's own Connect change, covered by `make test`), and the page in a browser on the live host (screenshots were taken from a local `console --dev` against the cluster, desktop and phone width).

## Instance module (12 October 2026)

`7bd9c5c`, `74be2a2` and `5d29c05`: an app in one environment has one module, `instance.py` (since deleted), for its names, its folder and how one is recognised ([glossary](../GLOSSARY.md)). A refactor: `make app-sync` on the result changed no file in `apps/`, `clusters/home/` or `platform/`. Console image `src-a016c849bb2b5263` (deployed as `fe6f0a0`); the console and the notify service rolled out on it and `make verify-platform` passed.

- **Commands:** `make app-status APP=demo-orders ENV=staging` reports as before; `APP=Bad` and `ENV=dev` are refused with "no instance …: APP must be a DNS label and ENV one of staging, prod" (exit 2). `DRY_RUN=true make clickstack-dashboards` found 8 apps.
- **Console, through a port-forward with the identity header:** the Apps/Services list (10 instances), app pages for a staging and a production instance, the catalogue, Platform, a unit page and Teams answer 200; `/apps/Bad/staging` and `/apps/demo-orders/dev` answer 404.
- **Notification checker:** its first runs on the new image completed with "11 instances, 0 pending" (the 10 app instances and the console).
- **Not exercised:** a message sent by an app through the notify service, and a HyperDX alert reaching it (both recognise the sender's namespace through the new module; covered by `make test`); a change made from the console (a connection, a promotion) on the new image.
- **Found, not caused by this change:** `make app-check APP=demo-shop ENV=staging` fails its `calls` rule, as it did at `ba9ce83`: checked alone, an instance is judged without the instances it calls or is called by. `make check-apps` passes.

## Promotion of an app with events: the held pull request's wording (12 October 2026)

Promoting `swhurl-try-12` for the first time from the console opened pull request #58 and logged "set the Secret values on the branch first", although the only encrypted file was its generated production events key. The operator merged it (`64e9840`); `make app-status APP=swhurl-try-12 ENV=prod` shows the release installed and the reviewed image running. `515e239` (console image `src-3707c1ac9d0d5c1b`, deployed as `4d5ef34`) makes the job say that the pull request adds the generated events key and needs nothing set; `make verify-platform` passed.

- **Not exercised:** the new wording on a real promotion (covered by `make test`); whether the auto-merge gate would accept such a pull request if the console did label it.

## A new-app job interrupted by a console deploy (12 October 2026)

The console's **Start a new app** for `test-1` created the repository `samclement/test-1`, its image webhook and its first image (`1-3cb751e`), then stopped: the console pod was replaced at 19:10:57 UTC by the deploy of `515e239` while the job waited for the build, and jobs are kept in the pod's memory (`/jobs/2` answered 404 afterwards). No platform pull request was opened. The operator finished it from a terminal with `make app-new NAME=test-1 ARGS="--from-repo samclement/test-1 --env staging --team insights --image …"` (`24fbfc1`).

- `make app-status APP=test-1 ENV=staging`: release installed, the first image running and matching, 1/1 ready, team `insights`, signed-in access. Signed out, `https://staging-test-1.homelab.swhurl.com/` answers 302 and `http://` 301; its certificate is Ready. `make verify-platform` passed.
- **Open:** a console deploy ends any running job without a trace, and an interrupted new-app job cannot be resumed from the console.

## Console jobs across a restart (12 October 2026)

`9713d2a`, console image `src-6605e9ecf1f5e6fa` (deployed as `597be21`): a console pod being replaced finishes its running jobs first, jobs are remembered in `console/console-jobs`, and an unfinished new app can be finished from its job page ([console](console.md#jobs-and-restarts)). The console's pod has `terminationGracePeriodSeconds: 900`; `make verify-platform` passed.

Exercised with reconciles of `platform-reloader`, started through a port-forward as the operator:

- **Recorded:** job 1 succeeded and its record (6 lines, the pod's name as owner) was in the ConfigMap.
- **Finished first:** job 2 was started and its pod deleted at once. The record said `running` a second later; the pod went away about 6 seconds after, with the job `succeeded` and written by that pod. The pod that replaced it listed jobs 1 and 2 on Activity and served `/jobs/2`.
- **Interrupted:** job 3 was started and its pod killed with `--grace-period=0 --force`. The next pod marked it `interrupted`, kept its 3 lines of output and said so on its page; job 4, on the same unit, then ran normally and continued the numbering.
- **Not exercised:** **Finish creating this app** on a real interrupted new-app job (it would create a real repository; covered by `make test`), a job long enough to hold a pod for minutes, and a job page left open in a browser across the restart.

## One state for an instance, and the review's stale statements (12 October 2026)

`fd71e50` corrects the stale statements an architecture review of the tooling found (comments, READMEs, two docs, one test's coverage, two live tests' namespace creation). `d4c1a1a` gives an instance's live state one definition, `state.py`: the console's Apps/Services list and Teams page, the app page, `make app-status` and the promotion gate ask it ([states](console.md#use-it)). Console image `src-949a1ab27fc86047` (deployed as `ff87492`); `make verify-platform` passed. The review's remaining candidates are [open work 15](plan.md#open-work).

- **List and page agree:** read from a terminal, the list's verdict and the page's verdict were the same for all 12 instances (all Healthy). The list with its three new reads (the Git source, pods, workloads) took 0.91 s against 0.38 s without them.
- **Commands:** `make app-status APP=demo-orders ENV=staging` prints `State      Healthy` under the instance's name.
- **Console, through a port-forward with the identity header:** Overview, Apps/Services (2.6 s), Teams, the catalogue, New app, Platform and the app pages of a staging and a production instance (3.1 to 3.4 s) answer 200; `/apps/demo-orders/dev` answers 404 and a request without an identity 401. The console's log has no error: its account may list pods and workloads in every namespace.
- **Not exercised:** an instance that is not Healthy (a list showing Updating for a Ready unit whose replicas are not ready is covered by `make test`); a promotion through the new gate on the new image; the two live tests whose namespace creation changed (`make live-test-reloader`, `make live-test-restore-sqlite`); page times before the change were not measured, so the cost on the app page is not known.

## Console pages read each thing once, and at once (12 October 2026)

`2a43d5a`: within one page an identical cluster read runs once and independent reads run together, three `kubectl` processes at a time ([how](contributing.md#operator-tooling)). Console image `src-8c5e326859d98e4c` (deployed as `44040bd`); `make verify-platform` passed.

- **Where the time went, measured first:** a page's time was the number of `kubectl` processes it ran one after another (0.06 to 0.12 s each in the pod, whatever the size of the answer); rendering took 0.02 to 0.04 s. A first load after a console restart also waits for GitHub (12 requests, 2.9 s on an app page), which this does not change.
- **Before and after, same method** (the old and the new code run inside the console's pod against the cluster, second load of each page):

  | Page | Commands | Before | After |
  | --- | --- | --- | --- |
  | An app page | 17 → 14 | 1.38 s | 0.51 to 0.59 s |
  | Apps/Services | 7 | 0.98 s | 0.41 to 0.48 s |
  | Teams | 7 | 0.98 s | 0.45 to 0.49 s |
  | Platform | 12 → 11 | 1.05 s | 0.49 to 0.52 s |
  | Overview | 18 → 16 | 1.98 s | 0.95 to 0.99 s |

- **Deployed, through a port-forward with the identity header, third load:** Overview 1.09 s, Apps/Services 0.80 s, Teams 0.91 s, the catalogue 0.35 s, Platform 0.61 s, an app page 0.90 s; every page answers 200 with the same states as before (24 healthy on the list, 29 on Platform) and a request without an identity 401.
- **Memory:** after twelve pages requested at once the pod's peak was 131 Mi of its 256 Mi limit, with no restart and no error in its log.
- **Not exercised:** a page while a cluster read fails on the deployed image (covered by `make test`); a signed-in browser.

## One table of what differs between environments (12 October 2026)

`d4e176e` states once what staging and production may differ in and what a promotion does with each setting (`per_environment.py` at `d4e176e`); the `env-drift` rule, promotion and the auto-merge gate read it ([app policy](apps.md#the-app-policy)). A refactor: nothing on the cluster changed. Console image `src-f3c9d530c2a196c2` (deployed as `4f99b8b`); Validate passed on the commit, and after `make flux-reconcile`, `make verify-platform` passed with no warning and `make app-status APP=demo-orders ENV=prod` says Healthy.

- **Same decisions as before, on the real apps:** run offline with the old tooling (`cb221b7`) and the new one over this repository, what the drift rule reads was identical for all 12 instances (with and without differing exposure), and the production release a first promotion would create was byte-identical for all 9 apps (production removed in a scratch copy, policy check stubbed).
- **Offline:** `make check` passed (634 tests; `check-apps` for every instance, including the three apps that have a production instance; every template combination).
- **Not exercised:** a real promotion, first or later, through the new code on the cluster, and the auto-merge gate on a real pull request (both covered by `make test`).

## One inventory of Flux units and namespaces (12 October 2026)

`e4c41c3` gives the Flux units and the namespaces Git defines one reader (`platform.units()`, `platform.namespaces()` in `tools/swhurl/platform.py`). The tests that parsed unit files by hand use it, a test fails when the tooling names a unit or namespace Git does not define, and `make check-repo` compares the [Flux units table](architecture.md#flux-units) with Git. Nothing on the cluster changed. Console image `src-a39c85a66db30499` (deployed as `5d2adb1`); Validate passed on the commit, and after `make flux-reconcile`, `make verify-platform` passed with no warning.

- **The doc check found a fault on its first run:** the table listed `platform-otel` as taking settings; the unit has no substitution. Corrected; `make check-repo` now prints `docs/architecture.md lists the 17 shared Flux units and their inputs`.
- **Offline:** `make test` passed (636 tests); `check-apps`, `check-templates` and `check-otel` passed on the same tree before a fix to one new test.
- **Left as they were:** namespace and workload names typed into `kubectl` calls (`flux-system`, `console`, `console-notifications`). `verify.py` cannot import the notification modules that name them (an import cycle through `ops`), which is candidate 8's to undo.

## A console change is one value (12 October 2026)

`2b2f92c` makes a change the console proposes one value (`changes.py`): `Change` holds its commands, pull request wording, job and merge rule, `Connections` what a form connects an app to, and `NewApp` the New app form's choices and the record a job keeps to finish later; a route handler only submits one. A refactor: nothing on the cluster changed. Console image `src-8f710d574fb05694` (deployed as `18a8b18`); Validate passed on both commits, and after `make flux-reconcile`, `make verify-platform` passed with no warning and `make app-status APP=demo-orders ENV=staging` says Healthy. Signed out, `http://console.homelab.swhurl.com` redirects to https and https to Google sign-in.

- **Same pull requests as before:** run offline with the old builders (`6e6136f`) and the new values over 25 forms (scale, access, connect, disconnect, remove, team add, edit and remove, channel set and remove, new apps of both stacks), the commands, standard input, titles, descriptions, branch names, job names, resume records and merge rule were identical.
- **Through the real app, stopping before the commit:** the console's own handlers with a dry-run runner, GitHub read only and `main`'s tooling in a downloaded clone. A CPU change to `demo-orders/staging` and a new description for team `demo` each ended `Dry run: would commit ... no PR opened`; the commands' own rules refused the rest (2 replicas on a single-writer app, publishing an event its offers do not describe, removing an app `demo-shop` calls); a malformed value answered 400 and an unknown change 404.
- **A fault that run found** (`ad89a28`): outside the image, each command left `__pycache__` files in the clone, and every file a change leaves there is committed, so a pull request opened from `make console-dev` would have carried about 30 bytecode files. The image sets `PYTHONDONTWRITEBYTECODE`; the command now sets it itself, and a test with a real interpreter fails without it.
- **Offline:** `make check` passed (639 tests).
- **Not exercised:** a real pull request opened by the deployed image through each form (it needs a signed-in browser), and finishing a new-app job from a record written by the previous image (the record's shape is unchanged and tested).

## One backup set for MongoDB and SQLite (12 October 2026)

`c3502f0` puts what a backup set is in one module (`backupset.py`, since deleted): the stamp, the archive and metadata file names, which archive is newest, its age, retention, the checksum and the S3 upload. `recovery.py`, `sqlite_backup.py` and `sqlite_restore.py` only fill and read archives, `retention.py` is gone and `make verify-platform` judges both kinds with one rule. A refactor: nothing on the cluster changed. Console image `src-cd65157ef8b9ecde` (deployed as `1639ccf`); Validate passed, and after `make flux-reconcile`, `make verify-platform` passed with no warning and `make app-status APP=demo-orders ENV=staging` says Healthy.

- **Real backups, without pruning** (`PRUNE=false`): `make backup-mongodb` wrote `clickstack-mongodb-20261012T215420Z` and uploaded its two files (18 already in the bucket); `make backup-sqlite` wrote `sqlite-20261012T215424Z` for the four app databases (`demo-orders` and `swhurl-try-10`, staging and prod) and uploaded two files each. The metadata files hold the same keys in the same order as that morning's.
- **Restores:** `make live-test-restore-mongodb` restored that archive into `recovery-test` (collection counts and the team ingestion key matched) and `make live-test-restore-sqlite` passed (one, two restored; the replaced two, three kept beside it; HelmRelease resumed and Ready); both deleted their namespaces. `make restore-sqlite APP=demo-orders ENV=staging DRY_RUN=true` chose `sqlite-20261012T215424Z.db.age` with its checksum checked.
- **A fault fixed:** the MongoDB restore test picked the newest archive by file time, which after `aws s3 cp` is the order of copying. With that morning's and that evening's backups copied to a scratch `BACKUP_DIR`, the older one last, the dry run chose the evening one.
- **Checks:** `make verify-platform` reported the newest MongoDB backup and each of the four SQLite backups, on the host and in S3, as 0.0 to 0.1 h old. `prune-backups --dry-run` on the real directory would prune only that morning's MongoDB backup (two on one day) and keep 9.
- **Offline:** `make check` passed (648 tests); the dry-run variants CI runs printed their plans.
- **Not exercised:** the 03:30 timer running the new code with pruning on (first run 13 October), a real `make restore-sqlite` on an app instance, and a failed upload or a cut-short stream outside the unit tests.

## One Notice and one ntfy sender (12 October 2026)

`1dc8c3a` makes a message for a person one value ([`notice.py`](https://github.com/samclement/swhurl-platform/blob/1124ef88/tools/swhurl/notifications/notice.py)): `Notice` holds the title, message, priority and link and writes itself for ntfy, for an outbox entry and for the notify service; the checker, the notify service and the host heartbeat send through one sender, and the platform topic has one reader with one address rule. A refactor: what is sent and what an outbox stores did not change. Console image `src-b1bcfe7d3e4be21a` (`eb34a98`), which the checker and the notify service run too.

- **Same messages as before:** run offline with the previous commit's tooling and the new, the checker's outbox entries, the notify service's entries for a request, an app's own message and a firing and a recovered ClickStack alert, both HyperDX webhook definitions, and every HTTP request (the heartbeat's and the checker's to ntfy, the checker's copy to the notify service with its token header) were identical.
- **The checker, live:** the first `console-notifications` job on the new image posted `console deployed` to the platform topic (ntfy answered 200) and ended with nothing pending.
- **The notify service, live:** a purchase of 12 tea through `demo-shop/staging` (port-forward with the sign-in header) made `demo-notifier` send `demo-notifier/staging: Big order`; the new pod accepted it for one channel and delivered it to channel `platform` a second later (ntfy answered 200). One real message.
- **ClickStack's webhooks:** `DRY_RUN=true make clickstack-ntfy-webhook` and `clickstack-notify-webhook` each reported the live webhook up to date, so neither body changed.
- **A fault that run found:** those two commands run with the system interpreter, which has no `httpx`, and the first draft imported it with the platform topic's reader. It is now imported only where a notice is sent, and a test loads the command without it.
- **Host heartbeat:** the timer's 22:20 UTC run used the new code and succeeded (checker fresh, nothing to send); `make notifications-check` previewed 13 instances with nothing pending.
- **Checks:** `make check` passed (659 tests); `Validate` passed on `1dc8c3a`; `make verify-platform` passed with no warnings (notification channels, notify service on the console's image, checker and heartbeat).
- **Changed on purpose:** the ClickStack webhook command accepts the platform topic on any HTTPS ntfy server, as every other sender does; it used to refuse anything but `ntfy.sh`. The live topic is on `ntfy.sh`.
- **Not exercised:** a real stale or recovered message from the host heartbeat, the checker's copy of an app message reaching the notify service (no app was deployed or failed in this window), and a ClickStack alert arriving at `/v1/alert` from HyperDX itself.

## Each area owns its live checks (12 October 2026)

`4ed543c` moves each live check beside what it checks (`flux.py`, `clickstack.py`, [`apps/checks.py`](https://github.com/samclement/swhurl-platform/blob/4ed543c87cf4111e237c6d2af57ff96e7edf3037/tools/swhurl/apps/checks.py), `notifications/checks.py`, [`console/checks.py`](https://github.com/samclement/swhurl-platform/blob/4ed543c87cf4111e237c6d2af57ff96e7edf3037/tools/swhurl/console/checks.py), `dashboards.py` and the backup modules) and leaves `verify.py` as the list of them (145 lines, from 835). A refactor: what `make verify-platform` checks and prints did not change. Console image `src-74fa58e2a48725ee` (`87eb773`).

- **Same output as before:** on the live cluster, the previous commit's `verify-platform` (from an export of `ba408e4`) and the new one printed the same 147 lines but one: the export is not a Git checkout, so it could not compare the console image with itself.
- **After the deploy:** `make verify-platform` passed with 99 `[OK]` lines and no warnings, with the notify service and the console on the new image. The console's Platform page, read through a port-forward with the sign-in header, showed its checks from the new image (Ingress, Image Automation with 9 passing, Notify service, App dashboards and alerts, Notifications) and no error; a `console-dashboards` job on the new image succeeded.
- **With the system interpreter:** `make check-config` (now in `validate.py`) and `make verify-platform` both run without `uv`; a test loads both modules with `httpx` and `ruamel` unavailable.
- **Offline:** `make check` passed (661 tests); `Validate` passed on `4ed543c`. The table of checks in [operations](operations.md#check-health) is printed from the registry and a test compares the two.
- **A stall this deploy met, not caused by the change:** the `console-notifications` CronJob started no job from 22:44 to 22:49 UTC. Helm updated it as its 22:44 job was created; the k3s controller logged `error syncing CronJobController console/console-notifications ... the server could not find the requested resource` four times and did not queue it again (`console-dashboards`, updated in the same second, carried on). Adding and removing an annotation on the CronJob made the controller look again: job `29864089` ran on the new image within ten seconds, delivered `console deployed`, and the jobs after it ran each minute. The gap was under the heartbeat's ten minutes, so no stale alert was sent. The symptom and fix are in [troubleshooting](operations.md#troubleshooting).
- **Not exercised:** a failing check of each kind on the live cluster (the unit tests cover them), the `live-test-team-scenario` test whose ClickHouse reads moved to `clickstack.clickhouse`, and whether that CronJob stall recurs on a later console deploy.


## Each command stated once (13 October 2026)

`41b5dd3`: `commands.py` states every command once, and the Makefile, `make help`, the usage lines and the [commands page](commands.md) follow it ([plan](plan.md) section 0, item 15, candidate 9). Console image `src-6c5f85889fd70b6c` (`6178a8d`).

- **After the deploy:** `make flux-reconcile` reached every unit Ready at `6178a8d`; `make verify-platform` passed with 99 `[OK]` lines and no warnings; `console-notifications` and `console-dashboards` jobs ran each minute on the new image (no CronJob stall this time).
- **Through `make`, on the live cluster:** `make app-status APP=test-1 ENV=staging` (and with `APP` and `ENV` from the environment) showed Healthy; `make verify-logs MINUTES=5` read five minutes; `make app-scale APP=x` stopped with `Usage: make app-scale APP=<app> ENV=<env> ARGS="--replicas N ..."` and exit 2; `make team-edit NAME=nope ARGS='--description "two words"'` reached the command's own refusal with the quoted words as one argument.
- **Dry runs:** each of the 31 targets that take `DRY_RUN=true` was run against executables that record every call and fail: the 19 marked as planning called none, the 12 others stopped at their first read. `make test` now does the same for the planning ones on every run.
- **Offline:** `make check` passed (670 tests); `Validate` passed on `41b5dd3`. The first full run caught four tests that named the old registry or `check-config`, and showed that `apps/ops.py` needs its own error handling (its tests call it directly), so that handler stayed.
- **Changed for the operator:** `make help` groups targets and shows what each touches; `check-config` is gone (its two checks are in `make check-repo`) and `make install` is `flux-reconcile` then `verify-platform`; `make app-new` without `ARGS` is refused by `make` with its usage line; recipes no longer echo the `python3 -m swhurl` line they run.
- **Not exercised:** the host timers' `make` units after this change (they run `make backup-mongodb`, `make backup-sqlite` and `make notifications-heartbeat` at their next times; `verify-platform` reports each), `make console-dev` and `make flux-install` through the new rule, and tab completion of targets in zsh.

## swhurl.yaml: fields read once or read again (13 October 2026)

`46c99d4`: `declaration.py` owns an app's `swhurl.yaml` ([plan](plan.md) section 0, item 15, candidate 10; [apps](apps.md#swhurlyaml)). Console image `src-efc2400fd2e3fb5c` (`a5eeb58`).

- **Every live app's file passes the one validation:** all 12 instances' files were read from GitHub through the new reader at their image's commit and at the default branch: 24 reads, none refused.
- **Same result as before:** `make app-offers ARGS="--all staging"` read 9 staging instances and reported each unchanged; the working tree stayed clean.
- **After the deploy:** `make flux-reconcile` reached every unit Ready at `a5eeb58`; `make verify-platform` passed with 99 `[OK]` lines and no warnings; jobs of both CronJobs ran on the new image. The deployed console, read through a port-forward with the sign-in header, showed a language for all 9 apps on **Apps/Services** and **Teams** (7 TypeScript, 2 Kotlin), now read through the GitHub API without a token.
- **Refusal:** `make app-new NAME=nope-x ARGS="--from-repo samclement/nope-x ..."` stopped with `samclement/nope-x has no swhurl.yaml, or is private`.
- **Offline:** `make check` passed (673 tests); `Validate` passed on `46c99d4`.
- **Not exercised:** the Offers workflow on a new image (it runs the same `app-offers --all staging`), an app repository whose file `app-new` would refuse meeting `app-offers` on the live path (unit-tested), and GitHub's anonymous rate limit on the console's language lookup (one request per app per hour).

## Conditional readability (13 October 2026)

Stages of [plan section 19](plan.md#19-conditional-readability--approved-13-october-2026) preserve the decisions and outputs while giving comparison, validation and transition responsibilities their own names.

- **Stage 1, log comparator (`668d780`):** 15 log tests passed, including ordered failures, missing-field defaults, attribute subsets, preserved fields and original-line checks with no fixture contents in diagnostics. Old and new code produced identical diagnostics for 380 comparisons across the 76 fixtures. `make check` passed (677 tests); the real collector accepted all 70 node and 6 event fixtures; CI passed.
- **Stage 1 deployed:** console image `src-a6361a5dc7c5ebd3` (`88b68f3`). `make flux-reconcile` and `make verify-platform` passed; `demo-orders/staging` was Healthy with desired/applied revisions matching, 1/1 ready and TLS ready. Scheduled notification job `console-notifications-29864556` succeeded on this image.
- **Stage 2, small expressions (`a39cd7d`):** all six production chained ternaries from the starting scan are gone. Exact file-status output remains covered; webhook output now has six state/dry-run combinations. 177 targeted tests and `make check` (678 tests) passed. Image `src-bb4c98555d3ff1ee` (`157e53f`) deployed; reconcile and platform verification passed, `demo-orders/staging` remained Healthy at the applied revision, and checker job `console-notifications-29864563` succeeded on the image.
- **Stage 3c, heartbeat (`1f21006`):** freshness observation and alert/recovery/reminder decisions are separate functions. All 13 heartbeat tests and `make check` (680 tests) passed, including time boundaries, invalid timestamps and input immutability. Image `src-2f36a5d7c7dd2140` (`5d44a44`) deployed; reconcile and platform verification passed, `demo-orders/staging` was Healthy, and checker job `console-notifications-29864570` succeeded on the image. The host heartbeat completed successfully at 07:45:53 BST, after the commit at 07:45:26 BST.
- **Stage 3a, app policy (`55dbaed`):** the checker now calls named pod/container, single-writer and ingress checks in its existing pass order. 39 targeted tests and `make check` (681 tests) passed; the new ordered multi-violation test passed before and after extraction. The policy also imported with `ruamel` explicitly blocked. Image `src-4346961b507ee94d` (`9a1ed0a`) deployed; reconciliation and platform verification passed and `demo-orders/staging` was Healthy at the applied revision.
- **Stage 3b, declaration parsing (`79e7e94`):** `apps/declaration.py` now names resource, event, provides and call default parsing while keeping the shared field validator and validation order. The public tests protect source-prefixed first errors, empty/falsy defaults and bool/int distinctions. 12 targeted tests and `make check` (683 tests) passed. Image `src-1197a18a39cd659b` (`897a449`) deployed; reconciliation and platform verification passed, `demo-orders/staging` was Healthy at the applied revision, and `console-notifications-29864630` succeeded on the new image.
- **Stage 3d, console PR progress (`ae82854`):** `console_prs` delegates one pull request's progress and checks link to `pull_progress`; 64 targeted tests and `make check` (688 tests) passed, preserving request order, status precedence, fallback wording and listing behavior. Image `src-99607cfa4225eef3` (`aa9e977`) deployed; reconciliation and platform verification passed, `demo-orders/staging` was Healthy at the applied revision, and `console-notifications-29864637` succeeded on the new image. Signed-out requests returned HTTP→HTTPS 301 and HTTPS→Google sign-in 302. A real signed-in Activity-page check is pending.
- **Stage 4, exposure edits (`1befeb9`):** `expose` now delegates route validation, host resolution, route mutation and dependency mutation. 36 targeted tests and `make check` (689 tests) passed; old/new results matched for 144 fixture cases including file bytes, and all 112 refusal cases left every file unchanged. Image `src-afd1916b09a75dc7` (`413b8dc`) deployed; reconciliation and platform verification passed, `demo-orders/staging` was Healthy at the applied revision, and `console-notifications-29864645` succeeded on the new image.
- **Stage 5a, notification observation (`9f93732`):** `evaluate` delegates active-instance observation and retired-instance pruning. 36 targeted tests and `make check` (693 tests) passed; 128 complete state/outbox old/new comparisons matched. Image `src-cc7fc1634d1bd620` (`6bba756`) deployed; reconciliation and platform verification passed, `demo-orders/staging` was Healthy at the applied revision, and `console-notifications-29864652` succeeded on the new image.
- **Stage 5b, notification events (`9858b56`):** lifecycle events now carry eligibility, notice text, state updates and inferred-removal handling through one named sequence. 39 targeted tests and `make check` (696 tests) passed; 1,440 complete state/outbox old/new comparisons matched across repeated passes and lifecycle boundaries. Image `src-f072c36d840dfc58` (`bb51ae5`) deployed; reconciliation passed, `demo-orders/staging` was Healthy at the applied revision, and `console-notifications-29864659` succeeded on the image. The first platform verification could not read a unique ClickStack team key; all ClickStack pods were Running and an immediate read-only retry passed.
- **Final candidate review:** the baseline AST scan at `effea13` was 80 Python files, 862 functions, 28 functions with at least ten decision nodes, and six chained production ternaries. The same per-function scan after these changes is 80, 887, 25 and zero. `apps/promotion.first_args`, `apps/derive.event_edits` and `console/merge.check_promotion` have coherent boundaries for separate future work; `dashboards.sync` and `clickstack.bootstrap` remain clear lifecycle sequences. The review made no additional code changes. See [plan section 19](plan.md#final-candidate-review).

## First promotion that changes the apps it calls (13 October 2026)

`dcbeaac`: the console opens a first promotion for manual merge when the apps it calls already run in production ([apps](apps.md#promote-to-production), [console](console.md#review-and-merge)). Console image `src-c41e1691520eee5c` (`f5a82ce`).

- **What prompted it:** PR #59 (`swhurl-try-11` to production) was labelled `auto-merge`, and the merge gate refused it with `diff includes encrypted files, infrastructure or unrelated edits`: it also added `swhurl-try-11` to the allowed callers and network policy of `swhurl-try-10/prod` and `swhurl-try-12/prod`. Activity showed `merge verification failed`.
- **PR #59 merged by hand (`7ad2b67`):** its merge result on the then-current `main` passed `make check-repo` and `make check-apps` first. `make app-status APP=swhurl-try-11 ENV=prod` reports Healthy, desired and applied revisions matching, 1/1 ready, TLS ready, the reviewed image running.
- **Deployed console:** read through a port-forward with the sign-in header, the review page of `demo-shop/staging` (calls `demo-orders`, which has production) says it also lets `demo-shop` call `demo-orders` in production and that the PR does not merge itself, with no **Hold** box; `swhurl-try-13/staging` (calls nothing) still offers **Hold for manual review**.
- **After the deploy:** `make flux-reconcile` reached every unit Ready at `f5a82ce`; `make verify-platform` passed with 100 `[OK]` lines and no warnings; jobs of both CronJobs ran on the new image.
- **Offline:** `make check` passed (697 tests); `Validate` passed on `dcbeaac`.
- **Exercised live with `demo-shop` (PR #61, `ed3c97f`):** **Promote to production** on the deployed console (image `src-fd3b804091dcf99e`) opened the pull request with no label; the job log said `Not merging automatically: it also lets demo-shop call demo-orders in production`, the pull request body named `demo-orders/prod`, and Activity showed `Awaiting setup or manual review` and `By you, on GitHub`. Validate passed and it was merged by hand. `make app-status APP=demo-shop ENV=prod` reports Healthy, 1/1 ready, the reviewed image running. A signed-in `GET /` on `demo-shop/prod` answered 200, and `demo-orders/prod` logged the same trace's `GET /orders` as 200 from an app caller.
- **Not exercised:** a call from `swhurl-try-11/prod` to its callees, and `POST /buy` on `demo-shop/prod` (it would write a production order).
- **The gate's reason on Activity (`00f0041`):** the gate comments `Auto-merge refused: <reason>` on a pull request it holds and Activity shows the newest such comment from the workflow as the status ([console](console.md#review-and-merge)). `make check` passed (700 tests); `Validate` passed on `00f0041`. Image `src-11d59e917fd20abe` (`ca11503`) deployed; `make flux-reconcile` and `make verify-platform` passed with no warnings and jobs of both CronJobs ran on it. **Not exercised:** a live refusal (no held pull request is open; the comment and its reading are unit-tested, including a look-alike comment from another account being ignored).

## A commit elsewhere does not hold a promotion (13 October 2026)

`8e09e7f`, console image `src-fd3b804091dcf99e` (deployed as `a309603`): the promotion gate asks which files changed between the commit staging's unit applied and main's newest, and holds a promotion only for a change to staging's own folder or unit file ([apps](apps.md#a-commit-elsewhere-does-not-hold-a-promotion)); the review is no longer pinned to a revision. `make check` passed (703 tests); after `make flux-reconcile`, `make verify-platform` passed with the new image running.

- **At rest:** through a port-forward, the review pages of `demo-orders`, `swhurl-try-13` and `test-1` answered 200 with every unit applied at `a309603`.
- **A commit elsewhere, live:** `0ef872f` (this page only) was pushed at 11:45:56 UTC while the review pages of `demo-orders`, `demo-notifier` and `swhurl-try-13` were requested in a loop. The console's log shows seven `GET /compare/a309603...0ef872f` between 11:46:03 and 11:46:14, so their units were behind main for those requests, and all seven review pages answered in that time (11:46:08 to 11:46:18) were 200; each would have been a 409 before.
- **Fault, caused by the test:** a second run started a review request every half second for 45 seconds without waiting for the answers (about 90 at once, each downloading the repository from GitHub). `/healthz` stopped answering within its timeout, the kubelet restarted the console's container at about 11:47:30 UTC and it was Ready again at 11:48:25; no job was running and none is recorded as interrupted. **Open:** a burst of review pages can starve the console's health check and restart it.
- **Not exercised:** a promotion refused live for an unapplied change to staging's own files, and `make app-promote` asking a checkout's history while staging is behind (both covered by `make test`); a comparison of 300 files or more.

## Activity merge plans (13 October 2026)

New-app call and subscription choices identify which existing app settings change, so the console can explain manual review before opening the PR. For other cases, the generated diff identifies encrypted event keys and Secret stubs. Activity now reads the PR's live `auto-merge` label to show whether it will merge automatically after checks or needs a manual merge, with the reason in the PR body and job output.

- **Offline:** `make check` passed (704 tests); GitHub `Validate` passed on `68daacd`.
- **Deployed:** console image `src-cd562c0eb032f5b6` was pinned by `de4288d`. `make flux-reconcile` reached all 32 Flux units Ready at `de4288d`; `make app-status APP=test-5 ENV=staging` reported Healthy, 1/1 ready and the desired image running. The first `make verify-platform` found no initial SQLite backup for `test-5`; `make backup-sqlite` created and uploaded it to the existing local and S3 backup locations, then `make verify-platform` passed.
- **Not exercised:** viewing a live auto-merge and manual-merge PR together in a signed-in browser session; the Activity merge wording and reasons are covered by the console tests.

## Console reads the API server without kubectl (13 October 2026)

In its pod the console answers each `kubectl get ... -o json` it can translate with one request to the API server as its service account ([how](contributing.md#operator-tooling)); writes, logs and Secrets still run `kubectl`.

- **Before** (image `src-cd562c0eb032f5b6`, measured inside the pod): one read took 50 to 120 ms through `kubectl` and 4 to 16 ms as a request; the overview's cluster reads took 1067 ms in 16 `kubectl` processes and an app page's 1132 ms in 13. Listing the console's pull requests from GitHub, which the overview does beside them, took about 380 ms with none open.
- **Offline:** `make check` passed (716 tests); GitHub `Validate` passed on `1f399c3`.
- **Deployed:** console image `src-b1d8a10413b52c6b` was pinned by `fe0c802` and `make flux-reconcile` applied it. Inside the new pod, the same reads through both runners (median of 5, `kubectl` then the API): overview reads 1173 and 186 ms, apps list 592 and 130 ms, platform checks 930 and 82 ms, an app page 958 and 232 ms, with no process started for any of them over the API. Both runners returned the same 15 app rows, units and platform checks, and the same `NotFound` and `Forbidden` wording and exit code for an absent unit and a ConfigMap the account may not read. Signed out, `http://` redirected to `https://` and every page to Google; both checker CronJobs completed a job on the new image. `make verify-platform` failed once straight after the rollout (the failing line was not captured) and passed on the next two runs.
- **Not exercised:** a signed-in browser session (page times as a browser sees them, with rendering and the sign-in check, were not measured), and a reconcile, suspend or resume started from the console on this image: their waits now poll over the API.

## Activity shows each change as stages (13 October 2026)

Activity, an app page's **Changes** list and a job's page show a change as labelled stages ending in a terminal stop ([stages of a change](console.md#stages-of-a-change)), in `74da7bd`.

- **Offline:** `make check` passed (727 tests); GitHub `Validate` passed on `74da7bd`.
- **Deployed:** the publish run pinned console image `src-c7f81d62d041705c` in `ee04fdb`; the console rolled out on it, `make verify-platform` passed, and the 19:35 UTC `console-notifications` and `console-dashboards` jobs ran on the new image.
- **Live, through a port-forward to the new pod with the identity header set by hand:** a reconcile of `platform-reloader` started from the console (job 9) succeeded, its record in `console/console-jobs` holds its stage marks (`fetch` at line 0, `apply` at line 3), and Activity listed nine changes: the reconciles as `Fetch source > Apply unit > Applied`, both of today's promotions and the `test-5/staging` new app followed through their merged pull requests to `Live in prod` and `Live in staging`, the refused `test-2` new app as failed at `Create repository`, and the job from before a restart as `Interrupted`. Records written before stage marks were kept render with all their output under their first stage.
- **Not exercised:** a signed-in browser session; an open pull request on the new image (the Validate, Merge and waiting-for-you stages, Hold and Request auto-merge in an opened row: no console pull request was open); a new-app or promotion job run on the new image (its output streamed under each stage, and the page re-reading itself when the job ends); a closed-unmerged pull request; a removal.

## Activity settles changes superseded by a later merge (13 October 2026)

`2809219`: only the newest merged pull request for an app instance uses its current cluster state. An earlier merged create or update row ends at **Merged to main** when a later change has already superseded it, instead of appearing to roll out again.

- **What prompted it:** PR #62 added `test-5/staging`; later PR #64 removed it. Activity read the current absent state for both merged PRs, so the older add row incorrectly showed **In progress** at **Flux applies it — not created yet**.
- **Offline:** `make check` passed (727 tests); GitHub `Validate` passed on `2809219`.
- **Deployed:** the publish workflow pinned console image `src-04510fd4ee68b44c` in `cad907f`. `make flux-reconcile` reached every unit Ready at `cad907f`; `make verify-platform` passed; `make app-status APP=demo-orders ENV=staging` reported Healthy, desired/applied revisions matching and 1/1 ready.
- **Activity route:** through a port-forward to the deployed console with an identity header, `/activity` returned 200. PR #62's row showed **Merged to main** and PR #64's row showed **Removed from staging**. Signed out, HTTP redirected to HTTPS and HTTPS redirected to Google sign-in.
- **Not exercised:** an interactive signed-in browser session; the activity for a second update superseded by a newer update (the same latest-merge comparison handles it).

## Activity edge cases settled (13 October 2026)

`cd9a75d`, from a review of the stages: a job's own page settles a superseded change as Activity does; a stage whose start was cut with a record's output keeps its lines; how a pull request ended is read from GitHub once and kept, so a GitHub failure no longer turns finished rows to **Unknown**; a closed new-app pull request says its repository and image still exist.

- **Offline:** `make check` passed; GitHub `Validate` passed on `cd9a75d`.
- **Deployed:** the publish run pinned console image `src-60c33066dd95803e` in `df53bdf`; `make flux-reconcile` applied it, the console rolled out on it, `make verify-platform` passed, and a `console-notifications` and a `console-dashboards` job ran on the new image.
- **Live, through a port-forward to the console's Service with the identity header set by hand:** job 8's page (the `test-5/staging` add that PR #64 later removed) ends at **Merged to main**, where it said Flux was still creating the instance; job 11's page ends at **Removed from staging**. `/activity` took 3.1 s on its first read in the new pod (six merged pull requests read from GitHub) and 0.7 s on the next, with no pull request read again. Signed out, `http://` redirected to `https://` and that to Google sign-in.
- **Not exercised:** a signed-in browser session; a GitHub failure on the live console (tested offline); a record cut to 20 kB (the largest live one is 3.5 kB; tested offline); a closed-unmerged new-app pull request.

## A merged change is judged against its own commit (13 October 2026)

`7352f6e`: a row's **Flux applies it** and terminal stop come from whether the revision Flux has applied contains the merge commit, and whether a later commit to the instance's own files is applied too ([stages of a change](console.md#stages-of-a-change)); an ending is kept with the job's record and not judged again. A failed change that still needs someone stays out of **Finished**. This replaces the day-long read of the instance's state and the latest-merge comparison of `2809219`.

- **Offline:** `make check` passed (734 tests); GitHub `Validate` passed on `7352f6e`.
- **Deployed:** the publish run pinned console image `src-fe2b5ad2572a0704` in `a611b7d`; `make flux-reconcile` applied it, the console rolled out on it, `make verify-platform` passed, and a `console-notifications` and a `console-dashboards` job ran on the new image.
- **Live, through a port-forward to the console's Service with the identity header set by hand:** the first `/activity` judged the six merged changes in the records and took 8.6 s (a pull request read, a comparison and a record write each, one after another); the next took 0.4 s and asked GitHub about none of them. The three promotions ended at **Live in prod**, both removals at **Removed from staging**, and the `test-5/staging` add that PR #64 later removed at **Merged to main** ("a later change to test-5/staging has been applied since"). `console/console-jobs` holds each ending (`live`, `removed`, `superseded`) on records written by earlier pods. Job pages 8 and 10 returned 200.
- **Not exercised:** a signed-in browser session; a change followed live from its merge (the merge not applied yet, then the ending found); an instance failing after its merge, and its row staying in the first list; an open pull request with failed checks; GitHub unreadable for a comparison. All are tested offline.

## Apps/Services list without the connections table (13 October 2026)

`cf09270`: an opened row on Apps/Services shows each environment's deployment facts (image, web address, address inside the cluster, database) and its actions; connections are on the app's own page and on **Map**.

- **Offline:** `make check` passed; GitHub `Validate` passed on `cf09270`.
- **Deployed:** the publish run pinned console image `src-3a43a94d6f48dda0` in `25fa424`; `make flux-reconcile` applied it, the console rolled out on it and `make verify-platform` passed.
- **Live, through a port-forward to the console's Service with the identity header set by hand:** `/apps` returned 200 with 16 environment panels and no connections table or **Connections** line; `/apps/demo-shop/staging` still has its connections table; `/apps?view=map` returned 200.
- **Not exercised:** a signed-in browser session (how the opened row looks).

## TypeScript compilation once (13 October 2026)

TypeScript template PR [#36](https://github.com/samclement/swhurl-app-template-typescript/pull/36), released as immutable tag `v0.2.2` at `0c0d3c7`, compiles/type-checks in Docker once, runs tests against that JavaScript, and copies it through the required check stage into `checked-runtime`. The generated Container workflow opts in together with the Dockerfile; older callers retain their runner checks when upgrading only the shared workflow. Tests and development dependencies stay out of the runtime image.

- **Offline and CI:** `make check` passed before the template and catalogue commits (734 tests, schemas, app policy, all 32 rendered template combinations, OTel fixtures and lint); host/fixture shell syntax and every workflow bash step passed. All seven TypeScript image builds and smoke tests passed locally and in GitHub Template runs [38471302551](https://github.com/samclement/swhurl-app-template-typescript/actions/runs/38471302551) and [38471550477](https://github.com/samclement/swhurl-app-template-typescript/actions/runs/38471550477), including SQLite migration/write/restart persistence. Deliberately invalid types, a failing test and an older Dockerfile with the new target each stopped image creation. The runtime contains compiled JavaScript, with no test directory or TypeScript compiler.
- **Existing app:** reviewed Copier update [demo-shop PR #3](https://github.com/samclement/demo-shop/pull/3), merged at `71e0154`, adopts the Dockerfile and workflow input while preserving its custom code and dependency lock. Its 16 tests and read-only image smoke test passed locally and in GitHub. The main run's log contains one compiler execution and one 16-test success summary; the later image push reused cached compilation and tests, and no separate runner type-check/build script ran.
- **Sample timings:** demo-shop's main workflow [38472209797](https://github.com/samclement/demo-shop/actions/runs/38472209797) took 54 s from creation to completion, against 66 s for [38250787149](https://github.com/samclement/demo-shop/actions/runs/38250787149). Its PR check [38472020151](https://github.com/samclement/demo-shop/actions/runs/38472020151) took 58 s against 72 s for [38250124574](https://github.com/samclement/demo-shop/actions/runs/38250124574). These are individual observations, with runner/cache variation; they do not establish an average speedup or include the subsequent GitOps rollout.
- **Catalogue and console:** platform commit `e8eec77` pins the release and documents adoption. Validate [38472196916](https://github.com/samclement/swhurl-platform/actions/runs/38472196916) and publish [38472368469](https://github.com/samclement/swhurl-platform/actions/runs/38472368469) passed; bot commit `e3b2fe1` deployed console image `src-0cc2251d3b1d27d8`. Successful notification-checker and dashboard jobs ran on this image after the rollout.
- **Image delivery:** GHCR accepted `demo-shop:8-71e0154` at 21:39:58 UTC, but GitHub's webhook deliveries had no new package event and Flux's last scan was 20:56:34. `make app-hooks` with the existing age key explicitly selected reported every webhook in place. A GitHub test ping returned 200 at 21:46:11; the scan at 21:46:12 selected the new digest, image automation committed `a1a77e8`, and Offers updated the source in `9d3c6dc`. No Flux-owned manifest was applied by hand. The missing publication event is a follow-up in [plan section 0](plan.md#0-where-this-paused-and-what-is-left); recovery and the hourly fallback are documented with the [image webhook](services.md#image-webhook).
- **Live:** `make flux-reconcile` applied `9d3c6dc`; `make verify-platform` passed. `make app-status APP=demo-shop ENV=staging` reported Healthy, 1/1 Ready, desired image `8-71e0154` at digest `e583fdecf515…` running, and TLS Ready. Both staging-demo-shop and console return HTTP 301 and signed-out HTTPS 302. Through Service port-forwards with the identity header supplied directly, the app's `/`, `/healthz` and `/openapi.json` returned 200, `/` returned `latestOrders`, and the console's app page returned 200 and showed `8-71e0154`.
- **Not exercised:** real Google-signed-in browser requests, repeated timing benchmarks, a brand-new repository created from this release, or adoption by the remaining TypeScript apps. Production promotion was not performed.

## Tested PR image reuse (13 to 14 October 2026)

Delivered with helper commits `5b917c3` and `3c1be32`, catalogue commit `53d4ac7`, TypeScript template `v0.2.4` (`f1a7ac6`, template PR #38) and Kotlin template `v0.2.3` (`0d8997d`, template PR #25). Both templates passed their seven GitHub combinations on PR and main; the default combination exports an attested OCI image, loads its runtime for a smoke test, and proves the config matches the retained export. All 32 rendered platform-policy combinations, `make check` (747 tests), Ruff, ShellCheck and all host/fixture `bash -n` checks passed.

The 13 helper tests cover equal source trees across commit identities, changed source/base inputs, expiry, failed and fork runs, unsupported Dockerfiles, corrupt archives and forged proof, runtime loading/config mismatch and publication refusal on altered archives, wrong destinations or changed published digests. A real local OCI copy preserved the manifest digest, and a real daemon-transport load preserved its runtime config. The template export check stopped the initial unsupported attestation-plus-Docker-load build before smoke testing; the corrected flow exports OCI once and loads only its runtime, keeping the original archive and provenance.

### Exact image publication

| App | Reviewed Copier adoption | Successful PR → main runs | Published staging image |
| --- | --- | --- | --- |
| demo-shop | PR #9, merged `394096f` | [PR 38480786001](https://github.com/samclement/demo-shop/actions/runs/38480786001) → [main 38480980997](https://github.com/samclement/demo-shop/actions/runs/38480980997) | `ghcr.io/samclement/demo-shop:21-394096f@sha256:cee493c856a252dbed66e403a1ac799815922257956c13faa4a4abcc25ecba35` |
| demo-notifier | PR #5, merged `75c4a0c` | [PR 38480795998](https://github.com/samclement/demo-notifier/actions/runs/38480795998) → [main 38481060698](https://github.com/samclement/demo-notifier/actions/runs/38481060698) | `ghcr.io/samclement/demo-notifier:9-75c4a0c@sha256:ff1387f59d4d759381fcfa64083c1f9e55a35e9f54a8f235748689389d938e68` |

Each main log reports `matching tested PR image` and publishes the exact OCI root digest from its PR's proof. Main skips Buildx setup, build and smoke testing. The downloaded OCI indexes contain SLSA provenance v1 whose subject matches their runtime manifest; copying the complete root digest preserves that provenance. The app source trees match across PR checkout and squash merge (`a768fdf9779b6c117bbed67e8020ddf897a0e2c3` and `4c4802407fd31c2de5dbe93d145411105dea29c1`). Copier changed only the caller and saved template version on these final PRs; concurrent Renovate dependency changes stayed in their own commits.

A real mismatch also passed: a dependency update landed between demo-shop PR #6's check and merge. [Main run 38478903878](https://github.com/samclement/demo-shop/actions/runs/38478903878) reported no matching tested image, compiled once, passed its 16 tests and smoke test, then published normally.

### Sample CI job times

| App | Prior normal main job | Final matching main job | Final PR job |
| --- | --- | --- | --- |
| demo-shop | 51 s ([run 38472209797](https://github.com/samclement/demo-shop/actions/runs/38472209797)) | 35 s | 53 s |
| demo-notifier | 95 s ([run 38251176159](https://github.com/samclement/demo-notifier/actions/runs/38251176159)) | 30 s | 119 s |

These are individual jobs from start to completion, not averages or a controlled benchmark; workflow versions, caches and registry latency differ. They exclude runner queue time and Flux rollout. Retention/export work happens on the PR. The observed changed-input shop rebuild took 73 s, illustrating that matching and artifact lookup have overhead on the ordinary build path as well.

### Live verification

Image automation pinned the final shop image in `054a906` and notifier image in `368e908`; the Offers workflow recorded the shop source in `07a2e17`. Automatic console pin `ee4997b` deploys `src-b40c2c302f7cd803`. At that revision `make flux-reconcile`, `make verify-platform` and both staging `make app-status` checks passed: both reused images run with 1/1 ready replicas, the shop's TLS is Ready, and console tooling matches Git. Notification and dashboard checker jobs scheduled at 23:01 UTC on 13 October succeeded on the new image.

Signed-out shop and console requests returned HTTP 301 and HTTPS 302 with certificate verification enabled. Through a temporary Service port-forward, the shop returned 200 for `/healthz`, `/openapi.json` and `/` with a simulated user header. This does not exercise a real Google-signed-in browser session.

The configured package hooks reported successful prior deliveries but these publishes again needed signed GitHub pings to trigger the normal image scan and Git automation, as in the earlier TypeScript build change. Fixing that existing delivery gap remains tracked in the plan. Rapid bot pushes also left a cancelled GitHub Pages deployment active; it was cancelled through the Pages API and the latest publish retried. No throwaway app repositories, packages or cluster services were created for this change.

## Skopeo dependency repair and remaining template adoption (14 October 2026)

The six remaining Copier adoption PRs compiled and passed their app tests, then stopped at OCI runtime loading: Quay returned `MANIFEST_UNKNOWN` for the helper's pinned rolling Skopeo digest `97772f3…`. No failing app PR merged. All six existing staging instances were Healthy at platform `9acbd9a`, with matching desired/running images and 1/1 ready replicas; `make verify-platform` passed.

The repair pins upstream `v1.22.3-immutable` at `c0ee1f4…`. The old and replacement images both report Skopeo 1.22.3, upstream commit `92397d5ba399784c6e2f9f229a4244b724743dba`. The 13 helper tests passed. A real copy of demo-shop's retained OCI export preserved root digest `cee493c…` with its provenance, and loading its runtime through the daemon transport preserved config `5206f6e…`. Helper `bd20f00` passed `make check` (747 tests, 32 policy combinations), was pushed to main and reconciled. Console publish run `38511477007` succeeded; automatic pin `2804ab1` deploys `src-4e9c6f911297ec33`. Platform verification passed and both checker jobs scheduled at 04:29 UTC succeeded on that image.

TypeScript repair [PR #39](https://github.com/samclement/swhurl-app-template-typescript/pull/39), merged `ce4745d`, passed all seven combinations on [PR run 38511426004](https://github.com/samclement/swhurl-app-template-typescript/actions/runs/38511426004) and [main run 38511573821](https://github.com/samclement/swhurl-app-template-typescript/actions/runs/38511573821) before release `v0.2.5`. Kotlin repair [PR #26](https://github.com/samclement/swhurl-app-template-kotlin/pull/26), merged `ac45c53`, passed all seven combinations on [PR run 38511427982](https://github.com/samclement/swhurl-app-template-kotlin/actions/runs/38511427982) and [main run 38511877416](https://github.com/samclement/swhurl-app-template-kotlin/actions/runs/38511877416) before release `v0.2.4`. Each default combination proved the retained OCI export matches the smoke-tested runtime. The catalogue pins these reviewed release commits.

### All eight apps adopted and reused their tested images

Reviewed Copier diffs preserve each app's custom source, current dependency files/locks, migrations and API/event documents. Renovate updated @hono/node-server separately in five TypeScript apps during this work; those main commits were included before the final PR checks. The Kotlin PR's workflow conflict markers were resolved. Every final PR passed compilation/tests, its read-only image smoke test and retained OCI proof before merging.

| App | Template / reviewed PR | Successful PR → main runs | Published staging image | PR / main job time |
| --- | --- | --- | --- | --- |
| demo-orders | TypeScript v0.2.5 · [#3](https://github.com/samclement/demo-orders/pull/3) | [PR 38511981139](https://github.com/samclement/demo-orders/actions/runs/38511981139) → [main 38512180394](https://github.com/samclement/demo-orders/actions/runs/38512180394) | `ghcr.io/samclement/demo-orders:12-6009ee1@sha256:5f41a0210a94334ee78b65267015acdaf7ab0ce86ab1f65110a4a30b57303365` | 82 s / 44 s |
| demo-shopper | TypeScript v0.2.5 · [#3](https://github.com/samclement/demo-shopper/pull/3) | [PR 38511982369](https://github.com/samclement/demo-shopper/actions/runs/38511982369) → [main 38512182102](https://github.com/samclement/demo-shopper/actions/runs/38512182102) | `ghcr.io/samclement/demo-shopper:12-31ccb73@sha256:498f44f23b937797adf1b607efcd98250d7ba6c74e98bb3da65911392b3360fc` | 61 s / 55 s |
| swhurl-try-10 | TypeScript v0.2.5 · [#4](https://github.com/samclement/swhurl-try-10/pull/4) | [PR 38511983220](https://github.com/samclement/swhurl-try-10/actions/runs/38511983220) → [main 38512183575](https://github.com/samclement/swhurl-try-10/actions/runs/38512183575) | `ghcr.io/samclement/swhurl-try-10:15-d3897b0@sha256:58bb84f4a30bb2f78711722e4f0b4c195328dfc00c4418022bb4b3abd1e07a9d` | 69 s / 36 s |
| swhurl-try-11 | TypeScript v0.2.5 · [#4](https://github.com/samclement/swhurl-try-11/pull/4) | [PR 38511983937](https://github.com/samclement/swhurl-try-11/actions/runs/38511983937) → [main 38512120466](https://github.com/samclement/swhurl-try-11/actions/runs/38512120466) | `ghcr.io/samclement/swhurl-try-11:14-8f4c279@sha256:09b922162533528dfe382daef414eb00bfd720bc910e79295d98141023a338fd` | 59 s / 42 s |
| swhurl-try-12 | Kotlin v0.2.4 · [#6](https://github.com/samclement/swhurl-try-12/pull/6) | [PR 38512447111](https://github.com/samclement/swhurl-try-12/actions/runs/38512447111) → [main 38512838412](https://github.com/samclement/swhurl-try-12/actions/runs/38512838412) | `ghcr.io/samclement/swhurl-try-12:23-207f637@sha256:2cca5673b17171c62b823211aa4e9c3d10b3e41fac9c8c945a83a544dbf74c44` | 220 s / 36 s |
| swhurl-try-13 | TypeScript v0.2.5 · [#4](https://github.com/samclement/swhurl-try-13/pull/4) | [PR 38511988684](https://github.com/samclement/swhurl-try-13/actions/runs/38511988684) → [main 38512184911](https://github.com/samclement/swhurl-try-13/actions/runs/38512184911) | `ghcr.io/samclement/swhurl-try-13:16-a368e36@sha256:02cc4a676765a043a101b8d943c67c9c0006f329f03a8edab4601be87cfa0d2a` | 69 s / 30 s |
| demo-shop | TypeScript v0.2.5 · [#10](https://github.com/samclement/demo-shop/pull/10) | [PR 38511820680](https://github.com/samclement/demo-shop/actions/runs/38511820680) → [main 38512042629](https://github.com/samclement/demo-shop/actions/runs/38512042629) | `ghcr.io/samclement/demo-shop:23-e7b188b@sha256:a117f0a7b6001e3a760502589d5eb243770800956c070cb300003c6ab4fae551` | 44 s / 40 s |
| demo-notifier | Kotlin v0.2.4 · [#6](https://github.com/samclement/demo-notifier/pull/6) | [PR 38512448370](https://github.com/samclement/demo-notifier/actions/runs/38512448370) → [main 38512737617](https://github.com/samclement/demo-notifier/actions/runs/38512737617) | `ghcr.io/samclement/demo-notifier:11-b0ff0cd@sha256:235c809eb8695740b0d77c26310abd3504333ee28a8d195252c23f653a69b4d3` | 112 s / 44 s |

Each main log reports `matching tested PR image` and publishes the exact OCI root digest exported on its PR. Buildx setup, image building and smoke testing are skipped on all eight matching main runs. The root digest preserves the PR's build provenance with the runtime. These job times include setup, artifact work and cleanup; they exclude runner queue time and Flux rollout and vary with cache and registry latency. They are samples, not a controlled speed comparison.

### Staging and platform verification

Catalogue commit `37c7e7e` passed `make check` (747 tests, all 32 policy combinations), Ruff, ShellCheck and documentation validation. It also expands the canonical [build optimisation guide](apps.md#compiling-typescript-once) with adoption requirements, fallback behaviour, provenance and storage/timing trade-offs. Automatic pin `f6ef5bd` deploys the matching console/checker image `src-90c087ac99e4ba50`; both checker jobs scheduled at 04:45 UTC succeeded on it.

At platform `f6ef5bd`, `make flux-reconcile`, `make verify-platform` and all eight staging `make app-status` checks passed: each app is Healthy, running its published tested digest with 1/1 ready replicas. All five web apps have Ready TLS; Service port-forwards returned 200 for `/healthz` and each API description, and signed-out ingress requests returned HTTP 301 and verified-TLS HTTPS 302. A real Google-signed-in browser session remains unexercised by this rollout. No production pin changed and no promotion ran.

Image automation scanned these publications and committed every staging pin without manual GitHub pings. Concurrent image-pin writers caused a transient rejected push (`cannot lock ref`, `774824b` versus `64b3124`); both commits reached main, every image automation became Ready and Flux fetched the subsequent revision. The earlier intermittent package-event delivery gap remains tracked separately. No new app repository, package, service, credential or backup destination was created.

## New app creation speed (14 October 2026)

### Baseline

Submitted Kotlin web/no-database/no-API/no-events app `swhurl-try-16`, team `demo`, authenticated exposure, through the deployed console's `/new/repo` route at 05:05:07 UTC. The request used a Service port-forward and a hand-set identity header; it exercises the deployed creation job, not Google browser sign-in. The catalogue used Kotlin `v0.2.4` (`ac45c53`). [Image run 38514791717](https://github.com/samclement/swhurl-try-16/actions/runs/38514791717) passed; [platform PR #66](https://github.com/samclement/swhurl-platform/pull/66) auto-merged as `d05a6e8`.

| Milestone | Seconds after submission | Evidence |
| --- | --- | --- |
| Image workflow observed complete | 148 | Build 72 s, smoke test 16 s, publication 5 s; dependency layer cached, app compilation and `jlink` ran |
| Platform PR observed open | 169 | Console job 13 finished at 05:07:50 UTC |
| Merge accepted | 252 | GitHub `merged_at` 05:09:20 UTC; gate's merge step took 71 s, including the full `make check` |
| Deployment created | 278 | Observed Kubernetes Deployment |
| Certificate Ready | 309 | Certificate Ready condition transition at 05:10:17 UTC |
| Deployment Available | 312 | Available condition transition at 05:10:20 UTC |
| Verified HTTPS sign-in redirect | 353 | HTTP 301 and HTTPS 302, certificate verification enabled |

Workflow and PR observations were polled roughly every five seconds; readiness rows use Kubernetes condition timestamps. The HTTPS observer initially saw Traefik's self-signed default certificate just after the Certificate became Ready, stopped, and was resumed; 353 s is the confirmed upper bound, not the instant the route first became usable. `make app-status APP=swhurl-try-16 ENV=staging` reports Healthy, 1/1 ready, matching digest and Ready TLS. `make verify-platform` passed at `d05a6e8`. No database or app Secret was created. The repository, package and staging instance remain for operator cleanup.

### Changes and validation

Kotlin [template PR #27](https://github.com/samclement/swhurl-app-template-kotlin/pull/27), merged as `03872aa`, releases `v0.2.5`: an independent `java-runtime` Docker stage for `jlink`, shared registry cache tags keyed by effective Gradle kind/database/API settings, legacy cache imports, and four one-second container liveness observations instead of fixed ten-second waits. SQLite still checks migrations, writes and persistence across restart. The seven-combination [PR run 38515364232](https://github.com/samclement/swhurl-app-template-kotlin/actions/runs/38515364232) and [main run 38515618757](https://github.com/samclement/swhurl-app-template-kotlin/actions/runs/38515618757) passed, including retained OCI/runtime identity proof on the default combination. The main builds wrote the new public cache tags. Every workflow shell block passed `bash -n`; an extracted liveness function observed a healthy container four times and failed on the second observation of a crashed one. Failures after that observation window remain outside the smoke test.

Platform `4a87c7c` limits new-app merge-result validation to parallel `check-repo` and `check-apps`, retaining the scope, current-head validation, hold-label and base-race checks. The unit-registration comment now agrees with the frozen test fixture. `FakeRunner` tests prove new-app checks precede the push; failed validation, a moved base and shared/encrypted changes cannot push. Operator commits still require full `make check`; it passed 749 tests, all 32 staging/production policy combinations, schemas, lint and collector fixtures, and host/fixture `bash -n` passed. No protected Flux-system file was changed. [Console publish 38515985648](https://github.com/samclement/swhurl-platform/actions/runs/38515985648) pinned `src-38226a17dc2ca9d6` in `9b99499`; reconciliation and platform/app verification passed, and both checker jobs scheduled at 05:21 UTC succeeded on it.

Catalogue `89a666e` pins the tested Kotlin release commit. `make check` passed again with that pin. [Publish 38516349011](https://github.com/samclement/swhurl-platform/actions/runs/38516349011) pinned `src-ddcdf7bf68de1adf` in `4196932`. A verification started during the console/notify rollout reported those two units reconciling; after they settled, `make verify-platform` passed. Both checker jobs scheduled at 05:26 UTC succeeded on the new image.

### Equivalent creation after deployment

Submitted `swhurl-try-17` through the updated deployed console at 05:25:22 UTC with the baseline's same stack, features, description, team and exposure. Its Copier answers record `v0.2.5`. [Image run 38516590629](https://github.com/samclement/swhurl-try-17/actions/runs/38516590629) passed; its log shows the `java-runtime` `jlink` stage `CACHED`, and app compilation/tests still ran. [Platform PR #67](https://github.com/samclement/swhurl-platform/pull/67) passed app-only Validate and the narrowed merge gate, auto-merging as `9ea0250`.

| Milestone or duration | Before (`swhurl-try-16`) | After (`swhurl-try-17`) |
| --- | --- | --- |
| Image build step | 72 s | 68 s |
| Smoke-test step | 16 s | 10 s |
| Complete image CI job, excluding queue | 115 s | 122 s |
| Image workflow observed complete after submission | 148 s | 159 s |
| Platform PR observed open after submission | 169 s | 178 s |
| Merge-verification step | 71 s | 21 s |
| Merge accepted after submission | 252 s | 212 s |
| Deployment Available after submission | 312 s | 247 s |
| Certificate Ready after submission | 309 s | 253 s |
| Verified HTTPS redirect observed after submission | 353 s upper bound | 260 s |

The narrowed gate removed 50 s in this pair, and app availability was about 65 s earlier. These are two individual fresh repositories, not a controlled benchmark. Runner setup, input verification, registry transfer and rollout times differ: the complete first-image workflow was slower after the change despite the cached runtime and shorter smoke test. Rollout variation also contributes to the availability difference. The baseline HTTPS observer interruption prevents attributing the full HTTPS difference to the optimisations. Prebuilt starter images or persistent runners were not implemented; compilation and CI setup remain first-image costs.

At `9ea0250`, `make verify-platform` passed, and `make app-status` for each of the 15 registered instances reported Healthy. Both apps answered signed-out HTTP with 301 and HTTPS with 302 using certificate verification. Service port-forwards returned 200 from `/healthz` and `/` with a simulated signed-in identity; `swhurl-try-17` reported the correct app name and user caller. A real Google-signed-in browser request remains unexercised. Both apps use existing telemetry, probes and digest verification; neither adds an app Secret, persistent volume, backup destination or cluster service beyond its normal app resources.

**Kept by the operator:** [swhurl-try-17](https://github.com/samclement/swhurl-try-17), its GHCR package and staging instance remain as a current-template example and timing reference. Owner cleanup remains for [swhurl-try-16](https://github.com/samclement/swhurl-try-16) and its GHCR package. The older baseline instance removal is recorded in [timing app cleanup](#timing-app-cleanup-14-october-2026).

### Timing app cleanup (14 October 2026)

The operator authorised cleanup, then chose to keep the updated timing app before any removal was committed or applied. `swhurl-try-17/staging`, its repository and package remain as a current-template example and timing reference. `make app-remove APP=swhurl-try-16 ENV=staging` removes only the older baseline app folder, Flux unit file and unit registration through Git. Neither timing namespace has a PVC or application Secret; their only Secrets are Helm release records and TLS certificates. No shared NATS users, Reloader configuration, real credentials or backup destination changed.

GitHub owner cleanup remains: repository `samclement/swhurl-try-16` and its same-named container package. Keep the `swhurl-try-17` repository and package. The current `gh` token has no `delete_repo` scope; both package metadata requests returned 403 requiring `read:packages`, so it cannot manage those packages either. Credentials were not expanded or borrowed from the console. Repository settings and [the owner's packages](https://github.com/samclement?tab=packages) are the deletion entry points.

For the next optimisation review, two local Copier renders from Kotlin `v0.2.5`, with distinct names and descriptions and the same web/no-database/no-API/no-events answers, were compared across the files Docker copies. Their only differing build input is `src/main/resources/application.properties`, which embeds `micronaut.application.name`. The earlier CI logs time `check shadowJar copyAgent` at 52.1 s before and 44.3 s after the runtime-stage change. Separating identity from compiled inputs could let the existing shared BuildKit cache reuse that stage; actual savings and local/deployed identity require a prototype. No optimisation code was changed in this cleanup.

Cleanup commit `f46ec79` passed `make check` (749 tests and all 32 template policy combinations), was pushed and reconciled. `make verify-platform` passed. Kubernetes lists no `swhurl-try-16-staging` namespace, no `app-swhurl-try-16-staging` Flux unit and none of its three image-automation resources. `make app-status APP=swhurl-try-17 ENV=staging` reports Healthy with 1/1 ready and Ready TLS; signed-out HTTP returns 301 and HTTPS returns 302 with certificate verification. Its Git files are restored unchanged and its repository/package must be kept.

The next proposal uses the existing cache: [Docker reuses layers whose inputs match](https://docs.docker.com/build/cache/optimize/), and [Micronaut supports configuration from environment variables and property placeholders](https://docs.micronaut.io/5.2.x/core/). The choice between runtime identity and a final packaging/configuration step needs a prototype that preserves local defaults as well as deployed naming. A single prebuilt default image remains a later option if cache downloads consume the savings; a persistent builder adds operational maintenance and is lower priority for occasional new-app creation.

## Undeployed test repository and retained data cleanup (14 October 2026)

The operator authorised deleting the undeployed GitHub repositories and their GHCR packages, and cleaning up `test-5` on the cluster. The GitHub repositories `samclement/test-1`, `test-2`, `test-3`, `test-4`, `test-5`, `swhurl-try-7`, `swhurl-try-8`, `swhurl-try-9`, `swhurl-try-14`, `swhurl-try-15` and `swhurl-try-16` are deleted; each DELETE succeeded and its subsequent repository GET returned 404. Before deletion, a live check found no Flux app unit, HelmRelease or workload for any of them. Deployed repositories `swhurl-try-10`, `swhurl-try-11`, `swhurl-try-12`, `swhurl-try-13` and `swhurl-try-17` are kept.

`make destroy-data TARGET=pvc/test-5-staging/test-5 CONFIRM=pvc/test-5-staging/test-5` passed its dry-run guards, then removed the claim and PV `pvc-d7d26dc1-d1a6-4cab-b58d-51fc5f5dce51`. The local-path provisioner logged successful deletion of its host directory at 07:08:07 UTC. The abandoned `test-5-staging` namespace, containing only its default ConfigMap, default ServiceAccount and TLS Secret after data removal, is also gone. Existing backups remain subject to normal retention. `make verify-platform` passed after the live cleanup, and `make app-status APP=<app> ENV=<env>` reported Healthy for all 14 remaining instances with 1/1 ready replicas and matching image digests.

All 11 same-named GHCR container packages are also deleted, including their 68 package versions. A separate local classic token with `read:packages` and `delete:packages` supplied package access; the fine-grained repository cleanup token cannot manage packages. Before deletion, a live check found no workload, HelmRelease or ImageRepository using those packages. Each package DELETE succeeded and its subsequent GET returned 404; the final owner package listing contains none of the 11 targets and still contains all five deployed test packages. Local cleanup credentials are SOPS-encrypted under the Git-ignored `secrets/` directory and are not deployed to the cluster.

## Feature flags stage 1 (14 October 2026)

Typed feature flags declared in `swhurl.yaml` ([apps](apps.md#feature-flags); [plan section 20](plan.md#20-feature-flags--proposed-14-october-2026-not-started)). Nothing new runs in the cluster.

- **Templates `v0.2.6`:** TypeScript [PR #40](https://github.com/samclement/swhurl-app-template-typescript/pull/40) (`5462053`) and Kotlin [PR #28](https://github.com/samclement/swhurl-app-template-kotlin/pull/28) (`3ace0c1`), each tag on a commit with the same tree as the tested PR. All eight Template workflow combinations passed on each, three of them with `flags=example`.
- **Locally, before the PRs:** the `flags=example` web image answered `HELLO FROM FLAG-APP` with `SWHURL_ENV=staging` and `hello from flag-app` with `prod` and with no environment, in both stacks (podman). A boolean set to `"yes"` failed the TypeScript build, and six bad declarations failed `./gradlew flags`, each with the platform's message. Every flag type, a keyword name (`` `in` ``) and a string with quotes and `$` compiled in Kotlin; removing a flag the example code reads failed the compile at that line.
- **Pinned** in `STACK_REVISIONS`; `make check-templates` passed all 64 combinations.
- **Spike for stage 2** (local podman, NATS 2.15.0, `nats@2.29.3`, `jnats 2.26.4`): findings in [plan section 20](plan.md#spike-findings-14-october-2026-local-podman-nothing-deployed).

Not exercised: an app created from `v0.2.6` on the cluster; an existing app's Renovate update to `v0.2.6`.

## Feature flags stage 2 (14 October 2026)

Every app instance has its own NATS key, and apps on templates `v0.2.7` watch their flag overrides ([apps](apps.md#feature-flags)).

- **Identities** (`6f40614`): `make app-sync` created keys for the six instances without events (`demo-shop` staging and prod, `demo-shopper` staging, `swhurl-try-11` staging and prod, `swhurl-try-17` staging). After `make flux-reconcile` all units were Ready at that revision; each of the six restarted once and was Ready with its own `SWHURL_EVENTS_NKEY`. `make verify-platform`: NATS running and all nine existing streams and consumers present. Its only failures were the SQLite backups (28 h old: the installed host unit predates `make backup-sqlite`) and the console image not yet deployed.
- **Buckets:** unit `platform-flags` Ready; `flags-staging` and `flags-prod` Ready in NATS.
- **Templates `v0.2.7`:** TypeScript [PR #41](https://github.com/samclement/swhurl-app-template-typescript/pull/41) (`fcaa769`) and Kotlin [PR #30](https://github.com/samclement/swhurl-app-template-kotlin/pull/30) (`38c6d57`), each with all eight Template combinations passing. Kotlin's `main` run failed once in the worker, SQLite, events and flags smoke test: the test stopped the container about 4 s after start, before the JVM had migrated. It passed on re-run, and in five local runs. Locally, against NATS 2.15.0 with the platform's generated permissions and real nkeys, both stacks changed their answer on a put, kept the override across a restart, ignored a wrong type, returned to the declared value on delete, and with NATS unreachable answered `/healthz` 503 for 5 s, then 200 with declared values.
- **Live** (`40da68b`, throwaway `swhurl-try-18` staging from `v0.2.7` with `flags=example`): `app-new` created its key. It answered `HELLO FROM SWHURL-TRY-18` (declared). After `nats kv put flags-staging staging.swhurl-try-18.shout false`, run with the console's NATS key from a temporary `nats-box` pod in `console`, the same pod answered `hello from swhurl-try-18`. That held after `rollout restart`; deleting the key brought back `HELLO …`. The app logged `flag override set` and `flag override cleared`. The console's user was refused another app's reply subject.

Not exercised: a Kotlin app on the cluster with overrides; a first promotion creating production's key for an app without events; the console's own deployment using its NATS Secret (stage 3).

## Feature flags stage 3 (14 October 2026)

The app page's **Feature flags** card sets and clears overrides ([console](console.md#use-it), [apps](apps.md#feature-flags)).

- **Deployed:** `d3f5eaa` (console image `src-568b72c7a51cac04`, deployed by `cd053d0`). The console Deployment reads the `console-nats` Secret, and its two CronJobs ran on the new image. `55370b4` read `swhurl-try-18`'s flags into `offers/flags.json` with `make app-offers`. It also fixes that command, which on any change to a single instance handed `True` to the policy check as the instance's folder (an existing bug; the Offers workflow's `--all` was not affected).
- **Live,** through a port-forward to the console with the identity and `Origin` headers that oauth2-proxy and a console page send: the card showed `shout` as boolean, declared `true`, no override. **Set** `false` answered 303 to the card; the card then showed override `false`, and the app answered `hello from swhurl-try-18`. **Clear** brought back `HELLO FROM SWHURL-TRY-18`. `yes` was refused with 400. The same app pod ran throughout. The audit log has `[AUDIT] sam.clement@gmail.com flag swhurl-try-18/staging shout = false` and `… cleared`.
- **Checks:** `make check` passed. The console's NATS client was tested against NATS 2.15.0 with the generated console permissions: read, set, clear; an unknown key refused; a missing bucket reported. Its signatures match RFC 8032 test 1 and openssl.

Not exercised: the card in a real signed-in browser; production overrides; the Offers workflow writing `flags.json` after a new image.

## Feature flags stage 4 (15 October 2026)

The **Feature flags** card shows when each override was set, marks one older than 14 days, and adds a row for an override whose flag the running image no longer declares ([console](console.md#use-it), [apps](apps.md#feature-flags)).

- **Deployed:** `93817d5` (console image `src-f05750d73857f1ec`, deployed by `a5a432d`). The console now lists an app's keys with `$JS.API.STREAM.INFO.KV_flags-<env>` and a subject filter, a request its NATS user already had.
- **Live** on the throwaway `swhurl-try-18`, through a port-forward to the console with the identity and `Origin` headers: **Set** `shout` = `false` (303). `swhurl-try-18` `ec421df` then deleted the flag from `swhurl.yaml` and the code. Its staging image deployed (`4e24567`), and the Offers workflow removed its `offers/` (`4b7de7d`), since the image offers nothing. The card then showed `shout | not declared | false, set today | unused` with **Clear** only. **Clear** answered 303, and the card says the image declares no flags. The audit log has `[AUDIT] sam.clement@gmail.com flag swhurl-try-18/staging shout cleared`. This also exercised the Offers workflow after a new image.
- **Checks:** `make check` passed. The 14-day mark is covered by a test with a 20-day-old override. `make verify-platform` fails only on SQLite backups 37 h old (the host backup unit, operator).

Not exercised: an override older than 14 days on the cluster; the card in a real signed-in browser; production overrides.

## Needs and grants stage 1 (15 October 2026)

[Plan section 21](plan.md#21-needs-and-grants-in-swhurlyaml-then-egress--decided-15-october-2026-not-started), stage 1: wording, and `autoDeploy` dropped from the templates.

- **Platform:** `b26f5b0` gives each `swhurl.yaml` field a kind (identity, need, offer, grant) in `declaration.py`, tested against the [`swhurl.yaml`](apps.md#swhurlyaml) table; `autoDeploy` is accepted and ignored (a file without it auto-deploys). Console image `src-70a778150e1b8869` (deployed by `f422cbd`).
- **Live**, through a port-forward to the console with the identity header: the Use and Connect captions say access, calls and subscriptions are granted on the platform, and the "Call this from my app" and "Subscribe to its events" boxes point at the New app form and Connect to an app, not `swhurl.yaml`. The Scale form reads the running image's `swhurl.yaml` at its tag's commit: `demo-notifier/staging` (Kotlin) shows "cpu request 100m, memory request 192Mi, memory limit 384Mi"; `demo-shop`, `demo-orders` and `demo-shopper` show "declares no minimum". `make verify-platform` passed.
- **Templates `v0.2.8`:** TypeScript `4584ef7` (PR #43), Kotlin `e865907` (PR #32): `swhurl.yaml` under one comment per kind, ending with a note that grants are set on the platform, and no `autoDeploy`; README, the call helper's error and the events comments point calls and subscriptions at the platform. All template CI combinations passed on the PRs and on `main`; pinned in `STACK_REVISIONS`.

Not exercised: a new app created from `v0.2.8` (`make check-templates` renders every combination through `app-new` offline); the pages in a real signed-in browser. Existing apps still carry `autoDeploy: true` until they take the template update.

## Needs and grants stage 2 (15 October 2026)

[Plan section 21](plan.md#21-needs-and-grants-in-swhurlyaml-then-egress--decided-15-october-2026-not-started), stage 2: grants leave `swhurl.yaml`.

- **App repositories:** the three that still held a grant dropped it by PR (the instances already held each one): `demo-shop` #12 (`calls`, merged as `c9a263b`), `demo-shopper` #8 (`calls`, `53f1668`), `demo-notifier` #7 (`events.subscribe`, `a82c785`). Their staging images deployed (`221f6df`, `f1a7470`, `5b01f5a`), and the Offers workflow passed on each.
- **Platform:** `ea79a0b`: `declaration.py` refuses `team`, `exposure`, `alerts`, `calls` and `events.subscribe` wherever the file is read, naming the command (`samclement/demo-shop@346bbfb:swhurl.yaml: calls: a grant, set on the platform, not in this file (make app-calls, or the console); remove it`). `app-new` takes grants only as flags or New app form choices. Console image `src-aca200e4f6a901d3` (`106a940`).
- **Production:** `demo-shop/prod` ran `346bbfb`, whose file held `calls`. It was promoted to `30-c9a263b` (`30c2e74`), carrying the eight earlier staging changes (dependency and template updates). It is Healthy at that revision.
- **End check:** each of the 15 instances' `swhurl.yaml` passes `declaration.read` at its image's commit and at the default branch (0 refused). `make check` passed (767 tests, 64 template renders), and so did `make verify-platform`.

Not exercised: creating a new app after the change (the template renders go through `app-new` offline in `make check-templates`).


## Needs and grants stage 3a (16 October 2026)

[Plan section 21](plan.md#21-needs-and-grants-in-swhurlyaml-then-egress--decided-15-october-2026-not-started), stage 3a: one commit per staging image.

- **Change:** `5f5105f`. An `image-dispatch` Alert on the apps' ImagePolicies sends to a `githubdispatch` Provider (`github-dispatch`), which starts the Deploy workflow (`.github/workflows/deploy.yml`, replacing the Offers workflow). `make app-deploy` reads the newest tag the policy's filter accepts from GHCR, and its digest (the sha256 of the stored manifest, which matched Flux's `latestRef` for `demo-shop:34-5dcc9c2`), then the image's offers; the run commits both. The 10 staging ImageUpdateAutomations and the setter markers are gone (`kubectl -n flux-system get imageupdateautomations`: none). Console image `src-e83d068f6a619c6c` (`57983e1`); both CronJobs scheduled on it at 04:09.
- **Token (operator's choice):** the console's `GITHUB_TOKEN`, a fine-grained token for `swhurl-platform` only (it reads the repository, gets 404 on a private one), with no expiry; `POST /dispatches` returned 204 and GitHub named `contents=write`. Copied with sops into `platform/image-automation/dispatch-secret.sops.yaml` without being printed; `make check-secrets` compares the two copies.
- **End check:** a README commit to `swhurl-try-18` (`2146eec`, 04:06:43) reached staging in one bot commit, `ef1f612` `deploy: swhurl-try-18 (deploy workflow)` (04:08:23); the pod running `4-2146eec` was Ready at 04:08:57. The image was published and the dispatch run started at 04:07:42; that push gave one dispatch run, not one per policy.
- **Timing, push to Ready:** 134 s, against 68 to 89 s (median 77 s) for five deploys the same night through image automation (`demo-shop`, `demo-shopper`, `demo-orders`, `swhurl-try-10`, `swhurl-try-11`), whose tag commit landed 0 to 3 s after the build and pod Ready about 25 s later. The new path spends 41 s from dispatch to commit (5 s queued, 1 s first job, about 8 s for the second runner, 11 s tool setup of which 4 s is sops, 18 s deploy, check and commit), and 34 s from commit to Ready. The plan expected about 25 s more than before; it is about 55 s more.
- **Faster run (`a94eda9`):** one job (the new-image check first, no second runner), sops cached, the registry read for all apps in parallel, offers not read again for an unchanged image, and `check-apps` rendering in parallel. Two more README pushes to `swhurl-try-18`: dispatch to commit 23 s (sops not yet cached; deploy step 8 s) and 18 s (cached; 4 s queued, 8 s setup, 9 s deploy step), against 41 s before. From build finished to commit: 2 s median with image automation, 35 s, then 14 s and 11 s. Push to Ready was 111 s and 112 s; `swhurl-try-18`'s build took 65 to 73 s in all three runs, against 37 to 61 s for the five apps measured before, so most of what remains against the 77 s median is the build, not the deploy.
- **Validation:** `make check` passed (766 tests, 64 template renders); Validate passed on `5f5105f`; the push-started Deploy run read every staging app and changed nothing (25 s); `make verify-platform` passed, every app `newest image …, deployed`.

- **Removed (operator's approval):** `b461519`. Flux pruned the write GitRepository `swhurl-platform-write` and its Secret `flux-image-automation-git`; `make flux-install` no longer installs image-automation-controller and deleted its Deployment, ServiceAccount and the `imageupdateautomations.image.toolkit.fluxcd.io` CRD (each `NotFound`); the five remaining controllers are Ready. The GitHub deploy key `flux-image-automation` (write) was deleted; the repository has none. Console image `src-5d91e318dea084e4` (`8be6f0d`), both CronJobs scheduled on it at 05:10; Validate passed on `b461519`; `make verify-platform` passed with no warnings.

Not exercised: a refused offer holding an image live (unit-tested), a lost dispatch caught by the hourly run, and a new app created after the change. The [repository blueprint](repository-blueprint.html) still shows image automation and the Offers workflow: rebuild it with the `repository-blueprint` skill.

## Needs and grants stage 3b (16 October 2026)

[Plan section 21](plan.md#21-needs-and-grants-in-swhurlyaml-then-egress--decided-15-october-2026-not-started), stage 3b: what an image needs arrives with it.

- **Change:** `0199483`. `make app-deploy` reads `swhurl.yaml` at the new image's commit and writes port, health path, uid, telemetry and the resources floor into the staging release in the same commit as the tag; a port change also rewrites the callers' addresses and the NetworkPolicy. Before pushing, `app-deploy --refresh` against a scratch copy of the repository changed no staging instance. Validate passed.
- **Templates `v0.2.9`:** the first live push failed the app's own build: the shared workflow's smoke test published `18080:8080` whatever `swhurl.yaml` said. TypeScript `2902b31` (#45) and Kotlin `68b6722` (#33) map it to the declared port (8 checks each passed); pinned in `STACK_REVISIONS` (`1300d99`).
- **End check, port:** `swhurl-try-18` moved to port 9090 in code, Dockerfile and `swhurl.yaml` (`040b159`) and took workflow `v0.2.9` (`bb13eba`, pushed 06:09:48). One bot commit, `df3afa6` (06:11:01), changed the image to `11-bb13eba` and every port (three probes, the Service, the NetworkPolicy) to 9090, with no platform edit. The pod was Ready at 06:11:40 with its readiness probe on 9090 (112 s from push); `make app-status`: Healthy, running matches desired; the Service maps 9090 to 9090; signed out, `https://staging-swhurl-try-18.homelab.swhurl.com/healthz` answers 302 to sign-in.
- **End check, hold:** `resources: {cpu: "1"}` (`b3576df`) built and published `12-b3576df`; its Deploy run failed with `[ERROR] swhurl-try-18/staging: resources: the image's minimum {'cpu': '1'} at 1 replica(s) exceeds the namespace quota for requests.cpu`, committed nothing, and staging kept `11-bb13eba`. Reverted in `66f1ddc`.

Not exercised live: a kind change, a uid change on an instance with a volume, the drift hold for an app with production, `app-scale` below the minimum, and `--refresh` from the workflow (each unit-tested).

## Needs and grants stage 3c (16 October 2026)

[Plan section 21](plan.md#21-needs-and-grants-in-swhurlyaml-then-egress--decided-15-october-2026-not-started), stage 3c: databases and secret names follow the image.

- **Change:** `5ebe630`, with `6d8018c` (`app-secret` finds the age key as `check-secrets` does) and `b9ffeb4` (`app-status` names the app's own Secret). Before pushing, `app-deploy --refresh` on a scratch copy changed no staging instance (the two SQLite apps declare the size their volume has). `make check` passed (771 tests); the app-template fixtures were regenerated, with `smoke-data`'s production placeholder encrypted by the real `sops`.
- **Templates `v0.2.10`:** `secret(name)` (TypeScript `ac210c7`, #46; Kotlin `caa835d`, #34) fails with the name and `make app-secret APP=… ENV=… NAME=…`; READMEs document it; 8 checks each passed; pinned in `STACK_REVISIONS`.
- **End check, value first:** `make app-secret APP=swhurl-try-18 ENV=staging NAME=WEBHOOK_KEY` (a dummy value on stdin) wrote an encrypted `secret.sops.yaml` (no plaintext in it; `check-secrets` 0 errors) and the optional reference (`c97d24f`); its own unit decrypted it, and the pod had the value (sha256 compared, never printed) before any image declared it.
- **End check, name first:** `swhurl-try-18` pushed `secrets: [API_TOKEN, WEBHOOK_KEY]` (`52f0eb4`, 07:00:09). One bot commit, `46e7d12` (07:01:36), carried image `15-52f0eb4` and the names; the run warned `value missing for API_TOKEN`. The pod rolled out Healthy without `API_TOKEN` and with `WEBHOOK_KEY`; `make app-status` showed `API_TOKEN (value missing), WEBHOOK_KEY (set)`, and `verify-platform` warned under App secrets with the command.
- **Then set:** `make app-secret ... NAME=API_TOKEN` took the `sops set --value-stdin` path on the existing file (`9c2313e`); Reloader restarted the pod, which then had both values (hashes match), and `verify-platform` reported `every secret its image needs has a value`.

Not exercised live: a database added by a push (unit-tested, including its namespace annotation); the console's Environment section in a signed-in browser (template and handler covered by the console tests); a first promotion of an app with secret names after this change (the fixture path renders it offline).

## Egress stage E1 (16 October 2026)

[Plan section 21](plan.md#stage-5-egress-grants), stage 5 step E1: every app instance reaches outside through the [egress proxy](services.md#egress-proxy), which allows everything and logs each request.

- **Change:** `18fcce3` (proxy, unit `platform-egress`, ports in each instance's `HTTPS_PROXY`, rule `egress-ports`, check `egress`) and `60df6cb` (log requests only: the kubelet's TCP probes made a line every few seconds). `make check` passed. Before deploying, the generated `squid.conf` ran in `ubuntu/squid:6.6-24.04_edge` locally as uid 13 with a read-only root: a `CONNECT` on an instance's port logged that instance, the health port answered 403.
- **Rollout:** all 15 instances restarted with their port (staging 30101 to 30110, production 30111 to 30115); both proxy replicas Ready. A configuration change (`60df6cb`) rolled the two pods one at a time through the chart's checksum, without Reloader.
- **From `swhurl-try-18` (TypeScript):** Node's own `fetch` to `https://example.com/` returned 200 through its port, logged `instance=swhurl-try-18-staging … host=example.com:443 status=200/TCP_TUNNEL`. A debug container in the same pod: its own port 30110 answered 200; another instance's port (30101) and the health port timed out (NetworkPolicy); `http://notify.notify.svc.cluster.local:8080/healthz` answered 200 directly. The first check ran a second `node` process in the app container, which took the pod over its 128Mi limit: the app restarted once (lesson: check from a debug container, not `exec node`).
- **JVM apps:** `demo-notifier`, `swhurl-try-12` (both environments) and `swhurl-try-17` log `Picked up JAVA_TOOL_OPTIONS` with their own port; no OTLP export errors since. `HOST_IP` is first in the rendered env, so `$(HOST_IP)` in `NO_PROXY` and `http.nonProxyHosts` expands.
- **Nothing in the cluster went through the proxy:** its log held only the test requests, no `.svc` host and no node address.
- **ClickStack:** the lines are in `otel_logs` as service `egress` (`api.github.com:443` at 16:17:08, 20 s after the request).
- `make verify-platform`: `[OK] the egress proxy runs 2 replicas`, `[OK] 15 instance(s) each have a port of their own`.

Not exercised live: a new app or first promotion getting its port (unit-tested); an app whose HTTP client ignores the variables (it still connects directly until E3).


## Egress stage E2 (17 October 2026)

[Plan section 21](plan.md#stage-5-egress-grants), stage 5 step E2: grants per instance ([reaching outside the cluster](apps.md#reaching-outside-the-cluster)); the proxy logs whether one covers each request and still allows all.

- **Change:** `de4ee27` (`make app-egress`, the release annotation `platform.swhurl.com/egress`, rule `egress-grants`, a `SETTINGS` row, **Reach a host outside** and a `host` row in the console's connections). `make check` passed (779 tests). Before deploying, a generated configuration with grants on ports 443 and 8443 and a wildcard ran in `ubuntu/squid` locally: no new warnings; a granted host logged `granted=yes`, a host granted only on another port `granted=-`.
- **Seed:** from E1's deploy to 17 October, ClickHouse held no `egress` request from any app, only E1's test requests: no grant was seeded.
- **Live, on `swhurl-try-18/staging`** (`cdfe1c9`, removed again after the test): granting `example.com` rolled the proxy (both replicas) and left the app's pod and restart count unchanged. From a debug container on its port: `example.com` logged `granted=yes`, `www.example.com` and `example.org` `granted=-`, all three answered 200.
- **Console** (image deployed by `1bdb158`), its page read through a port-forward with the identity header: the grant was a connections row (`host`, "through the egress proxy", `example.com:443`) with its **Remove**, and **Reach a host outside** was offered.
- `make verify-platform`: `[OK] the egress proxy runs 2 replicas`, `[OK] 15 instance(s) each have a port of their own`.

Not exercised live: the console's egress forms opening a real pull request (unit-tested), a promotion of an app with grants (unit-tested: stripped, and `app-promote` names them).

## Egress clients and template READMEs (17 October 2026)

Which HTTP clients follow the proxy settings the platform gives every app, checked from debug containers sharing an app pod's network, each request in the proxy's log with that instance's name:

- **Node 24.14** (every TypeScript instance runs it): `fetch` (E1), `node:http` and `node:https` with `NODE_USE_ENV_PROXY=1`. The HTTPS tunnel was logged when it closed, 400 s after the request (Node's keep-alive).
- **JVM:** `java.net.http.HttpClient` with the default selector (what the Kotlin template's `platform.call` builds) and `demo-notifier`'s own `JAVA_TOOL_OPTIONS`: HTTPS and HTTP both through its port.
- **Micronaut's HTTP client** (not in the Kotlin template's main code): from its source (`HttpClientConfiguration.resolveProxy`, core v5.2.16), no proxy unless one is configured; it ignores the variables and the JVM properties. Not run.
- **Templates `v0.2.11`:** the generated README's *Reaching outside the cluster* (Kotlin `d610ec5`, #36; TypeScript `54b8e50`, #49): grants on the platform, `granted=-`, which clients follow the proxy, and for Kotlin a `BeanCreatedEventListener` giving Micronaut's client `ProxySelector.getDefault()` (not run). 8 checks each passed; pinned in `STACK_REVISIONS`.

Not exercised: the Micronaut listener; OkHttp, axios, undici's own agents.

## Console: Egress page and Deployments (17 October 2026)

- **Change:** `8b79c1b` (console image deployed by `0d2b94d`); `make check` passed (780 tests).
- **Live**, through a port-forward with the identity header: `/egress` answered 200 with "0 of 15 instances are granted a host outside the cluster", a `staging` and a `prod` table, and the 15 proxy ports 30101 to 30115; the Platform page links to it. The navigation label and the list's heading say **Deployments**; no page under `/apps` says Apps/Services.

## Verify: image-automation off the console; actionable messages (17 October 2026)

- **Symptom:** the console's Needs attention listed all 10 staging instances as "staging has no instance in Git", while `make verify-platform` here showed each on its newest image. The console runs only `cluster` checks, and `image-automation` read `apps/<app>/staging/helmrelease.yaml`, which its image does not contain.
- **Change:** `f6704ed` tags it `cluster host`, and about 40 verify messages now say what the problem stops and what to run; console image `src-b7c6fa4947fe3734` deployed by `8742d62`; `make check` passed.
- **Live:** after `make flux-reconcile`, `make verify-platform` had no BAD or WARN lines (Image Automation: every app `deployed`; console image built from the current tooling). `platform_checks` (the console's check set) against the cluster passed with no warnings; its sections no longer include Image Automation. `console-dashboards` and `console-notifications` both succeeded at 10:45Z on the new image.

## Faster tests and console dev loop (17 October 2026)

- **Measured before** (`e2dd2ed`): a console change took about 3 minutes from push to the new pod (Validate 91 to 144 s over 40 runs, publish about 35 s, pod 17 s after the pin commit). Locally, `make test` took 222 s and `make check` 6 min 58 s (4 CPUs shared with k3s). `test_verify.ConsoleTokenTests` alone took 217 s locally and 42 s in CI: each verifier run read the instances' HelmReleases nine times through PyYAML's pure-Python parser.
- **Changes:** `a86094e`, `make test K=<pattern>` and the slowest classes after each run (`K=test_console`: 187 tests in 8.9 s); `4cce447`, every YAML read goes through libyaml (`swhurl/yamlio.py`) and the egress check reads the instances once. Console image `src-dd6835f994000c96` deployed by `90eca68`.
- **After:** the full suite in CI took 31 s (was 59 s); locally it took 110 s inside `make check`, which took 4 min 52 s. `make verify-platform` passed with no BAD or WARN lines; `console-dashboards` and `console-notifications` succeeded on the new image.
- **check-templates** (`0a58f47`): the 64 combinations run in parallel, one process per CPU of the machine running it; prod is checked once (by the promotion conversion), and Copier renders the pinned checkout as a plain folder (0.7 s a render instead of 1.9 s). Measured apart, because the two machines differ: locally, old and new back to back took 192 s and 97 s (4 CPUs shared with k3s and ClickHouse; load 5 to 10), and `make check` took 3 min 34 s at load 16 (was 4 min 52 s); now the test suite is the slowest part of it. In CI the job took 55 s (was 88 to 112 s). The same output in every combination before and after; a failing `helm` fails every combination and exits 1 with `--jobs 4`. Console image `src-0f3a360ab47e7787` deployed by `99a24c3`; `make verify-platform` passed with no BAD or WARN lines.
- **Test CPU** (`375ad7a`): measured class by class with nothing else from the suite running, the suite used 136 CPU-seconds and now uses 111. `ConsoleTokenTests` 14 to 2.4 s and `VerifyPlatformTests` 10 to 2 s: the fake cluster read each instance's image tag with the pure-Python parser for every test, and `yamlio` now parses a given text once and hands out copies (same objects and errors as `yaml.safe_load` on all 270 YAML files in the repo). Locally the suite is CPU-bound (4 CPUs shared with k3s and ClickHouse): it took 61 to 67 s at load 8 to 17 (was 77 s at load 11), and `make check` 198 s at load 14. In CI the suite took 25 s, within the 20 to 31 s of earlier runs. Tried and reverted: one job per test instead of per class (65 to 70 s either way, alternating three runs each), and caching ruamel parses (a deep copy loses a comment above a list's first item once edited). What is left is starting processes: `CommandSafetyTests` starts Python 448 times for its fake tools (36 ms each, about 45 CPU-seconds), and `EditTests` is ruamel round-trip parsing (19 CPU-seconds). Console image `src-44b2f067fe0c7ec0` deployed by `40396d3`; `make verify-platform` passed with no BAD or WARN lines.
- **Console deploy, push to pod** (measured on `375ad7a`): 124 s (was about 3 minutes; `0a58f47` took 140 s). Validate 55 s (the tests 42 s, starting after the 6 s classification; the template check 39 s), publish 48 s (Set up Buildx 13 s, build 10 s, pin commit 6 s), pin commit to new pod 22 s (artifact 4 s after the commit; `platform-console` waits one 5 s dependency retry; Helm 5 s). `ee10b6b` checks the console's readiness every 2 s instead of 10: the new pod was ready 5 s after starting (was about 11 s, the first probe failing at 1 s); the old pod stops before the new one starts, so this is also the console's gap. `make verify-platform` passed with no BAD or WARN lines.
- **Console image built alongside the checks** (`ed7f30e`, operator's choice B): `publish-console.yml` is folded into Validate as `console-image` (on pushes only, no `needs`) and `deploy-console` (needs every other job; runs when none failed or was cancelled and the build succeeded). On `ed7f30e`: push 15:58:54 UTC, image built 15:59:01 to 15:59:22, last check (templates, 55 s this run) done 16:00:04, pin commit `a1cb527` 16:00:13, new pod started 16:00:33 and ready 16:00:39: 99 s push to pod (was 124 s). The deploy job's 9 s and Flux's 20 s are what follows the checks now. A commit whose checks fail still publishes its `src-<hash>` image; not exercised: a failing check holding the deploy (asserted on the workflow file in `test_images.PublishWorkflowTests`). `make verify-platform` passed with no BAD or WARN lines.

## Seed images and new-app auto-merge (17 October 2026)

**Change.** Templates `v0.2.12` publish the image their own CI built and smoke-tested for the default answers on each `main` commit (`ghcr.io/samclement/swhurl-app-template-<stack>:seed-<commit>`, public); a new app's first run copies the one for its template revision to `<app>:0-<sha>` in a `seed` job ([TypeScript #51](https://github.com/samclement/swhurl-app-template-typescript/pull/51), #52; [Kotlin #38](https://github.com/samclement/swhurl-app-template-kotlin/pull/38), #39). Platform `63b9cfe` and `7e47875`: the console and `make app-repo` take the seed or the run's own image, whichever GHCR has first, and the catalogue pins TypeScript `c268ac5` and Kotlin `0548683`. Platform `6ae2a3b`: a new app's PR auto-merges again with its generated events key (a new Secret holding its NATS seed alone, encrypted to `.sops.yaml`'s recipients) and the shared files `make app-sync` derives (the gate regenerates them on the merge result and requires no difference); since 15 October every new app had needed a manual merge for that key.

**TypeScript, `swhurl-try-19`** (default answers, through the deployed console's `/new/repo` with a port-forward and a hand-set identity header), submitted 16:45:19 UTC: seed job done 16:45:57 (copy 11 s), PR #68 open 16:46:10 (51 s) pinning `0-800692c`; the run's own `1-800692c` on GHCR about 16:46:29. PR #68 predates `6ae2a3b` and waited for the operator (merged 17:02:07); after the merge: Deployment created on the seed 25 s, Available 39 s, HTTPS 302 55 s, own image rolled out by image automation 74 s, Available on it 80 s. TypeScript's own build is fast, so the seed saved about 25 s here.

**Kotlin, `swhurl-try-20`**, submitted 17:30:19 UTC on `6ae2a3b` and `7e47875`:

| Milestone | After submission | 14 October baseline (Kotlin, auto-merged) |
| --- | --- | --- |
| First image on GHCR | 46 s (seed) | 148 s (own build) |
| Platform PR #70 open, labelled `auto-merge` | 69 s | 169 s |
| Merged by the gate, no operator step | 147 s | 252 s |
| Deployment Available (on the seed `0-758b840`) | 204 s | 312 s |
| HTTPS 302 (sign-in redirect) | 210 s | 353 s upper bound |

The app's own first build failed at Gradle: Maven Central answered "could not find" for `kotlinx-coroutines-core-jvm:1.10.2` and `symbol-processing-common-deps:2.3.12`, which exist; the template's build of the same commit had passed minutes before. A rerun of the failed job (17:43:38 to 17:45:32) passed and image automation rolled out `1-758b840` at 17:46:21. Until then staging served the seed, as documented.

**Checks.** `make check` passed before each platform commit (789 tests at the end; one `check-otel` fixture collector timed out at load 21 and passed on its own and in a full rerun). Each template's PR and `main` runs passed all 8 combinations; both seed images answer anonymous pulls with 200. `make verify-platform` passed after each console deploy; once it failed while ClickStack's MongoDB recovered from an OOM kill at its 500 MB limit (16:42 UTC, its first restart in 18 days, unrelated) and passed after it was Ready. Gate tests hold, each for its stated reason: a hand-edited shared file, an events key with another value, a plaintext value, another recipient or another app's name, and any other encrypted or shared file.

**Removed.** Both staging instances (`make app-remove`, then `make app-sync`). Their repositories and packages are left for the operator ([plan item 8](plan.md#open-work)).

**Template CI export proof restored** (TypeScript #53 `4e06690`, Kotlin #41 `cc87570`): `CHECK_EXPORT` compared the answers with the string from before the `flags` question, so the default combination had skipped the OCI export, provenance and retained-image proof. It now matches the first matrix entry exactly; on both PRs and `main` runs those steps ran and passed, and the seed (now pushed from the loaded export) was published (`seed-4e06690`, `seed-cc87570`, anonymous pulls 200). Apps are unaffected: only the templates' own CI changed.

**Not exercised:** a seed whose template revision has none (the run's own image then comes first; unit-tested only), and the gate refusing a real PR (`FakeRunner` only).

## Calls carrying the signed-in person (17 October 2026)

Stage 1 of [app types](plan.md#23-app-types-for-new-apps--decided-17-october-2026). Templates `v0.2.13` (TypeScript #54 `8b13435`, Kotlin #42 `586d545`; both PRs passed all 8 Template combinations) send `x-swhurl-user` when a call passes `onBehalfOf`, and read it only beside a valid app token. Platform commits: `2578acea` (pin, [apps](apps.md#calling-another-app)), `be68481a` (throwaway instances), `ba825842` (collector promotes logback's `mdc.user.email`).

**Live proof** with two throwaway staging apps on their own first builds, calling each other: `swhurl-try-21` (TypeScript, `1-dcba456`) and `swhurl-try-22` (Kotlin, `1-c017e3d`), both created from the `v0.2.13` seeds. Each app's `/call/<other>` was requested from inside its own pod (`kubectl debug`, curl) with `x-auth-request-email: obo-proof@example.com`, as oauth2-proxy sets it:

| Request | Callee's answer |
| --- | --- |
| TypeScript calls Kotlin for the person | `caller: {type: app, id: swhurl-try-21, user: obo-proof@example.com}` |
| Kotlin calls TypeScript for the person | `caller: {type: app, id: swhurl-try-22, user: obo-proof@example.com}` |
| TypeScript, anonymous, with a forged `x-swhurl-user` on its own request | `caller: {type: app, id: swhurl-try-21}`: no person |

ClickStack: both callees' server spans carry `user.email = obo-proof@example.com` beside `caller.type = app` and `caller.id`. The Kotlin request log first carried it as `mdc.user.email`; after `ba825842` both stacks' request logs carry `user.email` at the top level and no `mdc.user.email`. `make verify-platform` passed; `make app-status` for both instances: running, matches desired. `make check` passed before each commit (789 tests); one `check-otel` fixture run failed while a Kotlin build loaded the host and passed alone and in a full rerun.

**Not exercised:** a real signed-in browser request through oauth2-proxy (the header was set inside the pod, past Traefik); a callee on an older template (it ignores the header by construction).

**Removed** (operator approved, 17 October 2026): both staging instances (`make app-calls --remove`, `make app-remove`, `make app-sync`). Their repositories and packages are left for the operator to delete.

## An image serves the name and description the platform gives it (17 October 2026)

Stage 2 of [app types](plan.md#23-app-types-for-new-apps--decided-17-october-2026). Platform `5485ffc1`: `swhurl.yaml`'s `description` (identity, read again) becomes `SWHURL_DESCRIPTION`, written by `make app-new` and with every staging image (`make app-deploy`), and carried by a promotion with the image (`per_environment.py`; the auto-merge gate expects it). Templates `v0.2.14` (TypeScript #56 `a46945a`, Kotlin #43 `80d0a72`; all 8 Template combinations passed on each PR), pinned in `f21de3e8`: `swhurl.yaml` declares the description, and the served API description takes its title and description from `SWHURL_APP` and `SWHURL_DESCRIPTION`, falling back to the creation answers off the platform.

**Live,** with the throwaway `swhurl-try-23` (TypeScript, `api=openapi`, `0ad006df`), read from inside its pod:

| Step | `SWHURL_DESCRIPTION` in Git | `/openapi.json` `info` |
| --- | --- | --- |
| Created (`make app-new`, image `1-cfbcd56`) | `Throwaway: runtime identity proof`, from its `swhurl.yaml` | title `swhurl-try-23`, that description |
| Only `swhurl.yaml`'s description changed and pushed (`4042801`); the Deploy workflow committed `969a35cf` with image `3-4042801` | `…, described again` | the new description; `openapi.json` in the repository unchanged |

`make verify-platform` passed; `make app-status`: running, matches desired. `make check` passed before each commit (791 tests).

**Not exercised live:** an image built for one app serving under another name (a seed for the types' answers comes with stage 6; the override is unit-tested in both stacks), the Kotlin `/openapi.yaml` rewrite on the cluster, and a promotion carrying the description (unit-tested). **Removed** (operator approved): the `swhurl-try-23` staging instance; its repository and package are left for the operator.

## A seed image for every app type (17 October 2026)

Stage 6 of [app types](plan.md#23-app-types-for-new-apps--decided-17-october-2026), run before stages 4 and 5. Templates `v0.2.15` (TypeScript #57 `8f41dda`, Kotlin #44 `b64da73`; 9 Template combinations each on PR and `main`), pinned in `be6b8aa8`: each Template matrix entry's smoke-tested image is published on `main` as `seed-<commit>-<kind>-<database>-<api>-<events>-<flags>` (9 per stack, read back anonymously from GHCR), the matrix gained the Worker type's answers, and `prune-seeds` lists the package and deletes versions older than 30 days whose every tag is a seed (it listed and deleted none: none was that old). A first merge attempt failed silently on a Renovate conflict and the release tag briefly pointed at Renovate's commit; both `v0.2.15` tags were deleted within two minutes and re-made on the merge commits.

**Live,** both submitted at 21:47:32 UTC through the deployed console's New app form (port-forward, hand-set identity, console image `src-bb5aba36c0b90263`), team `demo`:

| App | Type | Answers in `.copier-answers.yml` | Platform PR | Available | First image |
| --- | --- | --- | --- | --- | --- |
| `swhurl-try-24` | API, Kotlin | web, sqlite, openapi, asyncapi, example | #73 merged itself at 149 s | 213 s | seed `0-a612065`; own build `1-a612065` followed |
| `swhurl-try-25` | Worker, TypeScript | worker, none, none, asyncapi, example | #72 opened at 62 s; refused by the merge gate (below), merged by hand at 1211 s | 1240 s | seed `0-d953445`; `make app-deploy` moved it to `1-d953445` |

The API is private (a Service, no Ingress) with `DATABASE_PATH`; the worker has neither. Both carry `SWHURL_DESCRIPTION` from the form and publish their template's example event. `make backup-sqlite` made the API's first backup, which `make verify-platform` asks for.

**Found: two New app jobs at once conflict.** Both PRs were opened from the same `main` and edit the shared derived files (`clusters/home/kustomization.yaml`, the NATS users, the egress proxy, Reloader's namespaces), so once #73 merged, #72 conflicted and the auto-merge gate refused it. Both instances had also been given the same egress proxy port (30116), which `make check-apps` refuses. Resolved by hand: merged `main` into #72, took `main`'s derived files, added the unit, dropped `swhurl-try-25`'s proxy variables and ran `make app-sync` (port 30117), then `make check` and Validate passed. Tracked in the [plan](plan.md#23-app-types-for-new-apps--decided-17-october-2026).

**Not exercised:** the seed of a Kotlin API serving the new app's own name (its own build replaced the seed before it was read), and `prune-seeds` deleting a version (none is 30 days old yet). **Removed** (operator approved): both staging instances; their repositories and packages are left for the operator.

## Two new apps at once; removal notices (17 October 2026)

**Removal is not a failed deployment** (`c9790142`): removing an instance makes its Flux unit report `ArtifactFailed` (`kustomization path not found`, then what it prunes) for a few seconds before Flux deletes it, and the checker had sent "swhurl-try-25/staging deployment failed" for `90b5ab0c`. A unit's failure is now reported only when it is a minute old and the unit still exists. Unit-tested; not yet seen live on a removal.

**Two new apps at once** (`7bd5863f`): the auto-merge gate builds a new app's merge result on the newest `main` (`main`'s registry and derived files, the unit registered again, a taken egress port given up, `make app-sync`). Live, through the deployed console, `swhurl-try-26` (API, TypeScript) and `swhurl-try-27` (worker, TypeScript) submitted together at 22:33:57 UTC: both PRs were opened from the same `main` with egress port 30116; #74 merged itself at 156 s and #75 at 152 s, the gate giving `swhurl-try-26` port 30117; both Available on their seeds at 186 and 189 s. `make verify-platform` passed after `make backup-sqlite` made the API's first backup.

**Data destroyed** (operator approved): `make destroy-data TARGET=pvc/swhurl-try-24-staging/swhurl-try-24` deleted the claim and its volume, and the empty namespace was deleted; its backups remain in the local and S3 backup locations until retention prunes them. `swhurl-try-26` and `swhurl-try-27` were then removed the same way (operator approved), `swhurl-try-26`'s volume destroyed with `make destroy-data`.

## Code simplification design contracts (18 October 2026)

[Plan section 24](plan.md#24-code-simplification--design-contracts-18-october-2026) records the proposed operation, input, rendering, promotion, console and migration contracts. Revised twice the same day after review: primitives and use cases first, capabilities as the unit of co-location, a single cutover after a shadow period instead of per-group migration, backups moved to section 25, and automatic merge and the progress view kept but reimplemented on the primitives (one replaying gate, progress from a render hash). The operator keeps seed images and automatic merge.

This change is documentation only. The input formats, merge workflow, Activity implementation and deployed app manifests have not been refactored. `make check` passed, including 795 existing tests and both templates' policy combinations; documentation links and whitespace were checked. These checks validate the design's integration into the repository, not the future renderer or its migration. The fixture prototype, live no-op migration proof and creation timing/concurrency proof remain implementation acceptance gates.

## A Web app with a browser frontend (18 October 2026)

Stage 4 of [app types](plan.md#23-app-types-for-new-apps--decided-17-october-2026). TypeScript template `v0.2.16` (#58 `a976fad`; 11 Template combinations, every one published as a seed), pinned in `0b874c4a`: the question `frontend` (`vite`) gives a web app `web/`, its own npm project built with Vite+ 1.3.0 (MIT, stable since 28 September 2026); the image build runs `vp check` (formatting, lint, type-aware type checks) and `vp build`, and the app serves the page at `/` and its routes under `/api/*`. The Web app type answers it. The first push of #58 broke the Dockerfile of every app without a frontend (`RUN npm ciFROM deps`); Template CI caught it, and the fixed render is byte-identical to the previous release's.

**Live,** `swhurl-try-28` (Web app, TypeScript) through the deployed console (console image `src-f3c1eb119da01e15`, port-forward, hand-set identity), submitted 07:31:48 UTC: PR #76 merged itself at 158 s, Available on its seed `0-c3b3f7e` at 200 s, then its own `1-c3b3f7e`.

| Check | Result |
| --- | --- |
| `http://staging-swhurl-try-28.homelab.swhurl.com/` | 301 to https |
| `https://…/`, `/api/hello`, `/api/flags`, signed out | 302 to Google sign-in; Let's Encrypt certificate ready |
| Inside the pod with `x-auth-request-email` (as oauth2-proxy sets it) | `/` HTML and its script asset 200; `/api/hello` names the person, counts the visit and publishes `visited`; `/api/flags` `{"shout":true}` (staging) |
| `/openapi.json` | the runtime name and description; one path, `/api/hello` |
| Catalogue | no API offered: `offers/` holds the events and flags only, no `SWHURL_API_PATH` |
| Chromium through a port-forward | the page rendered the greeting and flags, no console errors |

`make backup-sqlite` made its first backup; `make verify-platform` passed; `make app-status`: running, matches desired.

**Not exercised:** the page in a real signed-in browser (the operator's Google sign-in), and a web app's route calling an API on the person's behalf from the page.

**Removed:** the instance, its volume (`make destroy-data`), its namespace, and its GitHub repository and package (the `secrets/` tokens).

## Backup simplification design (18 October 2026)

[Plan section 25](plan.md#25-per-database-backups--designed-18-october-2026-started-18-october-2026) defines the proposed per-database CronJobs, shared backup image and producer code, namespace ownership, scoped credentials, verified archive/metadata publication, independent freshness checks, restore proof, staged cutover and rollback. It explicitly gates cutover on the credential delivery and host-local cache decisions; existing archives, S3 destinations and restore compatibility are preserved. Section 0 points to the implementation stages and replaces the earlier tentative central-CronJob follow-up.

This is documentation only: the host timer and current MongoDB/SQLite execution paths remain in use. No backup image, CronJob, credential, storage or scheduler migration was implemented or exercised. H0 inventory/decisions and H1–H5 implementation/proof remain open. Validation of this documentation does not prove the proposed backup design; its job, failure, concurrency, network, retention and restore acceptance gates remain to be run.

`make check` passed, including 809 tests, both stack templates' combinations, app policy, schema validation, lint and collector validation. A final documentation check resolved 781 relative links; `git diff --check` passed. The existing `demo-orders/prod` instance was Healthy, with its desired image running, 1/1 replicas Ready and TLS ready at revision `ed3e946f`, before this documentation commit.

## Throwaway pruning (18 October 2026)

`swhurl-try-17/staging` and `swhurl-try-18/staging` were removed with `make app-remove` (`44e87647`; neither had a volume), as section 24's stage 0. After `make flux-reconcile` their namespaces and units were gone and `make verify-platform` passed. Their GitHub repositories and container packages were deleted with the `secrets/` tokens and confirmed absent. `swhurl-try-10` to `-13` stay to show several teams' deployments. Plan section 25 (per-database backups) is deferred until after section 24's cutover.

## App model shadow (18 October 2026)

Section 24's stage 1 (`c875b16c`): `make check-apps` reads each instance's App, Release and Settings back from its manifests (`tools/swhurl/apps/model`), renders them, and fails on any difference. At that commit it reported none for the 13 instances (94 files), the 3 generated fixtures and the shared files (NATS users, egress proxy, Reloader namespaces, unit registry); `make check-templates` found none in the staging and production instances of all 127 template combinations. `make check` passed 818 tests, and Validate passed on GitHub. Validate deployed console image `src-9a81404e132249e7` (`b4814730`); `make verify-platform` passed after `make flux-reconcile`, and a notification checker job succeeded on the new image. Nothing on the cluster changed format: no record file is written yet.

**Not exercised yet (stage 1's exit):** the zero holding through a staging deploy, a promotion and a new app. A subscription in production is covered only by the code staging's subscriptions use.

## App model: stage 1 exit and first stage 2 steps (18 October 2026)

**Stage 1 exit, throwaway `swhurl-try-29`** (an API, TypeScript, SQLite and events): created with `make app-repo` and `make app-new` (`792c174c`); the shadow reported no difference for the new app. The Deploy workflow moved staging from the seed `0-c86f48a` to its own build `1-c86f48a` (`9dba6056`), passing `make check-apps` with the shadow before it pushed. `make app-promote` created production (`25a819c2`), again with no difference; both instances ran 1/1, matching desired, and Validate passed on each of these commits. Removed the same day: `make app-remove` for both environments (`c2e18d84`), `make destroy-data` for both 1Gi claims and their volumes (throwaway data only), the two empty namespaces, and its GitHub repository and container package (confirmed absent).

**Stage 2:** `make app-sync` and every edit command's derivation render from the model (`56acd2c1`); `app-calls`, `app-egress` and `app-events` change the records and render (`0fb3544e`). `make check` passed 818 tests for each; Validate passed and deployed console image `src-f2299e9e19248e1a` (`8340e81d`). `make verify-platform` passed, a notification checker and a dashboard job succeeded on the new image, and `make app-sync` on the live tree reported nothing to rewrite.

**Stage 2, the remaining edit commands** (`63ba97ac`): `app-scale`, `app-schedule`, `app-expose`, `app-team` and `app-alerts` change the records and render. `sync.change` now refuses an instance whose files are not what its records render, listing each difference, so a hand edit is never silently dropped. `make check` passed 813 tests (five tests of in-place YAML preservation replaced by one refusal test); Validate passed and deployed console image `src-55ad1998d6920192` (`2666b670`). `make flux-reconcile` and `make verify-platform` passed; all 13 app HelmReleases are Ready; a notification checker and a dashboard job ran on the new image. `make app-scale APP=demo-shop ENV=staging ARGS="--replicas 1"` on the live tree passed the guard and wrote nothing ("already has those settings").

**Stage 2, the staging deploy** (`6760d930`): `app-deploy`, `app-offers` and `app-secret` change the records and render; a deploy is rendered (`sync.prepare`) and held on env-drift or a refused need before anything is written. `make check` passed 813 tests. Before the commit, `make app-deploy ARGS=--refresh` re-read all 8 staging images from GHCR and their `swhurl.yaml` and offers at each image's commit and changed no file. Validate passed and deployed console image `src-0ad80f09d3dca413` (`980f4957`); `make flux-reconcile` and `make verify-platform` passed; all 13 app HelmReleases are Ready; a notification checker and a dashboard job succeeded on the new image. The Deploy workflow run with `refresh=true` (run 39133316686) read all 8 again with the new code in CI and committed nothing.

**The first new image through the new deploy path** (`a35e1979`, Deploy workflow, 14:05 UTC): `swhurl-try-12/staging` moved from `45-c5dfe67` to `49-72f9fd8`; the commit changed the image, the offers commit (annotation and `offers/source.yaml`) and the new image's declared `SWHURL_API_PATH`, nothing else. Staging is Healthy on the new image.

**Stage 2, promotion** (`dbe9d403`): `make app-promote` renders production from the records; the merge gate replays a later promotion on a copy of `main` and merges only exactly that, and a person merges every first promotion. `make check` passed 805 tests (the tests of the removed conversion code went with it) and all template combinations through the new promotion. On a copy of the live tree, promoting `demo-orders` (production on build 3, staging on 34) changed only production's image pin, its offers commit and `offers/source.yaml`. Validate passed and deployed console image `src-226046e5a4f2ef9b` (`2ddbd713`); `make flux-reconcile` and `make verify-platform` passed; all 13 app HelmReleases are Ready; a notification checker and a dashboard job succeeded on the new image.

**Stage 2, new app** (`dde2868f`): `make app-new` builds the instance's records from the request and renders them once, with its NATS key made and a self-describing app's offers read first; record writing and image intake are `apps/release.py`, and `new` and `edit` no longer import each other. `make check` passed 805 tests and all template combinations (each created with the new path, then promoted and policy-checked). Validate passed and deployed console image `src-a796d3bbe819559b` (`8afa5399`); `make flux-reconcile` and `make verify-platform` passed; all 13 app HelmReleases are Ready; a notification checker and a dashboard job succeeded on the new image.

**`swhurl-try-30`'s data destroyed** (operator-approved): `make destroy-data` deleted its claim, its volume `pvc-a80bea76-…` and the host directory; its empty namespace was deleted.

**Stage 3, the cutover** (`b8cbfa9f`, 18 October 2026): every instance has `release.yaml` and `instance.yaml` and every app `app.yaml`, imported once from the manifests with each platform image's stack and resource minimum read from its `swhurl.yaml`; the commands, `make app-sync` and `make check-apps` read them, and the manifest reader is gone. The import rendered the 13 instances and both fixture trees exactly as committed. No pause was needed: each Deploy attempt resets to the newest `main` and runs `make check-apps` before it pushes, and the merge gate replays with `main`'s tooling. Validate passed and deployed the console; after `make flux-reconcile` no app pod had restarted (13 pods, all older than the push), all 13 HelmReleases are Ready and `make verify-platform` passed. A Deploy refresh (run 39141560662) then recorded each staging instance's default resources as an explicit capacity (`370d096d`, render unchanged): a rule from before the cutover in `with_needs`. Fixed (`e6ac56af`: a deploy keeps the instance's capacity) and reverted (`d590aacc`); the next refresh (run 39142301891) changed nothing. A notification checker and a dashboard job succeeded on console image `src-a262f2ab96344e8f`.

**Size** (`tools/swhurl`, from `64eaca7c` before stage 1 to `d590aacc`, stages 1 to 3): 2,050 lines added and 1,602 removed, net +448; the model is 1,178 lines (`apps/model/`, with the store and without the manifest reader). Removed entry points: the first-production conversion (`first_args`, `promotion.create`, `for_production`), the second later-promotion path (`after_promotion`, `carry_image_variables`, `carry_offers`), `derive.py`'s inference, the in-place manifest editors (`apply_needs`, `update_route`, `isolation_edits` and others), the new-app gate (`merge_new_app`, `check_new_app`, `release_taken_port`), the manifest reader and `--persistence`.

**A later promotion through the new path and the replay gate** (operator-approved, 18 October 2026): the console's code (`make console-dev` with the operator's GitHub token, dev identity) reviewed `swhurl-try-12`'s promotion from build 15 to build 49 ("Only the image changes") and opened PR #77 (`apps/swhurl-try-12/prod/helmrelease.yaml` and `offers/source.yaml`), labelled to merge itself. Validate passed and the Auto-merge gate (run 39136106300) replayed the promotion on `main` and merged it 35 s after it opened (`1cf83fd8`). Flux applied it and `swhurl-try-12/prod` is Healthy on `49-72f9fd8`.

**Stage 2, the gate's general form, proven live with `swhurl-try-30`** (`72ae3876`, operator-approved, 18 October 2026): console PR bodies carry their commands, and the gate replays a new app's `make app-new` (with the PR's events key) or a later promotion on the newest `main` and pushes the replayed tree as a merge of the PR head. `make check` passed 806 tests; Validate passed and deployed the console. The console's code (`make console-dev` with the deployed console's own tokens, dev identity) created `samclement/swhurl-try-30` (TypeScript Web app, team `demo`, signed-in) at 15:05:06 UTC and opened PR #78 on the seed `0-e5e73c0` 62 s later. The gate (run 39138955992) replayed it and merged `4385e0f8` (author `swhurl auto-merge`, parents `main` and the PR head, tree identical to the PR head as `main` had not moved) at 15:08:07; staging was Healthy at 15:08:50 (3 min 44 s from submission), and the Deploy workflow moved it to its own build `1-e5e73c0` through the new deploy path (`46f18a64`). Plain HTTP answered 301 to HTTPS and HTTPS 302 to Google sign-in. Removed the same day: `make app-remove` (`11628f5e`; Flux uninstalled the release, the namespace and its 1Gi claim are kept), and its GitHub repository and container package (confirmed absent). Its claim awaits `make destroy-data` (operator's decision).

**Not exercised live:** two new apps merging at once through the replay, a first promotion through the new path, the deployed console's promotion pages in a signed-in browser, `app-secret`, and any of the edit commands writing a change to a real instance since the change (the edit and model tests cover them on the sample instance).


## Activity from render hashes (18 October 2026)

**Stage 4 of section 24:** `e7a678d7` adds a deterministic render hash to each instance's HelmRelease metadata and derives Activity from the job, PR, current Git target and cluster state. `7de9afcb` finishes pre-hash merged jobs as **Merged (historical)** without claiming their rollout; it also corrects review of deleted encrypted files. Validate passed for both commits; the final console image is `src-d6abfc4ad132f2e4` (`6e0e4c1b`). `make check` passed 807 tests and all 120 supported template policy combinations. The offline collector fixture has a 30-second bound so parallel validation has time to flush; it still stops on failure and never retries a POST.

**Metadata-only introduction:** comparing all 13 app HelmReleases before and after the first reconcile showed the Git hash on each, unchanged generations and Ready conditions. All 13 app pods and their containers predated the annotation commit. The annotation changed no Helm specification or pod template and restarted no app.

**Real signed-in browser acceptance:** the operator completed Google sign-in in an isolated Chromium session; checks used the deployed console's pages and forms, without a supplied identity header or dev identity.

| Change | Browser evidence |
| --- | --- |
| Later promotion, job #24 / PR #79 | `swhurl-try-11` production moved to `42-4390f25`; **Live in prod**, Applied and Running done |
| New worker, job #25 / PR #81 | `swhurl-try-32` first showed Flux applying its seed `0-b0f53b1`, then **Superseded** when its own build 1 became the desired render in Git |
| Scale, job #26 / PR #82 | The worker's memory limit changed from 128Mi to 256Mi; **Live in staging**, Applied and Running done |
| Remove, job #27 / PR #83 | First **Flux is removing**, then **Removed from staging**, with the live HelmRelease and namespace absent |
| Historical job #22 / PR #76 | Under **Finished** as **Merged (historical)**; its rollout predates render hashes and cannot be tracked. The active section is empty |

A newer render replaces an unfinished change's target: **Superseded** describes that old request, not a failed app. After the later removal, the scale request is superseded too; its earlier live state was captured before removal. Removal was of a worker with `database: none`, with no volume or retained data. An initial API throwaway (`swhurl-try-31`, job #23 / PR #80) was mistakenly assumed to have no database; its SQLite declaration was caught before deployment and the PR closed unmerged. Its namespace never existed. Both throwaways' GitHub repositories and container packages were deleted with the documented cleanup tokens and confirmed absent.

**Entry points:** final browser checks returned HTTP 301 to HTTPS, then 200 with the signed-in identity. Signed-out HTTP and HTTPS both redirected to Google; neither exposed an identity. An initial check caught a transient 503 during the console rollout; the settled deployment passed.

**Live verification:** `make flux-reconcile`, `make verify-platform` and `make app-status APP=demo-orders ENV=staging` passed on `6e0e4c1b`. All 13 app HelmReleases are Ready and carry render hashes. Notification checker and dashboard jobs `29872396` succeeded on the final console image.

**Size:** stage 4's `tools/swhurl` diff from `46866761` adds 213 lines and removes 196, net +17. Removed progress machinery includes `Job.stage`, stored marks and endings, `Jobs.settle`, commit-comparison rollout checks and persisted verdicts. Immutable render targets are cached by commit; PR, current main and cluster facts are read afresh.

**Still unexercised:** two simultaneous new-app merges through the replay, a first promotion through the new path, and `app-secret`. Stage 5 (production needs, event compatibility and SQLite backups) remains planned in [section 0](plan.md#0-where-this-paused-and-what-is-left).

## Activity review fixes (18 October 2026)

**Change:** `48f1450b` replaces Activity's health adapter, which rewrote Git revisions to `render` and an Updating Flux unit to True, with an explicit rule in `apps/state.py` (`verdict(render_applied=True)`: once the render hash is proved applied, Git revisions do not count and the unit counts only when failing or suspended). Activity reads pull requests, the cluster, `main` and merged trees at once; merged pull requests are kept (a closed one can be reopened); both caches drop their oldest entry instead of clearing. A job's output is one log; `stage_of`, `sections` and `Section` are gone. Plan sections 21 and 22 name today's functions. `make check` passed 807 tests; Validate passed and deployed console image `src-213fa7ad112a2e74` (`1449ab11`).

**Live verification:** `make flux-reconcile` and `make verify-platform` passed. Notification checker and dashboard jobs `29872443` succeeded on the new image. Through a port-forward with an identity header (not a browser sign-in), `/activity` answered 200 in 1.10 s and then 1.17 s, and job #27's page in 0.64 s with one output block. There is no before measurement, so the gain from concurrent reads is not shown; the cache is in memory, so a restart still reads every merged tree once. Activity showed 5 Applied, 1 Live in prod, 3 Removed from staging, 2 Superseded, 13 Merged (historical), 1 Failed, 1 Interrupted and 1 Closed.

**Superseded, decided (operator, 18 October 2026):** `cca4e9bc` (console image `src-a12062f5a8d5dff7`, `815072f6`) follows a change to a newer release when main still renders its `instance.yaml` and `app.yaml` (a staging deploy; never a promotion), and keeps in the job record when its change was first seen at its end, so a later change shows "from <time>; a newer configuration has since replaced it". `make check` passed 809 tests and Validate passed. After `make flux-reconcile`, `make verify-platform` passed and checker and dashboard jobs `29872480` succeeded on the new image. The first Activity read stored that time on 4 of the 27 job records (the Live in prod promotion and the 3 removals); the two Superseded rows (jobs #25 and #26, whose instance was later removed) were never seen at their end and stay Superseded, now worded "replaced it before it was seen live in staging". **Unexercised live:** a new app's seed followed to its build 1, and a change shown as replaced; both are covered offline.

## Faster offline validation (18 October 2026)

**Change:** `21feb960`. `make check-templates` renders every combination but checks each distinct `swhurl.yaml` once (of 144 combinations, 24 are refused and 120 render 64 distinct files), and remembers a full pass outside the repository with a hash of what it read; `FORCE=true` renders anyway. The files it reads besides its modules were measured with an audit hook on a real run (`apps/teams.yaml`, `apps/signing-keys.json`, the platform settings and Helm repositories); a test fails if it opens another. `tests/run.py` runs each test as its own job unless its class has `setUpClass`.

**Measured on the 4-CPU host (load average 9 to 13 from the cluster itself):**

| | Before | After |
| --- | --- | --- |
| `make test` alone | 165 s | 68 s |
| `make check-templates` alone, rendering | 262 s | 221 s |
| `make check-templates`, nothing it reads changed | 262 s | 0.8 s |
| `make check`, nothing the template check reads changed | 3 to 4 min | 86 to 103 s |
| `make check` with a change the template check reads | 3 to 4 min | about 280 s (both renders and tests compete for 4 CPUs) |

Per combination, Copier takes 1.3 s (0.5 s of it starting Python) and the platform half 1.3 s (Helm and kustomize, 0.6 s per environment). Validate passed on GitHub (templates 79 s, tooling tests 48 s) and deployed console image `src-21db1234284394c4` (`93528a5c`); `make flux-reconcile` and `make verify-platform` passed, and checker and dashboard jobs `29872518` succeeded on it.

## Needs that move with the image (18 October 2026)

`a08e6beb`: a staging deploy of an app with production no longer holds a new health path, uid, telemetry setting or resource minimum (`SETTINGS` rows in `per_environment.py`); a promotion copies them with the image and raises production to the image's minimum, refused when production's quota cannot hold it at its replicas. A new port, secret name or database still holds the image ([apps](apps.md#deploy-a-new-image)). Proven offline only (`test_health_path_user_telemetry_and_minimum_move_with_the_image_to_production`, `test_a_promotion_carries_a_new_port_to_production_and_its_callers`); no live instance changed, since no image declared a different need. Validate passed and deployed console image `src-4fb8ffabade58033` (`e25100a0`); `make flux-reconcile` and `make verify-platform` passed with no warning, `make app-status` says Healthy for `demo-orders` and `demo-shop` in production, and checker and dashboard jobs `29872555` succeeded on the new image.

## Backup jobs deployed suspended (18 October 2026)

Plan section 25, H0 to H2. H0 (`9d6bccfe`): IAM user `swhurl-backup-writer` may only `s3:PutObject` under `app-sqlite/` and `clickstack-mongodb/` over TLS; its key was refused listing the bucket, reading an archive and writing elsewhere. `app-sqlite/` now expires after 90 days (replaced versions after 30), like `clickstack-mongodb/`. H1 (`2f83d12a`): Validate published `ghcr.io/samclement/swhurl-backup:src-069ed3000e256548` (`sha256:f1637924…`), pullable without credentials; in a local container the SQLite job's archive decrypted to the database (integrity ok) and, without AWS credentials, it stopped at the first upload with nothing published. H2 (`096723b8`): `make flux-reconcile` created unit `platform-backup` and five CronJobs, all suspended: `backup-mongodb` (03:30 UTC) and `<app>-backup` in `demo-orders` and `swhurl-try-10`, staging and prod (03:42 to 04:13). Each app namespace's `<app>-backup` Secret and `observability/backup-writer` hold the same 40-character key as `flux-system/backup-writer` (compared by hash); no backup pod ran. `make verify-platform` passed, the four SQLite instances are Healthy, and checker and dashboard jobs `29872623` succeeded on console image `src-c3ec1292f00a3d47`. The host timer still takes the nightly backups.

## Backup jobs pilot (18 October 2026)

Plan section 25, H3 (`148e1378`): `backup-mongodb` and `demo-orders-staging`'s `demo-orders-backup` are unsuspended; the other three SQLite jobs stay suspended and the host timer still runs. One Job created from each CronJob (`backup-pilot-1`) succeeded on its first run and published `sqlite-20261018T210930Z` and `clickstack-mongodb-20261018T210930Z`, archive then metadata. Restored from S3 with the private key: the SQLite archive and its plaintext match their metadata's SHA-256, `integrity_check` is ok and `orders` holds 1,000 rows; `make live-test-restore-mongodb` with the job's archive restored it into `recovery-test` with collection counts matching (14 collections). The SQLite upload went through the egress proxy (`instance=demo-orders-staging granted=- … host=swhurl-platform-backups-110927251694.s3.eu-west-2.amazonaws.com:443 status=200`), and both jobs' lines are in ClickStack's `otel_logs` (service name is the Job's name).

## Backup jobs beside the timer (18 October 2026)

Plan section 25, H4 part one (`3d193d8c`): all five backup CronJobs are unsuspended, so from 19 October each database is backed up by its job and by the host timer. `make verify-platform` now judges freshness from S3 alone, counting a backup only with its metadata, and expects one for every instance whose `release.yaml` declares SQLite; it passed with MongoDB 0.3 h old and the four SQLite databases at most 13.9 h old. Validate passed and deployed console image `src-f75e3f121fd0179f` (`d49b118f`). The cutover (`make backup-*` start Jobs from the CronJobs; the timer retired) is on local branch `h4-cutover`, to merge once the operator has switched the timer off.

## Backup jobs cutover (19 October 2026)

Plan section 25, H4. Overnight all five CronJobs ran on schedule and succeeded beside the host timer (MongoDB 03:30 UTC; SQLite 03:42 to 04:13). The operator then ran `make host-backup-delete`; `swhurl-backup-mongodb.timer` no longer exists. Cutover `3883dbef` (`make check` passed, 827 tests): `make backup-sqlite DRY_RUN=true` listed one Job per CronJob, including the new `swhurl-try-28-staging`; `make backup-sqlite` then ran all five, each published its archive and metadata (2 or 3 tables, integrity ok) and exited 0. `make verify-platform` passed with every SQLite backup 0.0 h old and MongoDB 2.8 h old. `make backup-mongodb` ran its Job the same way (14 collections, published). Not exercised: a missed-run retry.

## Backup host code removed (19 October 2026)

Plan section 25, H5 (`make check` passed, 806 tests). Both restore live tests passed from S3 with the operator's AWS credentials: `make live-test-restore-sqlite` ran the backup job on its throwaway app (1 table, integrity ok, published to `app-sqlite/sqlite-restore-test/`), changed the data, downloaded and restored the backup (rows one, two back; replaced files kept), and deleted the namespace and the S3 prefix (0 objects left). `make live-test-restore-mongodb` downloaded the newest complete backup, the job's `clickstack-mongodb-20261019T062026Z`, and matched collection counts and the ingestion key. Not exercised: a restore on another machine.

## Fixed answers per app type (19 October 2026)

Plan section 26, F1 and F2. **Templates:** TypeScript `v0.2.18` (#60, `5215350`) and Kotlin `v0.2.17` (#46, `04752d7`) accept only the app types' answers (a validator on the last question), always render `asyncapi.yaml` and the example flag, and build 4 and 3 types on PR and `main` (was 9 each); all 7 seeds were read back anonymously from GHCR. Each type's render is byte-identical to the previous release's with `events=asyncapi flags=example`, apart from comments and the AsyncAPI tests, which accept a document with no events (a worker with `channels: {}` passed its tests locally on both stacks). **Platform** (`01b38134`, console image `src-aa9882ac54e633ed`): pinned; `make app-repo` requires `TYPE`; `make check-templates` renders the 7 types and one refused set per stack in 16 s (was 221 s uncached, 144 renders) and passed locally and in Validate; `app-new` and `swhurl.yaml` refuse a database for a worker; `make check` passed (824 tests).

**Live,** submitted together at 05:38:09 UTC through the deployed console's New app form (port-forward, hand-set identity), team `demo`, TypeScript:

| App | Type | `.copier-answers.yml` | Platform PR | Available on its seed | Then |
| --- | --- | --- | --- | --- | --- |
| `swhurl-try-28` | Web app | `v0.2.18`, web, sqlite, openapi, vite (no events or flags keys) | #85 merged itself at 141 s | 204 s, `0-e2245bc` | own build `1-e2245bc` |
| `swhurl-try-29` | Worker | `v0.2.18`, worker, none, none, none | #84 merged itself at 153 s | 206 s, `0-b5ae9e2` | own build `1-b5ae9e2` |

The web app has a Service, Ingress, a claim and `DATABASE_PATH`, publishes `visited`; `http://` answers 301 to `https://`, which signed out answers 302 to Google sign-in (page and `/api/*`); signed in, `/` serves the page and `/api/hello` answers as the person with a visit count, and `/openapi.json` names the app. The worker has no Service, Ingress or claim and publishes `worked`; its first run was refused by NATS (`Authorization Violation`, the known wait for the server's config) and then reported `WORK DONE` every minute (`shout` is on in staging). `make app-status` shows both Healthy and `make verify-platform` passed. **Removed** (operator approved, 19 October): both instances (`1ec25a66`), `swhurl-try-28`'s volume with `make destroy-data` and its namespace, and both repositories and packages.

## Existing apps onto their types (19 October 2026)

Plan section 26, F3. Each app took one reviewed template update to the pinned release with its type's answers; the old `events` key is dropped from its answers file and `frontend: none` added. Renovate had opened the TypeScript updates; three had inline conflict markers and were resolved on their branches, keeping each app's own code:

| App | Type | PR | Resolution | Staging image |
| --- | --- | --- | --- | --- |
| `swhurl-try-13` | Worker | #6 (Renovate) | none needed; gains `asyncapi.yaml` with `worked` and the `shout` flag | `49-bfa12a9` |
| `swhurl-try-10` | API | #6 (Renovate) | none needed; gains the `shout` flag | `49-a4fdeeb` |
| `demo-shopper` | Worker | #5 (Renovate) | its shop visits kept; the template's example publish and flag left out; `asyncapi.yaml` with no channels | `52-eeffa26` |
| `demo-orders` | API | #5 (Renovate) | its routes, schemas and `created` event kept; `flagsLoaded` in `/healthz` adopted; the openapi test points at its own `/`; no example flag | `47-82b0f86` |
| `demo-notifier` | Worker (Kotlin, `v0.2.4` to `v0.2.17`) | #8 (by hand; Renovate's #4 and #1 were stuck at `v0.2.10` and closed) | as `demo-shopper` | `21-eab35a3` |

Each PR's Container checks passed (`demo-orders` 28 and `demo-shopper` 23 tests locally first; `demo-notifier` built and tested in podman). After the merges every staging instance ran its new image with no restarts and `make app-status` reported Healthy. What each publishes follows its document: `demo-orders` `created`, `swhurl-try-10` `visited`, `swhurl-try-13` `worked`, `demo-shopper` and `demo-notifier` nothing. The demo chain still runs: `demo-shopper`'s purchases return 201, `demo-orders` logged the `POST /orders` 201s and `demo-notifier` received `demo-orders.created`. `make verify-platform` and `make check-apps` passed. Production (`demo-orders`, `swhurl-try-10`) keeps its earlier images until promoted.

Renovate's updates for `demo-shop`, `swhurl-try-11` and `swhurl-try-12` failed on the template's validator, as expected, and were closed: `demo-shop` moves by hand in F5, the other two stay on their template versions.

## A promotion carries changed needs (19 October 2026)

Plan section 26, F4 (`f87b8ac7`, console image `src-2e22e596a55fdc27`): a staging image with a new port, database or secret name is no longer held while the app has production, a promotion carries those to production with the image (production's own retained volume, one replica, stop-first updates, its own backup job), a rollback across a database or uid change is refused, and the merge gate leaves a promotion that changes production's port, database or secret names to a person. `make check` (808 tests), `make check-templates` and Validate passed; `make verify-platform` passed after the console deploy. **Not exercised live:** F5 (demo-shop gaining SQLite in staging, then its promotion) is the first.

## YAML through libyaml in edits and rendering (19 October 2026)

Commit `7493388e` writes generated YAML with libyaml's dumper and reads files an edit does not save with libyaml instead of a round-trip ruamel parse. Offline: the dumper wrote the same bytes as the pure-Python one for all 189 YAML files under `apps/` and `tests/fixtures/`, and promotion fingerprints were unchanged for all 15 instances (30 comparisons, with and without the image). Test time on the 4-CPU host, added up across workers: `test_app_edit` 33 s to 14–22 s, `test_console_merge` 22 s to 8 s, the whole suite 153 s to 132–139 s (wall 40 s to 36 s). [Validate run 39216231152](https://github.com/samclement/swhurl-platform/actions/runs/39216231152) passed and deployed console image `src-0b91b23436cd933e` (`ef1a94a5`); the console, notify and both checker CronJobs run it, the 07:30 UTC checker jobs completed, and `make verify-platform` passed. Not exercised live: a console edit or promotion job on the new image.

## demo-shop is a web app (19 October 2026)

Plan section 26, F5. **demo-shop** (#20 `5bb895b`, then #21 `a244f82`): template `v0.2.18` with the Web app type's answers. A page at `/` (Vite+, `web/`) shows what it sells, your recent purchases and the latest orders, with a Buy button, and calls only `/api/shop` and `/api/buy`; `/api/hello` keeps the template's greeting and `visited` event (the image's SQLite smoke test writes through it). Its own SQLite logs the purchases made through it (`migrations/002_purchases.sql`); orders stay in `demo-orders`, which the shop now calls for the signed-in person. Its API is no longer offered. Checked before merging: 32 tests; the image built in podman and run read-only served the page, the API and both migrations across a restart; the PR's Container checks (with the template's SQLite smoke test) passed.

**Staging** (`59-5bb895b`): the Deploy workflow gave it a claim, `DATABASE_PATH`, one replica and the backup CronJob while the app has production (section 26 F4's path, first time live). `http://` answers 301; signed out, `/` and `/api/shop` answer 302 to Google sign-in; signed in, the page loads and a purchase returned 201 and appeared as yours (`via page`). `demo-shopper`'s old `POST /buy` kept answering 201 until **demo-shopper** #16 (`54-16b54ee`) moved it to `/api/buy` and `/api/shop` (all 201/200); then #21 removed the alias (`61-a244f82`).

**Production** (`d158a522`, `make app-promote` committed by hand: it adds production's database): `61-a244f82` with its own 1 GiB retained claim, one replica, stop-first updates, the `visited` event and its backup job; the same HTTP, sign-in and signed-in purchase checks passed (one real 2-tea order). `make backup-sqlite` published the first backups of `demo-shop-prod` and `demo-shop-staging` to S3 (3 tables, integrity ok), and `make verify-platform` passed with both 0.0 h old. Two tests that read the real `apps/` tree assumed demo-shop's production has no database; they failed Validate on `d158a522` and were pointed at apps without one (`79b09f81`, Validate green).

## One rule for declarations and protected Streams (19 October 2026)

[Plan section 27](plan.md#27-one-rule-for-what-swhurlyaml-declares--decided-19-october-2026-done-19-october-2026), S1–S6. **Deployed:** S1–S5 `951303aa`, S6 `c362b5d4`, console image `src-6d08295744e16f68` pinned by `fb14e595`. [Validate on S6](https://github.com/samclement/swhurl-platform/actions/runs/39234126228) passed. The console and notify run that image; both checker CronJobs succeeded on it at 10:01 UTC and continued scheduling. Independent re-review cleared the AsyncAPI parser fixes with no remaining blockers. Pre-commit `make check` passed (816 tests, lint, policy and render checks) and `make check-templates` passed.

**Live protection (10:05 UTC):** all nine app Stream resources have `spec.preventDelete: true`, Ready=True, and `status.observedGeneration` equal to their current generation. These are demo-orders, demo-shop, swhurl-try-10 and swhurl-try-12 in staging and production, plus swhurl-try-13 in staging. `make verify-platform` found all 12 declared Streams and consumers in NATS. No events, Stream resources, retained messages, credentials or namespaces were removed. This proves protection is configured and observed, not a destructive deletion test; retained broker Stream cleanup still needs explicit operator approval ([lifecycle](apps.md#events)).

**API metadata:** `make app-offers APP=demo-shop ENV=staging` and `ENV=prod` read the selected image's declaration at `a244f82`. Commit `0a4fddfa` clears only the stale `apiPath`, the HelmRelease's API-description annotation and its render fingerprint in both environments; the `visited` publication, flags and image are unchanged. `make check` passed again (816 tests), then the commit was pushed and `make flux-reconcile` completed. All ten web instances have rolled out the removal of `SWHURL_API_PATH`; it is absent from every app pod. Their current ReplicaSets were created between 09:59 and 10:01 UTC, and each current app container is Ready with zero restarts. The metadata-only offers refresh did not create another demo-shop ReplicaSet.

**Health:** at `0a4fddfa`, `make verify-platform` passed with no BAD or WARN lines. `make app-status APP=<app> ENV=<env>` for every one of the 13 instances reported Healthy, that revision applied, 1/1 replicas Ready and the running digest matching Git. TLS is Ready for every routed instance.

**Entry points:** with normal certificate verification and no cookies, HTTP returned 301 to HTTPS and HTTPS returned 302 to Google sign-in for demo-shop staging and production (`/`, `/api/shop`, `/api/buy`, GET requests only), demo-orders staging and production (`/`, `/openapi.json`), and the console (`/`, both demo-shop instance pages, `/new`). Through a port-forward to the deployed console with a hand-set `X-Auth-Request-Email`, all four demo-shop/demo-orders instance pages and `/new` returned 200. Demo-shop has no API-description row in either environment; demo-orders retains its `/openapi.json` link. The pages offer no publishing inputs or publication-removal forms, and direct developers to `asyncapi.yaml`. The port-forward was stopped afterwards.

**Not exercised:** a real Google-signed-in browser session after this rollout; removing a final live publication or deleting a protected Stream resource (deliberately not tested); a new app created on this console image. Failure-without-writes, final-publication removal, subscriber guards, subscription independence, idempotency and obsolete-input refusals are covered offline. `todo.txt` was untouched.

## Schedules within each cron field's range (19 October 2026)

[Plan section 28](plan.md#28-review-fixes-scale-schedules-and-creation--decided-19-october-2026), R1. **Deployed:** `ea94c334`; console image `src-343299a09412bece` pinned by `7e2cfb43`. [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39238689763) passed. `contract.schedule_problem`, the one rule behind `app-new --schedule`, `make app-schedule` and the console's **Schedule** form, now refuses values outside minute 0–59, hour 0–23, day 1–31, month 1–12 and weekday 0–6, backwards ranges and a zero step, naming the field. No committed instance overrides the default `17 3 * * *`, so no `make check-apps` rule was added. Pre-commit `make check` passed (816 tests, lint, policy and render checks). After the console deploy, `make flux-reconcile` completed and `make verify-platform` passed with no BAD or WARN lines.

**Not exercised:** a refused schedule on the deployed console or against a live job instance (none runs); the refusal writes nothing and is covered offline in `test_jobs`.

## app-scale changes only Settings (19 October 2026)

[Plan section 28](plan.md#28-review-fixes-scale-schedules-and-creation--decided-19-october-2026), R2. **Deployed:** `67b4671f`; console image `src-9201886738349ceb` pinned by `7262403a`. Validate passed on `67b4671f`. `make app-scale` (`edit.scale`) now reads the image's minimum from the instance's `release.yaml` and writes only `instance.yaml`; it makes no GitHub read, so an unreachable GitHub can no longer let resources go below the minimum, and a replicas-only scale no longer empties the recorded minimum. The console's **Scale** form reads the same record from Git instead of `swhurl.yaml` at the image's commit. Pre-commit `make check` passed (816 tests, lint, policy and render checks). **Repair:** `make app-deploy ARGS=--refresh` re-read every staging image's needs at its commit; all eight staging instances were unchanged, so no earlier scale had emptied a record and no repair commit was needed. After the console deploy, `make flux-reconcile` completed and `make verify-platform` passed with no BAD or WARN lines.

**Not exercised:** a scale opened from the deployed console in a signed-in browser; the offline tests cover the refusal below the recorded minimum without network access and a replicas-only scale leaving `release.yaml` byte-identical.

## app-new reads swhurl.yaml once, at the image's commit (19 October 2026)

[Plan section 28](plan.md#28-review-fixes-scale-schedules-and-creation--decided-19-october-2026), R3. **Deployed:** `d3b31ec2`; console image `src-030379d6498ce7a2` pinned by `608fc99a`. [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39241953740) passed. `app-new --from-repo` (`new.parse_args`) now reads `swhurl.yaml` at the commit the `--image` tag names (`<run>-<sha>`) and keeps that one declaration: `generate` takes what the app offers from it instead of reading again, so one creation can no longer record needs from the default branch and offers from the image's commit. `--from-repo OWNER/REPO@REF`, and a tag that names no commit (`1.0`, digest only), are refused before GitHub is asked; `--manifest` is unchanged. The merge gate's replay takes an injected opener, and its tests no longer patch `new.declared`. Pre-commit `make check` passed (818 tests, lint, policy and render checks) and so did `make check-templates`. After the console deploy, `make flux-reconcile` completed, `make verify-platform` passed with no BAD or WARN lines, and the dashboards and notification checker jobs succeeded on the new image.

**Live with `swhurl-try-33`** (operator-approved, 19 October 2026). `make app-repo NAME=swhurl-try-33 TYPE=worker` created the repository and took the seed `0-7d37e90`. A second commit, `737a1ec`, then changed the default branch's `swhurl.yaml`: a need (`description: "R3 default-branch description"`) and an offer (a new `r3branch` flag). `make app-new --from-repo samclement/swhurl-try-33 --image …:0-7d37e90@sha256:a1a18224…` recorded only what commit `7d37e90` declares: `release.yaml` and `SWHURL_DESCRIPTION` read `A swhurl app`, `offers/source.yaml` names commit `7d37e90`, and `offers/flags.json` holds only `shout`. `make check` passed (818 tests), and the instance was committed as `23f95f0e` and reconciled. The worker ran: first `Authorization Violation` (the known wait for the NATS config), then `WORK DONE`. The Deploy workflow (`ddeb1b60`) moved staging to its own build `2-737a1ec` and took the needs (`description`) and offers (`r3branch`) at that commit. `make app-status` shows Healthy with the running image matching desired, and `make verify-platform` passed. `make app-repo` could not add the image webhook because the shell's `SOPS_AGE_KEY_FILE` pointed to a missing file. `SOPS_AGE_KEY_FILE=./age.agekey make app-hooks` then added it, and its latest delivery returned 200. **Removed** the same day (operator-approved): `make app-remove` (`373aba76`), after which Flux deleted the namespace and unit (a worker with no volume, so no data was kept), and then the repository and container package, deleted with the cleanup tokens and confirmed absent.

## DRY_RUN=true is refused where a command has no dry run (19 October 2026)

Found during the [plan 28 R3 live check](#app-new-reads-swhurlyaml-once-at-the-images-commit-19-october-2026): `make app-remove … DRY_RUN=true` removed the instance's files, because commands without a dry run (every Git edit command, and the read-only ones) ignored `DRY_RUN`. **Deployed:** `9488ead8`; console image `src-494d6203146feeb5` pinned by `c4589323`. `swhurl make` now refuses `DRY_RUN=true` for a target with no † mark (exit 2, nothing done); targets with a dry run are unchanged. `make app-remove APP=swhurl-try-10 ENV=staging DRY_RUN=true` printed the refusal and left the working tree clean. `make test` and `make check` passed (819 tests); Validate passed and deployed the console. After `make flux-reconcile`, `make verify-platform` passed with no BAD or WARN lines, and checker and dashboard jobs `29873519` succeeded on the new image. Not changed: Makefile recipes that do not run through `swhurl` (`flux-reconcile`, `flux-bootstrap`, `check`, `test`) still ignore `DRY_RUN`.

## A rollback promotion is merged by a person (19 October 2026)

From the [gate review](plan.md#gate-review-19-october-2026). **Deployed:** `66ad33ff`; console image `src-bf5a6106a61b73a6` pinned by `72fa5ee7`. A promotion whose staging image is an older `<run>-<sha>` build than production's opens without `auto-merge`, says why in its merge plan, records `rollback` in its review metadata, and cannot be resumed; the merge gate works the rollback out from the reviewed image and production's release and holds it, whatever the PR body says. The gate test that claimed a newer staging build keeps the reviewed image edited only `helmrelease.yaml`; it now makes a real deploy (`release.yaml`) and shows that such a build holds an open promotion, as `console.md` and `apps.md` now say. `make check` passed (822 tests) and [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39270516184) passed and deployed the console. After `make flux-reconcile`, `make verify-platform` passed with no BAD or WARN lines; the notification checker and dashboard jobs `29873679` succeeded on the new image; `make app-status` showed `demo-shop` and `demo-orders` Healthy in both environments at `72fa5ee7`.

**Not exercised:** a real rollback promotion from the console, or the gate holding one live; the offline tests cover both.

## Render workflow for records-only commits (19 October 2026)

[Plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026), B1. **Deployed:** `737b5e69` (the [Render workflow](../.github/workflows/render.yml), and Validate rendering a records-only change before `check-repo` and `check-apps`) and `05352989` (the same before the tooling tests). `make check` passed before each (824 tests).

- **No-op push:** on `737b5e69` (workflow, tooling and docs only), [Render](https://github.com/samclement/swhurl-platform/actions/runs/39307119987) ran `app-sync`, printed `main is rendered; nothing to do.`, skipped the check tools and pushed nothing.
- **Records-only push:** `8a32daa0` changed only `apps/swhurl-try-10/staging/instance.yaml` (a capacity of 48Mi, operator-approved). It was pushed at 19:01:14 UTC. [Render](https://github.com/samclement/swhurl-platform/actions/runs/39307436872) pushed `4ed5368a` (`render: swhurl-try-10`, only `helmrelease.yaml`: memory request and render hash) at 19:01:38, 24 s later. The live HelmRelease carried render hash `84516194…`, Ready, and the pod ran with a 48Mi request. Validate on `8a32daa0` failed in the tooling job: on a push that job always runs `make test`, whose shadow test asserts the repository renders as committed, and it had no render step. `05352989` added the step.
- **Revert, records only:** `c66466dc` restored the record without `capacity`. [Render](https://github.com/samclement/swhurl-platform/actions/runs/39308269207) pushed `c2071760` at 19:07:33, 29 s later, and [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39308269212) passed every job. `make app-status APP=swhurl-try-10 ENV=staging` showed Healthy at `c2071760`, render hash `dd0ca53a…` (the value before the test), the pod at 32Mi; `make verify-platform` passed.

**B1 size:** net diff `a77a50b1..981e1050` (`git diff --numstat`, counting comments/blank lines): production Python +10/−1 and workflow YAML +149/−0, together +159/−1 (net +158); tests +16/−1 (net +15); all code +175/−2 (net +173). Documentation and generated/live manifests are excluded.

**Not exercised:** a lost push race in Render (the loop is Deploy's). Held console PRs merged on GitHub are covered by the [B2 evidence below](#records-only-promotion-prs-19-october-2026).

## Records-only promotion PRs (19 October 2026)

[Plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026), B2. **Done, including the live promotion and rollback proofs:** initial implementation `e3a76edf` (console image `src-95249ba6c9ec3ef1`, pin `08a90bb6`), corrected by `47bc584e` (console image `src-df89d769218e5391`, pin `06dbe76e`). [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39316579126) passed; `make flux-reconcile` and `make verify-platform` passed, and both checker jobs succeeded on that image. The preceding local `make check` passed (825 tests); one earlier run failed in the unchanged SQLite backup test, which passed three isolated reruns and the next complete run. A scratch-clone rehearsal using real Git (no pushes) merged a records-only `demo-orders` promotion onto an unrelated newer commit, found the digest in staging's history, rendered its HelmRelease and passed `check-apps` for all 16 instances.

**Throwaway:** the operator approved public repository `swhurl-try-30` for these proofs. `make app-repo TYPE=worker` created it and installed its image webhook. `23bd6cd4` added staging (team `insights`, private, no database or app Secret). `make check` passed before that commit. Reconcile passed; Deploy's `ba6047b3` replaced the seed with build `1-3cbe7bb`, digest `b9dc9318…`; `make app-status` showed Healthy and its worker logged `WORK DONE`.

**Activity regression found during the proof:** a held later promotion merged with GitHub's button leaves the old HelmRelease beside the new records until Render runs. Activity must not call the healthy previous image Live or persist a first-seen time. The regression changes only production's Release record in a mock GitHub tree, leaving the old HelmRelease, and asserts `applying` with `main has not rendered it yet`; it failed before the fix. A rendered digest different from the requested record's digest now means `unrendered`, as does a missing HelmRelease. A pending promotion whose records have already been replaced is superseded instead of waiting indefinitely.

**Gate review corrections before the live proof:** matching a digest anywhere in Git history was insufficient: a PR could retag a historical rollback as a newer build or change unchecked Release fields while keeping a known digest. The gate now compares the entire promoted Release against parsed staging records on `main`'s first-parent history (including refreshed records that kept the digest); the console uses the same rule against its current staging Release. Regressions cover a retagged rollback, altered health path/UID and a digest present only in a comment. Failed history reads, fatal merges without unmerged paths, and failed render/check commands remain operational failures (label intact), not permanent manual holds; only confirmed conflicts and the domain rule hold a PR. A pending Activity target is superseded/replaced when production has been removed, rather than waiting indefinitely.

**Corrections verified:** `make check` passed (829 tests), as did [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39320777630), reconcile and platform verification; both checker jobs succeeded on the corrected image. The independent read-only review found its blockers addressed. Real Git history accepted the throwaway's exact staging Release and rejected variants with tag `999-abcdef0` or a changed uid.

**First promotion, PR [#86](https://github.com/samclement/swhurl-platform/pull/86), console job #30:** its six files were only `prod/release.yaml`, `prod/instance.yaml`, `prod/events.sops.yaml` and `prod/offers/`. It was unlabelled and said a person merges it. Release equalled staging's; production's NATS public key and egress port differed from staging's (compared, never printed). [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39321208421) passed. After review, `gh pr merge --merge --match-head-commit …` used GitHub's normal merge API (the same path as the button, not the replay gate), producing `12cd6e26` at 20:40:59 UTC. The deployed job page immediately showed `main has not rendered it yet`, not Live. Render's `4840dfef` followed at 20:41:20 (21 s), adding the production manifests, unit and registration. Validate on the records-only merge also [passed](https://github.com/samclement/swhurl-platform/actions/runs/39321349516). Staging stayed byte-identical. Production became Healthy on build 1 and its worker logged `work done`; the deployed job page showed **Live in prod**, `swhurl-try-30/prod runs it.`

**Automatic later promotion, PR [#87](https://github.com/samclement/swhurl-platform/pull/87), console job #31:** app commit `dc545b3` added a `proof_revision: 2` startup-log field (local check/build and all 22 app tests passed). Its [build](https://github.com/samclement/swhurl-try-30/actions/runs/39321419754) published `2-dc545b3` (`c19fd807…`); Deploy's `d9efc874` put it in staging, Healthy. The deployed review page returned 200 and showed a bounded rendered diff of one file and the optional Hold checkbox. PR #87 contained only `prod/release.yaml` and `prod/offers/source.yaml`, and was labelled `auto-merge`. [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39321725434) and the [gate](https://github.com/samclement/swhurl-platform/actions/runs/39321726198) passed. The gate waited 10 s for Validate and merged on the newest main as `74727b94` at 20:44:29, including the rendered HelmRelease in that one commit. Production's running digest matched build 2; Activity showed **Live in prod**. The console stayed within its 256Mi limit with zero restarts (observed at 110Mi during the first-promotion job, 42–44Mi between jobs; not a measured peak).

**Rollback held, PR [#88](https://github.com/samclement/swhurl-platform/pull/88), console job #32:** `b55d3329` reverted only staging's build-2 deployment (records, offers source and rendered HelmRelease) to build `1-3cbe7bb`; `app-sync` was a no-op, `make check` passed (829 tests), and staging became Healthy on build 1 while production stayed Healthy on build 2. The deployed review page identified a rollback, omitted the Hold checkbox and said it needs a manual merge. PR #88 contains only `prod/release.yaml` and `prod/offers/source.yaml` and opened unlabelled. [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39322342547) passed. Adding `auto-merge` deliberately exercised the gate: the [queued workflow run](https://github.com/samclement/swhurl-platform/actions/runs/39322410956) failed as expected, removed the label and posted `Auto-merge refused: it promotes an older image than production runs (a rollback): a person reviews it`. The later label-triggered run succeeded with nothing to merge. At that checkpoint PR #88 was open and unlabelled, production remained on build 2, and the deployed job page said **Waiting for you**, naming the gate's refusal.

**Operator merge and completed rollback proof:** the operator merged PR #88 in GitHub at 21:01:06 UTC as `ade7392f`. [Render](https://github.com/samclement/swhurl-platform/actions/runs/39324115607) committed `c38c6d4f` at 21:01:28 (22 s), changing only production's rendered HelmRelease. [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39324115800) passed on the records-only merge. `make flux-reconcile` and `make verify-platform` passed; `make app-status APP=swhurl-try-30 ENV=prod` showed Healthy at `c38c6d4f`, running build `1-3cbe7bb` with its expected digest (`b9dc9318…`). The live HelmRelease's image and render hash matched the committed rendered rollback. The deployed console's job #32 showed **Live in prod**, `swhurl-try-30/prod runs it.`, not Superseded. Its persisted first-seen time was 21:02:40 UTC, after Render's commit, not the healthy-old-image interval. B2's live exit is met. The throwaway is a private worker with no database or app Secret; it remains in staging and production. Deploy may move staging back to its newest image on a subsequent dispatch or its hourly run; the held PR's production Release stays the reviewed build 1 regardless. The real signed-in Google browser path, concurrent newer staging/tooling while a promotion is open, the first-promotion `app-secret` command and a lost-push retry have not been exercised live (offline coverage exists for the latter cases).

**Entry points:** a direct request to the deployed console through localhost port-forward without an identity returned 401; with a test identity header, the first-promotion review returned 200 and correctly offered a manual merge. This is not evidence of a browser's real Google sign-in. Public HTTP redirected to HTTPS (301); signed-out HTTPS redirected to Google (302).

**B2 size, including review corrections:** net diff `981e1050..47bc584e` (`git diff --numstat`, counting comments/blank lines): production tooling, templates and CSS +469/−389 (net +80), no workflow changes; tests +540/−268 (net +272); all code +1009/−657 (net +352). Documentation and generated/live manifests are excluded. The rendered-diff preview, merge-render retry path and Activity handling outweighed the removed promotion machinery; B2 is not a net line-count reduction. Removed `fingerprint`, `inputs_hash`, `metadata`, `body_metadata`, `control`, `review_metadata`, `replay_promotion`, `stages.control`, the promotion-control route, the `swhurl-promotion` marker, `--expect-config`, the `promotion-review-required` label, Hold/Request auto-merge buttons, and `Setting.later`. New-app replay and its comparison code remain until B3.

## Record-based app validation (19 October 2026)

`d28e8ce6` removes rendered `env-drift`, `per_environment.py` and its allowlist tests. Strict App/Release/Settings parsing and the existing records-to-manifests comparison own validation; `store.world` checks workload kind and start command agree across an app's Release records. Explicit `check-apps <path>` now checks selected manifests against their records too, loading dependency records without checking unrelated manifests or shared files. Production keeps independent Settings; no first/later promotion implementation changed. Making Settings travel with promotion and B3 were out of scope.

**Offline:** `make check` passed (826 tests, 18 policy instances including fixtures, repository/schema/documentation checks, collector checks and lint); `make check-templates` passed for all seven supported stack/type combinations and both invalid worker/database refusals. Regression tests cover sign-in removal, image replacement, an extra route, a service-account token and a handwritten replica count even with no production sibling; kind/command disagreement; explicit-path checks; a newer staging release and independent environment settings. The first full test run exposed copied live Reloader/registry lists in scratch fixtures; those setups now describe only their own apps. Independent read-only review found no blockers.

**Live:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39328501899) passed and pinned console image `src-3ebf2bae0e67bb0c` in `f7e8e0cd`. `make flux-reconcile` succeeded; `make verify-platform` passed, confirmed the current console tooling and recent successful dashboard/checker jobs, with one warning: `swhurl-try-30` staging still runs build 1 while its image policy advertises build 2, following the preceding B2 rollback proof. No app was redeployed to clear that unrelated warning. `make app-status APP=<app> ENV=<env>` for every live instance showed all 15 Healthy. The first verification script ended nonzero only because its final `make app-status` omitted the required arguments; the explicit per-instance rerun succeeded. No new browser/sign-in or live mutation exercise was performed for this validation-only change.

**Size:** `git diff c57ac1a9..d28e8ce6 --numstat -- tools` is production Python +34/−246 (net −212), counting comments and blank lines. Removed `flatten`, `exposure_of`, `source`, `drift` and the entire rendered-key/file exception table. Generated app manifests are unchanged.


## Records-only new-app PRs offline (19 October 2026)

[Plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026), **Offline checkpoint; [live exit completed 20 October below](#records-only-new-app-prs-live-20-october-2026)**. This checkout implements records-only console creation: App, staging Release and Settings without an egress port, generated encrypted events key, and offers input documents (API, events and flags). Direct CLI creation still generates and writes its complete rendered tree. The gate shares promotion's merge/render/check/push-retry path, validates strict new-app records and key shape/recipients/public allocation, refuses existing apps, cross-app/generated paths, preallocated ports and automatic calls/subscriptions, and relies on policy for platform-owned images. It does not replay commands or fetch app declarations at merge time. Activity treats Render's system port allocation as completion of the same creation, including following the seed to its own build.

**Offline verification:** focused commands, all under `pi-durable-subagents hold machine --`: `PYTHONPATH=tools uv run --frozen python tests/run.py -k test_console_merge` (26 tests), the same with `-k test_console_changes` (77 tests), and `-k test_console_stages` (14 tests), all passed; `uvx ruff@0.16.9 check tools tests` passed. The new tests run actual app-new generation, records-only filtering, merge-tree simulation with FakeRunner and actual app-sync rendering: two PRs from one base both merge with unique ports and all unit registrations; a lost push race retries within the same run after a third creation takes a port; offers and the original key survive; malformed/missing records/keys, public key, allocated port, overwrite and cross-app path refusals; policy rejects a foreign image; failed merge/render/check commands or label removal never push. A real `Change.open` through the fake GitHub API asserts the exact committed paths and record/key/offer contents, while separately proving direct CLI output remains rendered and allocated. Complete-tree Activity tests cover a manual records-only merge, subsequent allocation/render, following an own build, and supersession by an operator settings change.

Initial `make check` runs passed all 828 tests, app policy for 18 instances, schema rendering, collector checks and lint, but failed the documentation link check while this evidence heading/link was being added (first absent, then a mismatched heading slug). The final `pi-durable-subagents hold machine -- make check` rerun passed: 828 tests, app policy for 18 instances, validation for 36 active render entrypoints, collector checks and lint. Existing collector deprecation and Starlette test-client warnings are unchanged. No templates, app types, workflows, shell scripts or layout changed. The initial verification omitted `make check-templates`; it is required because `app-new` changed and is included in the review-correction checks below.

**Not exercised here:** any live operation, deployed-console/browser entry point, real GitHub merge or push race, concurrent live creation, or cluster/key decryption. The parent owns independent review, deployment and the approved public `swhurl-try-31`/`swhurl-try-32` concurrency proof. No repository/package was created, no remote or cluster mutation was performed, and no commit or push was made by this implementation session. Earlier dated evidence is unchanged.

**B3 size, including review corrections:** implementation diff `9f65b6ae..32e03170` (`git diff --numstat -- tools tests`, counting comments and blank lines): production Python +126/−202 (net −76); tests +547/−286 (net +261); all code +673/−488 (net +185). Documentation is excluded; no generated manifests or workflows changed. Removed `replay_new_app`, `GATE_FLAGS`, `REQUEST`, `request`, `request_marker`, `scope`, `same_file`, the production `changed_files` comparison helper, the `swhurl-request` argv marker and the replay-only `app-new --events-key` option. Separate `merge_promotion`/`merge_new_app` paths are replaced by `merge_records`; the test-only tree-diff helper is not production comparison machinery.

**Independent review corrections:** reviewer `01M5B2VE3QH2J86AP308MTFB8K` blocked (P0) new-app records granting themselves policy exceptions and (P1) arbitrary job schedules bypassing CLI validation. The gate now holds any nonempty `settings.exceptions` for manual review before rendering. The regression uses `exposure: public`, the default shared-cookie-domain host and `exceptions: exposure=not actually reviewed`, and proves no push. The workload renderer now validates the effective job schedule using `contract.schedule_problem`, preserving the default; any explicit schedule on a non-job is refused. Regressions build arbitrary records, not CLI arguments: invalid ranges, zero steps and non-job schedules fail actual rendering and the gate's actual sync with no push; `app-sync` on manually merged records exits 2 without writing any files or registration. All four new test methods failed before the production fixes and pass afterwards. Focused reruns under the machine lease passed `test_console_merge` (28 tests), `test_app_model` (17 tests), and Ruff. The post-correction `pi-durable-subagents hold machine -- make check` passed (832 tests, 18 policy instances, 36 active render entrypoints, collector checks and lint). `pi-durable-subagents hold machine -- make check-templates` passed all seven supported stack/type combinations in staging and production and both invalid worker/database refusals.

**Source-audit corrections approved by the parent:** compared `new.validate` with strict records, rendering and policy. Team membership and alerts have policy checks, web port/health paths have strict records, and exposure/image pins have policy checks (policy exceptions are now held). The parent confirmed that the three further findings restore existing B3 restrictions: the gate now holds reserved app name `notify`, reusing `swhurl.apps.calling.NOTIFY` (the actual constant `new.py` uses); `model/secrets.apply` uses `contract.secret_key_problem` before annotating or referencing a Secret; `model/sqlite.apply` rejects worker/job databases before allocation. No CLI behavior was relaxed or new validation framework added. Tests use strictly parsed arbitrary records to exercise invalid, reserved and duplicate secret names, worker/job databases with and without allocations, actual sync refusal without file/registry writes, and gate no-push paths. Focused checks under the machine lease passed `test_console_merge` (30 tests), `test_app_model` (19 tests), and Ruff. The final restriction-restoration `pi-durable-subagents hold machine -- make check` passed (836 tests, policy for 18 instances, validation for 36 active render entrypoints, collector checks and lint). `pi-durable-subagents hold machine -- make check-templates` passed all seven supported stack/type combinations in both environments and both invalid worker/database refusals. Independent rereview found no remaining code blockers and independently passed 213 focused tests covering the gate, model, console changes, Activity and the existing app contracts, manifests, jobs and promotion. Deployment and the live proof subsequently passed, as recorded below.

## Records-only new-app PRs live (20 October 2026)

[Plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026), **B3 done**. Implementation `32e03170`, console image `src-460bbafeeada939a`, pin `5652e923`. Final pre-commit `make check` passed (836 tests), `make check-templates` passed all seven supported combinations and both expected worker/database refusals, the bash syntax loop passed, and independent rereview found no remaining blockers (213 focused tests). [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39354022164) passed and deployed the console; `make flux-reconcile` and `make verify-platform` passed with no BAD or WARN lines. CI still reports its existing Node 20 action-runtime deprecation and Ubuntu runner-migration notices; no action or runner versions changed in B3.

**Concurrent creation from one base:** the operator approved public repositories and packages `swhurl-try-31` and `swhurl-try-32`. Both were confirmed absent before the deployed console's `/new/repo` was submitted twice at 01:37:25 UTC (jobs [#33](https://console.homelab.swhurl.com/jobs/33) and [#34](https://console.homelab.swhurl.com/jobs/34)): TypeScript workers, team `insights`, private, no database or app Secret. Both public repositories were created at 01:37:31. The first watcher stopped after matching old closed PRs from an earlier use of these names; filtering to this exercise's creation time fixed the test script. It resumed the same jobs without resubmission or duplicate resources. Auto-merge labels were briefly removed until both current PRs were open and inspected, then restored at 01:38:36.

| App | PR / opened UTC | Base | PR image | Automatic merge / UTC | Allocated egress port |
| --- | --- | --- | --- | --- | --- |
| `swhurl-try-31` | [#89](https://github.com/samclement/swhurl-platform/pull/89), 01:38:21 | `5652e923` | `0-fe154f7` | `b91bca9f`, 01:39:34 | 30117 |
| `swhurl-try-32` | [#90](https://github.com/samclement/swhurl-platform/pull/90), 01:38:23 | `5652e923` | `0-62c03d3` | `feea9afc`, 01:39:21 | 30116 |

Each PR had exactly seven files: `app.yaml`, staging `release.yaml`, `instance.yaml`, `events.sops.yaml`, and `offers/{asyncapi.yaml,flags.json,source.yaml}`. Neither Settings held `allocations.egressPort`; neither PR carried rendered manifests, unit registration or shared configuration. Both [Validate runs](https://github.com/samclement/swhurl-platform/actions/runs/39354550433) ([second](https://github.com/samclement/swhurl-platform/actions/runs/39354552137)) passed. The [automatic gate run](https://github.com/samclement/swhurl-platform/actions/runs/39354551493) waited 20 seconds for Validate and merged both. Each merge has the PR head as its second parent; `swhurl-try-31`'s first parent is the other app's completed merge, proving it rendered on newer `main`, not its opening base. The merged trees retain the original encrypted events keys, App, Release and all offers byte-for-byte (compared by hashes, never printed); only Settings gained the allocated port. Both registrations and all instance ports survived, unique.

**Live and Activity:** `make flux-reconcile` succeeded, following source movement to Deploy's `1dcdf432`, which moved both seeds to their own first builds: `swhurl-try-31` runs `1-fe154f7` (`d0bba241…`), `swhurl-try-32` runs `1-62c03d3` (`e1b68042…`). Each `make app-status` showed Healthy, 1/1 replicas Ready and running digest matching desired. Both workers logged `WORK DONE`. The deployed job pages showed **Live in staging**, `runs it, with a newer image`, not Superseded, so creation followed each seed to its own build. The console remained on the new image, Ready with zero restarts. Dashboard and notification jobs succeeded on that image at 01:42:06 UTC.

**Final health at `1dcdf432`:** `make verify-platform` passed without BAD or WARN lines, including 17 unique egress ports, both new image webhooks returning 200, events and recent successful checker/dashboard jobs. Explicit `make app-status APP=… ENV=…` for all 17 instances reported Healthy and running digest matching desired.

**Entry points and limits:** normal-certificate public HTTP returned 301 to HTTPS and signed-out HTTPS returned 302 to Google on `/new`, `/activity` and both job pages. Through a temporary localhost port-forward, `/new` and `/activity` returned 401 without identity and 200 with a test identity header; a wrong-Origin creation POST returned 403 before any job was submitted. Both actual creations and the Live verdicts were exercised on the deployed console through that port-forward, which was stopped afterwards. This is not evidence of a real Google-signed-in browser session. A new-app manual GitHub merge followed by Render, a rejected-push retry and deliberate live invalid-record/key refusal remain unexercised; offline tests cover them. The gate cannot decrypt or prove that a supplied encrypted seed matches its public key; this test proved preservation and successful NATS use, not a general decryption check.

The two workers, public repositories and packages remain. No removal was approved or performed; neither worker has a database. B4's other console operations remain unchanged and are not started. Production/test line counts and deleted entry points are recorded in the preceding offline evidence; `todo.txt` remains untouched.

## Grants recorded by the callee (20 October 2026)

[Plan section 24](plan.md#grants-recorded-by-the-callee-operator-20-october-2026), **B4a grant model**. A call connects only when the caller's `calls` names the callee and the callee's `allows` names the caller or its current team (`team:<team>`); a call without a grant, a grant without a call and a call to an absent app render nothing for the pair ([calling another app](apps.md#calling-another-app)). New `make app-allows`; team rename rewrites `team:<old>` grants in the same render as the relabel; team removal is refused while a grant names the team; first promotion copies staging's `allows`; `make check-apps` reports a `team:` grant naming an unregistered team.

**Deploy order:** the parser commit `10bb5962` (accepts `allows`, renders nothing from it) deployed first; Validate's bot pinned console `src-7230ac92a6c62fa1` (`aafb4fac`), and its pod ran digest `1d94f4b6…` Ready with zero restarts from 07:23:17 UTC, before any record held `allows`.

**Migration, no render change:** a one-off script wrote the grants today's calls imply: `team:demo` on `demo-orders` (staging, prod) and `demo-shop` (staging); `swhurl-try-11`, `swhurl-try-12` on `swhurl-try-10` (staging, prod; different team); `team:insights` on `swhurl-try-12` (staging, prod). `git diff` showed only those seven `instance.yaml` files; a second `app-sync` wrote nothing and `make check-apps` passed for 20 instances. The `team:insights` grant also names `swhurl-try-30` to `-32`, which call nothing, so it is unused for them.

**Checks:** `make check` passed (839 tests). One earlier full run failed `test_backup_job.SqliteJobTests.test_a_database_that_is_not_one_or_is_missing_publishes_nothing` (exit 0 for a non-database file under the parallel run); it passed three times alone and on the full rerun. It is the intermittent failure seen on the plan commit; not investigated further.

**Live at `69817ca2`:** [Validate](https://github.com/samclement/swhurl-platform/actions) and Render passed for `15911b05`; Validate's bot pinned console `src-4c33d03e03b133de` (`69817ca2`), whose pod runs digest `68f84ce9…`, Ready with zero restarts. `make flux-reconcile` and `make verify-platform` passed with no BAD or WARN lines; Flux applied `69817ca2`. The live `SWHURL_ALLOWED_CALLERS` are unchanged from before the migration: `demo-orders` staging and prod `demo-shop`, `demo-shop` staging `demo-shopper`, `swhurl-try-10` staging and prod `swhurl-try-11,swhurl-try-12`, `swhurl-try-12` staging and prod `swhurl-try-11`. `make app-status` reported all 17 instances Healthy. Not exercised live: `make app-allows` on a real instance, an ungranted call, a team rename or removal with grants, and a first promotion carrying `allows` (offline tests cover each).

## Records-only instance PRs and the gate's table (20 October 2026)

[Plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026), **B4a**. `02140248`: scale, schedule, expose, connect, disconnect, egress and the new allow change open PRs carrying only the instance's `instance.yaml`; `merge.ACTIONS` is the gate's table and its branch pattern; `merge.settings_held` is the [instance rule](console.md#instance-changes). `7eef4a14`: **Allow callers** on a web app's Connect card, its `allows` listed with Remove, and calls recorded in Git that render nothing shown as waiting. `make check` passed for each (844, then 845 tests). Validate's bot pinned console `src-091767965338d6ba` (`3a511b43`), then `src-5e6e75e2972ee9d8` (`6d61f905`), whose pod runs digest `ccfad01d…`, Ready with zero restarts. `make flux-reconcile` and `make verify-platform` passed with no BAD or WARN lines.

**Live, through the deployed console** (localhost port-forward with a test identity header, not a Google-signed-in browser), on the approved throwaway `swhurl-try-31/staging`:

| Job | PR | Opened / merged UTC | Files | Outcome |
| --- | --- | --- | --- | --- |
| 35, scale to 2 | [#91](https://github.com/samclement/swhurl-platform/pull/91) | 10:21:18 / 10:22:12 (gate, `314d0f21`) | `instance.yaml` | Labelled `auto-merge`; the gate's merge commit carries the rendered HelmRelease; Flux applied `314d0f21`; Healthy, 2/2 ready; job page **Live in staging** |
| 36, scale to 1 | [#92](https://github.com/samclement/swhurl-platform/pull/92) | 10:28:41 / 10:29:31 (gate, `26ba45fa`) | `instance.yaml` | Same; Healthy, 1/1 ready, **Live in staging** |
| 37, egress `example.com` | [#93](https://github.com/samclement/swhurl-platform/pull/93) | 10:30:46 / 17:19:32 (operator, GitHub's Merge, `bf19a2ef`) | `instance.yaml` | No label; merge plan "grants hosts outside the cluster: example.com:443". Render pushed `02928961` (HelmRelease egress annotation, egress proxy ACL); Flux applied it; Healthy, 1/1 ready |
| 38, remove the egress grant | [#94](https://github.com/samclement/swhurl-platform/pull/94) | 17:22:13 / 17:23:03 (gate, `ca6356b8`) | `instance.yaml` | Labelled `auto-merge` (taking access away); `example.com` gone from the HelmRelease and proxy; Flux applied `ca6356b8`; Healthy, 1/1 ready |

`app-scale` also records the effective capacity (`cpu: 10m`, `memory: 32Mi`, `memoryLimit: 128Mi`) in Settings, as it has since R2; rendering is unchanged by it. `make verify-platform` passed afterwards with no BAD or WARN lines. **Not exercised yet:** an `allows` change, a waiting call and a subscription through the console live; the real signed-in browser.

## Model review follow-ups M0 (20 October 2026)

[Plan section 29](plan.md#29-model-review-follow-ups--started-20-october-2026), **M0 done**. `6bf05b87` corrects the stated sources of truth: caller `calls` and callee `allows` in `instance.yaml`; egress grants and persistent port allocations in Settings; reviewed policy exceptions in `Settings.exceptions`. Variables, tokens, annotations and NetworkPolicy are generated by `app-sync`. The calls rule's hint and its exact-message regression now point at the records. The architecture units diagram includes `platform-backup` and its conditional SQLite dependency. Section 24 rule 4 and the gate description now describe decision B's merge-records/render/check/push path, not request replay, and name B4b/B4c as unfinished.

**Deploy checks and review:** Deploy now runs `make --no-print-directory -j2 --output-sync=target check-repo check-apps`, matching Render. Independent review caught the missing CI prerequisite: Deploy had no `flux-schema`. The correction copies Render's pinned v0.9.0 install block, including its SHA-256 verification and path export, under Deploy's existing `deploy == 'true'` condition. Independent rereview passed with no remaining material M0 finding. No parallel or compatibility path was added; existing readers of rendered files remain for M1, not silently refactored here.

**Local validation:** the final `make check` passed (845 tests, policy for 20 instances including fixtures, schema validation for 38 active render entrypoints, documentation links, collector checks and lint). The first run failed only the test's two old hint assertions; those were updated, and both subsequent full runs passed. Existing collector component-name and Starlette test-client deprecation warnings remain. The exact new Deploy make command also passed locally. Both workflow YAML files parsed; the install `run` blocks compare exactly. Executing the copied install block in a temporary directory verified the download checksum, extraction, `GITHUB_PATH` export and executable version `0.9.0`. No shell scripts, Makefile, layout, app types or templates changed; the additional bash syntax loop and local template checks were not required.

**CI and live:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39486058810) passed, including template checks and console deployment; [Render](https://github.com/samclement/swhurl-platform/actions/runs/39486058475) passed. Validate pinned console/notify image `src-1b5d4ff6db2f5f43` in `4804e395`, pulled before further edits. `make flux-reconcile` applied that revision to all 37 Flux units; `make verify-platform` passed with no BAD or WARN lines. Explicit `make app-status APP=… ENV=…` for all 17 instances reported Healthy, applied `4804e395`, and running image matching desired. Console and notify pods are Ready with zero restarts; dashboard and notification jobs each succeeded on the new image. Normal-certificate HTTP on the console root returned 301 to HTTPS; signed-out HTTPS returned 302 to Google.

**Limits:** the changed Deploy check/install steps were not exercised on a GitHub runner by this change; Validate and Render success is not proof of Deploy execution. Local execution above proves the commands only. A next real Deploy run with changes must prove the check-before-commit path; a no-op run skips that line. No app image, grant, credential, repository, package or retained data was deliberately changed for this proof. No signed-in browser check was performed. `todo.txt` and `docs/platform-capability-catalogue.md` were left untouched. M1's proposed refusal to remove an app while any `calls` names it, even if waiting for a grant, and any live throwaway removal still need the operator's confirmation.

**Measured M0 delta** (`b0386bb9..6bf05b87`, counting comments and blank lines): production Python +24/−19 (net +5, docstrings and the hint only); tests +3/−4 (net −1); Deploy workflow +13/−2 (net +11, required schema-tool installation and the check/comment update). No functions were added or deleted. M0's contract/check-only budget is separate from M1–M7's net-negative production-code goal.

## Model review follow-ups M1 (20 October 2026)

[Plan section 29](plan.md#29-model-review-follow-ups--started-20-october-2026), **M1 done**. `26d8135d` moves Git semantic readers to checked App/Release/Settings records and World: removal relationships, events editing, promotion selection, image/deploy/offers inventory, teams, dashboards, webhook repositories, notification ownership and SQLite backup inventory. Shared NATS/egress checks use the same shared renderer as `app-sync`. `derive.py` and the superseded rendered readers are deleted without a compatibility facade. HelmRelease accessors remain for live observations and output validation. The operator approved the removal rule: every other same-environment caller whose `calls` names the target blocks removal, including a caller still waiting for a grant; subscribers also block, before any writes. M2's removal/shared-writer redesign, M3's status models and M7's relation semantics are unchanged.

**Review and validation:** independent review caught an uncaught YAML parser error on an actual update promotion and two remaining rendered inventories (notification ownership and SQLite backup selection). The corrections report unreadable committed output through the existing validation/`EditError` guard and use checked World inventories at the existing Report boundaries. Regression tests prove handled CLI refusal, console `diff_problem`, zero writes, waiting/connected caller and subscriber refusal, environment/self exclusions, record-only inventory and invalid-record failures before live reads. Independent rereview cleared both findings and passed the 305-test focused suite. Final pre-commit `pi-durable-subagents hold machine -- make check` passed **861 tests**, app policy for **20 instances**, schema/repository validation for **38 entrypoints**, lint and shellcheck; `git diff --check` and the required host/fixture `bash -n` loop also passed. Existing OTel component-name and Starlette test-client deprecation warnings remain outside M1. No app types, template pins or creation templates changed; local `check-templates` was not required, and CI's template job passed.

**CI and live:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39492069107) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39492069056) passed for `26d8135d`. Validate's deploy job pinned console/notify image `src-c9e2ba04b2e7227c` in `e3983f2f`, pulled before this evidence change. `make flux-reconcile` applied `e3983f2f` to all **37 Flux units**. `make verify-platform` passed without BAD or WARN lines, including the changed image, isolation, events, egress, webhook, channels and SQLite backup checks. Explicit `make app-status APP=… ENV=…` for all **17 instances** reported Healthy, desired/applied `e3983f2f`, and running images matching desired. Console and notify pods were Ready with zero restarts; dashboard job `console-dashboards-29875469` and checker job `console-notifications-29875469` succeeded on the new image. Console root HTTP returned **301** to HTTPS; signed-out HTTPS returned **302** to sign-in.

**Measured M1 delta** (`649743a7..26d8135d`, counting comments and blank lines): production Python **+247/−340, net −93**, from **20,149 to 20,056** lines; tests **+436/−76, net +360**. The necessary review corrections add 17 production lines to the initial −110 result, leaving M1 seven lines short of its −100 to −150 target but still net-negative; error handling was not weakened to meet the estimate.

**Limits:** the confirmed waiting-caller removal rule is proved offline, not by deleting a live throwaway. Live removal remains separately confirm-first and was not run. No real promotion or connection change, signed-in browser session, app repository/package creation, credential rotation, backup-destination change or data deletion was performed for this proof. Successful health and background-job checks do not prove those unexercised paths. `todo.txt` and `docs/platform-capability-catalogue.md` remain untouched. Next is M2; B4b's live removal proof remains open.

## Model review follow-ups M2 (20 October 2026)

[Plan section 29](plan.md#29-model-review-follow-ups--started-20-october-2026), **M2 done**. `4f6a6fe7` makes one model sync plan own complete shared-file updates (unit registrations, Reloader namespaces, NATS, egress and notification routes) and makes `Create`, `Update` and `Remove` explicit operations through `prepare`; `apply` only executes prepared writes and deletions. This finishes B4b (sync deletes the managed output, unit file and registry line of an instance whose records are both absent) and B4c (team PRs carry `apps/teams.yaml`, relabelled `app.yaml` files and renamed grants; Render writes the routes; channel PRs stay held).

**CI regression and fix:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39500185965) failed on `4f6a6fe7` with 11 test failures: release updates allocated a NATS key whenever NATS exists, which needs `sops`, absent on the runner. [Render](https://github.com/samclement/swhurl-platform/actions/runs/39500185904) passed with nothing to render, console deployment was skipped and cluster manifests did not change. `205d01aa` restores the pre-M2 rule (the condition is identical to `release.py` at `24c3458a`): ordinary updates allocate a key only for publications or subscriptions; first production and `app-sync`'s key bootstrap ask for one explicitly. A regression test fails before the fix and passes after it. Locally, `make check` with `sops` hidden from `PATH` (as on the runner) passed **885 tests** with exit 0; `git diff --check` passed. The implementation's independent rereview cleared all its findings; the queued review of `205d01aa` itself did not run (its provider's usage window was exhausted).

**CI and live:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39508059002) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39508058761) passed for `205d01aa`. Validate pinned console/notify image `src-22a61ca58ba9a560` in `76a02a2c`. The app [Deploy run](https://github.com/samclement/swhurl-platform/actions/runs/39508431546) on `76a02a2c` ran its "Deploy, check and commit" step and pushed `55466a6b` (swhurl-try-12 staging `56-eb7c7aa`): the first runner execution of the check-before-commit path that M0 left unexercised. `make flux-reconcile` succeeded; all **37 Flux units** applied `55466a6b`. `make verify-platform` passed with **101 OK** lines and no BAD or WARN (a run before that Deploy commit warned only that swhurl-try-12 staging's newest image was not deployed yet). `make app-status APP=… ENV=…` for all **17 instances** reported Healthy and applied `55466a6b`. Console and notify pods are Ready on the new image with zero restarts; jobs `console-dashboards-29875592` and `console-notifications-29875592` succeeded on it. Console HTTP returned **301** to HTTPS; signed-out HTTPS returned **302**.

**Measured M2 delta** (`24c3458a..205d01aa`, counting comments and blank lines): `tools/swhurl` **+299/−313, net −14**, from 20,056 to **20,042** lines; with `tools/ci_changes.py` **+304/−314, net −10**; tests **+451/−14**. Net-negative, but short of the −60 to −100 target: managed-only cleanup, the relationship preflight, prospective team/channel planning, input filtering and failure handling were kept rather than weakened. Whether to accept the shortfall or recover it in M3 is the operator's decision.

**Limits:** no live removal was run; B4b's removal of a throwaway stays confirm-first. A team rename merged with GitHub's button and a signed-in browser session were not exercised. No promotion, connection change, credential, repository, package, backup destination or data was changed for this proof. `todo.txt` and `docs/platform-capability-catalogue.md` remain untouched. Next is M3.

## Model review follow-ups M3 (21 October 2026)

[Plan section 29](plan.md#29-model-review-follow-ups--started-20-october-2026), **M3 done**. `cd10da1d` gives console Git changes one `merge.ACTIONS` table (branch, commands, input ownership, merge rule) used by console publication and every gate attempt, one encrypted-input rule, one meaning of staged (complete Release on `main`'s first-parent history), promotion readiness checked once per job after preparation and before the first GitHub write, and one Progress model whose Git reader includes the expected render hash from complete public inputs ([M3 result](plan.md#m3-scope-and-acceptance-approved-21-october-2026)).

**Before push:** an independent review found that a Settings-only change (for example `replicas: 0`) beside the old healthy render could show as Live before Render ran and save a false completion time; fixed before deployment with actual-reader regressions. A repeat review found no new P0/P1 safety finding. `make check` passed **900 tests** on the final tree and again after rebasing onto six deploy-workflow commits; `git diff --check` passed.

**CI and live:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39552458082) passed every job for `cd10da1d`, including **Deploy the console**, which pinned console/notify image `src-7f9b8b2c6c79fa00` in `77f19aba`; [Render](https://github.com/samclement/swhurl-platform/actions/runs/39552458303) passed. `make flux-reconcile` succeeded; all **37 Flux units** applied `77f19aba`. `make verify-platform` passed with **101 OK** lines and no BAD or WARN, including "console image src-7f9b8b2c6c79fa00 is built from the current tooling". `make app-status APP=… ENV=…` for all **17 instances** reported Healthy. Console and notify pods run the new image with zero restarts. The 05:58:00 checker jobs started 21 s before the new pod and ran the old image; the next ones, `console-dashboards-29876039` and `console-notifications-29876039` (05:59:00), succeeded on `src-7f9b8b2c6c79fa00`.

**Entry points:** console HTTP returned **301** to HTTPS on `/`, `/activity` and `/new`; signed-out HTTPS returned **302** to Google on all three. Through a temporary localhost port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue` and both `demo-shop` instance pages returned **401** without identity and **200** with a test identity header; Activity rendered 30 change rows with no Unknown state, job page 22 returned 200, and a wrong-Origin scale POST returned **403** before any job. The console log since the rollout showed no errors.

**Measured M3 delta** (`33a3307d..cd10da1d`): `tools/swhurl` Python **+810/−855, net −45** (20,042 → 19,997); with templates/assets net −43; tests **+948/−418, net +530**. The operator revised the original −500 to −850 budget to net-negative after a read-only proposal showed −500 needed removing console features, and dropped the `stages.py` ~150 target (357 lines).

**Limits:** no console change was opened, merged or tracked through Activity live by this proof, so the new publication path and Progress model are proven offline (including the 21-case console/gate parity table) and by reading existing Activity rows only. A real Google-signed-in browser was not used. The renderer-version limitation (skew can show correctly applied output as waiting for Render, never as complete) is documented and regression-tested, not fixed. No live removal, promotion, repository or package creation, credential, backup destination or data was changed. `todo.txt` and `docs/platform-capability-catalogue.md` remain untouched.

## Model review follow-ups M4 (21 October 2026)

[Plan section 29](plan.md#m4-scope-and-acceptance-approved-21-october-2026), **M4 done**. `334a0f11` separates app edit CLI handling (`apps/cli.py`), operations (`apps/edit.py`) and pure record/list transformations (`apps/transitions.py`), moves `EditError` to standard-library-only `apps/errors.py`, and renames `model/sync.py` to `model/write.py`. Commands and callers use the new owners directly, with no duplicate moved definitions or compatibility path. The final stale writer docstring in `model/store.py` is corrected by `466bbd53`.

**Offline and review:** all 40 original edit functions are AST-equivalent after normalizing module qualification and updated docstrings. Independent read-only review repeated the comparison, compared the renamed writer, checked fresh-process import order for teams/keys/CLI/new/edit/transitions/writer/release, verified `python -S` can import `EditError` without YAML libraries, and found no correctness issue. Its one documentation note is fixed. The corrected focused suite passed **404 tests**; full `make check` passed **901 tests** on the implementation, after rebasing, and after the final docstring correction. Shell syntax checks (`host/*.sh`, `tests/fixtures/*.sh`) and `git diff --check` passed. One focused invocation mistakenly named a nonexistent test module and was rerun correctly. The final docstring check first hit the previously recorded intermittent `test_backup_job.SqliteJobTests.test_a_database_that_is_not_one_or_is_missing_publishes_nothing`; three isolated reruns and the next full run passed without changing backup logic. Known OTel component-name deprecations and test cleanup/deprecation warnings remain. CI also warns about Node.js 20 actions being forced onto Node.js 24 and the runner-image migration; no workflow upgrade is included in M4.

**CI and live:** [Validate for M4](https://github.com/samclement/swhurl-platform/actions/runs/39561511025) and [Validate for the final docstring correction](https://github.com/samclement/swhurl-platform/actions/runs/39562328713) passed, including template checks and console deployment; both corresponding Render runs passed. Console/notify image `src-0a7e31cc63f9c5a5` was pinned by `ad827320`. `make flux-reconcile` succeeded; all **37 Flux units** were Ready at `ad827320`. `make verify-platform` passed with **101 OK**, no BAD or WARN, including the current-tooling image check. `make app-status` for all **17 instances** reported Healthy. Console and notify deployments rolled out with zero main-container restarts. Both checker jobs (`console-dashboards-29876131`, `console-notifications-29876131`) succeeded on that image. Inside the deployed console, the relocated module imports and `python3 -m swhurl app-scale --help` passed.

**Entry points:** external HTTP returned **301** and signed-out HTTPS **302** on `/`, `/activity` and `/new`. Through a temporary localhost Service port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue` and both `demo-shop` instance pages returned **401** without identity and **200** with a hand-set test identity header. The first Activity request exceeded the 30-second check timeout; the later retry returned 200 in **1.72 s**, with two repeat reads at **1.21 s** and **1.36 s**. The cause of the first timeout was not established. A wrong-Origin scale POST returned **403** before any job. No console error/traceback lines were found in the observed 15-minute rollout log window.

**Measured delta** (`75db9f83` through `466bbd53`): production Python **+545/−548, net −3** (19,997 → 19,994), tests **+55/−46, net +9**; no production code moved outside the package. `edit.py` is **539 lines**, down from 962; CLI is 311 and transitions 106.

**Limits:** the identity-header check is not a real Google-signed-in browser session. No app change was opened/merged/tracked live, and no real promotion, removal, repository/package creation, credential rotation, backup destination or data was changed. M5 allocation/rotation and M7 remain separate decisions. `todo.txt` is unchanged. During rebase another session committed the previously untracked `docs/platform-capability-catalogue.md` as `842fb447`; its blob matched the local copy exactly before rebase and its content was preserved, with the original copy retained under `/tmp/swhurl-m4-rebase.KmPz7a/`. No catalogue edit is part of M4.

## Model review follow-ups M5 offline (21 October 2026)

[Approved scope and result](plan.md#m5-scope-and-acceptance-approved-21-october-2026), **offline checkpoint; [deployment verified below](#model-review-follow-ups-m5-live-21-october-2026)**. Preparation has one allocation owner for egress ports, retained storage and NATS identities. Settings parses into Grants, Choices and Allocations while retaining the existing version-1 YAML. Pure rendering consumes existing or explicitly prepared encrypted credentials; only ciphertext enters the write plan. Database sizes are explicit operation inputs, and storage safety/production copying contracts remain intact. `app-sync --rotate-nkey APP/ENV` is an explicit, single-target one-step replacement requiring an existing complete pair; partial public/seed pairs refuse instead of implicitly rotating. See [operational contracts](apps.md#nats-identity-and-rotation).

**Offline evidence:** focused allocation/model/edit/promotion/egress/console/generator/command tests passed **317 tests**. All external encryption calls in the new regressions use FakeRunner; complete records-only sync rejects any unexpected SOPS invocation. Tests prove stable identities and deterministic unique ports, independent same-sized production storage and copied scaled-zero choice, unchanged subsequent production Settings, exact target-only rotation output, old-user removal, preserved streams/consumers/grants/subscriptions/flag input, redacted Secret errors and zero checkout writes on encryption or later render/route refusal, including multi-instance bootstrap and first-production placeholders. Records import without site packages; offline policy keeps its existing PyYAML-only/no-ruamel boundary.

**Size:** against `d6b04188`, production Python in `tools/swhurl` is **+273/−320, net −47** (19,994 → **19,947**); no production code moved elsewhere. The deleted functions/branches and intermediate validation failures are listed once in the [plan result](plan.md#m5-scope-and-acceptance-approved-21-october-2026).

**Independent review:** `01M5FF10095EYKQ6FECMSB9M64` found no blockers after inspecting the full diff/direct consumers and independently passing all **317 focused tests**; it repeated the production-line measurement and found no surviving parallel allocator. The parent also ran real SOPS bootstrap and rotation in a temporary checkout with a new throwaway age key, proving exact destination-rule/recipient selection, seed-to-public-key agreement after decryption and zero preparation writes; no platform credentials were used or printed.

**Offline limits:** this checkpoint precedes the [verified deployment](#model-review-follow-ups-m5-live-21-october-2026). Nothing in this offline checkpoint is cluster evidence: no real credential rotation, repository/package creation, data deletion or flux-system edit was performed. Encryption to platform recipients, NATS refresh/reloader ordering, reconnect interruption, existing-connection revocation and live signed-in paths are unexercised. One-step rotation makes no zero-downtime or immediate-revocation promise. `todo.txt` and `docs/platform-capability-catalogue.md` remain untouched.

**Final validation (all under `pi-durable-subagents hold machine -- …`):** `make check` passed **924 tests**, Ruff/ShellCheck, collector fixtures, app policy for **20 instances** and repository/schema validation for **38 active render entrypoints**. `make check-templates` passed all **7 supported app types** in staging and production and both worker/SQLite refusal cases. `for f in host/*.sh tests/fixtures/*.sh; do bash -n "$f"; done` and `git diff --check` passed. Known OTel component-name deprecations and Starlette/HTTPError cleanup warnings remain unchanged; BAD/WARN output from simulated verifier failure fixtures is not a live observation.

## Model review follow-ups M5 live (21 October 2026)

[Approved scope and result](plan.md#m5-scope-and-acceptance-approved-21-october-2026), **M5 done**. Implementation `e3df7032` centralizes allocation during preparation, separates parsed Grants/Choices/Allocations without changing version-1 records, and adds explicit single-target NATS rotation. The parent repeated `make check` (**924 tests**), `make check-templates` (all seven types and refusal cases), host/fixture shell syntax and `git diff --check` before committing. Independent review and temporary-key real-SOPS evidence are recorded in the [offline checkpoint](#model-review-follow-ups-m5-offline-21-october-2026). Production Python is **net −47 lines**, within the approved target.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39621630165) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39621630082) passed. Validate deployed console/notify image `src-79d578ece0e559cc`, pinned by bot commit `b873dcf8`. After `git pull --rebase`, `make flux-reconcile` reconciled all **37 Flux units** at that revision; `make verify-platform` passed with **101 OK**, no BAD or WARN. `make app-status` for every recorded instance reported **17 Healthy**, with running images matching desired. Console and notify rollouts succeeded with zero container restarts; no ERROR/traceback lines appeared in the inspected 15-minute rollout log window. Checker jobs `console-dashboards-29876584` and `console-notifications-29876584` succeeded on the new image. The deployed console's `python3 -m swhurl app-sync --help` exposes the targeted option without invoking it.

**Entry points:** external signed-out HTTP returned **301** and HTTPS **302** for `/`, `/activity` and `/new`. Through a temporary localhost Service port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue`, `/egress`, both `demo-shop` instance pages and its staging promotion review returned **401** without identity and **200** with a hand-set test identity header. The first Activity read took **56.67 seconds**; other identity-bearing reads took **0.11–8.22 seconds**. The slow Activity read resembles the unresolved first-read latency observed during M4; its cause is not established or changed here. A wrong-Origin scale POST returned **403** before a job; no valid mutation was submitted. The port-forward stopped and nothing remained listening on its local port.

**Verification-script correction:** the first final-smoke invocation completed all 17 status checks and rollouts but stopped when a hard-coded successful checker job had already been removed by normal CronJob history retention. The corrected script selects each CronJob's latest successful job and passed in full; no production change or cluster reset was needed.

**Limits:** a hand-set backend identity header is not real Google-signed-in browser interaction. No real identity was rotated, no valid app-change job/PR was opened, and no promotion, removal, public repository/package creation, data deletion, backup destination or flux-system configuration was changed. Encryption to platform recipients and live rotation/reconnect/revocation timing remain unexercised; one-step rotation promises neither zero downtime nor immediate revocation. M6 is next; M7 remains a separate decision. `todo.txt` and `docs/platform-capability-catalogue.md` are unchanged.

## Model review follow-ups M6 offline (21 October 2026)

**Offline implementation, not deployment evidence.** Against `a755d200`, the [approved scope and result](plan.md#m6-scope-and-acceptance-approved-21-october-2026) is implemented: one standard-library interface catalogue and canonical [apps table](apps.md#platform-provided-interface), direct consumers without compatibility exports, shared record vocabularies/grammars and the unchanged SQLite backup destination from `platform.SQLITE_S3_URI`. Capability decisions, boundary-specific errors, manifest bytes and ordering stay unchanged. Infrastructure-only recovery/test/backup labels are not listed as app capabilities.

**Checks performed under `/home/sam/.pi/durable-subagents/bin/pi-durable-subagents hold machine --`:**

- `env PYTHONPATH=tools:tests uv run --frozen python -m unittest test_interface test_app_model test_app_contract test_app_edit test_instance test_teams test_egress test_console_merge test_backup_job test_validate` passed **224 tests**. A later `env PYTHONPATH=tools:tests uv run --frozen python -m unittest test_interface` passed all **9 interface tests**, including the added dynamic-family case.
- Final `make check` passed **933 tests**, Ruff/ShellCheck, collector checks, app policy for **20 instances**, the **40-entry** interface table and repository/schema validation for **38 active render entrypoints**. An earlier successful full run passed 932 tests before the last dynamic-family regression was added. After recording this evidence, `make check-repo` was rerun successfully, including documentation links and all 38 entrypoints; shell syntax and `git diff --check` were repeated successfully.
- `make check-templates` passed all **7 supported app types** for staging and production and both invalid worker/SQLite cases. `for f in host/*.sh tests/fixtures/*.sh; do bash -n "$f"; done` and `git diff --check` passed.
- Fresh subprocess `python -S` imports interface and records with `Path.read_text` forbidden, no YAML modules or `swhurl.platform` loaded. Tests cover 24 independent kind/telemetry/proxy/NATS combinations, full conditional metadata and data/token paths, waiting versus connected calls, empty signing keys versus missing variables, prepared versus on-disk seed availability, actual synthetic seed encryption field names, every reserved environment entry, duplicate/malformed secret refusal order, and name/subscription boundaries with preserved `match`/`fullmatch` behavior.
- Six ordered-path/YAML SHA-256 goldens were captured by running the public synthetic fixtures against an offline source-only export of `a755d200`. They pass against the implementation. A separate before/after render over current app records found **133 files byte-identical, with identical path ordering**; only records, public configuration/keys and encrypted-file existence were read, not Secret contents. No live requests or subprocess tool effects are needed for that comparison.

**Intermediate failures:** the first before/after capture tried to render test-fixture records with the real root's egress configuration and stopped at the fixture's missing egress allocation; the corrected comparison covers the real app records only, while the six synthetic goldens cover web/worker/job capability variants. The first Ruff pass exposed `records` module imports colliding with the existing `new.records` and `promotion.records` functions; those imports now use `app_records`. The first 224-test focused run found one test depending on an implicit `policy.ENVIRONMENT` export; it now imports the registry directly. A subsequently noticed redundant `policy.EXCEPTIONS_KEY` alias was also deleted and its tests updated, rather than restoring an old API. Focused and full reruns passed. Existing OTel component-name, Starlette and test-resource cleanup/deprecation warnings remain unchanged.

**Size after review corrections:** all production Python additions/deletions against `a755d200` are **+365/−367, net −2**. `tools/swhurl` is **19,945 lines**; all `tools/` Python is **19,991**. No production code moved outside the package. The 107-line registry and net 19 validation lines are paid for by removed definitions/imports; this is below the +50–100 allowance, without weakening contracts or compressing code to meet it. Tests are **+288/−39, net +249** (17,539 → 17,788).

**Independent review and parent acceptance:** reviewer `01M5FNG055MR6RNAE8SQSFNHQ1/review` found no blockers, independently passed all nine interface tests, repeated the six baseline goldens and 133-file byte/order comparison, and proved policy imports with ruamel forbidden without loading edit/write. Its two notes are corrected: a surviving live-test Reloader literal and app-label alias now use the registry directly. The parent repeated `make check` (**933 tests**), all template checks, shell syntax and `git diff --check` successfully both before and after those two corrections. The final focused `test_livetests test_interface` suite passed **25 tests**. BAD lines in failure-simulation tests are not live observations.

**Offline limits:** pre-commit validation is complete; delivery is recorded in the [live checkpoint](#model-review-follow-ups-m6-live-21-october-2026). This offline checkpoint itself took no live actions. No platform credentials were used, no live instance identity was generated or rotated, and no data, backup destination, template/app type/revision, flux-system or M7 behavior changed. `todo.txt` and `docs/platform-capability-catalogue.md` are untouched.

## Model review follow-ups M6 live (21 October 2026)

[Approved scope and result](plan.md#m6-scope-and-acceptance-approved-21-october-2026), **M6 done**. Implementation `a7b55809` provides one checked 40-entry interface catalogue, direct consumers without compatibility exports, shared record vocabularies/grammars and one unchanged SQLite backup URI. Parent pre-commit validation passed **933 tests**, all template combinations/refusal cases, shell syntax and diff checks; the final interface/live-test focused suite passed **25 tests**. Independent review and baseline-output comparisons are recorded in the [offline checkpoint](#model-review-follow-ups-m6-offline-21-october-2026). Production Python is **net −2** for M6; across M0–M6 against review `fb553653`, tools/swhurl is **20,144 → 19,945 (−199)** and all tools Python is **20,186 → 19,991 (−195)**. No production code moved outside tools.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39638633505) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39638632897) passed. Validate pinned console/notify image `src-9bc0b48fa87862bd` (digest `767b5064…`) in `05706fc2`, pulled with `git pull --rebase` before further edits. `make flux-reconcile` applied that revision to all **37 Flux units**; `make verify-platform` passed with **101 OK**, no BAD or WARN. Explicit `make app-status` for all **17 instances** reported Healthy, applied `05706fc2` and running images matching desired. Console and notify deployment pods were Ready on the expected image digest, with zero restarts and no ERROR/traceback lines in their inspected 15-minute logs. Jobs `console-dashboards-29876696` and `console-notifications-29876696` succeeded on the new image. The deployed console imported the registry and records under `python3 -S`, checked all 40 entries and formatted the dynamic service-variable family correctly.

**Entry points:** external signed-out HTTP returned **301** and HTTPS **302** for `/`, `/activity` and `/new`. Through a temporary localhost Service port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue`, `/egress`, both demo-shop instance pages and its staging promotion review returned **401** without identity and **200** with a hand-set test identity header. The first Activity read took **56.06 seconds**; other identity-bearing reads took **0.07–8.76 seconds**. The unresolved first-read latency remains outside M6; its cause was not established or changed. A wrong-Origin scale POST returned **403** before a job; no valid mutation was submitted. The port-forward stopped and nothing remained listening on its local port.

**Verification-script correction:** the first smoke script passed all 17 instance checks, then incorrectly required the source tag in `containerStatuses.image`; this runtime reports a hash there. Its name-only pod selector also included completed checker pods. The corrected script uses each Deployment's own selector, compares the declared tag/digest and running `imageID`, and passed in full. No production-code or cluster reset was needed; the failed script is not reported as a failed deployment.

**Limits:** backend header tests are not real Google-signed-in browser interaction. No app-change job/PR, live rotation, promotion, removal, repository/package creation, data deletion, backup-destination change, template/app-type/revision change or flux-system configuration edit was performed. Existing OTel/action-runtime/test warnings and Activity latency remain unchanged. M7 still requires a decision brief and explicit scope before editing. `todo.txt` and `docs/platform-capability-catalogue.md` are unchanged.

## Model review follow-ups M7 live (21 October 2026)

[Approved scope and result](plan.md#m7-scope-and-acceptance-approved-21-october-2026), **M7 done**. Implementation `c563c5bb` supplies one pure call/event evaluator to rendering, shared NATS output, CLI preparation, console intent, promotion consent and declared-removal queries. Absent apps are pending without relation-specific access; invalid present targets and ambiguous Consumer names refuse before allocation. Existing record schema, connected output names/order and durable identities are preserved. The existing dashboard job now owns both reserved HyperDX webhook definitions; standalone webhook commands are removed in favour of `make clickstack-dashboards`. Notification delivery paths and bootstrap remain unchanged.

**Offline acceptance and review:** final parent `make check` passed **954 tests**, Ruff/ShellCheck, collector fixtures, app policy for **20 instances** and schema/repository validation for **38 entrypoints**. `make check-templates` passed all **7 supported app types** in staging/production and both invalid worker/SQLite cases; host/fixture `bash -n` and `git diff --check` passed. Independent M7a review passed **437 focused tests**, reproduced **152 byte/order-identical rendered files** plus shared NATS users against `7a155197`, and confirmed a **17-instance, zero-write/deletion/external-call** preparation. Independent M7b review passed **99 tests** and found no verified blocker. Its POST-response note was checked against pinned HyperDX **2.39.1** source (`@hyperdx/api@2.39.1`, commit `6db385cdeeddd91c947940b855fd0d4810737fe9`): the v2 webhook router returns `{data: webhook}` with string `id`; controller/model preserve IDs and readable fields on update/read-back. Upstream source inspection is not a live create/update test. Detailed deletion maps, test contracts and reviewer references are in the plan.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39662688622) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39662688583) passed. Validate pinned console/notify image `src-db8cdfd9e3f260a4` (digest `bd273855…`) in `0a5528a0`, pulled before evidence edits. `make flux-reconcile` applied that revision to all **37 Flux units**. `make verify-platform` passed with **101 OK**, no BAD or WARN; explicit `make app-status` for all **17 instances** reported Healthy, matching desired/running images and applied `0a5528a0`. Console and notify deployments were Ready with zero restarts and no ERROR/traceback lines in the inspected 15-minute rollout logs. Scheduled jobs `console-dashboards-29876857` and `console-notifications-29876857` succeeded on the new image. The console imported the relation evaluator and registry under `python3 -S`.

**Webhook ownership and credentials:** the new-image scheduled job logged both `ntfy: platform` and `swhurl notify` as up to date. Read-only before/after inspection confirmed definition hashes and IDs `6acba74f464e819134b13db3` and `6acbd090464e819134b1423e` are unchanged; there were no unrelated live webhooks. The ingestion-key hash is unchanged. No Secret values or webhook bodies were printed. Impersonated RBAC checks allow the existing `dashboard-sync` account to get exactly the two added destination Secrets; notify-namespace Secret listing and console GitHub credential reads are denied. The job already had its narrowly scoped observability credentials. No live webhook drift was introduced: create/repair/conflict behavior, unrelated preservation and first-run alert ordering are proved offline, while this rollout proves scheduled authenticated reads and no-op reconciliation.

**Entry points:** external signed-out HTTP returned **301** and HTTPS **302** for `/`, `/activity` and `/new`. Through a temporary localhost Service port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue`, `/egress`, both demo-shop instance pages and staging promotion review returned **401** without identity and **200** with a hand-set test identity header. The first Activity read took **61.42 seconds**; other identity-bearing reads took **0.05–9.04 seconds**. This unresolved first-read latency remains outside M7 and was not diagnosed or fixed. A wrong-Origin scale POST returned **403** before a job; no valid mutation was submitted. The port-forward stopped and its local port was no longer listening.

**Size:** against `7a155197`, production Python in `tools/swhurl` is **+285/−259, net +26** (**19,945 → 19,971**); tests **+624/−190, net +434** (**17,788 → 18,222**). M7a is **+46**, M7b **−20** production lines. Across M0–M7 against original review `fb553653`, `tools/swhurl` is **20,144 → 19,971, net −173** (all `tools/` Python **20,186 → 20,017, net −169**). No production code moved outside tools; the narrowed M7 does not claim the original deletion estimate.

**Limits:** backend identity-header checks are not real Google-signed-in browser interaction. No valid app change, pending relation, promotion, removal, deliberate webhook drift/create/update, notification delivery to a subscriber, credential rotation, repository/package creation, data deletion, backup-destination change, template/app-type revision or flux-system configuration change was exercised live. Topic-Secret consolidation, ingestion-key enforcement and backup-switch consolidation were deliberately not adopted. Existing OTel/action-runtime/test warnings remain outside scope. `todo.txt` and `docs/platform-capability-catalogue.md` are untouched. M0–M7's approved work is complete; remaining live-path limitations and Activity latency are not claimed fixed.

## Model review follow-ups M8 live (21 October 2026)

[Approved scope](plan.md#m8-scope-and-acceptance-approved-21-october-2026), **M8 done**. Implementation `95b40a59` gives Render, Deploy and the console's merge gate one way to push to `main`: `bots.push_main` (a fresh worktree of the newest `main`, the change, `make check-repo check-apps`, one commit, a non-forced push; a lost push starts again on the newer `main`; a refusal or failed check pushes nothing). Internal commands `bot-render` and `bot-deploy` replace the two bash retry loops; `merge_records` passes its merge as the change. `platform/backup/mongodb.yaml`'s `spec.suspend` is the one backup switch: `store.platform` and the console's `render_targets` read it through `backup.suspended`, `backup.SUSPENDED` is deleted, and a present `platform/backup/` with a missing or malformed file is an error.

**Offline:** `make check` passed **967 tests**, lint and repository checks; host/fixture `bash -n` and `git diff --check` passed. No template or app-type change, so `check-templates` was not run. New tests: 8 for `bots.py` (lost push then retry, every push lost, nothing to change, failed check showing its output, refusal from `change` or `ready`, Deploy's partial failure, Render's message, and one real-Git race against a local bare repository that lands on top of the other writer), 4 for the switch (repository value, scratch root, malformed/missing values, rendered jobs follow it, `check-apps` disagreement) and 1 that the console's targets read the same switch. All 43 existing merge-gate tests pass unchanged except the patched name of the check function.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39679828655) passed every job and pinned console/notify image `src-c9ce7970da5ad2fa` in `84a19727`. [Render](https://github.com/samclement/swhurl-platform/actions/runs/39679828799) passed but ended at its pre-check (`main` already rendered), so `bot-render` did not run. `make flux-reconcile` applied `84a19727` to all **37 Flux units**; `make verify-platform` passed with **101 OK**, no BAD or WARN; `make app-status` reported all **17 instances** Healthy. Console and notify deployments run the new image; scheduled jobs `console-dashboards-29876977` and `console-notifications-29876977` succeeded on it. All 7 backup CronJobs (MongoDB and six SQLite) remain unsuspended. Signed-out HTTP returned **301** and HTTPS **302** for `/`, `/activity` and `/new`. A manual [Deploy run](https://github.com/samclement/swhurl-platform/actions/runs/39680349558) ran `bot-deploy` live and ended with `Nothing changed.`, pushing nothing.

**Size:** against `1d8dcbeb`, production Python in `tools/swhurl` is **+226/−73, net +153** (**19,971 → 20,124**; B1 +33, A1 +120); workflow YAML **+7/−55, net −48**; tests **+230/−3, net +227**. This exceeds the scope's "about zero" estimate; the operator accepted it before commit. Across M0–M8 against original review `fb553653`, `tools/swhurl` is **20,144 → 20,124, net −20**.

**Limits:** the push paths of `bot-render`, `bot-deploy` and the merge gate have not run live: they need a merged held PR, a records-only push or a new staging image. Their retry and refusal behaviour is proved offline only. Suspending backups through the one switch was not exercised live. Activity latency, real Google-signed-in interaction and the other limits recorded for M7 are unchanged. `todo.txt` and `docs/platform-capability-catalogue.md` are untouched.

## Console Git read performance (21 October 2026)

**Approved first step, delivered:** `a23b5300` adds one request-owned platform-file reader to app details: one GitHub client through template rendering, one resolved `main` commit, one answer per path (including absence and failures), at most four file reads in flight, and concurrent independent related-app reads. Existing record parsing, relation evaluation and offer-document caches remain. PR/promotion checks retain their own readers. Diagnostic logs time page files, render-target cache hits/misses, archive download/extraction/model-render and the complete Activity handler. [Canonical behaviour and timing definitions](console.md#read-performance). Activity loading and progress rules are unchanged; there is no persistent cache or cross-request in-flight sharing.

**Offline:** final `make check` passed **980 tests**, lint, policy and repository checks; `git diff --check` passed. Eleven new reader tests cover concurrent result/absence/failure sharing, pinned commits and special-character paths, failed head lookup without moving-main fallback, per-request retry and isolation, nested-batch concurrency, injected readers, invalid records, client closure and template-time reads. Two render-target tests cover safe timings for success and each failed phase, including temporary-tree cleanup. Independent read-only review and rereview found no remaining blockers. No template, app-type, script, Makefile or layout changes; `check-templates` and the host/fixture syntax loop were not required.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39684079637) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39684079781) passed. Validate pinned console/notify image `src-32ef77a2a765c05d` in `1bca6339` (digest `ac9afe1f1cc32c623a981de0325ad0f4703300fd13603f9aa50a92a24f2e64a6`), pulled before verification. `make flux-reconcile` applied it to all **37 Flux units**, all Ready. `make verify-platform` passed with **101 OK**, no BAD or WARN; `make app-status` reported all **17 instances** Healthy, with desired/applied `1bca6339` and running images matching desired. Console was Ready with zero restarts; dashboard and notification jobs `29877012` succeeded on the new image. Console memory was 66Mi at one later observation, not a measured peak. No ERROR/CRITICAL records appeared in the observed rollout/application log window.

**Backend timing sample:** five sequential rounds before deployment, then the same five rounds after deployment through temporary localhost Service port-forwards, using a hand-set test identity header. Order each round: health, Activity, Deployments, demo-shop staging details, Catalogue, Overview. All returned 200. These are time-to-first-byte seconds; response-body download generally added little. The first read is reported separately from the median of the following four, not as a percentile or a controlled cold-start benchmark. The old process's prior cache state was not established; the new process's first Activity read is confirmed below to have render-cache misses.

| Page | First before | First after | Median rounds 2–5 before | Median rounds 2–5 after |
| --- | --- | --- | --- | --- |
| Health | 0.007 | 0.005 | 0.009 | 0.006 |
| Activity | 58.834 | 60.402 | 1.302 | 1.346 |
| Deployments | 3.431 | 3.304 | 0.178 | 0.147 |
| demo-shop/staging | 11.379 | 7.368 | 2.796 | 1.690 |
| Catalogue | 1.525 | 0.140 | 0.074 | 0.066 |
| Overview | 0.501 | 0.466 | 0.425 | 0.492 |

App details' four later samples were **2.793, 2.799, 3.196, 2.492 s** before and **2.004, 1.513, 1.748, 1.632 s** after: about **40% lower median** in this small sample, not a general performance guarantee. Its new reader logged **31 unique paths, 2 shared hits, 0 failures** on the first read, and **7 unique paths, 2 hits, 0 failures** on each later read, plus one commit resolution per page. The first read includes uncached offer documents; warm documents remain cached. Independent offline assertions prove each requested path is fetched once at the same commit and the file-reading client closes after rendering.

**Activity diagnosis, not a fix:** the first new-process request logged **28 concurrent archive reads** (27 remembered merge commits plus current `main`), totalling **31.86 MB**. Individual download phases took **32.19–57.75 s** (median **48.49 s**), extraction **0.15–0.67 s**, and model/render/cleanup **0.003–0.250 s**. All ended `phase=done`; **12 trees had zero record-based instances**. The complete handler took 60.396 s. The following four measured requests hit the immutable render cache and answered in **1.21–1.62 s**. This run localises the long first load to archive acquisition rather than rendering, but does not establish why GitHub/codeload was slow. Activity is not claimed faster. Deferring historical evidence and sharing in-flight immutable reads are next candidates requiring their own scope; no persistent storage is justified by this measurement alone.

**Entry points and limits:** external HTTP returned **301** and signed-out HTTPS **302** on `/`, `/activity`, `/apps/demo-shop/staging` and `/new`. Through the port-forward, `/`, `/activity`, `/apps`, `/platform`, `/teams`, `/new`, `/catalogue`, `/egress`, both demo-shop environments and staging promotion review returned **401** without identity and **200** with the test header. A wrong-Origin scale POST returned **403** before starting a job; no valid mutation was submitted. Port-forwards stopped and their port was no longer listening. These checks are not a real Google-signed-in browser session. No app change, repository/package creation or deletion, data deletion, credential rotation, backup-destination change or flux-system configuration edit was performed. Existing deprecation warnings remain outside scope; `todo.txt` and `docs/platform-capability-catalogue.md` are untouched.

## Model review follow-ups M9.0 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M9.0 done**. `24f182c4` commits the [review reconciliation](plan.md#review-reconciliation-and-offline-follow-up): the malformed Reloader file guard in `generated.problems`, `SWHURL_NOTIFY_TOKEN_FILE` as a listed reader override in `interface.py`, backup label hints built with `interface.label`, the contributing sentence and the corrected claims. M9 is measured against this commit.

**Offline:** `make check` passed **984 tests**; host/fixture `bash -n` and `git diff --check` passed.

**CI and rollout:** [Render](https://github.com/samclement/swhurl-platform/actions/runs/39971419788) passed. The first attempt of [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39971419875) failed one test, `test_backup_job.SqliteJobTests.test_a_database_that_is_not_one_or_is_missing_publishes_nothing` (`sqlite_main` returned 0, expected 1). The commit does not touch `backup_job.py` or that test, it passed in the 15 earlier Validate runs on `main`, and it passed locally 30/30 times on Python 3.14 (SQLite 3.53.3) and 20/20 on Python 3.12.13 (SQLite 3.50.4). Attempt 2 (failed jobs only) passed and pinned console/notify image `src-dc583b8e6c6635a5` in `9ca9f0a3`. The test is treated as flaky, cause not established; its `setUp` leaves its WAL connection open (`with sqlite3.connect(...)` commits but does not close), a candidate. `make flux-reconcile` applied `9ca9f0a3` to all **37 Flux units**. `make app-status` reported all **17 instances** Healthy. The console runs the new image with zero restarts; scheduled jobs `console-dashboards-29879449` and `console-notifications-29879449` succeeded on it.

**`make verify-platform`: 100 OK, 1 BAD, unrelated to this change.** BAD: 24 ClickHouse merges failed in the last hour, all code 241 (server memory limit 3.60 GiB) on `otel_metrics_histogram` (14), `otel_traces` (5), `otel_logs`, `otel_metrics_gauge` and `otel_metrics_sum` (2 each). Failed merges per hour rose from 2–15 overnight to 30, 26 and 24 in the hours from 12:00 UTC, before this commit. At inspection, tracked memory was 641 MiB, resident 1.00 GiB, cgroup 2.14 of 4.00 GiB; the largest finished query used about 27 MiB. The spikes come during merges; not diagnosed or fixed, and outside M9–M14 ([troubleshooting](operations.md#troubleshooting)).

## Model review follow-ups M9 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M9 done**. Implementation `5fa1e51f`:

- **One meaning of "applied" (C1).** `InstanceStatus.applied` (revision equality) is now `at_newest`; `AppRow.applied` is now `applied_revision`. `Progress.applied` is the one field named so: the intended render reached the cluster. `Track`, `Progress` and `MERGED` say in their docstrings what each is.
- **One file-equals-render test (C2).** `generated.same(path, text)` compares bytes. The writer (`write.plan`), the instance and NATS users checks, the egress proxy (both checks) and the notification routes check use it; `write._same` and `generated.normal` are deleted, and `generated.file_problems` names the differing document paths, or reports "formatted differently" when only the bytes differ. A scratch `app-sync` with byte comparison rewrote nothing: all **133** instance files and the 3 shared files of this checkout, and the **19** files of `tests/fixtures/apps`, equal their render byte for byte. The frozen sample `tests/fixtures/instance` had two `helmrelease.yaml` files equal as documents but not as bytes (key order); they were rewritten to their rendered bytes.
- **Records check their own grammar (C3).** `write.prepare` re-parses the App, Release and Settings of every created or updated instance before anything is written. `transitions.changed_list` refuses a name given twice (to the list, `--add` or `--remove`), and `app-calls` and `app-allows` now use it. `set_events`' subscription grammar check and `set_allows`' allow grammar check are deleted.
- **F1 leftovers.** `policy.evaluate` reads `published` from `Release.parse(release.yaml)`; the unused `instance.instances()` is deleted.

**Deliberate behaviour changes:** `check-apps` and the commands' guard fail on a file equal to its render as data but not as bytes (`make app-sync` rewrites it). `app-calls`/`app-allows` refusals read `already there:` / `not there to remove:` like `app-egress` and `app-events`; `app-allows --add x --add x` is refused instead of deduplicated. Grammar errors come from the record parser (`calls: not allowed: Bad`).

**Offline:** `make check` passed **983 tests** (one fewer: the deleted function's test); `make check-templates` passed all **7 app types** in staging and production and both refusals; `git diff --check` passed. Independent read-only review found no blocker; its two should-fixes (a stale `InstanceStatus.applied` in AGENTS.md and `set_allows`' repeated grammar check) were applied before commit.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/39976872249) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/39976872435) passed. Validate pinned console/notify image `src-abdaa0fa9fc64322` in `1a836c90`. `make flux-reconcile` applied it to all **37 Flux units**; `make app-status` reported all **17 instances** Healthy. The console runs the new image with zero restarts; `console-dashboards-29879480` and `console-notifications-29879480` succeeded on it. `make verify-platform`: **100 OK, 1 BAD**, the same ClickHouse merge memory failures recorded for [M9.0](#model-review-follow-ups-m90-live-23-october-2026) (33 in the last hour).

**Size:** against `24f182c4`, production Python in `tools/swhurl` is **+70/−86, net −16**, short of the −20 to −40 budget; tests **+24/−34, net −10**.

**Remaining beside the new paths:** the console's form checks (`console/merge.py`) still apply `NAME_RE`, `SUBSCRIPTION_RE` and `ALLOW_RE` to form input before building a command; `teams.py` and `release.py` compare their own files by bytes without `same` (neither is a render of the records). A Release with an empty image repository parses but does not round-trip, so a command would refuse that instance; rule `platform-image` already fails such a record.

## Model review follow-ups M10 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M10 done**. Implementation `0b82990c`:

- **Alerts as one value (C4).** `set_alerts(root, app, choice)` takes `Thresholds(changes) | NoAlerts() | DefaultAlerts()`; `make app-alerts` keeps `--none` and `--default` in an argparse mutually exclusive group and refuses thresholds mixed with either, or nothing (exit 2). The `sum(...) != 1` check is deleted.
- **Rotation is an operation.** `write.Rotate()` is an `Update` that clears the instance's NATS identity; normal allocation makes the new pair. Preconditions: the instance exists, has a complete identity, still needs one after the change, and (deliberate change) its files are what its records render (`guard`). `rotate=` is deleted from `prepare`, `allocate` and `write.sync`; `app-sync --rotate-nkey` passes `{target: Rotate()}`.
- **One NATS key rule.** The first step found why `app-sync` gave every instance a key: once NATS exists every instance needs one (its NATS user carries its feature-flag permissions, and `check-apps` fails an instance without one). The operator chose that as the rule for every operation; the `bootstrap=` mode is deleted. This reverses the M5 contract that an ordinary update leaves an unrelated missing identity absent: in a tree with such an instance any command now gives it its key in the same change (and needs `sops`). A healthy tree has none: a full `write.prepare` of this checkout with a FakeRunner (any external call fails) planned **0 writes, 0 deletions and 0 external calls** for **17 instances**, all keyed, so console PRs, the merge gate, Render, Deploy and Validate need no `sops`.
- **`app-new --no-register` is deleted.** Its two callers (`tests/fixtures/apps.sh`, `test_app_manifest.py`) run in roots without a registry, which `plan` already leaves alone; nothing changes.

**Offline:** validated in a clean worktree holding only the M10 files on `1dce9dbb` (another session's uncommitted v2 work excluded): `make check` passed **983 tests**; shell syntax (the fixture script changed) and `git diff --check` passed. The tests that asserted the old split now assert the one rule; tests of first-key creation start from a tree without keys (`with_units(keyed=False)`); a new test shows a rotation also gives another instance its missing key. Independent read-only review (retried after the provider's session limit stopped the first attempt) found no blocker; its cuts (`Rotate` as an `Update`, docstrings, help text without "bootstrap", exit-code assertions) were applied.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/40025736905) and [Render](https://github.com/samclement/swhurl-platform/actions/runs/40025736682) passed. Validate pinned console/notify image `src-f70848644950ebb3` in `c3622c2c`. `make flux-reconcile` applied it to all **37 Flux units**; `make app-status` reported all **17 instances** Healthy. The console runs the new image with zero restarts; `console-dashboards-29879841` and `console-notifications-29879841` succeeded on it. `make verify-platform`: **100 OK, 1 BAD**, the ClickHouse merge memory failures recorded since [M9.0](#model-review-follow-ups-m90-live-23-october-2026) (19 in the last hour). No identity was rotated live.

**Size:** against `1dce9dbb`, production Python in `tools/swhurl` is **+78/−48, net +30**, against a budget of −15 to −40; the operator accepted the overrun before commit. The plan's own shape costs it: three alert choice classes, the `Rotate` operation and the identity precondition, while the deleted modes were a few short lines. Tests **+88/−56, net +32**.

## Model review follow-ups M11 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M11 done**. Implementation `5dcc7ae1`:

- **One bot push (C5).** `console-image --commit` passes `images.pinned(...)` to `bots.push_main`: on a fresh worktree of the newest `main` it does nothing when that main builds other image inputs than `--expect` or is already pinned; otherwise it pins, renders any records Render has not rendered yet (as the merge gate does: the review found an unrendered records-only `main` would otherwise fail the checks with nothing to retry the pin), runs `make check-repo check-apps` and pushes without force, up to five attempts. `images.commit_and_push` (one rebase, no checks) is deleted. Validate's deploy job installs kubectl, Helm and flux-schema for the checks. The backup image pin is not on this path: its digest is edited by hand, not pushed by a bot.
- **Dispatch on declared kind (C6).** `changes.open_action` branches on `ACTIONS[action].kind`: `promotion` reuses an open promotion PR (moved from the route into the job) and takes its body, merge-plan note, staged history and once-per-job readiness check from one `console/promotion.proposal(...)`; `new-app` drops the egress port the gate allocates on newest `main`. The `promote` route is deleted: `change_app` refuses an environment the action does not name, `promote_commands` checks the image and host, and every change goes through `propose(..., auto_merge=)`. The existing promotion route tests pass unchanged.

**Offline:** validated in a clean worktree holding only the M11 files (another session's uncommitted v2 work excluded, apart from this change's one line of `docs/contributing.md`): `make check` passed **983 tests**; `git diff --check` passed; the workflow parses. The pin tests run through `push_main` with FakeRunner: a lost push pins again on the newer `main`, `main` moving to other inputs pins nothing, every lost push and a failed check push nothing, an already-current pin commits nothing, the checkout is left alone. Independent read-only review found no blocker; its should-fixes (the unrendered-`main` hold and an unqualified timing claim in [console](console.md#deploy-a-new-console)) and cuts were applied.

**Live: the new pin path ran.** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/40028441455) passed every job; its deploy job took **34 s** (tool setup, then about **18 s** for the pin step: pin, `app-sync`, `check-repo check-apps`, push) and pushed `1dd87220` (`deploy: console image src-d51099f76cb4de4f (Validate)`, only the two pinned files) as `github-actions[bot]` on the first attempt. Push to pin commit took **100 s** (79 s on 17 October, before the pin was checked). [Render](https://github.com/samclement/swhurl-platform/actions/runs/40028441489) passed. `make flux-reconcile` applied `1dd87220` to all **37 Flux units**; `make app-status` reported all **17 instances** Healthy. The console runs the new image with zero restarts; `console-dashboards-29879865` and `console-notifications-29879865` succeeded on it. Signed out, `/`, an app page and its promotion page return **301** over HTTP and **302** over HTTPS, and a POST to `/promote` **302**. `make verify-platform`: **100 OK, 1 BAD**, the ClickHouse merge memory failures recorded since [M9.0](#model-review-follow-ups-m90-live-23-october-2026) (20 in the last hour). A lost push or a held check have not happened live. No promotion or new app was submitted; a real signed-in click-through is not done.

**Size:** against `e420b41e`, production Python in `tools/swhurl` is **+98/−96, net +2**, against a budget of −20 to −50; the operator accepted it before commit. Workflow YAML **+30/−9**, tests **+74/−49**.

**Remaining beside the new paths:** four places still compare action names: `stages.py:158` (promotions do not follow a replacing release), `server.py:476` (an app created but not applied), `server.py:958` (the route allowlist) and `merge.py:109` (`action == 'new'` in `encrypted_reason`).

## Model review follow-ups M12 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M12 done**. Implementation `5d1f1c1a`:

- **Gate rules as a table (C7).** `merge.STAGING_REVIEW` gives each Grants and Choices field a reason and a review class (`changed`, `added` or `free`). `settings_held` loops over the table in its own order, not `dataclasses.fields` as the scope said, so that when several fields change the first reason shown is the one it was before (exceptions, then who can reach it, then added callers, then added hosts); allocations are still compared whole first. A test fails when a Grants or Choices field has no row, checks every row's verdict for a change from the defaults, that taking access away merges itself, that production is always held and which reason wins when several fields change.
- **Promotion.** `first_production` keeps its keep-list. A test runs it on a staging instance with every field set and requires each Settings field to be either copied (exposure, calls, allows, exceptions, issuer, replicas, capacity, schedule) or production's own (host, subscriptions, egress and every allocation). Note: it copies Choices whole, so a new Choices field would be promoted by default; the test fails until the field is classified.
- **Change identity.** `changes.creation_inputs(settings)` is the one hash input of `render_targets`; a test shows every Settings field changes it except the allocated egress port.

**Offline:** validated in a clean worktree holding only the M12 files: `make check` passed **986 tests** (3 new); `git diff --check` passed. Independent read-only review found no blocker and confirmed `settings_held` gives the same result as before for every input; its doc fixes and test guards (unique field names across the parts, every `added` field a tuple, every example value away from its default) were applied.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/40030529501) passed; its deploy job (24 s) pinned console/notify image `src-096de94fd798b1df` in `62e7fcc2` through `bots.push_main`. The docs-only push before it (`1f9217aa`) ran the pin's nothing-to-push path live: `already pinned to src-d51099f76cb4de4f`, no commit. `make flux-reconcile` applied `62e7fcc2` to all **37 Flux units**; `make app-status` reported all **17 instances** Healthy. The console runs the new image with zero restarts; `console-dashboards-29879882` and `console-notifications-29879882` succeeded on it. `make verify-platform`: **100 OK, 1 BAD**, the ClickHouse merge memory failures recorded since [M9.0](#model-review-follow-ups-m90-live-23-october-2026) (20 in the last hour).

**Size:** against `1f9217aa`, production Python in `tools/swhurl` is **+25/−15, net +10**, against "about zero"; tests **+99/−18** including the new shared example `tests/full_settings.py`.

## Model review follow-ups M13 live (23 October 2026)

[Approved scope](plan.md#m9-to-m14-scope-and-acceptance-approved-23-october-2026), **M13 deployed; signed-in browser acceptance pending**. Implementation `ca5ac377`:

- **GitHub and proposals.** `console/changes.py` is deleted, with no compatibility module: `github.py` owns the client and GitHub readers; `proposal.py` prepares and publishes changes; `stages.py` owns `render_targets` and `creation_inputs` beside `Target`. All importers and test patch targets use the new modules. The proposal-to-promotion import stays lazy to avoid a cycle.
- **Route groups.** `server.create_app` constructs a frozen, 23-field `Context` and gathers routes from `routes/pages.py`, `instance.py`, `teams.py`, `activity.py` and `new_app.py`. Shared caches remain per app; request-scoped file readers still span rendering and reset in `finally`. There is no second handler path beside the moved handlers.
- **Route ordering adjustment.** Grouping changes the route order, not the multiset of 26 path/method/name entries. The overlapping promotion GET stays before the generic instance-change POST; a new test pins that order. The static mount moves last without overlapping another current route.

**Offline and review:** in an isolated worktree excluding unrelated v2 work, the parent ran `make check`: **987 tests passed**, including lint and repository checks; shell syntax and `git diff --check` passed. All seven split modules import independently in fresh processes. Independent read-only review found no issues: all 22 original `changes.py` definitions and 66 original `server.py` definitions are AST-equivalent after normalizing moved module references; it checked closure bindings, cache/request lifetimes, route entries, imports and response/job/log handling. The first review provider hit its quota; the replacement completed. The committed patch exactly matched the validated tree, and unrelated unstaged edits and untracked files were preserved.

**CI and rollout:** [Validate](https://github.com/samclement/swhurl-platform/actions/runs/40034509862) passed every job, including templates; its deploy job (21 s) pinned console/notify image `src-1919480abf769c08` in `13a21ea8`. A local watcher incorrectly reported failure because its GitHub lookup used an abbreviated commit SHA and found no run; CI itself succeeded. `make flux-reconcile` reconciled all **37 Flux units**; `make app-status` reported all **17 instances Healthy**. The console runs the new image with **zero restarts**; `console-dashboards-29879920` and `console-notifications-29879920` succeeded on it, followed by successful `29879921` jobs. Signed-out `/`, the `demo-orders/staging` page and its promotion review return **301 over HTTP / 302 over HTTPS**; HTTPS POST promotion also redirects to sign-in (**302**). `make verify-platform`: **100 OK, 1 BAD**, the pre-existing ClickHouse merge memory failures (19 in the preceding hour), not changed here.

**Size:** against `fa3e437f`, production Python is **20,309 → 20,500, net +191** (**+1,415/−1,224**), exceeding the original 0 to +50 estimate. The added imports, module headers, route factories and explicit shared context account for the overrun. It was disclosed before the operator instructed review and commit if ready; the grouped layout and verbatim handler bodies were retained rather than compressing them to meet the estimate.

**Not exercised:** real Google-signed-in pages and action forms, live mutations, new-repository creation and job resumption. Browser acceptance must check Overview, Deployments (including map view), Catalogue, Teams, Platform, Egress, a unit page, staging and production app pages, promotion review, Activity, a job/log page and New app; inspect the app's access/caller/egress/connect/flag/schedule/scale/removal forms, Teams/channel forms, catalogue Use, unit controls and any applicable Finish creating form. Opening forms does not verify their live submission. New app creates a real public repository; do not submit it or destructive controls merely to inspect the split.

## ClickHouse metric_log daily partitions (24 October 2026)

Symptom: `make verify-platform` reported 19 to 57 failed merges an hour on the `otel_*` tables since 23 October (code 241, server limit 3.60 GiB), and ClickHouse used about 0.9 cores. Those merges peaked at 64 to 185 MiB; they failed because one other merge took the server to the limit. `system.text_log` showed it: the vertical merge of all of October in `system.metric_log` (11 Wide parts, 2.12M rows, 1,350 columns, about 580 MiB) failed 2,400 to 4,200 times an hour since 03:00 on 23 October, each attempt raising merge memory to 2.2 to 3 GiB for a second. `system.part_log` recorded none of those failures, so the check counted only the other tables. The 7-day TTL had not applied either: deleting rows rewrites the whole part and failed the same way every 4 hours (`merge_with_ttl_timeout`), so the table still held 29 September.

Applied at `2703fca6`: `metric_log` gets `partition_by: toYYYYMMDD(event_date)` and `ttl_only_drop_parts = 1` (accepted offline by `clickhouse-server:25.7.8.71-alpine` first). The operator restarted ClickHouse at 09:44:07 UTC; the new table carries both. The renamed old table `metric_log_1` kept retrying its October merge (124 failures in 2 minutes) even with `ttl_only_drop_parts`, so with the operator's approval it and `metric_log_0` (51k rows, from 29 September) were dropped at 09:47 UTC: ClickHouse's own metrics before 09:44 are gone, and HyperDX's ClickHouse page starts there.

Ten minutes later: no merge error in `system.text_log` or `system.part_log`, 195 merges succeeded, tracked memory peaked at 804 MiB (merges 354 MiB), ClickHouse 277m CPU. `make verify-platform`: **100 OK, 1 BAD**, the 37 failures before 09:46:19 still in its one-hour window. `make app-status`: all **17 instances** Healthy. Not yet seen: a day dropped whole by its TTL (the first on 31 October) and the merge check reporting OK after the window passes. `verify-platform` still reads only `system.part_log`.

## v2 and code graph push (24 October 2026)

Pushed `8bad66d1..be041cf4` (8 commits): code graph steps 0 to 3 and its `view`, the `AGENTS.md` refactoring steps, the v2 phase-1 kernel, and v2's [guardrails](iteration-2-plan.md#guardrails) with `make check-v2` in CI. None of it reaches a Flux path; the `check-v2` entry in `tools/swhurl/commands.py` changed the console image inputs. Validate run `40137705613` passed every job, including `make check-v2` on Go 1.26.0, and pinned console image `src-5ec440c4f6f75fcd` (`0fa00601`). `make flux-reconcile` applied it; `make verify-platform`: **101 OK**, no warnings (the console runs the new image); `make app-status`: all **17 instances** Healthy. Locally one `make check` run in about seven failed in `test_backup_job` (`test_a_database_that_is_not_one_or_is_missing_publishes_nothing`: exit 0 instead of 1) and passed alone and on rerun; the pushed commits do not touch that test or `backup_job.py`. Cause, found 25 October: the test's `setUp` left its WAL connection to the garbage collector, and closing it checkpoints the WAL into the file, so a collection after the test had overwritten the file restored a valid database (7 of 300 runs failed, none with collection disabled or forced first). The writer connection is now kept and closed explicitly, before the corruption in that test: 0 of 900 runs failed, and the copy test reliably reads rows from the WAL.

On 25 October, pushed `d84e269f` (the v2 change report and the record of the phase-1 review): Validate run `40169361728` passed every job and pinned console image `src-bb67b3ea5e9ba65f` (`989f1bf6`); `make flux-reconcile` applied it; `make verify-platform`: **101 OK**, no warnings; `make app-status`: all **17 instances** Healthy.

On 25 October, pushed `ca028e21` (the phase-1 review fixes and that record): Validate run `40171140752` passed every job, including `make check-v2`; the console image was unchanged, so no deploy commit followed; `make flux-reconcile` applied it and `make verify-platform` reported **101 OK**, no warnings.

On 25 October, pushed `2eaeaea4`, then `1262960f` and `ad334338` (the backup test fix; v2's phase-2 compiler and its review fixes): Validate runs `40173423834` and `40176357867` passed every job; the second fetched the chart v2's profile pins and ran `make check-v2` with `REQUIRE_HELM=1`, so the compiler's manifest check ran. Neither changed the console image. `make flux-reconcile` applied each; `make verify-platform` reported **101 OK**, no warnings, after each.

## First v2 instance live (25 October 2026)

`swhurl-try-v2-1` in staging is owned only by v2: its six files are `swhurl-v2 compile --out` output for `rel-sha256:c0f1fdc2f20cf221cb9b163bafe844ec7eed3ed3c1de37e329e499a7a2058c6b` (source `samclement/swhurl-try-11` at `d771828acf7bc301ed79df502f75c5866c65b774`, digest `sha256:63a4e954464150c9574981bd54900b46872f9e98ba0fb0a535702662462ccc5d`), and no v1 command, record or unit generated any of them. Pushed `58331a98` then `7ef3d79e`; `make flux-reconcile` applied both.

**Three findings, in the order they appeared:**

1. **The first image was wrong for the model, not for the compiler.** The instance was first pinned to `demo-orders`, which keeps a SQLite database; v2 generates no storage (a deferred row), so the pod crash-looped on `unable to open database file` and the Helm install timed out. `swhurl-try-11` (web, no database, no publishes) runs: `1/1 Running` on the pinned digest, `ResourceQuota pods 1/14`.
2. **A timed-out install leaves a release Flux cannot remediate.** The retry reported `Stalled=True … MissingRollbackTarget: cannot remediate failed release`, because a failed *install* has no revision to roll back to; the unit then failed its health check even though the replacement pod was healthy. `flux reconcile helmrelease swhurl-try-v2-1 -n swhurl-try-v2-1-staging --force` reset the counters and the release became `Ready=True Released=True`.
3. **NetworkPolicy egress is enforced, but not from the instant a pod exists.** From inside the app pod (`kubectl debug`, sharing its netns) `https://1.1.1.1`, `example.com` and even the cluster DNS service were unreachable — deny-all works. But a *new* pod wearing the same selector reached `https://example.com` (`HTTP 200`) in its first seconds, and the same pod was refused after 75 s. So the policy takes some seconds to program for a new pod; a v2 instance can egress until then.

**Verified live:** the running pod's image is the compiled digest; the unit and HelmRelease are Ready; a sibling pod in the same namespace cannot reach the service (`HTTP 000`, connect failed); a pod in `default` cannot reach it across namespaces; every one of the 37 other units stayed `True`; `make verify-platform` passed (one WARN: the console image was older than the checkout, because Validate had failed twice — see below); all v1 instances unchanged.

**Removed the same way, at the operator's confirmation (25 October 2026):** deleting the five instance files, the unit file and its line in `clusters/home/kustomization.yaml`, then pushing, was the whole removal — no command, no `kubectl`, no v1 record. `make flux-reconcile` completed its wait for the first time in this exercise, with every unit Ready. Flux pruned the namespace `swhurl-try-v2-1-staging`, the unit, the HelmRelease (`True: Helm upgrade succeeded`, three Helm release Secrets), the ResourceQuota and the NetworkPolicy; no object anywhere carries the name, managed namespaces went from 29 to 28, the units from 39 to 37 (`check-repo` entrypoints 39 to 38), and all 37 remaining units are Ready. `make verify-platform` passed. `demo-orders/staging` stayed `Healthy` on its own newer digest (`sha256:e2a5b5cf…`), so no v1 instance moved.

**CI caught what local checks could not:** both pushes failed Validate, so the console was not deployed. `test_docs.test_this_repository_passes` failed on the runner because the status page cited `354aae1e`, a hash my rebase had rewritten: `git cat-file` says it exists locally (the reflog keeps it) but no ref reaches it. The check now requires the cited commit to be reachable from `git rev-list --all`, which is what a reader of the repository has, and the page cites the current hash. That fix then failed for the opposite reason: the tooling job checked out with a depth of 1, so no citation could resolve; it now fetches full history and a shallow clone warns instead of failing. The next run (`795c1176`) passed every job and deployed console image `src-597131bf01433b14` as `6483d6f8`; `make verify-platform` then passed with no WARN.

## The image-declaration producer leaves Python, offline (5 November 2026)

- **Implemented and independently reviewed:** `swhurl-v2 image-declaration [--app-dir DIR]` now reads only the app's
  declaration and named documents. The pure producer owns source rules and encoding; the app-source
  adapter owns explicit YAML/file reads; orchestration wires them. Jobs and secret names are emitted
  truthfully, without weakening deployment refusal. The existing pinned YAML dependency is allowed in
  exactly this new adapter and Helm, not generally across v2.
- **Before replacement:** the 23 producer and 8 checker tests passed. Full-label goldens were frozen from
  Python before deletion, including exact generated flags bytes, Unicode, floats, large integers and
  source defaults. Go real/fake contract, pure, orchestration and CLI tests cover failures, YAML semantics,
  explicit named-file reads, opaque API/events bytes, publication order/references, standard I/O and the corrected
  120 KiB **UTF-8 byte** cap. The command-retirement invariant failed before deletion, as expected.
- **Deletion:** the 115-line Python producer, 357-line producer-only tests and two-line internal command
  entry are gone, plus the shared declaration's unused image-label method/constants and quantity helper
  and the now-unused `DEFAULT_MEMORY_MIB` constant in shared defaults.
  Shared declaration/offers/defaults/contract code stays for remaining importers. Python's template checker
  now calls the Go producer through Runner and then unchanged Go acceptance; coordinator, Copier and
  catalogue remain Python. No claim is made that all of `check-templates` is Python-free.
- **Offline verification:** `make check-v2` passed (format, vet, all Go tests/guardrails and 157-file
  render equality); focused producer, adapter/fake, orchestration and CLI suites passed. `make check`
  passed (649 tooling tests, 98 codegraph tests, app policy, repo/schema validation, Ruff/ShellCheck,
  OTel and workstream checks). OTel reported its existing component-name deprecations for k8sobjects,
  hostmetrics and kubeletstats. `make check-templates` passed all five current app types across the two
  pinned stacks; host/fixture shell syntax and `git diff --check` passed. Focused Python checker,
  command and repository suites passed (36 tests), with existing ResourceWarnings in repository tests.
  An earlier invocation named nonexistent `test_declaration` (28 tests passed, one loader error), then
  was rerun with the actual modules. Initial Go development failures (format, API inventory and function
  budgets) were resolved; no complexity budget was raised. The API inventory adds only the producer,
  app-source/fake and use-case boundary. A newly considered per-file read cap was removed to preserve
  source behavior; regressions prove a >1 MiB comment-heavy source still fits and an oversized document
  retains the encoded-cap diagnostic with its role and full byte size.
- **Independent review corrections:** the original source contract is restored for aliases/merges and
  duplicate-key final-value/first-insertion ordering, with safe cycle refusal. Python-compatible scalar
  resolution retains the reviewed signed fractional/date-like strings, safe timestamps/binary content,
  and boolean/arbitrary-integer address semantics. Mixed bounds now compare exact integers against the
  actual binary float, not its encoded decimal spelling. Database-size integer-prefix conversion is
  separate from resource grammar. The added root-confinement/regular-file restrictions were removed:
  only explicit paths are read, with original named-symlink behavior, including external targets.
  The archived HEAD producer generated 35 full-label success fixtures and seven refusal fixtures; added
  regressions were observed failing before fixes. A rebuilt Go CLI was compared directly with the archived
  original after the final correction: all 35 success labels were byte-identical and all seven original
  refusals retained no stdout.
  A full externally targeted symlink label is independently frozen in its Go regression. Documentation
  no longer claims the narrowed YAML/read restrictions were approved; the deletion inventory is
  explicitly historical. Final rereview also caught the blanket non-string-key ban: ordered fields now
  retain typed scalar keys, source/flag naming remains a domain rule, and channel sends use positions so
  numeric/string keys stay distinct while reference-string collisions remain last-wins. Numeric key
  assignment retains Python bool/int/float equality and first-key identity. Six new HEAD success labels
  cover unused numeric examples, numeric channels, both collision orders and numeric-key coalescing;
  two original flag-name refusals and direct adapter identity/domain checks cover the other boundary.
  After this correction, focused Go suites and `make check-v2` passed, including the intentional
  `Field.Name` API widening and all guardrails with no budget increases. `make check` passed (649
  tooling/98 codegraph tests), real `make check-templates` passed all five stack/type combinations, and
  host/fixture shell syntax plus `git diff --check` passed.
- **Final independent review:** a fresh reviewer build matched all 35 full-label success fixtures and
  seven refusals against archived HEAD Python with zero mismatches; focused suites and whitespace checks
  passed, with no remaining finding. The parent independently repeated the 35-label comparison and all
  three full gates (`make check-v2`, `make check`, real `make check-templates`) after the corrections.
  A clean staged-tree snapshot also passed `make check`. Staging exposed the intentional CRLF events
  fixture as whitespace; its exact path is now marked `-text whitespace=cr-at-eol` so Git preserves
  the test bytes and the staged whitespace check passes.
- **CI and live delivery:** implementation `4bc88efe`; [Validate](https://github.com/samclement/swhurl-platform/actions/runs/42110111458)
  and [Render](https://github.com/samclement/swhurl-platform/actions/runs/42110111585) passed, including
  every app type through Go production and declaration acceptance. Validate pinned console/notify image
  `src-1579f0d672c17966` in `500655ba`. After pulling that bot commit, `make flux-reconcile` applied it
  to all 31 units. `make verify-platform` passed with 84 OK lines and no BAD/WARN; `make app-status`
  reported all 10 instances healthy at that revision. The console pod had zero restarts, and scheduled
  jobs `console-dashboards-29898553` and `console-notifications-29898553` both succeeded on the new image.
  `swhurl-v2 image-declaration --help` succeeded inside the deployed console: this proves the binary is
  shipped, not that an external app workflow has adopted it.
- **Limits and next gate:** no sibling-repository edit, template pin or external build-workflow upgrade
  was included. Already pinned external workflows retain the old helper at their historical platform
  revision; their rollout remains a separate approval. No app image or declaration, credential, retained
  data or backup destination was changed, and no signed-in browser exercise was performed. The status
  map now records the implemented/reviewed producer with external adoption partial, and the registry
  waits for the operator to choose the next producer rollout or Python retirement slice.

## Go producer adoption by template workflows (5 November 2026)

- **Approved scope:** adopt the Go declaration producer in both stack templates, validate and release
  their shared workflows and advance this platform's catalogue pins. Existing app repositories' workflow
  pins and records, credentials, retained data and backup destinations stay unchanged.
- **Baseline captured before edits:** all seven template matrix combinations produced byte-identical
  labels with the historical pinned Python helper and the new Go producer. Both templates' actual
  image-assertion shells refused those labels because they still asserted version 1; their previous main
  CI runs failed at that same assertion. This rollout updates the assertions to the current version-2
  contract, including memory defaults and exact embedded document bytes.
- **Delivered:** both template workflows now check out only the pinned Go module, build the producer outside
  the app's Docker context and call it with no Python fallback; uv is installed only for template Copier.
  Each workflow's real Template matrix passed — four TypeScript and three Kotlin combinations — with the
  Go build and the version-2 memory/document-byte assertions in the logs. Immutable releases
  `swhurl-app-template-typescript@v0.2.26` and `swhurl-app-template-kotlin@v0.2.25` were tagged on the
  commits that point new apps' callers at them, and `STACK_REVISIONS` advances to those tag targets.
  `make check-templates`, `make check` and `make check-v2` pass on the new pins; local verification also
  confirmed all seven labels are byte-identical to the historical Python helper and fail closed on bad
  source. An independent review found no P0/P1 issues; its one P2 (setup-go cannot hash a moved go.sum) was
  fixed with `cache: false`.
- **Live delivery:** platform commit `0909720b`; Validate's deploy job then redeployed the console itself
  to image `src-91b7022554b0a85f` (`7565a1d0`). `make flux-reconcile` applied all 31 units; `make verify-platform`
  passed with 84 OK lines and no BAD/WARN, and `swhurl-v2 status --all` reported all 10 instances healthy.
  No app image, record, credential, retained data or backup destination changed, and existing app
  repositories' workflow pins stay unchanged.

## The platform page's checks leave Python (6 November 2026)

- **Approved scope:** the six `verify-platform` checks that only read the cluster (Flux units, the Traefik redirect,
  Flux alerts, the notify service, the console's dashboard and notification CronJobs) become `swhurl-v2 verify`, and
  the console calls it instead of importing `verify`
  ([contract](iteration-2-plan.md#slice-the-platform-pages-checks-approved-6-november-2026)). The Python checks,
  `kube.cronjob_run`, the console's skipped-check filter and their tests are deleted; the console no longer reaches
  `verify`, `apps/checks`, `recovery`, `backupset`, `sqlite_backup`, `notifications/checks`, `notifications/heartbeat`
  or `apps/images` (82 to 74 of 114 modules). Python's `flux` check is named `flux-units`: v2's guardrail refuses a
  string that starts with a command's name.
- **Independent review:** no P0; two P1s (the plan named `flux` and a `health` package; bootstrap did not list Go,
  which `make install`'s verify step now needs) and P2s (a binary that cannot start aborted the run, Go's names and the
  operations table could drift, a notify message order, three copies of the credential choice, three stale doc
  lines); all fixed, the first two P2s with tests.
- **Offline verification:** `make check-v2` (Go table tests for every check, `ListNamespace` contract tests against
  the real adapter and the fake, the command against a test API server), `make check` (650 tests), host/fixture shell
  syntax and `git diff --check` passed.
- **Live delivery:** `373ee676`; Validate `42180929751` passed every job and `ee06abb6` pinned console image
  `src-29da498cc8db1879`; `make flux-reconcile` applied every unit and the console rolled out. In the pod,
  `swhurl-v2 verify --in-cluster` read all eight objects with the console's ServiceAccount (no RBAC change) and
  passed. Through a port-forward with a set sign-in header, Overview and Platform returned 200 and said all 36 checks
  pass and all 31 units are applied; signed out, https redirects to Google sign-in and http to https. `make
  verify-platform` (28 s, building the binary) passed with 83 OK, one WARN (`swhurl-try-10`'s latest image webhook
  delivery returned 502) and no BAD, and the Apps page shows all 10 instances healthy. No record, credential or
  retained data changed.

## The template check leaves Python (5 November 2026)

- **Approved scope:** `make check-templates` becomes [`v2/check-templates.sh`](../v2/check-templates.sh) with the names
  scan in Go (`swhurl-v2 names`), and both catalogues become v2's JSON with one writer each
  ([contract](iteration-2-plan.md#the-template-check-leaves-python-approved-5-november-2026)). The Python
  coordinator (227 lines) and its 8 tests are deleted; 10 shell-level tests with fake `git`, `copier`, `go` and
  `swhurl-v2` replace them, and a mutation of the script's exit status or its BAD count fails 5 and 4 of them.
  Copier, through `uvx`, is the only Python left on this path. No template pin, app record or live object changes.
- **Same values, same verdicts:** the Python catalogue values read from `v2/contract/` are byte-identical (`repr`) to
  the constants they replace, and against the pinned templates the shell check printed the same nine result lines as
  the Python coordinator (seven types accepted, both stacks refusing the answers no type has), in 8 s. Copier's own
  refusal of an answer a template no longer offers (`Invalid choice for 'kind'`, observed against the Kotlin
  template) is reported as the template refusing it; an answer Copier silently ignores (a question the template no
  longer asks) is caught from the rendered `.copier-answers.yml`, which the Python pre-check used to catch.
- **Independent review:** one P1 (that ignored answer would have passed), two gaps where the gate could pass having
  checked nothing (a check that died, a catalogue jq could not read) and three P2s (the kernel's strict-JSON
  primitive, a stale `STACK_REVISIONS` instruction, "same lines" wording); all fixed, each new failure path with a
  test that fails without the fix.
- **Offline verification:** `make test` (651 tests), `make check-v2` (with Go tests for the catalogue decode, the scan
  and the command), host/fixture/v2 shell syntax, ShellCheck on the script, `git diff --check` and the real `make check-templates` (8 s) passed. The kernel's
  exported API grew by `NameCatalogue`, `DecodeNameCatalogue` and `Unlisted`; the console-image guard admits exactly
  `v2/contract/`.
- **Live delivery:** `f1c701d1` (GitHub refused every ref update for a few minutes with `fatal error in
  commit_refs_rules`, for a commit already on the remote as well; the push went through two minutes later). Validate
  `42129480809` passed every job, its template job running the shell check in CI, and Render passed; `6d1d8077`
  pinned console image `src-45d56b6fa83547bb`. `make flux-reconcile` applied all 31 units and the console rolled out.
  In the running pod `/app/v2/contract/` holds both files and the tooling read 46 names, both stacks and the three
  types from them; the New app page (a port-forward with a set sign-in header) rendered the three types and both
  stack descriptions. `make verify-platform` passed with 84 OK lines and no BAD or WARN, and `swhurl-v2 status --all`
  reported all 10 instances healthy. No template pin, app record, credential or retained data changed.
