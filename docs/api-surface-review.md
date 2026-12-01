# API surface review: the top-level API behind the CLI and the web UI

**Status: approved design, T1–T5 delivered; T6 offline-complete (task 149, 1 December 2026), live acceptance unexercised.** The 50
current CLI verbs are classified by `swhurl-v2 api [--json]`; the allocation covers every verb and console route.
The review runner's 16 operation IDs are declared by their owners (14 console forms; egress and deploy are CLI-only). Derivations use `records …`, identities use `release id`
and `instance id`, app settings use typed `app …` operations, and runtime flags now use `app flag set|clear` with
no standalone `flags` alias or terminal read mode. Both runtime surfaces share the audit formatter; the console
card remains. [Live CLI evidence](current-state.md#runtime-flags-cli-read-back-verified-live-console-deferred-30-november-2026)
proves set/clear JSON, audit and independent store read-back on the sole approved throwaway key, then restored
its original absence. [Browser acceptance](current-state.md#runtime-flags-browser-set-and-clear-verified-against-live-nats-30-november-2026)
now proves Set false/Clear, rendered state, exact audit and independent reads with verified restoration.
T5 is complete on the reviewer-approved local dev surface; OAuth and the deployed image remain unverified.
T6.1 removes the `v2-` prefix from the eight versioned review operation IDs, with no aliases;
composite scale/memory and connect/subscribe requests are unchanged. Stored jobs retain their history.
T6.2 unifies deploy/release selection under `app deploy`, with no aliases; `--release` selects on stdout,
`--current-release` supplies image discovery, and batch stays intact ([contract](apps.md#deploy-modes),
[evidence](current-state.md#deploy-and-release-selection-share-app-deploy-offline-30-november-2026)). T6.3 adds `--open-pr` to all eleven app settings through those declarations and typed steps
([contract](#t63-app-setting-review-effects), [evidence](current-state.md#app-settings-offer-review-effects-offline-30-november-2026)).
T6.6 adds `create --open-pr` through the existing new-app declaration and create/render steps
([contract](#t66-create-review-effect), [evidence](current-state.md#create-offers-a-review-effect-offline-30-november-2026)).
T6.7 adds `team --open-pr` on all six existing actions through the registry declarations and typed steps
([contract](#t67-team-review-effect), [evidence](current-state.md#team-offers-review-effects-offline-30-november-2026)).
T6.8 adds single-staging-app `app deploy --open-pr` through delivery’s `DeployImage` and typed review/render steps
([contract](#t68-deploy-review-effect), [evidence](current-state.md#deploy-offers-a-review-effect-offline-1-december-2026)).
T6 is offline-complete, not live-accepted ([completion evidence](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). Caller migration and deletion of the legacy `change` verb are complete. Next is one operator-approved live promotion using the [acceptance procedure](console.md#t6-live-promotion-acceptance); no target is authorised by this page. The plan below records earlier slices; [v2 status](v2-status.md) owns progress, [apps](apps.md#feature-flags)
the runtime contract, [console](console.md) the browser, and [commands](commands.md) the `make` reference.
The operator approved the design on 28 November 2026 from the offline exercise at `fdb7f95e`.

## 1. Three surfaces, three vocabularies

The counts below describe the original audit snapshot; delivered changes are recorded in §8.

| Surface | Size | What it is | Documented at |
| --- | --- | --- | --- |
| Web console | 24 routes, 8 of them POST, plus `/healthz` and `/static/`, which serve the console itself | Server-rendered pages; a POST either opens a review pull request as a job, writes an override record, or acts on the cluster | [console](console.md) |
| `make` | 51 targets | The operator's terminal entry points, each a recipe plus one `##` line | [commands](commands.md) |
| `swhurl-v2` | 50 verbs, plus `api`, which lists them | "An offline adapter. Only explicitly named files are read" (`v2/cmd/swhurl-v2/main.go:1`) | [Generated reference](api.md); `swhurl-v2 api [--json]` prints the classification or the full document, and `api --write PATH` regenerates its Markdown. Individual verbs are quoted in [apps](apps.md) beside the console action they mirror |

The console is not a thin client: it is a capability in its own right. v2's layer rule declares it layer 2 beside `apps` and `delivery` (`v2/archtest/rules_test.go:152`), lists it as a use-case package (`:179`), allows it to read `orchestration`, `health` and `apps` (`:192`), and keeps its view models (`pages`) importable only by the console and the command (`:201`).

## 2. The two consumers

| Concern | CLI (operator) | HTTP (web UI) | Shared? |
| --- | --- | --- | --- |
| What an operation means, what it refuses | argv | form fields | **must be** — one definition |
| Confidence before effect | `--expect <revision>` | reviewed digest shown on the page | one field, two names |
| Effect | writes the working tree | opens a PR, runs it as a job, is resumable | **must not** — the console is review-first by design |
| Reach | works offline, no cluster, no server | needs the live platform and a signed-in identity | **must not** — offline `records render --check` is what makes the CLI verifiable |
| Report | JSON on stdout, human line on stderr, exit 0/1/2 | HTML page, job output, activity row | same values, different rendering |

## 3. One operation vocabulary, shared review execution

The capability declarations are the sole grammar source: apps owns `new`, `scale`, `expose`,
`team` and `remove`; connectivity owns `connect`, `disconnect`, `allow` and `egress`;
delivery owns `deploy` and `promote`; orchestration owns `team-add`, `team-edit`,
`team-remove`, `team-channel-set` and `team-channel-remove`.
These are the 16 retained operation IDs, not CLI spellings. Egress and deploy are CLI-only;
the other 14 have console forms. `console.OperationNamed` resolves declaration grammar;
`console.ChangeNamed` adds review presentation and typed steps. There is no copied flag/scope
fallback table in the console.

```text
browser → POST /apps/{app}/{env}/{operation} → resolve declaration → validate typed form
                                                                    ↓
                                                  ChangeProposal.Operation → job
                                                                    ↓
operator → operation command --open-pr → typed review input → shared review runner
                                                                    ↓
                              capability use cases → render scratch tree → owned files → PR
```

The resolved operation is execution input, not a new persisted job format. Pages keeps string IDs
and typed form values; it cannot import declaration types. Scale keeps replicas and memory in one
form; connect/disconnect keep calls and subscriptions. Historical job actions are read without
rewriting records or backfilling targets; old `v2-` labels affect stage rendering only, not new
request lookup. Routes, stored job labels and branch spellings stay unchanged.

Unit actions, runtime flags, repository creation and resume retain their separate routes and
lifecycles. The legacy CLI `change` and its flags are deleted, without an alias. Review uses an operation’s
`--open-pr` effect and `--expect` for its Git base. `records render`, `status` and `verify` keep
their own `--revision` inputs.

## 4. What worked, and what the original audit cost

Working, worth keeping: refusals are typed and quotable (`refused: replicas: already_set`, `invalid: configuration.replicas: a database admits one writer`), refusal is exit 2 rather than an error, every write reports the files it touched, `--expect` guards against a stale caller, and the pure model is testable offline.

What the gaps cost: **every new setting is edited twice**, once in the table's step builder and once in a verb, with no test that the two agree; **verification doubles**, because the two surfaces decode differently; and the surface **reads bigger than it is** — 41 verbs and 24 routes suggest a product API where what exists is a scripting surface plus a review workflow.

## 5. The top-level API this exercise defines

**Definition.** The platform's top-level API is the set of named operations that read or change platform state, each declared once, in the capability that owns its meaning, as a typed request, a typed result and a set of named refusals. The CLI and the console's HTTP surface are its only adapters; no adapter may call a capability that no declaration names.

**One declaration carries:** `id` (one stable name, used by the CLI spelling, the console route and the reference), `request` (typed fields, allowed values, which are required, which are alternatives), `scope` (app or team, which environments, whether both), `preconditions` (what the caller must supply to be trusted), `refusals` (named codes with the sentence each produces), `result` (identities, files written, what a human must confirm), `effects` (the classes below it offers), and `surfaces`.

### 5.1 Effect classes

Effort is not a boolean: what a change writes decides whether review can exist at all.

| Effect | Source of truth | Review | Concurrency guard | Operations |
| --- | --- | --- | --- | --- |
| `review` | Git, through a pull request | yes, a job | reviewed digest | everything a person may review |
| `record` | Git, the working tree | no | `--expect` revision | the same operations, without `--open-pr` |
| `runtime` | NATS KV, watched by the running app | no — an audit line with the caller's identity instead | none exposed; no `--expect` | `app flag set`, `app flag clear` |
| `cluster` | the API server | no | `--expect` where the object carries it | `unit …`, `data destroy`, `app restore`, `platform …` |
| `derivation` | Git, files derived from the records | no | `--check` | `records …` |
| `read` | whatever it reads | n/a | n/a | `app status`, `platform verify`, `… id` |

An operation declares the effects it offers. A caller asking for an unoffered one gets a named refusal, never a silent no-op:

```
$ swhurl-v2 app flag set --name checkout --value on --open-pr
refused: effect/unoffered: app flag writes the runtime store; review is not offered
```

`runtime` is the class with no Git record, so it owes three things instead of review: **identity** (`--requested-by` is required and becomes the audit line, `[AUDIT] <identity> flag <app>/<env> <name> <done>`, [`orchestration.FlagAudit`](../v2/orchestration/flags.go)), **read-back** (the `--json` result carries the value actually stored, as the console's page does), and **a stated limit** (no `--expect`; the declaration says so).

### 5.2 Rules

- R1 **One definition per operation.** An operation spelled two ways is two entries or a bug.
- R2 **Adapters decode, they do not decide.** The CLI turns argv into a request; HTTP turns form fields into one.
- R3 **One refusal vocabulary.** A named code and one sentence, rendered as `refused:`/`invalid:` plus exit 2, as page text, and as a job's last line.
- R4 **One identity field and one concurrency field:** `--requested-by`/signed-in email, `--expect`/reviewed digest.
- R5 **Effect class is data**, so "may this run from a terminal without review" is answered by a declaration, not by which file a handler lives in.
- R6 **The declaration is published:** a generated reference page and `swhurl-v2 api --json` print the same set, and a check fails when either disagrees with the code.

### 5.3 Acceptance criteria

1. Every one of the 50 current verbs and 24 routes is classified; the API is exactly the operations, and a test fails when a new verb or route is not classified.
2. Every operation has a complete declaration, with a test against an empty refusal set or an undeclared effect.
3. No adapter calls a capability outside a declared operation's step function; a guard proves it.
4. The generated reference exists and a check fails when it disagrees with the code.
5. Verification recipes are per operation, naming both surfaces where both exist.

## 6. The proposed API

```
swhurl-v2 <noun> <operation> [settings] [context] [effect]
```

Context, hoisted once and defaulted: `--records` (`v2-records`), `--profile` (`v2/testdata/profile.json`), `--out` (`.`), `--calls`, `--egress`. Trust: `--expect`, `--requested-by`. Effect: `--open-pr`. Output: `--json` everywhere. No `--set name=value` bag and no aliases.

### `app`

| Operation | Replaces | Effects |
| --- | --- | --- |
| `app create` | `create` | record, review |
| `app remove` | `remove` | record, review |
| `app scale --replicas N` | `edit --set replicas=` | record, review |
| `app memory --limit MiB` | `edit --set memoryMiB=` | record, review |
| `app expose --exposure private\|authenticated-web` | `edit --set exposure=` | record, review |
| `app connect --call APP` / `app disconnect --call APP` | `edit --set calls=` | record, review |
| `app allow --name NAME` / `app disallow --name NAME` | `edit --set allows=` | record, review |
| `app subscribe --event APP.EVENT` / `app unsubscribe --event …` | `edit --set subscriptions=` | record, review |
| `app egress --grant HOST` / `--drop-grant HOST` | `edit --set egress=` | record, review |
| `app move --team TEAM` | `edit --set team=` | record, review (both environments) |
| `app flag set --name F --value V` / `app flag clear --name F` | `flags` | runtime |
| `app deploy [--release FILE]` | Selection uses `--release`, discovery uses `--current-release` or `--records`; T6.8 adds single-app staging review ([contract](apps.md#deploy-modes)) | record (selection: derivation), review (single staging app only) |
| `app promote` | `promote` | record, review |
| `app status [--all]` | `status` | read |
| `app restore --confirm …` | `restore` | cluster |

### `team`, `unit`, `platform`, `repo`, `data`

| Operation | Replaces | Effects |
| --- | --- | --- |
| `team add` / `team edit` / `team remove` | `team --action …` | record, review |
| `team channel set` / `team channel remove` | `team --action …` | record, review |
| `unit reconcile` / `unit suspend` / `unit resume` | `unit --action …` | cluster |
| `unit wait` | `flux-wait` | read |
| `platform verify` | `verify` | read |
| `platform certs --issuer NAME` | `platform-certs` | record |
| `platform bootstrap` / `platform dashboards` | `clickstack-bootstrap`, `clickstack-dashboards` | cluster |
| `platform notifications check` / `heartbeat` | `notifications-check`, `notifications-heartbeat` | read |
| `platform api [--json]` | — (new) | read |
| `repo create --type TYPE` | `app-repo` | cluster, review |
| `repo hooks` | `app-hooks` | cluster |
| `data destroy --target pvc/NS/NAME` | `destroy-data` | cluster |

### `records`, `release`, `instance` — pure, offline, the verifiable core

| Operation | Replaces | Effects |
| --- | --- | --- |
| `records render [--check]` | `render` | derivation |
| `records compile` | `compile` | derivation |
| `records policy` | `policy` | derivation |
| `records proxy` | `proxy` | derivation |
| `records chart` | `chart` | derivation |
| `release id FILE` / `instance id FILE` | `release-id`, `instance-revision` | read |
| `instance mint` | `mint` | record |

### Deliberately not the API

| Group | Spellings | Why |
| --- | --- | --- |
| Checks | `check repo`, `check secrets`, `check docs` (was `workstreams`) | repository hygiene, may call capabilities directly |
| Test drivers | `test lifecycle`, `test template`, `test scenario` | they exist to prove operations, so they must go through them |
| Servers | `serve console`, `serve notify` | processes |
| Build-time | `build declaration`, `build image`, `build names` | run by image builds |

The table is the proposed allocation of the audit's 51 verbs, not a list of current command recipes. Review moves to `--open-pr`; the 16 existing operation IDs remain stable. For example, the console's `scale` composes the operations spelled `app scale` and `app memory` in the CLI. Current creation, removal and promotion spellings remain `create`, `remove` and `promote`; see [apps](apps.md) for runnable recipes.

## 7. Decisions

| # | Decision |
| --- | --- |
| D1 | **Rename, no aliases.** Noun-first grammar above; the old names are not kept as spellings. |
| D2 | **`swhurl-v2` is the API.** `make` keeps composites, `sudo` host units, checks and the throwaway live tests; per-operation pass-throughs (`app-status`, `suspend`, `resume`, `platform-certs-*`, `team-*`, `clickstack-*`) are deleted, since they duplicate a spelling and drift from it. `make v2-render` and `make check-apps` stay as composites and call the bare commands with defaults. |
| D3 | **Reads get JSON, writes stay forms.** `--json` on every CLI verb; `Accept: application/json` on the console's read routes later. No write endpoint becomes a JSON API. |
| D4 | **No URL or noun versions.** `platform api --json` carries `version: 1` for its own shape; a rename bumps it. Records keep their own `version`. |
| D5 | **Declarations live in the capability that owns the meaning** (`apps`, `delivery`, `provisioning`, `notifications`, and a team registry); `v2/console` keeps only review metadata — branch and title shape, merge policy, job bookkeeping. |
| D6 | **Checks may call capabilities directly; test drivers may not.** A test driver that bypasses the API proves nothing about the API. |
| D7 | **Six effect classes**, `--open-pr` only where offered, `app flag` = `runtime` with required identity, read-back and no review; `app egress` and `app memory` stay their own operations. |

## 8. Plan

One task per slice; each is independently verifiable and leaves one spelling behind, so no slice waits on a flag day. `depends` names the tasks that must land first. The tracker's task chain for this plan was planned as **112–119**, one session each, named `Top-level API, <pass>`; the number beside each T label is that planned allocation, not the tracker's. The tracker gave T2 more than one task: 113 (parity baseline) and 114 (connectivity's `v2-connect` declaration), so T3 is not tracker task 114 and later slices take the numbers the tracker allocates.

| Task | Goal and changes | Checks | Depends | Done when |
| --- | --- | --- | --- | --- |
| **T1 · 112 Classify** | `swhurl-v2 api [--json]` prints a hand-written classification of every verb (`v2/cmd/swhurl-v2/api.go`); a test fails when a dispatched verb is unclassified or a classification names no verb | `make check-v2`; `swhurl-v2 api --json \| jq '.operations \| length'` = 50 (51 at the original audit) | — | Delivered 29 November 2026: criterion 1 holds for the verbs (`TestAPIClassifiesEveryCommand`); the routes wait for T2. One `effect` per verb, a multi-effect verb taking its least-reviewed class (`app-repo`, `console`: cluster); no other verb changed |
| **T2 · 113 Declare** | The declaration type (id, request, scope, preconditions, refusals, result, effects, surfaces) in the owning capabilities; `v2/console`'s 14 kinds keep only review metadata and reference operation ids | `make check-v2` (archtest layers; a new package needs its `Layers` entry); a test that no declaration has an empty refusal set; console tests still green | T1 | `console.Change` states no operation meaning; the 14 kinds are unchanged in behaviour. Delivered 29 November 2026 (tasks 113–118; final independent review approved at `e1b40ee4`, recorded by task 119): the parity baseline landed 29 November 2026 ([evidence](current-state.md#the-consoles-14-kinds-of-change-are-pinned-offline-29-november-2026)), pinning each kind's job lines, pull request, carried files, refusals and form on unchanged main (`v2/cmd/swhurl-v2/change_parity_test.go`); connectivity's transitional `v2-connect` declaration landed 29 November 2026 (task 114, [evidence](current-state.md#connectivity-declares-the-transitional-v2-connect-offline-29-november-2026)); it is the composite connect-and-subscribe kind, not T4's `app connect`, and offers no new record effect. The shared shape landed 29 November 2026 (task 115, [evidence](current-state.md#apps-and-connectivity-declare-six-kinds-in-one-shape-offline-29-november-2026)): `v2/operations` holds one `Declaration` (id, flag grammar, scope, preconditions, refusals, result, effects, surfaces) and a completeness check, with no registry, lookup or execution; apps declares `new`, `v2-scale`, `v2-expose`, `v2-team` and `v2-remove`, connectivity's `v2-connect` moved onto the shape, and the console projects each one's name, flags and scope, with no change in behaviour. The other eight kinds are declared by their owners (task 116). The allocation (task 117, [evidence](current-state.md#every-verb-and-route-is-allocated-offline-29-november-2026)) is `v2/cmd/swhurl-v2/allocation.go`: each of the 41 verbs and 26 route registrations (the 24 routes, `/healthz` and `/static/`) with the step it is bound to today, the noun-first spelling that replaces it or the group that is not the API (check, test driver, server, build-time, console page, job bookkeeping, moved address, serving), and for `change`, `unit`, `team` and the console's selector routes each dispatched kind or action; each of the 14 kinds names its owner and its operation. `allocation_test.go` parses `commands()` and `routes()` with `go/parser` and fails on a missing, stale or misbound entry, on a selector list that is not what the step dispatches on, on a kind its owner does not declare, and on a route whose command the classification does not put on the console. `v2-scale` states `app scale, app memory`, since the scale form also sends memory alone (task 118, [evidence](current-state.md#a-memory-only-scale-is-allocated-to-app-memory-offline-29-november-2026)); a test reads what the real scale and access forms write and fails when the kind their route dispatches to does not state each setting's operation |
| **T3 · 114 Derivation noun** | `records render\|compile\|policy\|proxy\|chart`, `release id`, `instance id`; delete `render`, `compile`, `policy`, `proxy`, `chart`, `release-id`, `instance-revision`; Makefile and docs follow | `make check`, `make check-v2`, `make check-repo`, `make check-docs`, `make check-apps`; offline `records render --check`; the verification skill's doctor | T2 | The pure, offline core is single-spelled; this is the slice that proves the shape. Delivered 30 November 2026 (task 120, [evidence](current-state.md#derivation-commands-are-spelled-under-records-release-and-instance-offline-30-november-2026)): a noun and the word after it are one command key; the old spellings parse as unknown commands (exit 2), with no alias; document kinds and flags unchanged |
| **T4 · 115 `app` settings** | Split `edit` into `app scale\|memory\|expose\|connect\|disconnect\|allow\|disallow\|subscribe\|unsubscribe\|egress\|move`; delete `edit`, `--set` and `apps.ParseSetting`; connections and grants become incremental, matching the console | Table test per operation (accepted value, refused value, effect); `make check-apps`; `records render --check`; a mapping test for every console kind | T2, T3 | Every former `--set` name has a typed operation; `docs/apps.md` rows updated. The replan of 30 November 2026 (after task 122 was cancelled) split the cutover into five independently verifiable slices; the first, the typed bindings behind the unchanged parser, landed offline (task 123, [evidence](current-state.md#typed-edit-bindings-land-behind-the-unchanged-parser-offline-30-november-2026)): `v2/apps/operations.go` binds one setting per function (`Replicas`, `Memory`, `Exposure`, `Calls`, `Allows`, `Subscriptions`, `Egress`), `ParseSetting` calls them, and tests pin typed and parsed edits to the same records, files and refusal words. The second, connectivity's typed declaration plans through the existing console callers, landed offline (task 124, [evidence](current-state.md#connectivity-plans-typed-declaration-changes-offline-30-november-2026)): `Connect` and `Allow` return whole-list results (`Connections`, `Declaration`), an unchanged list is omitted from a mixed change, a net no-op refuses `nothing_changed` before writes, and the console's typed setting step runs task 123's typed settings without re-parsing text. The third, a scale's replicas and memory, an access form's exposure and an app team's value as typed settings from the form to the step, landed offline (task 125, [evidence](current-state.md#scalar-and-team-console-plans-are-typed-offline-30-november-2026)). The fourth, the New app form's answers as typed choices kept in a versioned typed job record, read back through a version check that refuses older or mixed records without translating them or creating a repository (task 126, [evidence](current-state.md#new-app-choices-are-typed-and-versioned-offline-30-november-2026)); `orchestration.AppRepoInputs.Team` replaces its settings list, while the CLI's `--set` still supplies memory overrides, allows and egress to the staging change. The fifth, the public `app …` spellings, landed offline (task 127, [evidence](current-state.md#the-app-operations-replace-edit-offline-30-november-2026)): `apps.ParseSetting` and the `--set` bag are deleted, each operation reads its own typed flag, `edit` is gone with no alias and the command's usage prose describes the eleven operations in its place. Post-cutover console comments and team/app-repo documentation name the current operations and typed flags (task 131, [offline evidence](current-state.md#post-edit-vocabulary-matches-the-typed-operations-offline-30-november-2026)) |
| **T5 · 116 Runtime** | `app flag set\|clear` with `--requested-by` required, read-back in `--json`, `--open-pr` refused as `effect/unoffered`, one audit line from both surfaces | Unit tests for the refusal text and the read-back; a live read-back against the store (needs approval) | T4 | Implemented offline 30 November 2026 (task 132, [evidence](current-state.md#runtime-flags-have-one-spelling-and-one-audit-format-offline-30-november-2026)): `app flag set` and `app flag clear` replace `flags` with no alias or standalone read; identity is required, JSON carries typed stored values, review is refused before I/O, and both adapters share the pure audit formatter. **CLI live acceptance passed** in task 133 on only `swhurl-try-10/staging/shout`, with independent reads and original absence restored ([evidence](current-state.md#runtime-flags-cli-read-back-verified-live-console-deferred-30-november-2026)). **T5 complete:** task 134's reviewer-approved local dev browser proved Set false/Clear, rendered state, exact audit and independent reads, with original absence independently restored ([evidence](current-state.md#runtime-flags-browser-set-and-clear-verified-against-live-nats-30-november-2026)). OAuth and deployed-image acceptance remain unverified; nothing was deployed |
| **T6 · 117 Review as effect** | `--open-pr` on every reviewable operation; delete `change` and `select-release`; console routes move from `{kind}` to `{operation}`; the job runner takes the declaration | `make check-v2`; console tests; `--open-pr` dry run per operation; one approved live promotion | T4, T5 | **Offline-complete (T6.1–T6.13), not live-accepted.** Review effects, fake-boundary dry runs/publication and failure guards are implemented; capability declarations own the console grammar, `{operation}` selectors and resolved-operation jobs. All 16 operation IDs, scale/connect composites, stored actions, history and branches are retained. Caller migration is complete; `change`, `select-release` and their obsolete spellings are deleted without aliases, while shared review publishing and render/status/verify `--revision` remain. [Offline completion evidence](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026). One approved live promotion remains **unexercised**, following the [operator-run acceptance procedure](console.md#t6-live-promotion-acceptance); batch review is deferred |
| **T7 · 118 Publish** | Generate `docs/api.md` from the declarations; a check fails when code and page disagree; a grep/guardrail rule that no adapter calls a capability outside a declared step | `make check-docs` with the new rule; `swhurl-v2 api --json` equals the page | T2, T6 | **Partial (T7.0–T7.1, offline 1 December 2026):** `swhurl-v2 api --json` adds `declarations`, carrying all 16 capability-owned `Declaration` values with their existing Go field names, from the same fresh list used by console lookup. `kind: "v2-api"`, `version: 1`, `operations` and the text output are unchanged ([regression tests](../v2/cmd/swhurl-v2/api_test.go)). T7.1 adds `api --write PATH`, rendering that same document into [docs/api.md](api.md), inside generated-region markers ([offline evidence](current-state.md#api-markdown-renderer-and-write-mode-offline-1-december-2026)). Drift check and declared-step guardrail remain pending; R6 and T7 are not yet complete |
| **T8 · 119 Recipes** | One verification recipe per operation in the verification skill, naming both surfaces; live recipes marked and gated | Launch → doctor → recipe → cleanup for three sample operations | T7 | Acceptance criterion 5 holds |

Not in the plan: any shared network API between CLI and console (option 4, rejected — it would end offline `--check`), any compat aliases, and the console's write routes becoming JSON.

### T6.3 App-setting review effects

The owning capabilities are **apps** (replicas, memory, exposure and app team) and **connectivity**
(calls, subscriptions, admission and outside hosts). The command only decodes each verb into the
existing capability declaration and typed review steps; no registry or aliases were added.

| Input | Record effect (default, unchanged) | Review effect (`--open-pr`) |
| --- | --- | --- |
| Setting | `app scale`, `memory`, `expose`, `connect`, `disconnect`, `subscribe`, `unsubscribe`, `allow`, `disallow`, `egress`, `move`, with their existing value flags | Same verbs and value flags; scalar settings stay whole and declaration settings stay deltas |
| Target | `--app`, `--env`; `move` takes no environment and rewrites both | `--app`, `--env staging\|prod`; `move` requires the environment only as branch context and still rewrites both |
| Context | Explicit `--records`, `--profile`, `--out`, optional `--calls` and `--egress` | Downloaded Git base and its existing paths; local record-context flags refuse, even when empty |
| Identity and destination | No review inputs accepted | Required nonblank, single-line `--requested-by`; optional `--repository OWNER/REPO` (default `$CONSOLE_REPO`); existing `$CONSOLE_TOKEN` credential |
| Base | No new record concurrency field | Optional `--expect COMMIT` pins the Git base (default main HEAD), **not** an instance revision or a current-HEAD/freshness assertion; it becomes the archive revision, render provenance and commit parent. The legacy `change` verb and its `--revision` are deleted; `records render`, `status` and `verify` retain theirs |
| Result | Existing JSON report, identities and stale-resolution/allocation notes | Existing review transcript and PR; typed edits followed by whole-tree render in a temporary copy. `--dry-run` does the same reads/edits/render but no GitHub writes |

Missing/invalid review target or identity, mixed effect contexts and invalid integer syntax refuse
before I/O. Domain validation, unchanged requests and failed source reads prevent publication.
`egress` declares a grant/revocation delta (normalizing hosts with the record's parser); dropping the
last declared host is a real change, never removal of a profile-granted host. Its typed step quotes
the same grant/drop command, including a drop-only edit. It adds no console form.

Other commands return exit 2 with `refused: effect/unoffered: <command> does not offer --open-pr`
before files, environment or clients are read. Runtime flags retain their exact existing refusal.
This includes stdout-only `app deploy --release` selection, derivations, reads and cluster actions.
The legacy `change` CLI is deleted; console jobs use typed operations in-process
([caller migration](#t611-caller-migration-offline-1-december-2026)). Composite scale/memory and
connect/subscribe requests and historical job pages remain intact. T6 is offline-complete;
approved live promotion acceptance remains unexercised.

### T6.4 Remove review effect

The owning capability is **apps**. `remove --open-pr` decodes into the existing
`RemoveDeclaration` and `RemoveStep`; no rename, alias, registry or new removal rule is introduced.
Its target is `--app` and `--env staging|prod`. Review uses the same identity, destination, base pin
and result contract as [app-setting review](#t63-app-setting-review-effects), without setting value
flags. `--requested-by` is required, nonblank and single-line. `--expect` pins the downloaded Git base,
render provenance and commit parent, not freshness. Explicit local record context (`--records`,
`--profile`, `--calls`, `--out`) refuses even when empty; review-only inputs also refuse in record mode.

Default record removal keeps its required inputs, JSON report and dependency/source/write guards.
Review removes only in the downloaded temporary checkout, then renders the whole tree before
publication; `--dry-run` performs those reads and fixture-tree effects without GitHub writes.
Dependency and source refusals prevent publication. Both environments, last-environment app-record
cleanup, retained environments, record deletion/registration parity
are tested through the CLI. Console Uninstall now runs the same typed removal operation in-process;
its route value, stored job action and branch spelling stay unchanged. T6 is offline-complete; live promotion acceptance remains unexercised.

### T6.5 Promote review effect

The owning capability is **delivery**. `promote --open-pr` decodes into the existing
`PromoteDeclaration` and promotion/render steps, preserving the reviewed-image guard and publisher.
No alias, registry, new promotion rule or live readiness read is introduced.

| Contract | Record effect (default, unchanged) | Review effect (`--open-pr`) |
| --- | --- | --- |
| Target | `--app`, `--env prod` | `--app`, `--env staging`; the declaration targets prod |
| Guard | Required `--expect INSTANCE_REVISION` guards production's record | Required `--image REPOSITORY@sha256:DIGEST` must still be selected by staging in the downloaded Git base; otherwise `stale_review` refuses publication |
| Context | Explicit `--records`, `--profile`, `--out`; optional `--calls`, `--egress` | Existing temporary Git checkout; local record-context flags refuse even when empty |
| Identity/base/result | Existing versioned JSON report, identities, no-op and failure semantics | [Shared review contract](#t63-app-setting-review-effects): required nonblank single-line `--requested-by`, repository/token defaults, optional `--expect COMMIT` pin (not freshness), transcript and PR; `--dry-run` writes nothing to GitHub |

The review base becomes the archive revision, render provenance and commit parent. Review-only
identity/destination/image/dry-run inputs refuse in record mode. Missing target/image/identity,
invalid environment and mixed contexts refuse before I/O. Invalid or stale reviewed images and
failed source reads prevent publication. Both effects keep production's own configuration, grants,
calls, storage and broker identity, and leave staging unchanged. CLI tests cover fake-GitHub dry
runs/publication, record/render parity, explicit/default base pins
and refusals. Console promotion now runs the same typed operation in-process with its existing
route value, stored job action and branch spelling. T6 is offline-complete; live promotion acceptance remains unexercised.

### T6.6 Create review effect

The owning capability is **apps**. `create --open-pr` decodes the existing creation inputs into
`apps/rules.NewDeclaration` and the existing create/render review steps. No alias, registry,
rename, new creation rule or repository creation is introduced.

| Contract | Record effect (default, unchanged) | Review effect (`--open-pr`) |
| --- | --- | --- |
| Target/inputs | Required `--app`, `--team`, `--image`; optional `--exposure` | The same inputs; staging is implicit in both effects, with no `--env` flag |
| Context | Explicit `--records`, `--profile`, `--out` | Downloaded temporary Git checkout; local record context refuses even when explicitly empty |
| Identity/base/result | Existing versioned JSON report, identities and next-render note; records only | [Shared review contract](#t63-app-setting-review-effects): required nonblank single-line `--requested-by`, repository/token defaults, optional `--expect COMMIT` pin (not freshness), transcript and PR; `--dry-run` writes nothing to GitHub |

Review uses the pinned Git base for the archive, render provenance and commit parent. It reads the
published image, creates staging records and renders the whole tree before publication, including
the new instance's unit and allocations. Missing app/team/image/identity, multiline or blank identity
and mixed contexts refuse before I/O. Review-only context also refuses in record mode; `--image`
remains a creation input in both effects. Existing-app, invalid image/declaration/team/exposure and
source-read refusals prevent publication. The image, registry, seed encryption and create rules are
the existing workflow's, not a second implementation.

CLI tests use fake GitHub only: dry-run/publication assertions, default/private
and authenticated-web exposure, unchanged record JSON and record/render file parity, base pins and
refusals. Neither effect creates an app repository. Console new-app jobs now pass the resolved
`new` operation to the typed review runner. T6 is offline-complete; live promotion acceptance remains unexercised.

### T6.7 Team review effect

The owner is the **team registry workflow in orchestration**, which renders the registry's
notification routes and channel list; this does not change incident routing or delivery rules.
`team --open-pr` reuses its five existing declarations and typed team steps. It adds no verb,
alias, kind registry, console route or job.

| Input | Record effect (default, unchanged) | Review effect (`--open-pr`) |
| --- | --- | --- |
| Target/action | `--team`, `--action add\|describe\|rename\|remove\|channel\|drop-channel`; no environment | Same target and action grammar |
| Values | Add/describe: optional `--description` (describe without it clears it); rename: required `--rename`; channel: optional `--transport` (default ntfy) | Same; rename selects only the rename step, preserving the description and channel, unlike the combined console edit |
| Context | Required `--records`, `--profile`, `--out`; existing versioned JSON report | Temporary downloaded Git base; local context flags refuse even when explicitly empty; transcript and PR |
| Identity/base | No review context accepted | [Shared review contract](#t63-app-setting-review-effects): required nonblank single-line `--requested-by`, optional repository/default token, optional `--expect COMMIT` pin (not freshness), and `--dry-run` with no GitHub writes |

The pin is the archive revision and publication parent. Registry steps render their own routes
and channel list; they do not perform an unrelated whole-tree render. Missing target/action/identity,
invalid action/value grammar and mixed contexts refuse before file/environment/stdin I/O.
A channel's address remains the first line of stdin only: no argv flag, transcript, command quote,
PR text or plaintext publication. The existing workflow encrypts it to the profile's recipient.
Existing name/description/transport/address validation, app ownership and admission-grant guards,
channel-before-team removal, occupied-name, unchanged-change, encryption and source-read refusals
prevent publication. Record JSON and the retained combined console edits are unchanged.

Verification is offline: fake encryption and GitHub, record/review file and deletion parity, all six
actions' dry runs/publication, default/explicit bases, pre-I/O refusals and failure guards.
Routes/jobs use resolved operations and the legacy `change` verb is deleted. T6 is offline-complete;
live promotion acceptance remains unexercised.

### T6.8 Deploy review effect

`app deploy --open-pr --app APP --env staging --requested-by ID` discovers the newest image
for **one staging app only** in a downloaded Git copy. The delivery capability owns its declaration
and checkout workflow; the typed deploy step calls `DeployImage`, then the existing whole-tree
render and publisher carry the selected instance, release, offers and owned derived files.
There is no new registry push, release format, command alias, console route or job-runner migration.

Review uses the shared [identity, repository/token and base-pin contract](#t63-app-setting-review-effects):
`--expect COMMIT` pins the archive and commit parent (default: main HEAD), not an instance revision
or a freshness assertion. `--dry-run` still reads the image and renders in a temporary copy but
writes nothing to GitHub. Explicitly supplied local context (`--instance`, `--release`,
`--current-release`, `--records`, `--profile`, `--calls`, `--egress`, `--out`), even empty,
refuses before I/O. Record modes refuse review context, including `--env` and `--dry-run=false`.
The existing selection, single-discovery and batch JSON, revision guards and exit contracts stay intact.

A newest digest already selected refuses review with “nothing to propose” **before rendering**,
so changing shared provenance alone cannot create a no-op PR. Record no-ops still succeed unchanged.
Source, pin, record/folder, registry, metadata, write and render failures prevent publication;
publisher errors propagate through the existing publisher (no new rollback guarantee).
Production discovery, selection review and batch review remain outside this review effect.
Console jobs carry the resolved operation. T6 is offline-complete; live promotion acceptance remains unexercised.

**Test it yourself — run with `!`**, fake registry/GitHub only:

```bash
(cd v2 && go test ./cmd/swhurl-v2 ./delivery ./delivery/rules ./console -run 'Test(Deploy|ChangeKinds|ChangeSteps|ChangeGrammar|Allocation)' -count=1)
```

### T6.9 Console route/job baseline

The console capability's baseline tests pin the existing form routes, proposal resolution,
job labels, persistence across a console replacement, and all 16 operation IDs and branch
spellings before ownership moves. App jobs use their operation ID; team jobs retain the labels
`team add`, `team edit`, `team remove`, `channel set` and `channel remove`. The new-repository
form retains `new app and repository` (and historical resume jobs retain `finish new app`).
`egress` and `deploy` have no console form. The `scale` form carries both replicas and memory;
`connect` carries calls and subscriptions. Stored current and versioned labels remain readable
without rewriting history, inferring targets or resuming a job with no resumable choices.

These baseline contracts remain in force after the routing and job execution migration.
T6 is offline-complete; live promotion remains unexercised.

**Test it yourself — run with `!`**, offline only:

```bash
(cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off go test ./cmd/swhurl-v2 ./console -run 'Test(ConsoleOperations|ConsoleJob|ChangeKinds|Branch)' -count=1)
```

### T6.10 Capability-owned console grammar

`console.OperationNamed(id)` resolves each of the 16 IDs through its owning capability's
fresh declaration, refusing unknown and versioned IDs without aliases. `console.Change` embeds
that complete declaration beside the console's review title, ordered operations and typed steps.
The duplicate `Name` and copied flag/scope fields are deleted; callers use the declaration's `ID`.
`declaredChange` attaches the whole value, so preconditions, refusals, result, effects and surfaces
cannot be silently omitted when the console reads an operation.

The declaration is the sole grammar source, not a new route vocabulary or form model. All
[T6.9 route, job and branch contracts](#t69-console-routejob-baseline) are retained, including
both constituent operations in the scale/connect forms. `ChangeNamed` remains the review-metadata
lookup; the HTTP edge now names its three app/team/channel selectors `{operation}`.
Allocation links accepted review selectors to capability declaration functions and checks their
complete values against `OperationNamed`, in addition to exact route/handler bindings.
Missing, stale and misbound operation routes are rejected by allocation tests. URL values,
public refusal sentences, unit/flag routes, stored job actions and branch names are unchanged.
The validated form now carries its resolved `console.Change` as `ChangeProposal.Operation`.
`ChangeWork`, `openProposal` and the typed command input preserve that value instead of
looking up a kind string again; the duplicate `proposalChange` adapter is deleted in favour
of the existing `typedChange`. New-app publication passes the resolved `new` operation into
the same typed input. The generic job registry and stored record format do not change:
existing action strings (including `scale` and `team add`), history pages and branch names
remain readable without rewriting actions or backfilling targets. Success/failure forwarding,
resolved review metadata and pre-existing history contracts are tested offline
([evidence](current-state.md#console-jobs-carry-resolved-operations-offline-1-december-2026)).
Caller migration is complete in T6.11; T6.12 deletes the legacy `change` verb.
`records render`, `status` and `verify` keep their `--revision` flags. Live promotion is still operator-gated
and unexercised.

**Test it yourself — run with `!`**, offline only:

```bash
(cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off go test ./console ./cmd/swhurl-v2 -run 'Test(Allocation|ConsoleOperations|ConsoleRoute|ConsoleJob|ChangeWork|Jobs|Resume|Activity)' -count=1)
```

### T6.11 Caller migration (offline, 1 December 2026)

The pages package names form selectors `operation` and retains the existing typed fields and refusal sentences.
No declaration import crosses the pages boundary. The stage helper explicitly handles historical
job actions; tests retain their stages without record rewriting, and reject versioned selectors
for new app forms. Existing tests continue to pin composite scale, calls and subscriptions.

Canonical [app recipes](apps.md), [journeys](journeys.md), [console execution](console.md#how-a-pull-request-is-made)
and the [verification skill](../.pi/skills/verify-swhurl-platform/SKILL.md) use typed operation commands
or describe in-process jobs, not a `change --kind` subprocess. Document-kind assertions such as
`v2-edit` and `v2-promote` remain unchanged. Skill record-mode recipes remain isolated from network
and credentials; review dry runs still need GitHub reads. This slice changes nothing live.

**Test it yourself — run with `!`**, offline only:

```bash
(cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off go test ./pages ./console ./cmd/swhurl-v2 -count=1)
make check-v2
make check-docs
git diff --check
```

T6.12 deletes only `change` and its `--revision`; `records render`, `status` and `verify`
retain that flag. T6 is offline-complete ([completion evidence](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). The one approved live promotion
remains operator-gated and unexercised; this offline migration does not satisfy live acceptance.

### T6.12 Legacy change command removed (offline, 1 December 2026)

The dispatcher, named inputs, flag registration, usage and API/allocation no longer offer `change`.
There is no alias: even `change --help` is an unknown-command usage error (exit 2) before I/O.
Only that command’s `--revision` spelling is removed; render/status/verify retain theirs.
The shared `changeSpec`, `openChange`, `changeApplied` and typed step runner remain for `--open-pr`
and in-process console jobs. Review tests assert dry-run isolation, carried files, identity/base
pins and record/render outcomes rather than comparing against the deleted verb. Legacy command
and parity suites are deleted; their shared fixtures live with the retained review suite.
All 16 operation IDs, scale/connect composites, branch names and stored job actions remain unchanged.
Composite requests are offered by the [console forms](console.md#how-a-pull-request-is-made);
the CLI takes their parts separately. Console routes carry operation IDs and jobs carry resolved operations.

[Offline evidence](current-state.md#legacy-change-command-removed-offline-1-december-2026). No live effect was performed; one approved live promotion
remains operator-gated and unexercised. T6.13 records [offline completion](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026) and the [operator-run acceptance gate](console.md#t6-live-promotion-acceptance).

**Test it yourself — run with `!`**, offline only:

```bash
(cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off go test ./cmd/swhurl-v2 ./console ./pages -count=1)
make check-v2
make check-docs
git diff --check
```

## 9. How this page is kept

One page for this topic. Findings and decisions are overwritten as the surface changes, not appended to; each delivered task changes the row that moved, links its evidence from [current state](current-state.md), and deletes what it made false. T7 replaces this page with `docs/api.md`. Re-derive the numbers with `(cd v2 && go run ./cmd/swhurl-v2 api --json) | jq '.operations | length'` (verbs), `grep -c '^## [a-z]' Makefile` (targets) and `grep -c 'mux.Handle' v2/cmd/swhurl-v2/console.go` (26: the routes, `/healthz` and `/static/`).
