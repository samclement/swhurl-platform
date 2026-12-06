# Workstreams: what is in flight, and what finishes it

The one table that says where each piece of work stands. Everything else is the work: a **status page** per workstream (its state, current slice, handoff and resume steps), the pages that own contracts, and [current state](current-state.md) for dated evidence.

Read this first when resuming. `make check-docs` compares it with Git, so it cannot quietly go stale ([why it exists](contributing.md#agent-assisted-changes)).

## Workstreams

| Workstream | Kind | State | Current slice | Next gate | Needs | Page | Paths |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go replacement (v2) | main | approved | The live platform profile is `v2/profile.json`, outside testdata; its bytes and rendered output are unchanged, and current references use the new path ([offline evidence](current-state.md#live-platform-profile-moved-out-of-testdata-offline-5-december-2026)). T1–T5 delivered; T6 and T7 offline-complete, not live-accepted. Delivery and console share the production-output plan, reviewed release/offer pins and production revision guards ([promotion evidence](current-state.md#console-reviewed-release-and-offers-pinned-offline-5-december-2026)). Provisioning owns callee signing keys in each instance folder. Shared auth unit retirement and operator-authorised orphan deletion are verified live: twelve non-callee copies were deleted after zero workload references were confirmed; only the three app-owned callee ConfigMaps remain, with unchanged UIDs and clear post-deletion health. A law forbids platform documents naming instance namespaces ([live retirement evidence](current-state.md#shared-auth-unit-retirement-verified-live-5-december-2026)). Calls/key rotation remain unverified. The workstream check's `Uncommitted` assertion excludes only its own status page; real owned edits still need an accurate list, and findings retain their remedies ([offline regression evidence](current-state.md#workstream-status-self-reference-fixed-offline-6-december-2026)). Unused migration and template auth fixtures are removed; live fixtures and the frozen chart regression remain ([offline cleanup](current-state.md#unused-migration-and-template-auth-fixtures-removed-offline-5-december-2026)). Chart tests use the Go manifest decoder; explicit CI PyYAML installs and Deploy's Python setup are removed ([offline evidence](current-state.md#go-chart-tests-decode-yaml-without-python-offline-5-december-2026)). Repository Secret validation now scans compiled instances, including event seeds, and permits only the generated backup credential substitutions; published offers stay outside the Kubernetes scan ([offline evidence](current-state.md#compiled-app-secrets-checked-offline-5-december-2026)). App checks reuse one CLI for chart acquisition, rendering and policy; Validate runs the existing fake-backed DNS regression ([offline evidence](current-state.md#dns-regression-in-validate-and-one-cli-per-app-check-offline-5-december-2026)). | One operator-approved live promotion; T6 is offline-complete only | operator-named target/digest, production impact, separate PR and merge/reconciliation approvals, and cleanup; live gate unexercised; batch review deferred | [v2 status](v2-status.md) | `v2/`, `v2-apps/`, `v2-records/`, `images/backup/`, `tests/` |
| Top-level API | main | approved | The live platform profile is `v2/profile.json`, outside testdata; its bytes and rendered output are unchanged, and current references use the new path ([offline evidence](current-state.md#live-platform-profile-moved-out-of-testdata-offline-5-december-2026)). T1–T5 delivered; T6.1–T6.13 **offline-complete, not live-accepted**. Review effects and capability-owned console grammar/selectors/jobs verified offline; all 16 IDs, scale/connect composites, stored actions, history and branches retained. Caller migration complete; legacy `change` and duplicate proposal adapter deleted, shared publisher retained ([evidence, 1 December 2026](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). T7.0–T7.3 publication is done offline: JSON declarations, generated Markdown, committed-page drift check and canonical contracts in `docs/api.md` ([evidence, 1 December 2026](current-state.md#api-reference-consolidation-and-publication-offline-1-december-2026)). T7.4’s declared-step guardrail is done offline ([evidence](current-state.md#declared-step-guardrail-offline-1-december-2026)): capability calls require a declared operation step or an exact classified verb; unresolved receivers fail. T7 is **delivered offline only**, including its [delivery record](current-state.md#t7-delivered-offline-only-1-december-2026). First-production CLI/console review, volume-size transport through the form/job/step, and reviewed-production revision/absence guards at submit and planning are verified offline ([transport tests](../v2/cmd/swhurl-v2/console_app_test.go), [planning tests](../v2/console/steps_test.go)); the generated declaration, app/console guides and checked inheritance table agree ([evidence, 2 December 2026](current-state.md#first-production-allocation-and-reviewed-target-guards-offline-2-december-2026)); existing-production revision guards remain. Nothing was verified live; T6’s live promotion remains unexercised and no cluster, browser or GitHub effect is claimed | One operator-approved live promotion; T6 is offline-complete only | operator-named target/digest, production impact, separate PR and merge/reconciliation approvals, and cleanup; live gate unexercised; batch review deferred | [API reference](api.md) | `v2/cmd/swhurl-v2/`, `v2/console/`, `v2/orchestration/` |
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

`Uncommitted: none` must match a clean `git status` for that workstream's paths, excluding its own status page; to name other work in progress instead, list the paths. This exclusion applies only to the `Uncommitted` assertion: ownership and the requirement to update a workstream's page when its owned files change are unchanged. A self-list is stale when only the status page is dirty. Below the block the page is a **map, not a log**:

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
| `Uncommitted` matches `git status` for that workstream, excluding its own status page | the drift this page exists to catch: a record that says "pending review" after the review |
| Every commit a status page cites is reachable from a ref (a shallow clone warns instead) | evidence cannot be misremembered |
| A change under a workstream's paths (anything `git status` reports, a new file included) also changes its page | "update the row in the same change", made mechanical |
| A status page has the sections above, states `done` or `partial` per capability, gives each row one evidence link that resolves, keeps a deferred table whose last two cells are non-empty, has no `## Slice record` heading, and stays at or under 250 lines | a map that is overwritten, not a log that grows |
| A status page is the only place its workstream's deferred list lives | one list, so deferring and delivering cannot disagree |

Remaining staleness is judgement, not mechanism: whether a capability's evidence supports its row, and whether a deferred feature is still worth deferring. Those are review questions, and the page's own "How this page is kept" says who applies them.
