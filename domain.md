# The Swhurl domain

`demo-orders/staging` needs to call another app. Which repository should change? The orders code decides **when** to call. The platform records **whether** the caller may reach the callee. The callee must allow it too. First promotion copies staging’s connection grants: review them against the production callee before merging. Later promotions preserve production’s own grants.

This is the vocabulary for that distinction throughout the code, console and [user journeys](docs/journeys.md). For why the boundaries exist, see [decisions](decisions.md).

## Apps and instances

A team builds an app from a supported template. A **team** identifies ownership and can be named in a grant; it is not an isolated tenant. A **stack** supplies the implementation language and template. The app type answers a different question: what should the template build?

```mermaid
flowchart TD
  A[App: demo-orders] --> S[Instance: demo-orders/staging]
  A --> P[Instance: demo-orders/prod]
  S --> R[Selected release]
  S --> SS[Staging settings]
  P --> PR[Selected release]
  P --> PS[Production settings]
  R -. promotion .-> PR
```

| Term | Meaning | Avoid |
| --- | --- | --- |
| **App** | What a team deploys: one repository, one image, one name (`demo-orders`). The name is a DNS label of at most 40 characters ([apps](docs/apps.md)). | service (kept for what the platform provides), project |
| **Environment** | Where an app runs: `staging` or `prod`. In code, `env`. | stage, tier |
| **Instance** | One app in one environment (`demo-orders/staging`). Everything about it is named from that pair: the namespace `<app>-<env>`, the Flux unit `app-<app>-<env>` in `clusters/home/app-<app>-<env>.json`, its records in `v2-records/<app>/<env>/` and the manifests they compile to in `v2-apps/instances/<app>/<env>/`. v2 derives every one of these names from the pair ([apps](docs/apps.md)). Each runs as one Kubernetes Deployment, so the console's list of them is **Deployments**; in prose, say instance. | release, target |
| **App type** | What a team is building, chosen when an app is created: web app, API or worker. It sets every answer of the stack's template (`kind`, `database`, `api`, `events`, `flags`) and the access staging starts with; it is not recorded on the app afterwards. `types` in [`v2/contract/stacks.json`](v2/contract/stacks.json) is the one list ([apps](docs/apps.md#app-types)). `kind` is the template's and `swhurl.yaml`'s own word: web or worker, what runs. | template, preset, flavour |

## Declarations and grants

Ask who is authorised to change a fact. The app repository owns the first three kinds of declared fact below. The platform repository alone owns grants. An app can ask for storage without deciding which other apps can read its API.

| Term | Meaning | Avoid |
| --- | --- | --- |
| **Declaration** | An app's `swhurl.yaml`, in its own repository: its **identity**, its **needs** and its **offers**. A grant field there is refused, naming the command that sets it. Supported fields are read again for new images (`kind` is checked, never changed); a removed field clears its value or restores its documented default, subject to data and dependency guards. Publications come only from the AsyncAPI document named by `provides.eventsFile`. `swhurl-v2 image-declaration` writes it and `swhurl-v2 declaration` is its reader, naming each field's kind ([apps](docs/apps.md#swhurlyaml)). | manifest (kept for Kubernetes files), app config |
| **Identity** (of an app) | What the app is: `version`, `stack` and `kind` in its `swhurl.yaml` (its name is the repository's). A change in the app's repository does not change the instance. Who a request comes from (a signed-in person or a calling app) is a request's identity, not an app's. | |
| **Need** | What an app's image needs to run, declared in its `swhurl.yaml` beside the code that needs it: `port`, `healthPath`, `uid`, `telemetry`, `resources` (the image's minimum), `database`, `databaseSize` and `secrets` (names only). | requirement, capability (for a single field) |
| **Offer** | What an app gives other apps, declared in its `swhurl.yaml` and read with each image: its API description and events (`provides`, including AsyncAPI send operations) and its feature flags (`flags`) ([what an app offers](docs/apps.md#what-an-app-offers)). | provides (except as the field's name), contract |
| **Grant** | What the platform allows an app: its team, who can reach it (`exposure`), its alerts, the hosts it may reach outside the cluster (`egress`, one environment's list, through the proxy), the apps it calls, the apps allowed to call it (`allows`: an app or `team:<team>`, recorded by the callee; a call connects only when the callee allows it) and the events it may receive. It lives only in this repository and changes through a `make app-*` command, a `swhurl-v2 app …` operation or the console, so a push to the app's repository cannot widen it. | permission, declaration |

## Releases and settings

A **release** identifies the artifact and the facts that accompany it, including its runtime requirements, source information and published documents. An instance **selects** a release. The image digest identifies the artifact; the revision of the platform repository identifies a set of desired changes, potentially for many apps.

**Settings** are the choices that stay with the destination instance. Promotion selects staging's release for production without rebuilding it. First promotion creates the production instance under the [promotion rules](docs/apps.md#promote-to-production); later promotions keep its settings.

| Term | Meaning | Avoid |
| --- | --- | --- |
| **Per-environment setting** | A choice or allocation owned by one environment's instance record (`v2-records/<app>/<env>/instance.json`), independent of the other environments. A later promotion takes staging's Release while keeping production's Settings ([app policy](docs/apps.md#the-app-policy)). | override, VARIES |

For example, suppose an existing production instance uses a different external API host:

| Fact | Staging | Production before | Production after promotion |
| --- | --- | --- | --- |
| Selected artifact | Image B | Image A | Image B |
| Offered API document | B's document | A's document | B's document |
| Granted outside host | `sandbox.example.org` | `api.example.org` | `api.example.org` |

The last row is permission to contact a host. It does not tell the app which endpoint to use. A release that needs new access requires a separate grant in the destination environment.

## Connections

- **Calls:** the caller names the callee in `calls`; the callee names an app or team in `allows`. Both halves must agree in the same environment. A route alone is not authorisation. See [calling another app](docs/apps.md#calling-another-app).
- **Events:** a publisher offers an event; a subscriber needs a subscription grant. Publishing an event does not choose its recipients. See [events](docs/apps.md#events).
- **Egress:** an instance's grant names outside hosts it may reach through the proxy. The profile supplies the backup host for a database instance. See [outside access](docs/apps.md#reaching-outside-the-cluster).

## From intent to observation

```mermaid
flowchart LR
  A[App image and declaration] --> D[Deploy]
  D --> R[Platform records]
  G[Operator choices] --> R
  R --> C[Compile and render]
  P[Platform profile] --> C
  C --> M[Resources in Git]
  M --> F[Flux]
  F --> K[Cluster]
  K --> O[Observed facts]
  O --> V[Verdicts]
  V --> U[Console and CLI]
```

A **record** holds desired facts. Compare the [release](v2-records/demo-orders/staging/release.json) with the [instance](v2-records/demo-orders/staging/instance.json) that selects it. The **profile** supplies platform-wide inputs. An **allocation** assigns something the instance needs, such as a proxy port. A **rendered resource** expresses the result for the infrastructure. Editing a generated proxy rule does not change the grant that produced it.

| Term | Meaning | Avoid |
| --- | --- | --- |
| **Unit** | One Flux `Kustomization` in `flux-system`: what Flux applies and reports on as a whole. An instance has exactly one; the platform's own are listed in [architecture](docs/architecture.md#flux-units). | layer, component |
| **State** | An instance's one live verdict: Healthy, Updating, Failing, Suspended, Stopped or Unknown, with the reason. `swhurl-v2 status` judges it from the facts it reads off the cluster, for the console, `make app-status` and the promotion gate ([console](docs/console.md#use-it)). | status (kept for the facts), health (kept for what the notification checker decides to tell someone) |
| **Notice** | One message for a person: a title, a message, normal or high priority and a link. The checker, the notify service and the host heartbeat all build one and hand it to a sender; [`notify.Publication`](v2/notifications/rules/notify/outbox.go) is the one place that says how it is written for ntfy ([services](docs/services.md#notification-expectations)). | notification (kept for what arrives on a phone), alert (a ClickStack or Flux rule that fires) |

A **fact** is an observation, such as the revision Flux last applied. A **verdict** interprets facts for a particular question. After a rollback the route can serve traffic while the requested deployment has failed. A failed read is not evidence that an instance was removed.

## Lifecycle and ownership

| Question | Capability that owns the answer |
| --- | --- |
| Which instances exist, what do they select and what is their state? | Apps |
| Which release can move to production, and did it land? | Delivery |
| Which allocations and resources realise the records? | Provisioning |
| Which calls, subscriptions and outside destinations are permitted? | Connectivity |
| Which backup can be restored and how is recovery verified? | Recovery |
| What do operational checks tell the operator? | Health |
| Which incidents need a notice, for whom and when? | Notifications |
| How does a person inspect or request a change in the browser? | Console |

[Removing an instance](docs/apps.md#remove-an-app) retires its workload. Retained storage and backup archives have separate lifecycles. Removing the workload is neither a request to destroy the data nor proof that a backup can be restored.

For code ownership see the [capability map](docs/iteration-2-plan.md#capability-map). For actions see the [command reference](docs/commands.md):

| Term | Meaning | Avoid |
| --- | --- | --- |
| **Command** | One thing an operator runs, `make <target>`: its name, the make variables it takes, its help line, whether it takes `DRY_RUN=true` and what it touches. A `##` line at the top of the [Makefile](Makefile) states each once ([commands](docs/commands.md)). | task, script |
| **Check**, **verify**, **live test** | In a command's name: `check` and `check-*` never touch the cluster, `verify-*` only read it, `live-test-*` exercise real systems (check the target: lifecycle tests create temporary resources, `live-test-team-scenario` only reads). In the code, a *live check* is one entry of `make verify-platform` and `check-repo` *validates* the files in Git. | validate (as a command name), test (for a live check) |
