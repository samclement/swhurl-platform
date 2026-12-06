# Workstreams

Use this index to find a workstream and its handoff. The linked page owns the current slice, next action and what it waits for. [Current state](current-state.md) holds dated evidence.

## Workstreams

| Workstream | Kind | State | Page | Paths |
| --- | --- | --- | --- | --- |
| Go replacement (v2) | main | approved | [v2 status](v2-status.md) | `v2/`, `v2-apps/`, `v2-records/`, `images/backup/`, `tests/` |
| Top-level API | main | approved | [API reference](api.md#publication-and-remaining-gate) | `v2/cmd/swhurl-v2/`, `v2/console/`, `v2/orchestration/` |
| Live platform | main | approved | [independent recovery drill](operations.md#independent-recovery-drill) | — |
| Platform telemetry | sidequest | in progress | [status page](platform-telemetry-status.md) | `host/telemetry-inventory.sh`, `infra/traefik/`, `v2/dashboards/` |
| Workload identity (SPIFFE) | sidequest | proposed | [status page](workload-identity-status.md) | `docs/workload-identity-status.md` |
| Code graph | sidequest | parked | [handoff](visual-change-tool.md#9-handoff) | `devtools/codegraph/` |

**Kind** is `main` (a workstream the platform's direction depends on) or `sidequest` (useful now, blocking nothing). **State** lives in this index: `proposed` (an idea), `approved` (scope agreed, not started), `in progress` (someone is changing its files now), `blocked` (waiting on a decision), `parked` (deliberately set aside) or `done`. At most one workstream is `in progress`. **Paths** lists what the workstream owns; `—` declares no owned paths.

## What a progress page is

A `docs/*-status.md` page is a map, not a log. It states the goal, the status of each capability (`done` or `partial` with a resolving evidence link), what remains and what to do next, deferred features and what reopens them, durable decisions, and how the page is kept. Existing plan and reference pages can hold a handoff without a separate progress page.

Overwrite the row that moved; record dated evidence in [current state](current-state.md). Keep decisions and next actions in the linked page, not in the index. When resuming, read the handoff, then use Git for the actual checkout and history. For example, for v2:

```sh
git status --short -- v2/ v2-apps/ v2-records/ images/backup/ tests/ docs/v2-status.md
git log -5 --oneline -- docs/v2-status.md
git diff -- docs/v2-status.md
```

## What `make check-docs` enforces

In addition to checking the generated API reference, `make check-docs` runs `swhurl-v2 workstreams` over the checkout without writing to it. It checks:

- Index shape, known kinds and states, and at most one `in progress` row.
- Linked pages and headings resolve, declared paths have tracked files, and every tracked `docs/*-status.md` is indexed.
- An uncommitted edit under an owned path is accompanied by an edit to its workstream page. The page does not list dirty paths.
- Progress pages have the required sections and evidence, no `## Slice record` heading, and at most 250 lines. Cited commits must be reachable from a ref (a shallow clone warns instead).

Whether the evidence really supports a row, and whether the next action is right, are review questions.
