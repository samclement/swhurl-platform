# Workstreams: what is in flight, and what finishes it

The one table that says where each piece of work stands. Everything else is the work: a **status page** per workstream (its state, current slice, handoff and resume steps), the pages that own contracts, and [current state](current-state.md) for dated evidence.

Read this first when resuming. `make check-docs` compares it with Git, so it cannot quietly go stale ([why it exists](contributing.md#agent-assisted-changes)).

## Workstreams

| Workstream | Kind | State | Current slice | Next gate | Needs | Page | Paths |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go replacement (v2) | main | approved | capability slice 6, the console, moved offline: `v2/console` owns its pages, jobs, publication, source and job registry; `connectivity/rules` owns Offers, and only console and the command import `pages`. Activity now keeps merged targets and first-seen outcomes in job records across restarts; pre-outcome records show historical without backfill. Slices 1–5 and their ownership follow-ups remain complete offline; no live verification of these changes ([evidence, 28 November 2026](current-state.md#activity-keeps-merged-targets-and-outcomes-in-job-records-offline-28-november-2026), [plan](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)) | Operator selection of the next capability slice after the offline console changes | the operator's choice of the next slice | [v2 status](v2-status.md) | `v2/`, `v2-apps/`, `v2-records/`, `images/backup/`, `tests/` |
| Top-level API | main | approved | plan approved 28 November 2026: declare each operation once, then one noun per slice — T1 classify every verb, T2 declarations, T3 derivation noun, T4 `app` settings, T5 runtime flags, T6 review as `--open-pr`, T7 publish `docs/api.md`, T8 per-operation recipes. T1 delivered (task 112, 29 November 2026): `swhurl-v2 api [--json]` classifies all 41 verbs by effect and surface, and a test fails on an unclassified verb ([review and plan](api-surface-review.md)). T2 delivered 29 November 2026, final independent review approved at `e1b40ee4` (recorded by task 119): the parity baseline pins the console's 14 kinds of change on unchanged main (task 113, [evidence](current-state.md#the-consoles-14-kinds-of-change-are-pinned-offline-29-november-2026)), connectivity declares the transitional `v2-connect` (task 114, [evidence](current-state.md#connectivity-declares-the-transitional-v2-connect-offline-29-november-2026)), and `v2/operations` holds the one declaration shape in which apps declares `new`, `v2-scale`, `v2-expose`, `v2-team` and `v2-remove` and connectivity `v2-connect` (task 115, [evidence](current-state.md#apps-and-connectivity-declare-six-kinds-in-one-shape-offline-29-november-2026)), and the other eight are declared too — `v2-disconnect` and `v2-allow` by connectivity, `v2-promote` by delivery, the five `team-*` by orchestration's team registry — so the console reads every kind's name, flags and scope from its owner (task 116, [evidence, 29 November 2026](current-state.md#all-14-console-kinds-are-declared-by-their-owners-offline-29-november-2026)), and `v2/cmd/swhurl-v2/allocation.go` allocates all 41 verbs and 26 route registrations to an operation or a non-API group, checked against the parsed registrations (task 117, [evidence, 29 November 2026](current-state.md#every-verb-and-route-is-allocated-offline-29-november-2026)), with `v2-scale` allocated to `app scale` and `app memory` because the scale form sends memory alone (task 118, [evidence, 29 November 2026](current-state.md#a-memory-only-scale-is-allocated-to-app-memory-offline-29-november-2026)); all offline; T3 delivered (task 120, [evidence, 30 November 2026](current-state.md#derivation-commands-are-spelled-under-records-release-and-instance-offline-30-november-2026)): `records render`, `records compile`, `records policy`, `records proxy`, `records chart`, `release id` and `instance id` replace the seven old verbs, which are deleted with no alias; JSON document kinds unchanged; its console image runs live, T4's baseline is captured offline (task 121, [evidence, 30 November 2026](current-state.md#the-derivation-commands-run-live-and-t4s-edit-baseline-is-pinned-30-november-2026)), and after task 122 was cancelled and T4 replanned, its typed edit bindings land behind the unchanged parser (task 123, [evidence, 30 November 2026](current-state.md#typed-edit-bindings-land-behind-the-unchanged-parser-offline-30-november-2026)), then its typed connectivity declaration plans reach the console's typed steps without re-parsing text (task 124, [evidence, 30 November 2026](current-state.md#connectivity-plans-typed-declaration-changes-offline-30-november-2026)), its scalar and team console plans become typed values behind the unchanged command grammar (task 125, [evidence, 30 November 2026](current-state.md#scalar-and-team-console-plans-are-typed-offline-30-november-2026)), and the New app choices become typed values kept as a versioned job record behind the unchanged command grammar (task 126, [evidence, 30 November 2026](current-state.md#new-app-choices-are-typed-and-versioned-offline-30-november-2026)), and T4 is delivered (task 127, [evidence, 30 November 2026](current-state.md#the-app-operations-replace-edit-offline-30-november-2026)): the eleven `app …` setting operations replace `edit --set`, which is deleted with `apps.ParseSetting`, and the console's kinds quote them | T5, runtime flags: `app flag set` and `app flag clear` | T5's two operations, its audit line from both surfaces and one approved live read-back | [review](api-surface-review.md) | `v2/cmd/swhurl-v2/`, `v2/console/` |
| Live platform | main | approved | the 24 open items in the plan index; the eight v1 app repositories stopped reusing a tested PR image, take the newest template and run Node.js 26 (30–31 October 2026), the two throwaways that could not take the template update were removed, with their namespaces, repositories and packages, and `make verify-platform`'s Image Automation check reads a v2-owned instance's own record (31 October 2026) | the next open plan item | the operator's confirmations for live actions | [plan index](plan.md#0-where-this-paused-and-what-is-left) | — |
| Platform telemetry | sidequest | in progress | slices 1 to 3 delivered (14 November 2026): Traefik writes an access line and a span per request at the edge, the reconciler keeps a `Platform: <service>` dashboard for each of thirteen catalogued services, and the console and notify write their own request and job lines ([record](current-state.md#console-and-notify-telemetry-14-november-2026)); slice 3b delivered: the console's own spans and metrics reach ClickStack, and its pages read as traces ([record](current-state.md#console-traces-and-metrics-14-november-2026)); slices 4 and 5 and service metrics remain | slice 4's selective scrape, with its day-long cost baseline (D5) | an answer to D5 | [status page](platform-telemetry-status.md) | `host/telemetry-inventory.sh`, `infra/traefik/`, `v2/dashboards/` |
| Workload identity (SPIFFE) | sidequest | proposed | none started: a phased plan to give every instance one SPIFFE ID, checked on calls, events and egress in place of each channel's own credential | phase 0, the issuer decision brief | operator approval of the scope | [status page](workload-identity-status.md) | `docs/workload-identity-status.md` |
| Code graph | sidequest | parked | steps 0 to 3 and `view` retained; README examples analyse the surviving package at HEAD ([cleanup evidence](current-state.md#python-tests-and-the-host-probe-retired-offline-13-november-2026)) | step 4 (`diff`) | operator approval | [tool page](visual-change-tool.md) | `devtools/codegraph/` |

**Kind** is `main` (a workstream the platform's direction depends on) or `sidequest` (useful now, blocking nothing). **State** is `proposed` (an idea), `approved` (scope agreed, not started), `in progress` (someone is changing its files now), `blocked` (waiting on a decision), `parked` (deliberately set aside) or `done`.

At most one workstream is `in progress`, so a sidequest cannot silently become the main line. Every row names its next gate and what that gate waits for, so "what is next" is a lookup rather than a memory.

## What a progress page is

A `docs/*-status.md` page holds, in its first lines, the three facts the registry also states:

```text
Status: in progress
Gate: the post-cutover leftovers (M14, re-scoped), then the ownership milestone
Uncommitted: none
```

`Uncommitted: none` must match a clean `git status` for that workstream's paths; to name work in progress instead, list the paths. Below the block the page is a **map, not a log**:

- **Goal** — one paragraph: what "done" means, in the operator's terms.
- **Where it stands** — one row per capability: `done` or `partial`, and one dated evidence link.
- **Remaining Python / remaining work** — what still stands between it and the goal, ordered.
- **Deferred features** — the one list of what it does not model, and what reopens each.
- **Durable decisions** — rules one line each; the reasoning stays in Git and current-state.
- **How this page is kept** — the rules, stated once.

The page is overwritten, not appended to. A delivered slice changes the row it moved and adds one dated entry to [current state](current-state.md); it does not add a section to the page. Git keeps the narrative: `git log -p -- docs/v2-status.md`. Contracts stay on the page that owns them and are linked, never copied.

## What `make check-docs` enforces

`make check-docs` is `swhurl-v2 workstreams` over this checkout, reading Git without writing to it ([contract](iteration-2-plan.md#the-workstream-check-in-go-approved-5-november-2026)); CI runs it on every push.

| Rule | Why |
| --- | --- |
| The table's columns, each row's kind and state, a non-empty next gate and needs | a row without a next gate is work that has quietly stopped |
| At most one workstream `in progress` | sidequests stay sidequests |
| Each page resolves, including the heading when one is named; each path exists | links are how a new session finds the work |
| A status page's `Status` and `Gate` equal the registry's; every `docs/*-status.md` is in the table | one record of progress, not two |
| `Uncommitted` matches `git status` for that workstream | the drift this page exists to catch: a record that says "pending review" after the review |
| Every commit a status page cites is reachable from a ref (a shallow clone warns instead) | evidence cannot be misremembered |
| A change under a workstream's paths (anything `git status` reports, a new file included) also changes its page | "update the row in the same change", made mechanical |
| A status page has the sections above, states `done` or `partial` per capability, gives each row one evidence link that resolves, keeps a deferred table whose last two cells are non-empty, has no `## Slice record` heading, and stays at or under 250 lines | a map that is overwritten, not a log that grows |
| A status page is the only place its workstream's deferred list lives | one list, so deferring and delivering cannot disagree |

Remaining staleness is judgement, not mechanism: whether a capability's evidence supports its row, and whether a deferred feature is still worth deferring. Those are review questions, and the page's own "How this page is kept" says who applies them.
