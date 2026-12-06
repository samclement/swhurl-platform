# Go replacement (v2): progress, deferred work and the next gate

Status: approved
Gate: One operator-approved live promotion; T6 is offline-complete only
Uncommitted: `v2/cmd/swhurl-v2/console_actions_test.go`

**The goal is one Go platform implementation.** v2 becomes the platform's only implementation — kernel, compiler, CLI, console, checks and recovery, built from this repository — and `tools/swhurl` (Python) is retired. Bash stays for host glue. v2 already owns every instance and the live loop; Copier and the separate codegraph development aid are retained exceptions. Each retirement is its own approved slice; the console left by the [approved strangling](iteration-2-plan.md#11-the-console-port-strangled-from-inside-approved-3-november-2026).

This page is the one place v2's progress, remaining work and deferred features live. Contracts are in [iteration 2](iteration-2-plan.md); dated evidence in [current state](current-state.md); the registry in [workstreams](workstreams.md). Rows are overwritten in place; history is Git and current-state.

## Where it stands

| Capability | State | Evidence |
| --- | --- | --- |
| Release selection and identity (`app deploy` selection/discovery modes verified offline); the registry adapter reads a single-platform manifest only when its config states `linux/amd64`, as it reads an index only through its `linux/amd64` entry (tested offline) | done | [deploy/release evidence, 30 November 2026](current-state.md#deploy-and-release-selection-share-app-deploy-offline-30-november-2026) |
| Deterministic compiler; each callee's signing keys are rendered and claimed in its own instance folder. Folder laws pair auth mounts with ConfigMaps; no platform unit document may name an instance namespace. Shared auth unit retirement and operator-authorised orphan deletion are verified live: twelve non-callee copies were deleted after zero workload references were confirmed; only the three app-owned callee ConfigMaps remain, with unchanged UIDs and clear post-deletion health. Calls/key rotation remain unverified | done | [live retirement, 5 December 2026](current-state.md#shared-auth-unit-retirement-verified-live-5-december-2026) |
| App policy: Go decisions, legacy checker/API retired | done | [record](current-state.md#legacy-app-policy-retirement-4-november-2026) |
| The v1 records model, its fixture oracle and the Python nothing ran are retired; unused migration and template auth fixtures removed, live fixtures and chart regression evidence retained. Go chart tests reuse the manifest decoder without Python | done | [offline fixture cleanup, 5 December 2026](current-state.md#unused-migration-and-template-auth-fixtures-removed-offline-5-december-2026), [Go YAML reader, offline 5 December 2026](current-state.md#go-chart-tests-decode-yaml-without-python-offline-5-december-2026) |
| Workstream check (`check-docs`) in Go; `Uncommitted` excludes only its own status page | done | [offline self-reference regression, 6 December 2026](current-state.md#workstream-status-self-reference-fixed-offline-6-december-2026) |
| Python-free `check-apps`: one CLI shared by explicit chart acquisition, render comparison and policy, with standalone chart/render checks retained | done | [single-build verification, offline 5 December 2026](current-state.md#dns-regression-in-validate-and-one-cli-per-app-check-offline-5-december-2026) |
| Notify service in Go, Python implementation retired | done | [retirement](current-state.md#the-python-notify-service-is-retired-5-november-2026), [live cutover](current-state.md#the-notify-service-switches-to-go-5-november-2026) |
| Notification checker in Go, Python implementation retired | done | [lifecycle acceptance and retirement](current-state.md#notification-checker-lifecycle-acceptance-and-python-retirement-7-november-2026) |
| Dashboard reconciler in Go (`swhurl-v2 clickstack-dashboards`), Python implementation retired; it also keeps the `Platform: <service>` dashboards of the platform's own services | done | [retirement](current-state.md#the-dashboard-reconcilers-python-is-retired-7-november-2026), [live cutover](current-state.md#the-dashboard-reconciler-switches-to-go-7-november-2026), [platform family](current-state.md#platform-dashboards-13-november-2026) |
| Host heartbeat in Go (`swhurl-v2 notifications-heartbeat`), Python implementation retired | done | [cutover and retirement](current-state.md#the-host-heartbeat-runs-go-and-its-python-is-retired-7-november-2026), [offline](current-state.md#the-host-heartbeat-in-go-offline-7-november-2026) |
| ClickStack bootstrap in Go (`swhurl-v2 clickstack-bootstrap`), Python implementation retired | done | [record](current-state.md#clickstack-bootstrap-runs-go-7-november-2026) |
| `check-repo` in Go (`swhurl-v2 check-repo` decides; `v2/check-repo.sh` renders, substitutes, parses shell and, with `SCHEMA=1`, validates schemas), Python implementation retired; its SOPS check covers compiled app JSON/YAML manifests and encrypted event seeds, excludes published offers, and accepts only the generated backup Secret's exact credential substitutions, its manifest reader bounds alias expansion to 100,000 nodes, and rendered folders enforce [namespace membership](contributing.md#rendered-folder-namespaces) without reordering Kustomize output (tested offline) | done | [compiled Secret scan, offline 5 December 2026](current-state.md#compiled-app-secrets-checked-offline-5-december-2026) |
| Git delivery and units | done | [record](current-state.md#first-v2-instance-live-25-october-2026) |
| Observation | done | [record](current-state.md#first-v2-observation-of-a-live-instance-25-october-2026) |
| Routes | done | [record](current-state.md#first-v2-route-live-signed-in-exposure-25-october-2026) |
| Calls between apps | done | [record](current-state.md#the-first-call-between-two-v2-owned-instances-26-october-2026) |
| SQLite storage | done | [record](current-state.md#sqlite-storage-proved-live-25-october-2026) |
| Backup and restore | done | [record](current-state.md#the-first-content-changing-restore-swhurl-try-10-staging-moved-back-a-day-27-october-2026) |
| Delivery: promotion and rollback; first production derives prospective-tree egress before compiling, preserves ports and grants database backups from the profile. It copies staging with an independent broker identity and its own empty storage when configured. `--volume-size MIB` is accepted in record and review modes only for a staging claim without a size; it refuses to add a volume, override a size or resize existing production. Console review offers an input only for that unsized claim, a read-only copied size for sized staging, and **Production keeps no volume** otherwise. Existing production needing egress refuses a missing allocation and names `records render`; stateless production without grants needs none. CLI and console review pin the image; console submission and planning also guard production's reviewed revision or absence. Later promotions retain production's settings and revision guard, and refuse a pull-repository change even with equal digests; first production and same-repository releases remain allowed. One delivery-owned offline plan now compares production records, compiled files and offered documents, including removals and API-path-only changes; execution consumes it and an empty plan makes no writer/pruner/removal calls. First-production seed encryption stays execution-only; the console preview is not yet integrated. All 34 promotion facts are checked against the documented table. These paths are verified offline only; the live promotion gate remains unexercised | done | [shared promotion plan, offline 5 December 2026](current-state.md#shared-delivery-promotion-plan-offline-5-december-2026), [image-repository guard, offline 5 December 2026](current-state.md#image-repository-promotion-guard-offline-5-december-2026), [storage refusal rules](../v2/delivery/rules/firstproduction_test.go), [allocation and size transport](../v2/delivery/promote_test.go), [review storage facts](../v2/console/app_test.go), [console rendering and submission](../v2/cmd/swhurl-v2/console_app_test.go), [CLI help](../v2/cmd/swhurl-v2/main_test.go), [promotion table drift tests](../v2/orchestration/checkrepo_test.go), [planning target guards](../v2/console/steps_test.go), [earlier live rollback](current-state.md#a-rollback-exercised-live-2-november-2026) |
| Image declaration producer in Go; its source reader refuses a YAML file whose aliases expand to more than 100,000 nodes (tested offline) | done | [workflow rollout](current-state.md#go-producer-adoption-by-template-workflows-5-november-2026) |
| Feature flags: Go NATS adapter and console card retained; T5 now uses `app flag set` / `app flag clear`, required identity, typed stored-value JSON read-back and the shared pure audit formatter; standalone `flags` and terminal read mode deleted. CLI and reviewer-approved local dev browser set/clear verified against live NATS, with exact audit, independent reads and original absence restored; OAuth/deployed image unverified | done | [T5 browser acceptance](current-state.md#runtime-flags-browser-set-and-clear-verified-against-live-nats-30-november-2026), [runtime contract](apps.md#feature-flags), [adapter reconnects](current-state.md#the-consoles-flag-store-reconnects-16-november-2026) |
| The console server in Go: the CLI requires a cluster credential even with `--dev`; only a server constructed without a cluster data port runs no jobs ([comment correction, offline 5 December 2026](current-state.md#console-credential-and-job-comments-corrected-offline-5-december-2026)). `swhurl-v2 console` serves Overview, Platform, Deployments (list and map), Egress, a Flux unit, Teams, the Catalogue (with each app's own OpenAPI and AsyncAPI documents), Activity, a job's page (each change followed past its pull request to the cluster), an app instance's page and the page that waits for it, a promotion's review and the New app form — byte-identically from embedded templates and assets, with the oauth2 identity, `/healthz` and `--dev`; outside `--dev` it refuses to start without a real `GITHUB_TOKEN`, and reads `CONSOLE_REPO` or by default `samclement/swhurl-platform`; merged instance changes keep their target render and first-seen outcome in the job record across restarts, and pre-outcome records are historical rather than re-read, and a new-app job whose kept record is another version offers no Finish, its page saying why and a finish asked for anyway refused (tested offline); its step comments and the team/app-repo documentation name the current operations and typed flags; job mutations and store writes are serialized with a five-second deadline per best-effort save, so pending terminal saves cannot erase later outcomes but a canceled or timed-out save can leave an outcome absent from storage (tested offline) Its pinned bundle supplies the shared delivery plan for existing-production review, with actual before/after records, compiled files and offers; same-image changes remain reviewable, empty plans suppress promotion, and first production states why its diff is incomplete. Review now pins staging's release identity, actual staging/production offer paths and bytes, and production's revision or absence through submission and job planning; same-image metadata and byte-only edits refuse stale review. Already-open PRs are unchanged; no new adapter or workflow dependency was added | done | [stale-review protection, offline 5 December 2026](current-state.md#console-reviewed-release-and-offers-pinned-offline-5-december-2026), [production-output review, offline 5 December 2026](current-state.md#console-production-output-review-offline-5-december-2026), [pinned promotion inputs, offline 5 December 2026](current-state.md#console-promotion-inputs-in-one-pinned-bundle-offline-5-december-2026), [signed off](current-state.md#the-unreachable-python-leaves-and-the-console-is-signed-off-12-november-2026), [stored outcomes, offline 28 November 2026](current-state.md#activity-keeps-merged-targets-and-outcomes-in-job-records-offline-28-november-2026), [version-aware Finish, offline 30 November 2026](current-state.md#finishing-a-new-app-needs-its-records-version-offline-30-november-2026), [vocabulary, offline 30 November 2026](current-state.md#post-edit-vocabulary-matches-the-typed-operations-offline-30-november-2026), [persistence ordering, offline 1 December 2026](current-state.md#console-job-persistence-ordering-offline-1-december-2026) |
| The console's and notify's own telemetry in Go: one structured line per request and per job state change, and the `Platform: <service>` dashboards' request and job tiles that count them | done | [record](current-state.md#console-and-notify-telemetry-14-november-2026) |
| The console's own traces and metrics: the pure `telemetry` model and OTLP/JSON encoding, the `adapters/otlp` exporter, a span per request with its cluster, GitHub, pinned-tree and render reads inside, and request and job metrics | done | [record](current-state.md#console-traces-and-metrics-14-november-2026) |
| Platform verification in Go (`swhurl-v2 verify`: all twenty-four groups, six of them the console's cluster scope) | done | [record](current-state.md#every-platform-check-is-go-7-november-2026); the egress check asks a port only of an instance that reaches the proxy, and the events check warns when JetStream cannot fit another app stream ([record](current-state.md#a-new-worker-from-the-go-console-test-01-11-november-2026)) |
| `check-otel` as bash in the collector's own image (`platform/otel/check.sh`: `helm template`, then `validate` and the log fixtures in the rendered image), `otel.py` and the Python fixture harness retired | done | [record](current-state.md#check-otel-runs-in-the-collectors-own-image-11-november-2026) |
| `check-secrets` in Go (`swhurl-v2 check-secrets`: the pure `secretcheck` decisions over a local SOPS decrypt), `secrets_check.py` retired | done | [record](current-state.md#check-secrets-runs-go-13-november-2026) |
| `platform-certs-*` in Go (`swhurl-v2 platform-certs`: the pure `certissuer` edit of `CERT_ISSUER`), `settings.py` retired | done | [record](current-state.md#platform-certs-runs-go-13-november-2026) |
| `destroy-data` in Go (`swhurl-v2 destroy-data`: the pure `datadestroy` guards over the API server, Helm's records read by name only), `lifecycle.py` retired | done | [record](current-state.md#destroy-data-runs-go-13-november-2026) |
| `live-test-team-scenario` in Go (`swhurl-v2 team-scenario`: the pure `teamscenario` chain and verdicts, the chain from the records alone, ClickHouse by API-server exec), `team_scenario.py` retired | done | [record](current-state.md#the-team-scenario-runs-go-13-november-2026) |
| `live-test-lifecycle` in Go (`swhurl-v2 lifecycle-test`: the pure `lifecycletest` verdicts, v2's unit actions and destroy-data in process, the marker by API-server exec), `livetests/lifecycle.py` retired | done | [record](current-state.md#the-lifecycle-test-runs-go-13-november-2026) |
| Host suspend and resume through Go for units and HelmReleases | done | [contract](iteration-2-plan.md#32-make-suspend-and-make-resume-use-go-approved-13-november-2026), [record](current-state.md#host-suspend-and-resume-use-go-13-november-2026) |
| The command catalogue without Python: each target one `##` line in the Makefile, `make help` an `awk` over them, `commands.py` and its dispatch deleted | done | [contract](iteration-2-plan.md#34-the-command-catalogue-leaves-python-make-help-over-the-makefiles-own-lines-approved-13-november-2026), [record](current-state.md#the-command-catalogue-leaves-python-13-november-2026) |
| The last of `tools/swhurl` (`charts.py`, `run.py`, `platform.py`, `yamlio.py`) and Validate's classifier (`.github/records-only.sh`, the dead app-only path dropped) | done | [contract](iteration-2-plan.md#35-the-last-of-tools-the-clickstack-render-test-pulls-its-own-chart-and-validates-classifier-is-bash-approved-13-november-2026), [record](current-state.md#the-last-of-tools-leaves-13-november-2026) |
| Top-level Python regression suite and host probe dropped; Copier-only runtime dependencies | done | [delivered console image and host removal verified](current-state.md#python-tests-and-the-host-probe-retired-offline-13-november-2026) |
| Live log coverage as a saved SQL diagnostic, Python command retired | done | [record](current-state.md#log-coverage-is-a-saved-query-11-november-2026) |
| Template check without Python but Copier | done | [record](current-state.md#the-template-check-leaves-python-5-november-2026) |
| Offers and documents | done | [record](current-state.md#every-image-states-its-documents-and-the-productions-follow-1-november-2026) |
| Bulk status and revision evidence | done | [record](current-state.md#bulk-status-and-revision-evidence-in-go-3-november-2026) |
| Status with the pod's ServiceAccount | done | [record](current-state.md#status-with-the-pods-serviceaccount-3-november-2026) |
| Status from the records | done | [record](current-state.md#swhurl-v2-status-replaces-make-app-status-3-november-2026) |
| Console reads Go status | done | [record](current-state.md#bulk-status-and-revision-evidence-in-go-3-november-2026) |
| Team registry and notification routes | done | [record](current-state.md#the-team-registry-leaves-python-4-november-2026) |
| Backup and restore commands without Python | done | [record](current-state.md#the-backup-and-restore-commands-leave-python-4-november-2026) |
| Every instance v2-owned | done | [record](current-state.md#the-ownership-milestone-every-instance-is-v2s-3-november-2026) |
| Cutover: one writer | done | [record](current-state.md#the-production-cutover-four-instances-31-october-2026) |
| Checks read v2's tree | done | [record](current-state.md#the-checks-read-v2s-tree-31-october-2026) |
| One render from the records; the live platform profile is `v2/profile.json`, outside testdata, with unchanged bytes and generated output | done | [profile move, offline 5 December 2026](current-state.md#live-platform-profile-moved-out-of-testdata-offline-5-december-2026) |
| One render is the only producer of the platform files; the snapshot export and migration tools are retired | done | [record](current-state.md#the-snapshot-export-leaves-python-and-v2s-migration-tools-are-retired-8-november-2026) |
| Egress and the proxy | done | [record](current-state.md#the-egress-cutover-v2-renders-the-proxy-and-grants-are-enforced-26-october-2026) |
| Always-on instance surface | done | [record](current-state.md#the-always-on-instance-surface-is-live-29-october-2026) |
| Team grants | done | [record](current-state.md#team-grants-carry-from-a-predecessors-records-30-october-2026) |
| Reloader watch list | done | [record](current-state.md#v2-renders-reloaders-watch-list-and-a-migrated-instance-is-watched-again-29-october-2026) |
| Worker kind | done | [kernel](../v2/kernel) |
| Events | done | [record](current-state.md#v2-owns-natss-user-list-and-its-first-event-subscriber-is-live-29-october-2026) |
| Broker identity minting | done | [record](current-state.md#v2-minted-a-broker-identity-for-both-keyless-instances-29-october-2026) |
| Image automation and deploy | done | [record](current-state.md#the-first-image-delivered-by-v2-30-october-2026) |
| Create | done | [record](current-state.md#a-new-app-created-from-its-own-image-live-1-november-2026); the render registers the unit ([record](current-state.md#a-new-worker-from-the-go-console-test-01-11-november-2026)) |
| Review effects and console migration (T6.1–T6.14) offline-complete only; CLI help now describes console-only composites and operation routing; capability-owned grammar, `{operation}` selectors and resolved-operation jobs retain all 16 IDs, scale/connect composites, stored actions, history and branches. Caller migration and legacy `change` deletion are complete; one approved live promotion remains unexercised | done | [CLI help correction and unchanged live gate, 1 December 2026](current-state.md#t6-cli-help-matches-console-composites-offline-1-december-2026) |
| API publication and declared-step guardrail (T7.0–T7.5, delivered offline only 1 December 2026): `api --json` carries all 16 capability-owned declarations; `api --write PATH` renders the same document into the marked region of [the canonical API reference](api.md), alongside the binding rules, decisions and retained T6 contracts. `make check-docs` rejects committed-page drift. Publication and T7.4’s declared-step guardrail are done offline: capability calls resolve to a declared operation step or an exact `api.go` verb, and unresolvable receivers fail. T7 is delivered offline only; nothing was verified live and no cluster, browser or GitHub effect is claimed | done | [delivery evidence](current-state.md#t7-delivered-offline-only-1-december-2026), [regression tests](../v2/cmd/swhurl-v2/api_test.go), [guardrail evidence](current-state.md#declared-step-guardrail-offline-1-december-2026) |
| The Flux unit actions in Go (`swhurl-v2 unit`: reconcile, suspend, resume, the source before the unit, and the wait on `lastHandledReconcileAt` (its own request or a later timestamp, since concurrent reconciles of one source overwrite each other's annotation), `observedGeneration` and `Ready`) with the console relaying its three POSTs to it | done | [contract](iteration-2-plan.md#25-the-flux-unit-actions-in-go-step-2b-proposed-9-november-2026), [record](current-state.md#the-consoles-flux-actions-run-swhurl-v2-unit-9-november-2026) — the deployed console's suspend, refused reconcile, resume and reconcile changed a throwaway unit and reverted it, and `actions.py`'s `kubectl` patches are deleted; the job lifecycle is ported to `orchestration` and gets its store, pages and stream at the cutover |
| New app's repository in Go (`swhurl-v2 app-repo`): the stack catalogue's questions, one pinned Copier run into a scratch folder, the public repository (made only once the staging pull request's `CONSOLE_TOKEN` is set, so a missing or placeholder one writes nothing) with its first commit and image webhook through the GitHub write port, the app's own first image through the registry adapter (the template's seed is a copied build, so it is not a release) and the ordinary staging pull request; the console's New app relays it, and `apps/repo.py` is deleted | done | [record](current-state.md#the-new-app-path-takes-the-apps-own-image-9-november-2026) — the deployed console resumed a job, found the repository's `1-<sha>` image, opened the staging pull request with the app's own description and documents, and the instance then ran, was removed, and its repository and package deleted |
| The Flux commands without Python: `swhurl-v2 flux-wait` (every unit Ready at the fetched revision, through the API server), `make reconcile` over `swhurl-v2 unit`, and `make flux-install` as bash over `flux` and `kubectl` (`host/flux-install.sh`), so Go gains no install effect | done | [record](current-state.md#the-flux-commands-leave-python-12-november-2026) |
| CI's bot pushes and the console image pin without Python: [`host/push-main.sh`](../host/push-main.sh) (`render`, `deploy`, `console-image --expect`) over Git and `make`, and [`images/pin-console.sh`](../images/pin-console.sh) behind `make console-image`, with `bots.py` and `images.py` deleted | done | [record](current-state.md#the-bots-and-the-console-image-pin-leave-python-12-november-2026) |
| Console writes v2's records; an `app …` operation, `remove` and a team change refuse, before writing, a folder whose records name another app or environment than its path (tested offline) | done | [record](current-state.md#the-consoles-new-app-is-v2s-live-1-november-2026) |
| Interface catalogue: templates and v2's tree | done | [record](current-state.md#the-interface-catalogue-checks-the-templates-and-v2s-tree-2-november-2026) |
| Egress grants an instance declares (`app egress --grant`, rendered to the proxy) | done | [record](current-state.md#an-instances-egress-grants-are-its-records-8-november-2026) |

## Remaining Python

The platform's own Python implementation and the top-level Python test suite are retired. No replacement
suite was added: those manifest, workflow, image, script and make-safety regression checks are lost,
including the ClickStack chart-secret render check and automatic plan-only dry runs. `tests/fixtures/`
stays for Go, collector and live checks; Go, backup and codegraph tests stay intact. One bash host test was
added: `tests/host/dns-updater.sh` runs the DNS updater against a fake `curl` and `aws` ([record](current-state.md#the-dns-updater-stops-on-a-failed-address-lookup-offline-27-november-2026)).

| Python surface | What replaces it | State |
| --- | --- | --- |
| Copier in the console image and template checks | Kept upstream Python tool | Pinned alone in `pyproject.toml`/`uv.lock`; Jinja2 and PyYAML remain transitive dependencies, not platform runtime libraries. No Starlette, uvicorn, httpx, check or backup group remains |
| Codegraph and its own tests (`devtools/codegraph/`) | Kept read-only, standard-library development aid | Separate from the platform and console image; `check-codegraph` and Ruff remain in `make check` and CI |
| Capability layout ([§36](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026)): recovery, delivery, notifications and health moved in slices 1–4. Slice 5 and its ownership follow-ups are complete offline: provisioning owns compilation, document validation, writing and encrypted seed construction; delivery/rules owns image acceptance; connectivity, pure throughout in `connectivity/rules`, owns calls/events rules, document readers and declaration merging; apps owns creation, editing, SetTeam, removal and single/bulk status, composing delivery’s deployment-health and revision-currentness verdicts into one state; recovery owns restore sequencing, taking status as a port. Slice 6, the console (approved 26 November 2026), has moved offline: `v2/console` holds the one change-kind table (each kind's branch, title, flags and planned operations, turning a request into typed steps; all 14 kinds read their name, flags and scope from their owners' declarations in `v2/operations`' one shape — apps, connectivity, delivery and orchestration's team registry; Top-level API T2 delivered, final review approved at `e1b40ee4`, with `v2/cmd/swhurl-v2/allocation.go` allocating every verb and route; T3 deployed and T4's baseline captured, [30 November 2026](current-state.md#the-derivation-commands-run-live-and-t4s-edit-baseline-is-pinned-30-november-2026); T4's typed edit bindings landed offline (task 123, [evidence](current-state.md#typed-edit-bindings-land-behind-the-unchanged-parser-offline-30-november-2026)) and connectivity's typed declaration plans now reach the console's typed steps without re-parsing text (task 124, [evidence](current-state.md#connectivity-plans-typed-declaration-changes-offline-30-november-2026)), and a scale's, an access form's and an app team's values are typed from the form to the step without an executable `name=value` between them (task 125, [evidence](current-state.md#scalar-and-team-console-plans-are-typed-offline-30-november-2026)), and the New app choices are typed values kept as a versioned job record, with no flag text between the form and a step (task 126, [evidence](current-state.md#new-app-choices-are-typed-and-versioned-offline-30-november-2026)), and the public `app …` cutover makes them the operations the console quotes (task 127, [evidence](current-state.md#the-app-operations-replace-edit-offline-30-november-2026))), the composition root, every page's reads, Activity, the change and new-app jobs, publishing, merge evidence, the pinned tree's `Bundle` and `Source`, the flag store with its audit line, the job registry (`Jobs`, `ConsoleJobs`) and the jobs' redactor; `orchestration` holds no console file, and `adapters/files` is the one records reader over kernel’s record paths and `kernel.RecordsRoot`. Console still calls `orchestration` for unit actions, the flag operations, the ordered decoder (`DecodeOrdered`) and the registry's default transport; the team registry change stays there, called by the command. `connectivity/rules` owns Offers, and only `console` and the command import `pages`, which rule `layers` checks; Activity now stores merge targets and reached times in the job registry, with no in-memory outcome history | partial | [stored outcomes, offline 28 November 2026](current-state.md#activity-keeps-merged-targets-and-outcomes-in-job-records-offline-28-november-2026), [console moved](current-state.md#the-consoles-code-leaves-orchestration-offline-27-november-2026) |
| Host connectivity probe | Dropped, no replacement | Source, systemd templates, make targets and installer support removed; installed units removed and no timer scheduled ([record](current-state.md#python-tests-and-the-host-probe-retired-offline-13-november-2026)) |

## Remaining work

**Next gate:** One operator-approved live promotion, using the [canonical acceptance procedure](console.md#t6-live-promotion-acceptance). T6 is **offline-complete, not live-accepted** ([evidence](current-state.md#t6-offline-complete-live-promotion-unexercised-1-december-2026)). The operator must name the app, reviewed digest, production impact and cleanup, and approve PR creation and merge/reconciliation separately. Delivery's no-volume refusal, conditional console size input and record/review CLI help are documented and verified offline ([rules](../v2/delivery/rules/firstproduction_test.go), [console](../v2/cmd/swhurl-v2/console_app_test.go), [help](../v2/cmd/swhurl-v2/main_test.go)); nothing changed live. No target is authorised and the live gate remains unexercised; batch review is deferred. T7 is delivered **offline only**: API publication and the declared-step guardrail are complete ([delivery evidence](current-state.md#t7-delivered-offline-only-1-december-2026)); nothing was verified live, and this does not waive T6's live acceptance criterion.
T5's CLI and local dev browser flag checks passed with original absence restored ([evidence](current-state.md#runtime-flags-browser-set-and-clear-verified-against-live-nats-30-november-2026)); OAuth/deployed image remain unverified.

**Capability migration:** slice 5 and its ownership follow-ups are complete offline ([evidence](current-state.md#ownership-follow-ups-and-job-test-synchronization-offline-22-november-2026)); [contracts](iteration-2-plan.md#ownership-follow-up-contracts-approved-22-november-2026) keep mechanical refusal helpers local, share provisioning’s encrypted seed construction and retain Mint in orchestration. Status has one composed state: a healthy rollback is `rolled back`, stuck/retrying requests are `stalled`, active rollouts are `updating`, and unreadable facts are `unknown`; incident still treats a healthy rollback as healthy. Observation documents are Version 6. [Slice 6](iteration-2-plan.md#36-capabilities-as-the-main-navigation-approved-22-november-2026) (the console) has moved offline ([first moves](current-state.md#slice-6-begins-the-consoles-change-kinds-and-one-records-reader-offline-27-november-2026), [the rest](current-state.md#the-consoles-code-leaves-orchestration-offline-27-november-2026)): the change-kind table, the one records reader, and a console promotion that expects production’s revision instead of staging’s (with staging’s, `promote` refused every console promotion as stale). Every kind’s steps run as typed calls (`create`, `configure`, `connect`, `subscribe`, `allow` and `remove` to apps, `promote` to delivery, `render` to provisioning, team changes to orchestration’s registry use case), each quoted line derived from its step, and a change returns its pull request’s address; capability declarations own operation grammar and `console.Change` adds review steps, while `pages` keeps string IDs and typed values only. The composition root, every page's reads, Activity, the change and new-app jobs, publishing, merge evidence, the flag store using orchestration’s shared audit formatter, the job registry and the jobs' redactor are in `v2/console`, and `orchestration` holds no console file. Offers is `connectivity/rules`', and only `console` and the command import `pages` (rule `layers`), so the `pages` boundary is complete offline. Activity's merged targets and first-seen outcomes now survive a new job-registry load; records from before outcome recording show historical without a render-history backfill ([offline evidence, 28 November 2026](current-state.md#activity-keeps-merged-targets-and-outcomes-in-job-records-offline-28-november-2026)). The CLI and reviewer-approved local dev browser flag read-back and restoration are verified; T5 is complete on that surface, caller migration and legacy `change` deletion are complete offline, and the next gate is the operator-approved live promotion. Only the approved throwaway flag changed transiently; nothing was deployed.

**A. The record.** One open item, and it changes no behaviour: **Renovate's app-template bumps take a shorter
hand step** — one Renovate PR bumps the profile and the three platform releases together, and the v2 tests read the
version from the profile, but the render and the goldens (compiled, profile identity, `chart-prod.json`) are still a
person's on the PR's branch ([record](current-state.md#one-renovate-pr-bumps-app-template-everywhere-11-november-2026),
[steps](operations.md#chart-updates)). Open: a CI job that finishes the branch, if bumps become frequent.

**B. The rest of the road.** What still runs Python, in the order it leaves; each is its own slice. Each surface is
shrunk, retired or ported (the rule is under [durable decisions](#durable-decisions)):

1. **Kept checks** (done 13 November 2026). `check-secrets`, `platform-certs-*`, `destroy-data`,
   `live-test-team-scenario` and `live-test-lifecycle` were ported with the same behaviour, and
   `live-test-app-template` was rebuilt over instances v2 renders, without its two Secret checks
   (§[27](iteration-2-plan.md#27-check-secrets-in-go-approved-13-november-2026),
   [28](iteration-2-plan.md#28-platform-certs-in-go-approved-13-november-2026),
   [29](iteration-2-plan.md#29-destroy-data-in-go-approved-13-november-2026),
   [30](iteration-2-plan.md#30-live-test-team-scenario-in-go-approved-13-november-2026),
   [31](iteration-2-plan.md#31-live-test-lifecycle-in-go-approved-13-november-2026),
   [33](iteration-2-plan.md#33-live-test-app-template-in-go-over-instances-v2-renders-approved-13-november-2026)).
2. **The catalogue** (done 13 November 2026). Each target is one `##` line at the top of the Makefile and
   `make help` prints them with `awk`; `commands.py`, its dispatch, `report.py` and `kube.py` are deleted
   ([§34](iteration-2-plan.md#34-the-command-catalogue-leaves-python-make-help-over-the-makefiles-own-lines-approved-13-november-2026)).
3. **The last of `tools/`** (done 13 November 2026). The ClickStack render test pulls its own chart, so
   `charts.py`, `run.py`, `platform.py` and `yamlio.py` are deleted; Validate's records-only rule is
   `.github/records-only.sh` over v2's inputs, and the app-only fast path, which matched only v1's layout, is gone;
   v2's coexistence guard no longer expects `tools` among the console image's inputs
   ([§35](iteration-2-plan.md#35-the-last-of-tools-the-clickstack-render-test-pulls-its-own-chart-and-validates-classifier-is-bash-approved-13-november-2026)).
4. **Approved cleanup delivered** (13 November 2026). Top-level `tests/*.py`, `make test`, the host
   probe and its installation support are dropped, not ported. Copier is the only runtime Python
   dependency group. CI passed and the
   deployed console/notify image contains Copier and none of the retired packages; all 11 instances
   are healthy. The operator removed the installed probe units; both are not found and no timer is
   scheduled. Cleanup is complete. Genuine signed-in New app creation on this image remains unexercised ([record](current-state.md#python-tests-and-the-host-probe-retired-offline-13-november-2026)).

**C. Libraries over hand-written protocols** ([modules](iteration-2-plan.md#third-party-modules)). NATS, `adapters/kube`'s exec
WebSocket (`coder/websocket`) and S3 signing (AWS's signer) done (16 November 2026); the OTel SDK is undecided.

Copier in the console image stays Python: it renders a new app's repository
([§23](iteration-2-plan.md#23-the-console-server-in-go-the-pages-the-jobs-and-the-consoles-last-python-proposed-9-november-2026)).

## Deferred features

The one list of unmodelled features and known ownership violations. A row leaves when its capability lands or the operator decides against it. Passing import checks does not make deferred ownership violations compliant.

| Feature | v2 today | Reopen when |
| --- | --- | --- |
| An instance that must not reach outside | Every instance that needs one gets a proxy port; nothing withholds one | A kind that must not egress |
| The egress namespace's own egress | Not restricted (the rendered policy states Ingress only) | Default-deny for the platform's own namespaces |
| Routes: `public`, a host override | `authenticated-web` and `private` only; no host is stored; status reads the expected route and certificates by name | An instance needs a public route or an unusual host |
| App kinds: `job` and a command override | Refused (`unsupported`); `worker` is modelled, and no app type is a job | An instance needs a schedule or a command override |
| The kind or type of an existing app | Fixed by the image at creation; `deploy` refuses a changed `runtime.kind` and says "create a new app for another kind" | An instance must change kind without a new app |
| A connection at creation | `create` takes the team and the exposure; calls and subscriptions are each their own `app connect`/`app subscribe`, which the console's New app runs in the same pull request, and `allows` is always an `app allow` afterwards | One command must create a connected app, or a new app must allow callers at creation |
| A team rename relabelling its apps | `app move --team` (the app page's **Change team**) moves one app; `swhurl-v2 team --action rename` and `remove` refuse while a v2 record names the team or allows it | A team must be renamed across its apps in one change |
| Secrets (`envFrom`, Reloader) and bindings | Non-empty `bindings` and `secrets` are refused | An app declares one; `live-test-app-template` gains back its two Secret checks with it |
| Alerts | Not generated; no `app …` operation states one | An app needs an alert |
| A per-instance memory or CPU choice | CPU from the profile; one memory value for request and limit | An app needs more |
| Quota reserve for transient platform pods | Rendered workloads, surge/init and backup are counted; no profile reserve for HTTP-01 solver or restore pods. The legacy fixture reserve checker is retired | An explicit v2 reserve contract is approved |
| Image automation: auto-merge and a production path | Staging follows its images; production follows a promotion | An unattended production update is wanted |
| Restore breadth | One live restore over the newest archive, and one that changes content; another instance's archive, a point in time, the failure paths, the per-instance claim, the backup drain, keeping a release or schedule the operator had suspended, and reversing a failed swap or holding the app stopped without evidence that the database is in place (all tested offline only) are unexercised, and no live test repeats a restore | A restore beyond the newest archive over itself |
| Restoring a MongoDB | Nothing restores or test-restores ClickStack's MongoDB: its nightly archive is kept for 90 days, `swhurl-v2 restore` is SQLite only, and the Python restore test is deleted | A MongoDB holds data nothing rebuilds |
| The tag an instance was selected with | Not recorded; `verify-platform` resolves the tag through the index | A record-shape change carries it |
| Complete release, source and build verification | Claims are stated, not verified; a migrated release's artifact is checked | Before claiming verified release semantics |
| Observation breadth | The unit, release, workload, pods (readiness and failing containers), the expected Ingress and Certificates by name, and the backup; no foreign ownership, no other kind | A consumer needs them |
| A YAML kubeconfig | Kubeconfig JSON, or an explicit `status --in-cluster` using the pod's mounted ServiceAccount; no YAML | A consumer needs YAML |
| Live ownership of foreign objects | The bridge reads the repository's own claims; another owner's objects are not read | A migration needs the wider inventory |
| Feature-flag state in the records | Overrides only: the console and `app flag set` / `app flag clear` write to NATS with the same audit format, and no record holds a flag's state or renders it | A record must own a flag's state |

## Durable decisions

Rules that constrain the next change, one line each. The reasoning stays in Git and current-state.

- Navigate by capability, depend by kind: pure imports need `PureDependencies`, no new shared type goes into `kernel`, and [workflow imports](iteration-2-plan.md#workflow-dependency-policy-approved-22-november-2026) need `WorkflowDependencies` (`orchestration` → `provisioning`; `delivery` → `provisioning`; `apps` → `provisioning`; `console` → `orchestration`, `health`, `apps`; restore takes apps’ status as a port, not an edge); [deferred violations](#deferred-features) are not permission for copied business verdicts or command-owned sequencing (22 November 2026).
- One writer per fact, no compatibility layers, records are v2 JSON only, unused features stay on the
  backlog, promotion is one-way, and one `app …` operation per setting is the settings primitive (31 October 2026; spelled `edit --set` until task 127).
- A refusal names the operation that changes the fact, and no user-facing text quotes a deleted spelling:
  `app move --team`, `app disallow --name`, `app egress`, `app connect --call`, `app subscribe --event` (task 128).
- A rollback is a promotion of an older release. A release from before declaration label version 2 is
  converted once as data, never read by a new decoder (2 November 2026).
- A team grant is the callee's rule, matched against the caller's own record: no member list, no registry
  read (30 October 2026).
- The backup host is the platform's grant from the profile; an instance record gains no `egress` field until
  one needs an outside host (28 October 2026).
- Restore: v2 orchestrates and a pod decrypts, with a presigned URL for one archive and the age key in a
  Secret v2 creates and deletes (26 October 2026).
- The bucket is read with AWS's SigV4 signer (hand-written until 16 November 2026) and the operator's credentials; the region comes from
  the bucket, not the profile (26 October 2026).
- The egress proxy renders only its generated objects; its deployment stays hand-written and grants are
  enforced (25 October 2026).
- Delivery uses the operator's credentials from the host; status uses either an explicit kubeconfig or the
  pod's mounted ServiceAccount, without fallback or a new Secret (3 November 2026).
- The declaration is label version 2: the image states its whole declaration, version 1 is refused, and a
  digest determines a release (1 November 2026).
- `create` writes records only; the whole-tree render allocates the port and writes the files
  (1 November 2026).
- Each backup location is stated once, where its job reads it (MongoDB's in `platform/backup/mongodb.yaml`,
  the apps' in the profile), and no environment variable overrides it (3 November 2026).
- The console port is complete; its [approved boundary](iteration-2-plan.md#11-the-console-port-strangled-from-inside-approved-3-november-2026) remains Go with Copier at the edge.
- The console's server keeps the markup, the URLs and its two auth rules, computes every page's facts in Go and
  carries no trusted HTML in page data; Copier stays as one pinned subprocess for a new app's repository, the fourth
  after SOPS, Helm and Git (9 November 2026).
- The binary is built, never committed: make targets build it into a throwaway folder, and a local build in
  `v2/` is ignored — so the change report reads the working tree as Git carries it, not as the disk holds it,
  and an artifact left there is not a change to v2 (3 November 2026; 8 November 2026).
- The team registry is a v2 record (`v2-records/teams.json`): a team has at most one channel and a channel one
  team, `swhurl-v2 team` writes it and its channel Secrets, and `records render` refuses a record or grant naming a team it
  does not hold (4 November 2026).
- `helm template` is the second approved subprocess, beside SOPS: one chart-rendering adapter for app-policy
  checks. Explicit pinned `helm pull` into the check cache is separately approved; rendering stays
  local-only, with no cluster reads or install/upgrade (5 November 2026).
- Read-only `git` is the third: four fixed reads of one checkout for the workstream check, with no write,
  fetch or general command runner (5 November 2026).
- Pure packages use the standard library alone; an adapter may use a library that owns a protocol, once approved
  and listed in [`Modules`](iteration-2-plan.md#third-party-modules). `make v2-deps` bootstraps with checksums and
  builds/checks stay offline (4 November 2026; adapters' libraries 16 November 2026).
- The stack and name catalogues are v2's files (`v2/contract/stacks.json`, `names.json`), read by Go and shell;
  the console reads them from the pinned tree, not files copied into its image.
- A test earns a Go port only if it keeps catching regressions in code this repository owns. A one-time proof of
  k3s or a third-party component is retired, and its evidence stays in current-state (11 November 2026).
- The v1 Python model and the top-level Python regression suite are deleted, not ported. Go keeps tests of
  its own decisions; Copier and the read-only codegraph aid remain Python exceptions.

## How this page is kept

- One row per capability. Overwrite it; never append. Its evidence is one dated link.
- No slice records and no dated narrative: history is `git log -p -- docs/v2-status.md` and
  [current state](current-state.md)'s dated entries.
- A change that moves a capability updates its row and adds one dated `current-state.md` entry, in the same
  commit.
- A change deletes what it makes false, here and in every page it links. The independent review asks: "what
  did this change delete from this page, and what else did it make false?"
- `make check-docs` enforces the shape: these sections, the state vocabulary, a resolving evidence link per
  row, a non-empty deferred table, no slice records, and the line cap (250).

## Where the rest lives

- **Contract:** schemas, identity, selection, refusal codes, layers and guardrails —
  [iteration 2](iteration-2-plan.md).
- **Dated evidence:** [current state](current-state.md).
- **Workstream registry:** [workstreams](workstreams.md).
- **Removal inventory:** [deleting v1](v2-deletion-plan.md); **commands and app lifecycle:** [commands](commands.md), [apps](apps.md).
