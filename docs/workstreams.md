# Workstreams: what is in flight, and what finishes it

The one table that says where each piece of work stands. Everything else is the work: a **status page** per workstream (its state, current slice, handoff and resume steps), the pages that own contracts, and [current state](current-state.md) for dated evidence.

Read this first when resuming. `make check-docs` compares it with Git, so it cannot quietly go stale ([why it exists](contributing.md#agent-assisted-changes)).

## Workstreams

| Workstream | Kind | State | Current slice | Next gate | Needs | Page | Paths |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go replacement (v2) | main | approved | T1–T5 delivered; T6.1–T6.13 **offline-complete, not live-accepted**. Review effects and capability-owned console grammar/selectors/jobs verified offline; all 16 IDs, scale/connect composites, stored actions, history and branches retained. Caller migration complete; legacy `change` and duplicate proposal adapter deleted, shared publisher retained ([evidence, 1 December 2026](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). T7.0–T7.3 publication is done offline: JSON declarations, generated Markdown, committed-page drift check and canonical contracts in `docs/api.md` ([evidence, 1 December 2026](current-state.md#api-reference-consolidation-and-publication-offline-1-december-2026)). T7.4’s declared-step guardrail and T7.5’s delivery record complete T7 **offline only** ([delivery evidence, 1 December 2026](current-state.md#t7-delivered-offline-only-1-december-2026)). First-production allocation, reviewed-target guards and the checked 34-leaf inheritance table are delivered offline ([evidence, 2 December 2026](current-state.md#first-production-allocation-and-reviewed-target-guards-offline-2-december-2026)). The [app recipe](apps.md#promote-to-production) and [console review](console.md#promotions) document the one-time `--volume-size MIB` input only for an unsized staging claim, the refusal to add storage when staging has none, the read-only copied size otherwise, and both CLI modes ([storage rules](../v2/delivery/rules/firstproduction_test.go), [console tests](../v2/cmd/swhurl-v2/console_app_test.go), [CLI help tests](../v2/cmd/swhurl-v2/main_test.go)); verified offline only, nothing changed live. Later promotions retain production settings and now refuse pull-repository changes even with equal digests ([offline evidence, 5 December 2026](current-state.md#image-repository-promotion-guard-offline-5-december-2026)); first production and same-repository releases remain allowed. The live promotion gate remains unexercised. Separately, console job-persistence ordering is serialized with a five-second deadline per best-effort save; canceled or timed-out writes can lose the latest stored outcome ([offline evidence](current-state.md#console-job-persistence-ordering-offline-1-december-2026)). Delivery now shares one production-output plan between the offline API and execution; empty plans have no file effects, including pruning. The shared plan is [verified offline](current-state.md#shared-delivery-promotion-plan-offline-5-december-2026). The console bundle now retains complete promotion inputs and generated production output from one commit ([offline evidence, 5 December 2026](current-state.md#console-promotion-inputs-in-one-pinned-bundle-offline-5-december-2026)); shared-plan preview wiring remains task 196, without a UI or publication change here. | One operator-approved live promotion; T6 is offline-complete only | operator-named target/digest, production impact, separate PR and merge/reconciliation approvals, and cleanup; live gate unexercised; batch review deferred | [v2 status](v2-status.md) | `v2/`, `v2-apps/`, `v2-records/`, `images/backup/`, `tests/` |
| Top-level API | main | approved | T1–T5 delivered; T6.1–T6.13 **offline-complete, not live-accepted**. Review effects and capability-owned console grammar/selectors/jobs verified offline; all 16 IDs, scale/connect composites, stored actions, history and branches retained. Caller migration complete; legacy `change` and duplicate proposal adapter deleted, shared publisher retained ([evidence, 1 December 2026](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). T7.0–T7.3 publication is done offline: JSON declarations, generated Markdown, committed-page drift check and canonical contracts in `docs/api.md` ([evidence, 1 December 2026](current-state.md#api-reference-consolidation-and-publication-offline-1-december-2026)). T7.4’s declared-step guardrail is done offline ([evidence](current-state.md#declared-step-guardrail-offline-1-december-2026)): capability calls require a declared operation step or an exact classified verb; unresolved receivers fail. T7 is **delivered offline only**, including its [delivery record](current-state.md#t7-delivered-offline-only-1-december-2026). First-production CLI/console review, volume-size transport through the form/job/step, and reviewed-production revision/absence guards at submit and planning are verified offline ([transport tests](../v2/cmd/swhurl-v2/console_app_test.go), [planning tests](../v2/console/steps_test.go)); the generated declaration, app/console guides and checked inheritance table agree ([evidence, 2 December 2026](current-state.md#first-production-allocation-and-reviewed-target-guards-offline-2-december-2026)); existing-production revision guards remain. Nothing was verified live; T6’s live promotion remains unexercised and no cluster, browser or GitHub effect is claimed | One operator-approved live promotion; T6 is offline-complete only | operator-named target/digest, production impact, separate PR and merge/reconciliation approvals, and cleanup; live gate unexercised; batch review deferred | [API reference](api.md) | `v2/cmd/swhurl-v2/`, `v2/console/`, `v2/orchestration/` |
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
