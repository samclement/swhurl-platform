# Architecture

One k3s node, one Git repository, one Flux. Flux reconciles `clusters/home` and everything it references; nothing reaches the cluster any other way except the operator commands listed in [how changes reach the cluster](#how-changes-reach-the-cluster).

The [repository blueprint](repository-blueprint.html) is an **archival snapshot**, not current architecture or operator guidance. It maps commit `3221727` (15 October 2026), including retired commands and paths; use this page for the current system and [commands](commands.md) for supported entrypoints.

## Principles

- **Git is the deployment path.** Commit, push, reconcile. Scripts check and operate; manifests define state.
- **One owner per resource.** Flux owns each manifest and HelmRelease; helm-controller owns what a release renders; k3s owns packaged Traefik (this repo owns only its override).
- **Failures stay local.** A Flux unit is a reconciliation and deletion boundary, so each capability and each app instance gets its own and depends only on what it uses.
- **Secrets live beside their consumer**, SOPS-encrypted; non-secret cluster settings live in `platform-settings`.
- **Destruction is explicit.** Nothing deletes data implicitly; [lifecycle](operations.md#lifecycle) explains the guards.

## Concepts

| Concept | Means here | Lives in |
| --- | --- | --- |
| Host | The machine: disks, manual k3s install, dynamic DNS, router forwards | `host/` (including `host/dns.env`), [bootstrap](bootstrap.md) |
| Cluster composition | Which units run, their dependencies, sources and settings | `clusters/home/` |
| Foundation | Cluster primitives with no user-facing endpoint: namespaces, storage classes, cert-manager, issuers, Traefik settings | `infra/` |
| Shared service | A service with its own lifecycle that apps use or people visit: sign-in, observability, Reloader | `platform/` |
| App instance | One app in one environment, with its namespace, release, route, Secret and data | `v2-records/<app>/<env>/` (what it is) and `v2-apps/instances/<app>/<env>/` (what it compiles to) |
| Environment | Deployment settings and promotion policy (`staging`, `prod`); not a namespace or trust boundary by itself | Instance values |

App instances are separated by namespace, and each namespace carries a team label, a quota and a NetworkPolicy that admits Traefik or nobody to the app's pods ([teams and isolation](apps.md#teams-and-isolation)). A team is a label, not an access boundary: there is no per-team RBAC.

**Names.** A Flux unit is named `<area>-<component>` after its directory (`platform/oauth2-proxy` is `platform-oauth2-proxy`; an app instance `v2-records/<app>/<env>` is `app-<app>-<env>`), with one directory per unit. Namespaces are named by function (`ingress`, `observability`, `logging`, `platform-system`, `<app>-<env>`) and HelmReleases by product. `swhurl` names the project: the repository, its `GitRepository` source (`swhurl-platform`), the `swhurl-v2` command and the `platform.swhurl.com/*` label domain. `home` is the cluster (`clusters/home`), and `homelab.swhurl.com` is the parent DNS domain.

## How apps work together

Teams deploy apps that find and call each other, publish and receive events, keep their own data and can be followed end to end. Two rules keep that simple:

- **One contract.** An app says what it is, what its image needs and what it offers in [`swhurl.yaml`](apps.md#swhurlyaml); what the platform allows it (its grants: team, access, calls, subscriptions, alerts) is set here, at creation or with a `make app-*` command; and the platform generates the rest. Each capability is one field, one platform piece and one helper in the stack templates, the same in TypeScript and Kotlin.
- **One declaration, many effects.** What an app declares is the only thing written by hand; everything on the other side is derived from it by v2's one render and checked against it (`make check-apps`, which runs that render's `--check`), so the two cannot drift apart.

| Capability | `swhurl.yaml` says, or the platform grants | The platform derives | Built on |
| --- | --- | --- | --- |
| [Team and isolation](apps.md#teams-and-isolation) | `--team` (a grant) | Namespace label, quota, a NetworkPolicy admitting Traefik and declared callers; `swhurl.team` on telemetry | Kubernetes |
| [Calling another app](apps.md#calling-another-app) | `--calls orders` (a grant) | For a connected pair: the callee's address, a short-lived token only it accepts, the callee's allowed callers and network rule | Kubernetes DNS and service-account tokens |
| [Events](apps.md#events) | `events: {publish}` or `provides.eventsFile` (an offer); `--subscribe` (a grant) | A key, a publisher stream or connected subscription consumers, and a NATS user limited to that access | [NATS JetStream](services.md#nats) |
| [Data](apps.md#stacks-and-features) | `database: sqlite` | A retained volume, one writer, nightly backups | local-path storage |
| [Telemetry](apps.md#telemetry) | `telemetry: otlp` | The collector address; pod, namespace and team on every signal | OTel collectors, ClickStack |
| Finding what exists | nothing | The console's [Deployments](console.md#use-it) list and map, and each app page's Connect part: live observations with [Git intent](console.md#instance-changes) on the app page | The console |

```mermaid
flowchart LR
  user([Browser]) --> traefik[Traefik + sign-in]
  subgraph cluster[k3s]
    traefik --> reports["reports<br/>team insights"]
    reports -- "token for orders" --> orders["orders<br/>team payments · SQLite"]
    orders -- "orders.created" --> nats[(NATS)]
    nats --> notifier["notifier<br/>team payments · worker"]
  end
```

One request through that chain is one trace: `reports` and `orders` each name their caller (`caller.type`, `caller.id`), and `notifier` handles the event inside the same trace. `make live-test-team-scenario` (`swhurl-v2 team-scenario`) finds such a chain among the instances from their records and checks the newest trace ClickStack recorded through it. It is a proof of the contract on one node, not of capacity.

## Flux units

Arrows mean **must be Ready before**. The stack unit creates all the others; that ownership is separate from their dependencies.

A unit file is YAML, or JSON (a YAML subset, which the v2 compiler writes): `cluster-stack` applies whichever `clusters/home` lists, and `make check-repo` renders every unit Git defines, whatever holds it.

```mermaid
flowchart LR
  sources[cluster-sources] --> stack[cluster-stack]
  base[infra-base] --> cm[infra-cert-manager] --> issuers[infra-issuers]
  base --> auth[platform-oauth2-proxy]
  base --> ops[platform-clickstack-operators] --> clickstack[platform-clickstack]
  auth --> clickstack
  base --> otel[platform-otel]
  base --> reloader[platform-reloader]
  base --> backup[platform-backup]
  base --> webhook[platform-flux-webhook]
  base --> imageauto[platform-image-automation]
  base --> alerts[platform-alerts]
  base --> notify[platform-notify]
  base --> console[platform-console]
  auth --> console
  base --> nats[platform-nats] --> flags[platform-flags]
  base --> egress[platform-egress]
  traefik[infra-traefik]
  base --> app["app-APP-ENV (one per app instance)"]
  imageauto -. if staging .-> app
  auth -. if signed-in .-> app
  nats -. where NATS exists .-> app
  backup -. if SQLite .-> app
```

| Unit | Owns (path) | Waits for | Inputs |
| --- | --- | --- | --- |
| `cluster-sources` | Git and Helm sources, `platform-settings` (`clusters/home/flux-system/sources`) | — | Applied by `make flux-bootstrap` |
| `cluster-stack` | All unit definitions (`clusters/home`) | sources | Applied by `make flux-bootstrap` |
| `infra-base` | Shared namespaces, `local-path-retain` | — | |
| `infra-cert-manager` | cert-manager release and CRDs | infra-base | |
| `infra-issuers` | ClusterIssuers | cert-manager | |
| `infra-traefik` | k3s Traefik `HelmChartConfig` | — | |
| `platform-oauth2-proxy` | oauth2-proxy, its Secret, the sign-in middleware | infra-base | settings, SOPS |
| `platform-clickstack-operators` | MongoDB and ClickHouse operators and their CRDs (`platform/clickstack-operators`) | infra-base | |
| `platform-clickstack` | ClickStack release and its Secret | infra-base, clickstack-operators, oauth2-proxy (sign-in middleware) | settings, SOPS |
| `platform-otel` | Both collectors, the ingestion Secret | infra-base | SOPS |
| `platform-reloader` | Reloader (`platform/reloader`) | infra-base | |
| `platform-backup` | The backup jobs' upload-only key (`backup-writer`, in `flux-system` for app units to substitute and in `observability`) and the ClickStack MongoDB backup CronJob (`platform/backup`) | infra-base | SOPS |
| `platform-alerts` | The ntfy Provider and the infrastructure/source failure Alert, with their SOPS Secret (`platform/alerts`) | infra-base | SOPS |
| `platform-notify` | The [notify service](services.md#notify-service) with its RBAC, outbox ConfigMap and NetworkPolicy, one SOPS Secret per [notification channel](services.md#notification-channels) (`platform/notify/channels`) and the team routes v2 renders from `v2-records/teams.json` (`platform/notify`). Defined in its own file, `clusters/home/platform-notify.yaml` | infra-base | SOPS |
| `platform-image-automation` | The `github-dispatch` Provider and `image-dispatch` Alert that start the [v2 Deploy workflow](apps.md#deploy-a-new-image), and the dispatch token Secret (`platform/image-automation`); each app's `ImageRepository` and `ImagePolicy` belong to its staging unit | infra-base | SOPS |
| `platform-flux-webhook` | GitHub push `Receiver` and the app image `Receiver`, their token Secrets, the Ingress and HTTP-01 NetworkPolicy, all in `flux-system` (`platform/flux-webhook`) | infra-base | settings, SOPS |
| `platform-nats` | NATS JetStream and its stream controller, the generated user list and a NetworkPolicy, in `messaging` (`platform/nats`; [services](services.md#nats)) | infra-base | SOPS |
| `platform-egress` | The [egress proxy](services.md#egress-proxy) app instances reach outside the cluster through, its generated ports, configuration and NetworkPolicy, in `egress` (`platform/egress`) | infra-base | — |
| `platform-flags` | The two NATS key-value buckets of [feature flag](apps.md#feature-flags) overrides, `flags-staging` and `flags-prod`, in `messaging` (`platform/flags`) | platform-nats | — |
| `platform-console` | The web console, dashboard sync and [notification checker](services.md#alerts), dedicated RBAC, state and Secrets, and the console NetworkPolicy (`platform/console`) | infra-base, oauth2-proxy (sign-in middleware) | settings, SOPS |
| `app-<app>-<env>` | One app instance (`v2-records/<app>/<env>`) | infra-base; oauth2-proxy if signed-in; platform-image-automation if staging; platform-nats (its NATS key); platform-backup if it has a SQLite database | SOPS (its NATS key); the upload key substituted from `backup-writer` if it has a SQLite database |

Unit definitions: [`clusters/home/flux-system/kustomizations.yaml`](../clusters/home/flux-system/kustomizations.yaml) (roots), [`infra.yaml`](../clusters/home/infra.yaml), [`platform.yaml`](../clusters/home/platform.yaml), `clusters/home/app-*.json`. Issuers wait for cert-manager and apps never wait for ClickStack or OTel; these dependency rules require review, since the retired top-level Python suite no longer asserts them. `make check-repo` checks that the units table lists the shared units and their settings/SOPS inputs, and that each decrypting unit has an encrypted Secret in its path; it does not prove the dependency graph or the reverse decryption requirement. See [validation](contributing.md#validation) for the current checks and lost coverage.

**Waiting.** Every unit waits for its own resources to be healthy (`wait: true`) except `cluster-stack`, which applies the unit definitions and returns, so a slow or failing unit never holds back a new or changed definition. `make flux-reconcile` does the waiting: `swhurl-v2 flux-wait` polls until every unit is Ready at the fetched revision. A unit whose dependency is not Ready yet is retried after 5s (kustomize-controller `--requeue-dependency=5s`, set by `make flux-install`; the Flux default is 30s per `dependsOn` level).

**Deletion.** Every unit prunes what is removed from Git. Deleting a unit *object* differs: shared units use `deletionPolicy: Orphan` and leave their resources running unmanaged; app units keep the default and uninstall. Data is also protected by never-prune annotations (`observability`, persistent app namespaces), operator-created claims that Helm uninstall leaves behind, `Retain` volumes and backups.

**Suspension** stops a unit applying Git changes. The HelmReleases it created keep reconciling unless they are suspended too.

**Namespace ownership.** An instance's namespaced documents stay in the folder that creates its Namespace
(except its image-automation objects in `flux-system`). No platform unit document may name an instance
namespace; `make check-repo` checks explicit `metadata.namespace` against the compiled instance Namespaces.
A callee's `swhurl-auth` ConfigMap belongs beside its HelmRelease in
`v2-apps/instances/<app>/<env>/auth.json`, applied by its app unit. See the
[completed auth handoff and retained orphans](operations.md#auth-ownership-handoff).

**Moving a resource between units** without recreating it: `deletionPolicy: Orphan` protects resources when the old unit is deleted, not when it reconciles a changed path with `prune: true`. First prevent the old unit from reconciling during the handoff, then add the resource unchanged to the new unit, reconcile, and confirm its inventory, the live ownership labels and unchanged object UID before retiring the old owner. The [auth handoff](operations.md#auth-ownership-handoff) records these checks; suspension alone is not adoption. The capability split moved 22 resources this way with no recreation ([evidence](current-state.md#pr03-capability-split)). To rename a unit, replace it in one commit once the old one is `Orphan` and the new path renders byte-identically ([evidence](current-state.md#names-and-layout-cleanup-step-4)). A Git suspension lands as a new revision: a unit suspended before it is Ready stays not Ready, and its last-applied revision stops advancing. Check suspension explicitly rather than treating an old Ready condition as proof of a handoff.

## How changes reach the cluster

- **Flux substitution** consumes unescaped `${...}` in any manifest of a unit with `postBuild.substituteFrom`; escape literal references there as `$${...}` (`make check-repo` fails on an unresolved one). Units without substitution, such as `platform-otel` with its `${env:...}` collector references, need no escaping.
- **`flux reconcile` does not preempt** an in-flight `wait: true` reconciliation; new requests queue until its health checks finish or time out, and `lastAttemptedRevision` can look stale meanwhile.
- Root units in `clusters/home/flux-system/kustomizations.yaml` require `make flux-bootstrap`. Use `make flux-install` for controllers: plain `flux install` drops the repository patches. See [bootstrap](bootstrap.md#4-flux).

Almost every change is a commit on `main` that Flux applies. They differ in who writes the commit and whether anyone reviews it first:

| Change | Who writes it | Path to `main` | Reviewed before it deploys | Details |
| --- | --- | --- | --- | --- |
| Anything in the repo: manifests, app values, Secrets (SOPS), settings | You, by hand or with a `make` target that only edits files (for example `app-repo`, `team-add`, `console-image`; the full list is in [commands](commands.md); v2's records change with a `swhurl-v2 app …` operation, `promote` or `remove` instead) | Direct push | `make check` locally; CI runs after the push, it does not gate Flux | [README](../README.md#make-a-change), [commands](commands.md) |
| New app, promote, scale, access, connections, events, uninstall, teams and channels from the browser | The console (its GitHub token) | Pull request from a `console/*` branch | Validate; review follows the [console policy](console.md#review-and-merge) | [console](console.md#use-it) |
| Chart version bumps (platform charts and every app's app-template) | Renovate | Pull request | Yes: you merge | [chart updates](operations.md#chart-updates) |
| The console's own image pin | Validate's "Deploy the console" job (`github-actions[bot]`) | Direct push, after every check in that Validate run passed on the commit that changed the image's inputs, and `make check-repo check-apps` on the newest `main` with the pin | No | [deploy a new console](console.md#deploy-a-new-console) |
| A staging instance's image pin and what the image declares (its release and compiled files) | The [v2 Deploy workflow](../.github/workflows/deploy-v2.yml) (`github-actions[bot]`), started by Flux when an app's ImagePolicy picks a newer `<run>-<sha>` image, hourly, and by hand | Direct push, after `make check-v2` in the run | No; production still changes only through a promote | [deploy a new image](apps.md#deploy-a-new-image) |
| The rendered files of a commit that changed only [app inputs](apps.md#operate-an-instance) or [team/channel inputs](console.md#removals-teams-and-channels), including an input-only removal, such as a console pull request you merged on GitHub | The [Render workflow](../.github/workflows/render.yml) (`github-actions[bot]`), on every push to `main`; it does nothing when `main` is already rendered | Direct push, after v2's render, `make check-repo` and `make check-apps` in the run | The records were (Validate renders them before checking); the rendered files follow from them | [plan section 24](plan.md#records-only-prs-decision-b-operator-19-october-2026-stages-started-19-october-2026) |

Console Git changes have one owner for their branch grammar, commands, input paths and merge rules: `console/merge.ACTIONS`, used by the console's common scratch/preparation and REST publication path and by every newest-`main` gate attempt. Promotion has no separate publisher; its live readiness check belongs to the job after preparation, before any GitHub write, while direct CLI promotion remains guarded. [The console policy](console.md#how-a-pull-request-is-made) defines the shared encrypted-input and complete first-parent staging Release checks. Git readers return immutable evidence, including the expected hash from the existing renderer over complete public inputs (encrypted files contribute presence only); one [Progress model](console.md#stages-of-a-change) combines them with live observations for Activity, job and app pages, without turning failed reads into absence or completion.

Flux applies only rendered files: the records are in no Kustomization's resources, so between a records-only commit and its Render commit (about a minute) the cluster keeps what `main` rendered before. `main` has no branch protection: the console's code alone limits it to `console/*` branches. Because bots also push to `main`, run `git pull --rebase` before pushing. Render, Deploy and Validate's console image pin push the same way ([`host/push-main.sh`](../host/push-main.sh)): a fresh worktree of the newest `main`, their change, `make check-repo check-apps` (Deploy: `make check-v2`), one commit and a push that is never forced; a push lost to another writer starts again on the newer `main`, and a refusal or failed check pushes nothing.

**From commit to running pods.** The same chain runs for every change on `main`; this is an app's image update:

```mermaid
sequenceDiagram
  participant Git as GitHub (main)
  participant NC as notification-controller<br/>(Receiver github)
  participant SC as source-controller<br/>(GitRepository swhurl-platform)
  participant KC as kustomize-controller<br/>(unit app-demo-shop-staging)
  participant HC as helm-controller<br/>(HelmRelease demo-shop)
  participant K as Deployment demo-shop
  Git->>NC: push webhook, signed with the shared token
  NC->>SC: request a reconcile (main only)
  SC->>Git: fetch main, store the new revision
  SC-->>KC: new revision available (watch)
  KC->>HC: server-side apply the changed HelmRelease values
  HC->>K: helm upgrade: new image tag and digest
  K->>K: rolling update: the old pod stops once the new one is Ready
```

About 2 seconds from push to fetch ([push webhook](services.md#push-webhook)); without the webhook, the `GitRepository` polls every minute. Every unit then reconciles against the new revision; a unit with `dependsOn` is retried every 5 seconds until its dependencies have applied it (kustomize-controller `--requeue-dependency=5s`, [Waiting](#flux-units)). Units whose files did not change find nothing to apply. The rollout itself takes as long as the new pod needs to become Ready.

**Making Flux act now.** All of these fetch Git first; they differ in what they wait for:

| Trigger | Waits for |
| --- | --- |
| Push webhook (automatic) | Nothing: it only starts the chain above |
| `make flux-reconcile` | Every unit Ready at the new revision; stops at the first unit that fails there |
| `make reconcile UNIT=<name>`, `make app-reconcile APP= ENV=`, the console's **Reconcile** | That one unit |

**Outside Git.** A few changes cannot be a commit Flux applies, so they are operator commands that write to the cluster directly:

| Command | Why it is not a commit |
| --- | --- |
| `make flux-bootstrap` | Applies the root units and sources that tell Flux what to reconcile; Flux does not reconcile itself |
| `make flux-install` | Installs Flux's controllers, including the image reflector, which picks each staging image, and deletes a component the cluster no longer runs (the version, components and patches are in Git; the upstream manifests are rendered at install time) |
| `make suspend`, `make resume`, the console's **Suspend**/**Resume** | Stop or restart Flux applying Git for one unit or release ([lifecycle](operations.md#lifecycle)) |
| `make destroy-data` | Deletes a volume and its data, which Flux never does ([lifecycle](operations.md#lifecycle)) |
| `make clickstack-bootstrap` | Writes the admin account and team key into ClickStack's database, which has no setting for them ([services](services.md#clickstack-and-otel)) |
| The `console-dashboards` CronJob, and `make clickstack-dashboards` by hand | Create/repair the two reserved platform webhooks, then app dashboards and alerts through one authenticated HyperDX API client; HyperDX keeps these objects in MongoDB, not in files Flux could apply ([apps](apps.md#dashboards)) |
| `make host-dns`, `make host-heartbeat` | systemd units on the host, not in the cluster ([commands](commands.md#host)) |

## C4 views

Mermaid diagrams, rendered by GitHub; edit them here ([conventions](contributing.md#diagrams)).

### Context

```mermaid
flowchart TB
  operator([Platform operator])
  user([App user])
  github[GitHub repository<br/>swhurl-platform]
  route53[Route53 DNS]
  google[Google OIDC]
  le["Let's Encrypt (ACME)"]
  ntfy[ntfy push notifications]
  platform[[Swhurl platform<br/>k3s + Flux + shared services]]

  operator -- commit manifests --> github
  operator -- make targets --> platform
  github -- Flux pulls --> platform
  user -- resolve host --> route53
  route53 -- node address --> platform
  user -- HTTPS --> platform
  platform -- sign-in --> google
  platform -- certificates --> le
```

### Containers

```mermaid
flowchart TB
  user([Browser])
  git[GitRepository swhurl-platform]
  google[Google OIDC]
  le["Let's Encrypt (ACME)"]
  ntfy[ntfy push notifications]

  subgraph cluster[k3s cluster]
    subgraph edge[Edge]
      traefik[Traefik<br/>kube-system]
      oauth[oauth2-proxy-shared<br/>ingress]
      cm[cert-manager<br/>cert-manager]
    end
    subgraph telemetry[Telemetry]
      otelds[OTel DaemonSet + cluster collector<br/>logging]
      kubelet[kubelet<br/>node]
      csotel[ClickStack collector<br/>observability]
      cs[ClickStack UI, ClickHouse, MongoDB<br/>observability]
    end
    flux[Flux controllers<br/>flux-system, applies everything here]
    reloader[Reloader<br/>platform-system]
    console[Console<br/>console: reads; patches Flux units]
    notifications[Lifecycle and health checker<br/>console, own ConfigMap state]
    notify[Notify service<br/>notify]
    nats[(NATS JetStream<br/>messaging)]
    app[demo-orders, app-template<br/>demo-orders-staging, demo-orders-prod]
  end

  user -- HTTPS --> traefik
  traefik -- ForwardAuth --> oauth
  oauth -- OIDC --> google
  traefik -- route --> app
  traefik -- route --> console
  app -- events --> nats
  app -- team messages --> notify -- team channels --> ntfy
  notifications -- app messages --> notify
  console -- reads Flux, workloads --> flux
  flux -- release Events --> notifications
  app -- health and running image --> notifications
  notifications -- JSON publish --> ntfy
  notifications -- JSON logs --> otelds
  cm -- ACME HTTP-01 --> le
  cm -- TLS Secrets --> traefik
  app -- logs --> otelds
  otelds -- stats --> kubelet
  otelds -- OTLP --> csotel --> cs
  flux -- pulls manifests --> git
  reloader -. restart on Secret change .-> oauth & otelds
```

### Console code

The console container runs `swhurl-v2 console`, built from three v2 packages in its [development layers](iteration-2-plan.md#4-development-layers-and-adapters):

| Package | Layer | Owns |
| --- | --- | --- |
| `cmd/swhurl-v2` | 3, the command | HTTP handlers, templates, and wiring the adapters and the clock |
| `console` | 2, the console's use cases | Its flows, the changes it opens, the jobs that run them and their records, and assembling each page from what it read |
| `pages` | 0, pure | The view models and wording the pages show, computed from values it is given |

Only `console` and `cmd/swhurl-v2` import `pages`, so a view model never becomes another capability's type: a type another capability needs lives with the capability that owns its meaning, as connectivity's offered documents do. `make check-v2` enforces it (rule `layers`).

### Request path to a signed-in app

```mermaid
flowchart LR
  browser([Browser]) -- HTTPS --> router[Traefik router]
  router --> mw[oauth-auth-shared middleware]
  mw -- ForwardAuth --> proxy[oauth2-proxy-shared]
  proxy -- OIDC login --> google[Google]
  router -- host --> ingress[demo-shop Ingress] --> svc[demo-shop Service] --> pod[demo-shop Deployment<br/>non-root, :8080]
  cm[cert-manager] -- ACME --> le["Let's Encrypt"]
  cm -- demo-shop-tls --> ingress
```

App creation through the commands and console deploys staging. Production is created through [promotion](apps.md#promote-to-production); later promotions update its image and what moves with it. A console promotion runs `promote` and then `records render`, so its pull request carries production's records and the files rendered from them; you merge it on GitHub, and the Render workflow finds `main` already rendered ([console](console.md#promotions)). Each environment retains its own Flux unit, settings, storage and credentials. Custom deployments remain reviewed Git edits.
