# Working on Swhurl Platform

This is the GitOps source for a **live single-node k3s platform**. Flux applies `main`. A push can affect running apps and persistent data. Use Git or the documented [operator commands](docs/commands.md), never ad hoc writes to the cluster.

## Before changing behaviour

1. Trace a concrete [user journey](docs/journeys.md). Read the relevant [domain terms](domain.md) and [decisions](decisions.md). Identify who owns each fact and who can change it.
2. Check [workstreams](docs/workstreams.md) for approved scope and the current handoff. For v2, name the owning [capability](docs/iteration-2-plan.md#capability-map) and read the [design principles](docs/iteration-2-plan.md#design-principles) before designing a change.
3. Capture current behaviour with meaningful tests. Say which behaviour must survive and which should change.
4. Identify the structural problem. Make the smallest reshape that addresses it, verify each step and keep a refactor only if it makes the result easier to understand.

## Safety gates

- **Confirm first:** deleting data (including namespaces and PVs), `make destroy-data`, rotating real credentials, changing backup destinations or anything under `flux-system`. Never delete units or namespaces as a reset. Never `kubectl apply` Flux-owned resources. Follow [bootstrap](docs/bootstrap.md) for root units and controllers; never use plain `flux install`.
- Never print Secret values. Compare bytes or hashes with `make check-secrets` or `make verify-platform`. Keep `age.agekey` and decrypted material out of Git. Scripted `kubectl` needs `export KUBECONFIG=$HOME/.kube/config`.
- `make app-repo` and **Start a new app** create real public GitHub repositories and packages. Name throwaways `swhurl-try-<n>`. After removing the instance, delete **only** its throwaway repository and package. Use `secrets/github-cleanup.sops.yaml` for repositories and `secrets/github-packages.sops.yaml` for packages with `SOPS_AGE_KEY_FILE=./age.agekey`. Refuse an empty token: `gh` otherwise falls back to its own login. Leave all other repositories to the operator.

## Implementation

- Follow [operator tooling](docs/contributing.md#operator-tooling): new logic is a Go `swhurl-v2` subcommand; use short Bash glue only. No operator target runs repository Python. A new target needs a recipe, a `##` header line and a command reference entry.
- Navigate by capability. Keep pure decisions in its `rules/`, workflows beside them, external effects in adapters and wiring in the command. Do not add shared types to `kernel`. Use the Kubernetes API, never `kubectl`, in v2.
- Pure code uses the standard library alone. Prefer maintained libraries at protocol boundaries; justify hand-written protocols. Get approval **before** adding an external-effect adapter or dependency. Pin and scope dependencies; register v2 additions in [approved modules](docs/iteration-2-plan.md#third-party-modules).
- Keep `images/backup/tool/` a separate Go module. The [code graph](docs/visual-change-tool.md#4-primitives-and-contracts) is a read-only, standard-library development aid: use its Git reader and never import or run analysed code.
- Edit records and profile inputs, not generated resources. Run `make v2-render` for derived changes and review the full diff, including shared egress, NATS and callee authentication. See [app policy](docs/apps.md#the-app-policy).

## Validate and deliver

- Run `make check` **before every commit**. For any `v2/` change run `make check-v2`; fix violations, never relax the baseline. Run `make check-templates` before pinning templates or changing app types or the image-declaration producer. See [validation](docs/contributing.md#validation).
- For script, Makefile or layout changes also run `for f in host/*.sh tests/fixtures/*.sh; do [ ! -f "$f" ] || bash -n "$f" || exit 1; done`.
- Review only the intended diff. Commit to `main`, push, run `make flux-reconcile`, then `make verify-platform` and `make app-status APP=<app> ENV=<env>`. Record dated [evidence](docs/current-state.md). Push fixture changes before live tests: they reconcile from Git. `check-*` stays local; `verify-*` reads; `live-test-*` may create resources (the team scenario only reads).
- After `v2/`, `images/console/` or `.dockerignore` changes, Validate deploys the [console](docs/console.md#deploy-a-new-console) through a bot commit. Check a checker job runs on the new image; see [troubleshooting](docs/operations.md#troubleshooting). `git pull --rebase` before the next push.

## Documentation ownership

Update docs with behaviour. Describe what is true now. Link rather than copy. Change [domain.md](domain.md) when meaning changes and [decisions.md](decisions.md) when a constraint changes. [README](README.md) indexes the technical guides: [architecture](docs/architecture.md), [apps](docs/apps.md), [services](docs/services.md), [console](docs/console.md) and [operations](docs/operations.md).

[Workstreams](docs/workstreams.md) owns state; linked pages own gates and next actions. For `v2/` or `devtools/codegraph/`, update the linked page, overwrite the row that moved, remove stale claims and add one dated current-state entry. Run `make check-docs`. `tk` owns tracked task state; Git owns checkout status and history.

## Working with the operator

- **Explain concretely.** Lead with an example; show before and after for renames and moves; draw a flow for anything crossing systems; say what an offered next step produces ("draft files, nothing applied"). After a change the operator can see, end with a "Test it yourself" block.
- **Verify like a user.** Check every entry point (http and https, signed in and out), prove scripts stop on failure, and read release notes and propose an upgrade path before merging a major version.
- **End every turn that advances v2 with progress against its goals.** Name what moved this turn as a capability and the evidence, and whether it changed anything live, plus the next gate ([the standing summary](docs/v2-status.md#where-it-stands)); the report says what this turn did to that page.
- **Act without asking** on warnings and doc gaps within the current change, offline-only fixes, and the next step of an approved outline. Stop for the confirm-first list above, a real choice between options, or scope growth.
- **Hand off commands precisely.** Label each block "run with `!`" or "run in your own terminal" (`sudo`, interactive logins; `!` has no terminal). Say what you will check afterwards, and watch long waits in the background instead of asking to be prompted.
- **Skills:** `decision-brief` before recommending a costly or undecided approach, `new-component-checklist` when adding anything that runs, stores data or holds a credential, `phase-handoff` for multi-step work.
- **Keep a session lean.** One session per slice, started with `/slice` at `high` thinking; cheap `low` thinking belongs to a subagent doing a bounded subtask, never to the session that decides the slice's contracts. Send broad exploration to a subagent so greps and file dumps stay out of the conversation; read long documents by section; keep a repeated script in a file instead of re-pasting it. Every turn re-sends the whole transcript, so context that is no longer needed is paid for again on every later turn. Measure with `pi-context-cost`.
