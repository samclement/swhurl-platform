# Services

The shared services every app can rely on. Each is its own Flux unit ([architecture](architecture.md#flux-units)); operating them is covered in [operations](operations.md).

| Service | Flux unit · path | Namespace | Host | Chart |
| --- | --- | --- | --- | --- |
| Namespaces, storage classes | `infra-base` · [`infra/base`](../infra/base) | — | — | — |
| cert-manager | `infra-cert-manager` · [`infra/cert-manager`](../infra/cert-manager) | `cert-manager` | — | cert-manager |
| ClusterIssuers | `infra-issuers` · [`infra/issuers`](../infra/issuers) | — | — | plain manifests |
| Traefik settings | `infra-traefik` · [`infra/traefik`](../infra/traefik) | `kube-system` | — | k3s packaged (chart 38, Traefik 3.6) |
| Sign-in (oauth2-proxy) | `platform-oauth2-proxy` · [`platform/oauth2-proxy`](../platform/oauth2-proxy) | `ingress` | `oauth.` | oauth2-proxy |
| ClickStack operators | `platform-clickstack-operators` · [`platform/clickstack-operators`](../platform/clickstack-operators) | `observability` | — | clickstack-operators (MongoDB and ClickHouse operators and CRDs) |
| ClickStack | `platform-clickstack` · [`platform/clickstack`](../platform/clickstack) | `observability` | `clickstack.` | clickstack |
| OTel collectors | `platform-otel` · [`platform/otel`](../platform/otel) | `logging` | — | opentelemetry-collector |
| Reloader | `platform-reloader` · [`platform/reloader`](../platform/reloader) | `platform-system` | — | reloader |
| [NATS](#nats) | `platform-nats` · [`platform/nats`](../platform/nats) | `messaging` | — | nats, nack |
| [Console](console.md) | `platform-console` · [`platform/console`](../platform/console) | `console` | `console.` | app-template, image from this repo |
| [Image automation](apps.md#deploy-a-new-image) | `platform-image-automation` · [`platform/image-automation`](../platform/image-automation) | `flux-system` | — | Flux's image reflector (from `make flux-install`) and a `githubdispatch` Provider |
| [Alerts](#alerts) | `platform-alerts` · [`platform/alerts`](../platform/alerts) | `flux-system` | — | The Flux notification Provider and Alert, to ntfy.sh |
| [Notify service](#notify-service) and [notification channels](#notification-channels) | `platform-notify` · [`platform/notify`](../platform/notify) | `notify` | — | app-template, the console's image; channel Secrets and the generated routes as plain manifests |
| [Push webhook](#push-webhook) and [image webhook](#image-webhook) | `platform-flux-webhook` · [`platform/flux-webhook`](../platform/flux-webhook) | `flux-system` | `flux-webhook.` | plain manifests (two Flux `Receiver`s) |

Hosts are under `BASE_DOMAIN` (`homelab.swhurl.com`). Chart versions are pinned in each HelmRelease and updated by Renovate ([chart updates](operations.md#chart-updates)).

## Settings

| Setting | Where | Used by |
| --- | --- | --- |
| `CERT_ISSUER` | [`platform-settings`](../clusters/home/flux-system/sources/configmap-platform-settings.yaml) | Platform ingresses (sign-in, ClickStack) via Flux substitution; change with `make platform-certs-*` |
| `BASE_DOMAIN` | same | Parent of every platform host (`oauth.`, `clickstack.`) and of the sign-in cookie and redirect allowlist; v2 reads the settings for repository checks. There is no longer a regression test refusing literal platform hostnames |
| `DYNAMIC_DNS_RECORDS` | [`host/dns.env`](../host/dns.env) | Host DNS updater only, never the cluster |

`CERT_ISSUER` switches only the platform's own certificates (sign-in, ClickStack); each app names its issuer in its own HelmRelease. App hosts are written literally by v2's compiler. Two things stay literal on purpose: the Let's Encrypt account email (`ops@homelab.swhurl.com`, a mailbox rather than a host) and the approved sign-in addresses. A unit substitutes settings only if its manifests use them (the OTel unit also substitutes, to unescape `$${...}`); the former top-level regression test for both directions is retired.

Changing `BASE_DOMAIN` moves every platform host and the cookie: it needs DNS records, new certificates, a new Google redirect URI, re-generated app hosts, and everyone signs in again.

## Sign-in

- **oauth2-proxy ForwardAuth** needs `upstream=static://202`, `skip-provider-button=true` and the middleware pointing at `http://oauth2-proxy-shared.ingress.svc.cluster.local/` (not `/oauth2/auth`) so unauthenticated browsers get a followable 302. `set-xauthrequest: true` makes it return `X-Auth-Request-Email`, which the console needs (a test with a hand-set header cannot show it is missing; only a real signed-in request can). `email_domains = []` must stay in `config.configFile` or the chart's `*` default admits any Google account. Switching to GitHub: `provider: github`, drop `oidc-issuer-url`, keep the callback URL.

oauth2-proxy signs users in with Google (OIDC) and serves the Traefik middleware `ingress-oauth-auth-shared@kubernetescrd`. Any Ingress that references it requires sign-in; apps get it with `--exposure authenticated-web`.

- **Who may sign in:** only the addresses in `authenticatedEmailsFile.restricted_access` in [`platform/oauth2-proxy/helmrelease.yaml`](../platform/oauth2-proxy/helmrelease.yaml) (currently `sam@swhurl.com`). The chart's default "any domain" is overridden with `email_domains = []`; the former top-level regression tests for these restrictions are retired. Add an address there and push.
- **Cookie scope:** the session cookie covers `.homelab.swhurl.com`, so every host under it receives it. Put public or untrusted apps on a different parent domain.
- **HTTPS only:** cookies are `Secure`, so sign-in fails with 403 over plain HTTP. Traefik redirects all HTTP to HTTPS.
- **Secret** `ingress/oauth2-proxy-shared-secret`: `client-id`, `client-secret` (from the Google OAuth client, which must allow `https://oauth.<BASE_DOMAIN>/oauth2/callback`) and `cookie-secret` (random, for example `openssl rand -base64 32`). Reloader restarts oauth2-proxy when it changes.
- **How ForwardAuth works:** oauth2-proxy runs with `upstream=static://202`, and the middleware ([`middleware.yaml`](../platform/oauth2-proxy/middleware.yaml)) calls its root `/` rather than `/oauth2/auth`, so an unauthenticated browser gets a redirect it can follow. The callback is `https://oauth.<BASE_DOMAIN>/oauth2/callback`. The return URL after sign-in comes from `X-Forwarded-*` headers: Traefik's entrypoints drop client-supplied ones, and oauth2-proxy accepts them only from the k3s pod CIDR `10.42.0.0/16` (`trusted-proxy-ip`), where Traefik runs; any pod can still set them, since pods are not a trust boundary here ([limits](apps.md#limits)). If the pod CIDR changes, sign-in returns users to the wrong URL. Sign-in uses PKCE (`S256`).
- ClickStack uses its own login, not this middleware.

## ClickStack and OTel

- **ClickStack:** `hyperdx.config` changes do not restart the app or the ClickStack collector, which reads the same ConfigMap as its environment (no checksum; Reloader does not watch `observability`): bump both `platform.swhurl.com/config-revision` pod annotations with them. Cold image pulls can exceed Helm's default wait (the HelmRelease sets `spec.timeout`). HyperDX registration stays open until a team exists and the team's ingestion key is random: `make clickstack-bootstrap` sets both from SOPS; the UI can rotate the key away from Git. Chart 3.x ignores `hyperdx.frontendUrl` (use `hyperdx.config.FRONTEND_URL`). ClickHouse renames a system log table to `<name>_N` when its definition changes. On ClickHouse 25.7 `system.query_log` has no `query_parameters`: match `query_id` against `clickstack-app` logs; `BAD_QUERY_PARAMETER (457)` with `nan` shows there as `param_HYPERDX_PARAM_*=nan`.
- **ClickHouse load** swings about 3x from hour to hour (merge time cycles over 3 to 4 hours), and cutting rows does not cut merge CPU: judge a change over a day against a baseline, not one window.
- **OTel node metrics** on k3s use host networking and the kubelet at `127.0.0.1:10250`.

ClickStack stores logs, metrics and traces: the HyperDX app (UI and API), ClickStack's own OTel collector, MongoDB (team, users, sources) and ClickHouse (telemetry). MongoDB and ClickHouse are run by operators that `platform-clickstack-operators` installs first (MongoDB Community operator; ClickHouse operator with a Keeper). Two OTel collectors in `logging`, a per-node DaemonSet and a cluster Deployment, send node and cluster telemetry to ClickStack's collector (`clickstack-otel-collector.observability:4318`). The DaemonSet also accepts OTLP logs, metrics and traces from apps on the node IP (host networking, ports 4317 and 4318) and forwards them with the same key; apps send no key of their own ([apps](apps.md#telemetry)). A v2-owned app reaches it through the address block the profile states (`telemetry.nodeCIDR`) admitted by its own policy; a v1 app's policy states `Ingress` only. It normalizes logs ([formats](#structured-logs)), attaches their trace context, and drops the spans of Kubernetes probe requests (`filter/kube-probes`, user agent `kube-probe/…`). The cluster Deployment's OTLP Service is the chart default and forwards nothing that apps send.

**At the edge.** Traefik writes one JSON access line per request (`logs.access.enabled` in [`infra/traefik/helmchartconfig.yaml`](../infra/traefik/helmchartconfig.yaml)) and sends one OTLP span per request, at a 100% sample rate, to the node collector. Both reach it on the node's own address, as an app's telemetry does: `--tracing.otlp.http.endpoint=http://$(HOST_IP):4318`, with `HOST_IP` taken from the pod's `status.hostIP`, so no address is written in Git. The endpoint carries **no path**: Traefik appends `/v1/traces`, the one path the collector's OTLP/HTTP receiver answers. Traefik's documented default, `/v1/tracing`, is answered `404` and the spans are lost with no error in Traefik's log, so a trace that never arrives is checked at the collector first. Traefik's span is the parent of an app's own span; an app's web tiles filter on its namespace, so they do not count Traefik's spans twice. A request Traefik answers itself — a redirect, a 404, a rejected sign-in — has a Traefik span and access line and no app span. Traefik's Prometheus and OTLP metrics stay off until a metrics scrape has a keep-list and a day's cost ([platform telemetry](platform-telemetry-status.md)).

**The console's own traces and metrics.** With `OTEL_EXPORTER_OTLP_ENDPOINT` set (its HelmRelease sets
`http://$(HOST_IP):4318`, as an app's), the console sends OTLP/HTTP JSON from v2's standard library, with no SDK:
spans every 5 s and metrics every 30 s, both once more when the pod stops; at most 2,048 spans wait, past which
they are dropped and counted in a `WARN` line, and an export that fails is not retried (one line when exports start
failing, one when they recover). Without the variable it sends nothing. Each request but a probe or an asset is a
server span named by method and route pattern (`GET /apps/{app}/{env}`), a child of Traefik's span through the
`traceparent` header Traefik sends, so the edge and the console are one trace; its children are each cluster read
(`kube.*`), each read of the pinned tree (`source.Tree`, `source.Files`, `source.Revision`) with the GitHub calls
inside them (`github.*`), and the template's render. A span names what was read — a kind, namespace and object, a
repository and path, a revision, a template — never a token, a query or what came back; a 5xx or a failed read is
an error status with the adapter's short error. A read made outside a request (a job's own work) makes no span; a
job that ended is one span of its own (`job <action>`, with its target, id and state). The metrics, cumulative from
the pod's start, are `console.requests` and `http.server.request.duration` (seconds) by method, route and status,
and `console.jobs` and `console.job.duration` by action and state. In HyperDX, the request's log line opens its
trace (`trace_id` and `span_id` below).

**Platform dashboards.** The same `console-dashboards` job keeps one dashboard per platform service, named
`Platform: <service>` and tagged `swhurl-platform`, from a fixed catalogue in
[`v2/dashboards/platform.go`](../v2/dashboards/platform.go): the console and its two jobs, notify, Traefik,
oauth2-proxy, Flux, cert-manager, NATS, Reloader, the egress proxy, the backup jobs and HyperDX. The two families
never cross: this pass reads, updates and deletes only `Platform:` dashboards, and the app pass only `App:` ones. A
service behind the ingress counts Traefik's spans filtered by its request host, so it needs no OpenTelemetry SDK of
its own; a service with no spans but its own request lines (notify) charts those, and the console's own jobs are
charted from the line each start and end writes, a start not counted as a run; a service that reports only logs gets
log tiles; a scheduled job counts the one log line that marks each
completed run (the backup's `Published …`, the console jobs' pass-completed lines) and its error lines, because a
failed run writes no marker. It deletes only a tagged dashboard named `Platform: <x>` whose service the catalogue no
longer has, and an empty catalogue fails instead of deleting everything ([platform telemetry](platform-telemetry-status.md)).

### Structured logs

For example, `{"level":30,"msg":"request completed","req":{"method":"GET"},"status":200}` becomes body `request completed`, severity INFO, and searchable `LogAttributes.req.method` and `LogAttributes.status`. The node collector parses after container framing and partial-line reassembly; ClickStack receives normalized OTLP, without a second platform parser at ingestion. Existing rows keep their original format.

| Source | Handling |
| --- | --- |
| Apps, Flux, MongoDB, MongoDB operator, cert-manager, Traefik, Reloader, console, OTel collectors; any JSON object | `msg`/`message` becomes the body; other fields become attributes. HyperDX's `[API]`, `[APP]` and `[ALERT-TASK]` JSON prefixes are accepted. |
| ClickHouse and Keeper | Timestamp, thread/query IDs, level, logger and message from their text prefix. |
| ClickHouse operator and platform collectors | Tab-separated logger output and its trailing JSON fields. |
| metrics-server and older cert-manager logs | Kubernetes klog prefix (level, caller, PID, message and quoted key/value fields). |
| oauth2-proxy | Request fields (method, path, status, client, user agent, sizes); a separate parser for application lines. |
| CoreDNS | Bracketed level and message. |
| Egress proxy (Squid) | An access line's `instance`, `granted`, `client`, `method`, `host`, `status`, `bytes` and `duration_ms`, with a one-line body (`instance method host status`); its own `cache_log` lines keep their timestamp and message. Both are INFO: a refusal is the `granted` field's business, not severity. |
| local-path provisioner; older Traefik and Reloader logs | Quoted logfmt fields. |
| Older console logs | Uvicorn access/application lines and audit prefixes. |
| Host timers | Existing filename-to-service mapping and `[OK]`/`[WARN]`/`[BAD]`/`[ERROR]` prefixes. |
| Kubernetes events | Message or note becomes body, Warning becomes WARN and Normal becomes INFO; event metadata uses `k8s.event.*` attributes. |
| Helpers, shell output, MongoDB agent, unmatched or malformed lines | Body passes unchanged; `log.parser=plain` explicitly identifies the fallback. No severity is guessed from words in the message. |

`LogAttributes.log.parser` identifies the matched format. Explicit string levels, Pino numeric levels and MongoDB's `s` field become OTel severity. Valid trace/span IDs at the top level or under `mdc` populate the record so a trace opens its logs. Existing OTLP severity, timestamps, attributes, resource identity and trace context take precedence. Source timestamps fill missing record timestamps; container timestamps remain authoritative.

cert-manager's three components, Traefik's existing log streams, Reloader, the platform collectors and console emit native JSON. cert-manager's klog JSON uses `v` for informational records and `err` for error records; the source-specific mapping handles these without guessing from message text. The console and notify write one JSON line per request and the console one per job state change, each in the console's shape: `event`, `method`, the route **pattern** (`GET /apps/{app}/{env}`, or `unmatched`), `status` and `duration_ms` for a request, with its trace's `trace_id` and `span_id` when the console sends traces; `event`, `action`, `target`, `state`, `job` and, once it ended, `duration_ms` for a job, whose message is the `[AUDIT]` or `[ERROR]` audit line with its identity and link. The path, query, headers and body are never written, so a token or a form value cannot reach the log; probes (`/healthz`) and assets (`/static/`) write no request line; and a 5xx request, a failed job and an interrupted job are ERROR lines. A flag change keeps its plain `[AUDIT]` line ([console](console.md#how-it-is-protected)). Verbosity and access-log enablement stay at their existing settings.

HyperDX also sends already structured native OTLP logs directly to ClickStack, alongside its stdout stream. Those retain their SDK attributes and trace context; the [log coverage query](../platform/clickstack/log-coverage.sql) identifies scope `node-logger` as `native-otlp`, without claiming they passed through a node parser. Missing SDK severity remains unspecified. Native map-valued OTLP bodies passing through the node collector remain structured maps.

Nested objects flatten to dotted attribute names, arrays remain JSON strings, and objects below four map levels remain JSON strings. The collector's `ottl.functions.enableLambda` gate enables the bounded array-preserving mapping; `make check-otel` uses that same gate and runs synthetic fixtures through the actual deployed collector version, including CRI partial lines and Docker framing. This catches changed parser behaviour during collector upgrades.

When the body changes, `LogAttributes.log.record.original` retains the complete original line (additional storage, under the same retention). A JSON object without a message retains its JSON body and still exposes its fields. Malformed input never drops the record. Parsers are scoped to the source workload for non-JSON formats.

**Deliberately not collected.** ClickStack's own pods are the noisiest log source, nearly all of it health-probe and connection chatter nobody reads. The node collector's `filter/platform-noise` drops, after parsing: Keeper and ClickHouse operator lines below INFO (the Keeper logs every kube-probe at trace level, the operator each reconcile step at debug) and MongoDB's connection lifecycle (`Connection accepted`, `Connection ended`, `client metadata`, `Authentication succeeded`). Warnings and errors from those pods, a line whose severity could not be parsed, and every other pod's lines are kept. The pods' own container logs are untouched, so `kubectl -n observability logs <pod>` still shows everything; to look at the dropped lines in ClickStack, remove the filter from the logs pipeline in [`helmrelease-daemonset.yaml`](../platform/otel/helmrelease-daemonset.yaml). The fixtures in `tests/fixtures/logs.json` (`dropped: true` cases) prove each drop and each keep through the real collector (`make check-otel`).

**Volume.** HyperDX's own traces are sampled at 10% (`OTEL_TRACES_SAMPLER_ARG` in `hyperdx.config`). Host metrics are scraped every 30 s, kubelet metrics and cluster state every 60 s (`collection_interval` in the two OTel HelmReleases). ClickStack's scrape of ClickHouse's own metrics (about half of all metric rows) stays at 30 s: the chart's `global.otelCollector.customConfig` is merged below the remote configuration HyperDX pushes over OpAMP, which defines that receiver, so it has no effect there. These cut stored rows, not ClickHouse's CPU, which is dominated by merging many tiny inserts ([current state](current-state.md#steps-2-and-3-and-the-final-comparison)): every batch the ClickStack collector flushes becomes a part, and with only a few parts in a daily partition the merge selector rewrites the day's growing part every five or so new ones. The collector therefore flushes every 30 s (`HYPERDX_OTEL_BATCH_TIMEOUT` in `hyperdx.config`, which the collector reads as its environment; the chart's default is 5 s), so telemetry reaches HyperDX, and its alerts, up to 30 s late ([current state](current-state.md#clickhouse-merge-rewrites-2-november-2026)).

In ClickStack's Logs source, try `LogAttributes.log.parser:json`, or `ResourceAttributes.k8s.namespace.name:demo-orders-prod AND LogAttributes.method:GET`; open a result to see fields, its original line and any linked trace. The saved [log coverage query](../platform/clickstack/log-coverage.sql) reports counts of observed logs by namespace, pod, container, service and parser, with severity, trace and original-line coverage and the latest timestamp. It includes events and host timers observed in the window, labels logs without a known parser `unclassified`, and returns no bodies or arbitrary attribute values. The systemd/k3s journal is not collected.

Run with `!` from the repository root (read-only; change `--param_minutes=15` for a different window):

```bash
export KUBECONFIG="$HOME/.kube/config"
kubectl -n observability exec -i clickstack-clickhouse-clickhouse-0-0-0 -- \
  clickhouse-client --param_minutes=15 < platform/clickstack/log-coverage.sql
```

This is a diagnostic query, not a health gate. No rows means no logs were observed in that window; the query does not enumerate running containers or identify quiet ones. Use `make verify-platform` for platform health and `make check-otel` for the offline parser fixtures.

**Sign-in.** `https://clickstack.<BASE_DOMAIN>` sits behind Google sign-in, then HyperDX's own login. HyperDX has no setting for its first account: `make clickstack-bootstrap` registers `CLICKSTACK_ADMIN_EMAIL` with `CLICKSTACK_ADMIN_PASSWORD` while no team exists, and HyperDX closes registration once one does (`make verify-platform` checks that it is closed). Read the password with `sops -d --extract '["stringData"]["CLICKSTACK_ADMIN_PASSWORD"]' platform/clickstack/secret.sops.yaml`. Invite further users from the UI.

**Keys and passwords** live in [`platform/clickstack/secret.sops.yaml`](../platform/clickstack/secret.sops.yaml) (`observability/clickstack-runtime-inputs`, `stringData`):

| Value | Used by | Purpose |
| --- | --- | --- |
| `CLICKSTACK_INGESTION_KEY` | The team's `apiKey` in MongoDB (written by `make clickstack-bootstrap`); the app's own logs (`hyperdx.secrets.HYPERDX_API_KEY`); a copy in `logging/clickstack-ingestion-key` ([file](../platform/otel/secret.sops.yaml)) that the collectors send | The only key ClickStack's collector accepts. `make check-secrets` fails if the two SOPS copies differ; `make verify-platform` fails if the live copy differs from the team key. |
| `CLICKSTACK_ADMIN_EMAIL`, `CLICKSTACK_ADMIN_PASSWORD` | `make clickstack-bootstrap` | The first HyperDX account |
| `MONGODB_PASSWORD`, `CLICKHOUSE_PASSWORD`, `CLICKHOUSE_APP_PASSWORD` | The chart's `hyperdx.secrets.*`, through `valuesFrom` | Internal logins, replacing the chart's public defaults. A render test fails if any chart secret is not taken from SOPS. |

Personal API keys in the HyperDX UI belong to users (for HyperDX's external API; `make clickstack-dashboards` uses the admin's, [apps](apps.md#dashboards)) and have nothing to do with ingestion. Don't rotate the ingestion key in the UI: that moves the team away from Git and the collectors get HTTP 401. Rotate it in SOPS ([operations](operations.md#secrets)).

**Alert destinations.** The existing `console-dashboards` job runs every minute and owns exactly two reserved Generic webhooks in HyperDX: `ntfy: platform` and `swhurl notify`. `make clickstack-dashboards` runs the same reconciliation by hand; `DRY_RUN=true` previews without writing. Each run reads the live `console/notification-ntfy` platform topic and `notify/notify-alerts` shared secret, preflights both reserved names and the complete webhook listing, then creates missing definitions or repairs changed ones in place before app alerts. Duplicate reserved names, a reserved name with another service type, or a truncated listing fail without webhook writes. Existing IDs and unrelated webhooks are preserved. **UI edits to either owned webhook are repaired on the next minute's run**, including after a credential change, even with no apps. The job uses the existing console image, 50-second bound and `Forbid` concurrency; a run that has not succeeded within five minutes fails platform verification. It does not bootstrap accounts or enforce the ingestion key: [bootstrap](commands.md) stays explicit.

`ntfy: platform` sends JSON to the topic's ntfy server (`https://ntfy.sh/`) with the topic, ClickStack title and message, a link back to ClickStack, high priority when an alert fires and normal priority when it recovers. The topic and notify secret stay out of Git and command output; HyperDX stores them in webhook bodies in MongoDB, where users who can manage ClickStack webhooks can read them. Existing ClickStack backups cover those records. Reconciliation creates no platform alert rule and sends no test notification. To use the platform destination, open Search, enter a query, choose **Alerts** and select `ntfy: platform`. The existing Alerts page lists saved alert rules; an empty list is expected until one is saved. HyperDX does not send an alert from the destination alone.

**Known limitation:** the chart writes `MONGO_URI`, including the MongoDB password, into the `clickstack-config` ConfigMap, and the ClickHouse passwords into the `ClickHouseCluster` resource. Anyone who can read ConfigMaps or those resources in `observability` can read them.

**Retention and storage:** telemetry expires after 30 days (`HYPERDX_OTEL_EXPORTER_TABLES_TTL`), ClickHouse's own system logs after 7 days (set by the chart in `clickhouse.cluster.spec.settings.extraConfig`; our values give `metric_log` vertical merges, daily partitions and `ttl_only_drop_parts`, because a horizontal merge of its ~1,350 columns otherwise exceeds the memory limit and retries forever; the parts stay Compact, since forcing Wide ones makes every write allocate a buffer per column, and flush it and `asynchronous_metric_log` once a minute rather than every 7.5 s, because each flush is a part to merge. HyperDX's ClickHouse page charts read `metric_log`, so keep it); `make verify-platform` checks both. MongoDB's data volume uses `local-path-retain`, so it outlives its claim; ClickHouse and Keeper use `local-path`. Helm uninstall leaves the operators' claims in place; delete them with `make destroy-data`.

**Memory limits:** ClickHouse 8Gi (a 7.2 GiB accounting cap; the chart's 2Gi is below what it uses, and 4Gi killed `metric_log`'s merges at 3.6 GiB, with `mark_cache_size` capped at 2 GiB so the cache leaves that room to merges) and `mongod` 1Gi (the MongoDB operator's default 500M OOM-killed it); both set in the ClickStack HelmRelease. A limit reserves nothing: the requests stay 2Gi and 400M.

**Chart quirks:** `hyperdx.frontendUrl` is ignored; the URL is `hyperdx.config.FRONTEND_URL`. ClickStack's collector image ignores the subchart's `config`; customise it with `global.otelCollector.customConfig`.

The DaemonSet also reads the host timers' output, `/var/log/swhurl-platform/<unit>.log` through its read-only `/hostfs` mount: dynamic DNS arrives as service `aws-dns-updater` and the heartbeat as `swhurl-notification-heartbeat`, with `[ERROR]`/`[BAD]` lines at severity Error and `[WARN]` at Warn, which a HyperDX alert can match. Only lines written while the collector runs are read (`start_at: end`). Each unit rotates its own file before a run once it passes 5 MiB (to `<unit>.log.1`, replacing the previous one), so each keeps at most about 10 MiB; ClickStack holds the searchable 30 days. systemd itself rotates only the journal, and logrotate is not installed.

The collectors' `authorization` header reads `${env:CLICKSTACK_INGESTION_KEY}` as written: `platform-otel` does no Flux substitution, so nothing needs escaping.

## Reloader

Restarts a workload when a Secret it names changes, so rotations need no manual restart. It is opt-in (`secret.reloader.stakater.com/reload: "<secret>"` on the Deployment or DaemonSet) and scoped: it watches only the namespaces in [`platform/reloader/values.json`](../platform/reloader/values.json), with a Role in each and no cluster-wide Secret access. That file is v2's output (`make v2-render`, which the Render workflow runs): the platform's own namespaces are the profile's (`ingress`, `logging`, `console`), and an instance's is watched when it declares a Secret a change must restart it for — its broker key, or a Secret its release names — so a new broker key or a promotion needs no edit to any list. The Reloader HelmRelease merges the ConfigMap as values and keeps no list of its own; the Render workflow regenerates it, so a change reaches Reloader in the same committed tree. ConfigMaps are ignored. Current opt-ins: oauth2-proxy (`oauth2-proxy-shared-secret`), both OTel collectors (`clickstack-ingestion-key`) and the console (`console-github`). Reloader restarts by patching a pod-template annotation; a later Helm upgrade may drop it and roll the pods once more, which is harmless.

## NATS

- Helm replaces lists, so keep all of `authorization.users` in the generated `users.json`. Stream and consumer names cannot contain dots: use `<env>-<app>` and `<subscriber>_<event>`.
- **The Java NATS client reads `$JS.API.STREAM.INFO.<stream>` before binding to a consumer**; the JavaScript one does not. A subscriber's NATS user allows it. A permission a client needs shows only as `Permissions Violation` in the app's log: try a new stack's subscriber live. `nats.js` re-creates its ordered consumer after a reconnect on `$JS.API.CONSUMER.CREATE.KV_flags-<env>` with the filter in the body, so an app's user needs that nameless subject too, or its flag watch never returns after a NATS restart while the app keeps serving.

The event broker: apps publish events and subscribe to each other's ([events](apps.md#events)), and receive their [feature flag](apps.md#feature-flags) overrides. One NATS server with JetStream in `messaging`, reachable only inside the cluster at `nats://nats.messaging.svc.cluster.local:4222`, and the JetStream controller (NACK) beside it.

- **Staging and production share the server.** They are kept apart by name and permission: an event's subject is `<env>.<app>.<event>`, and a publishing app's user may publish under its own prefix (`<env>.<app>.>`), never another app's or environment's. Its helper validates event names and payloads against AsyncAPI; broker permissions are not per-event schema enforcement.
- **Who may do what** is [`users.json`](../platform/nats/users.json): one user per app instance (each may watch its own flag overrides — and, to re-create that watch after a reconnect, create a consumer on its own environment's flags stream — publish its events and receive its [connected subscriptions](apps.md#events)), one for the stream controller and one for the console (it writes flag overrides and touches no events). v2 owns it: `make v2-render` renders it from the records with `swhurl-v2 records render` (the profile's broker facts and every instance's key, publication and connected subscriptions), the Render workflow runs that step so a record change reaches the file, and `make check-v2` fails when the committed file is not what the records render ([v2 status](v2-status.md#where-it-stands)). v1 no longer writes it. A v2-owned instance's own side — the variables, the stream and consumers, the seed it reads — is rendered by `records compile`; its seed is the encrypted file the operator delivers, which v2 copies and never reads. It holds public keys and permissions only, so it is plain JSON in Git. Flux upgrades the release when it changes and NATS reloads without restarting. Do not edit it by hand.
- **Credentials.** Every client signs in with an nkey: a key pair whose public half is in `users.json` and whose seed is a Secret. An instance's seed is `v2-records/<app>/<env>/events.sops.yaml`, beside the record that states its public key, and the render copies it beside the manifests; `swhurl-v2 mint` creates a pair, and no render invents one. Neither is ever printed. The console's seed is [`platform/console/nats.sops.yaml`](../platform/console/nats.sops.yaml) and its public key `console-nkey.pub`. The controller's seed is [`secret-controller.sops.yaml`](../platform/nats/secret-controller.sops.yaml) and its public key `controller-nkey.pub`; it may use the JetStream API and nothing else. There is no admin login and no default account.
- **Streams and consumers** are manifests in each app instance (`events.yaml`), which the controller creates in NATS. It runs with `controlLoop`, so a stream changed or deleted by hand is put back while its resource remains managed. The chart's default permission to read every Secret in the cluster is removed.
- **Stopping publication is not deleting history.** App Streams set `spec.preventDelete: true`: when the last event is removed (or an app is removed), Flux may remove its Stream resource, but NACK leaves the broker stream and its messages. Existing age/size retention still expires messages; an empty broker stream remains, reserving its 64Mi, until explicit operator cleanup ([leftover event streams](operations.md#leftover-event-streams); `make verify-platform` names them). Reintroducing the same stream name manages it again, with whatever history remains. Before removing an existing last event, verify its live Stream already has `preventDelete: true`; adding that setting and removing the resource in the same rollout cannot protect an old unprotected stream. Deleting retained streams/messages is a separate, confirm-first operator action, not part of app deployment. Subscriptions still block removal of the event they use.
- **Flag overrides** are two key-value buckets, `flags-staging` and `flags-prod` (unit `platform-flags`), keys `<env>.<app>.<flag>`, five values of history each, 1Mi and 1KiB per value at most. An app's user may watch only its own keys; it cannot read another app's or write any. Not backed up: an app without its overrides uses its declared values.
- **What is kept.** Each publishing app has one stream, limited to seven days and 64Mi, oldest first out. The server may use 1Gi of a 2Gi `local-path` volume. Streams are **not backed up**: an event stream is not a system of record, and after a loss subscribers see only new events.
- **Replacing a key.** `swhurl-v2 mint --instance v2-records/<app>/<env>/instance.json --profile v2/profile.json --out . --rotate`, then `make -s v2-render`, which copies the new seed beside the manifests and rewrites the broker's user list; the record states the new public key, the app restarts on its annotation and signs in with the new seed. Rotation is one step, with no overlap: the old identity stops being accepted when the user list and the pod change, so there is a reconnect gap. For the controller or console, generate a NATS user NKey pair with [upstream NATS tooling](https://github.com/nats-io/nkeys) in a private terminal (never log the seed), then update all three corresponding inputs:

  | Identity | Encrypted seed | Render input in `v2/profile.json` | Matching published public key |
  | --- | --- | --- | --- |
  | Controller | `platform/nats/secret-controller.sops.yaml`, key `seed` | `nats.controllerKey` | `platform/nats/controller-nkey.pub` |
  | Console | `platform/console/nats.sops.yaml`, key `NATS_SEED` | `nats.consoleKey` | `platform/nats/console-nkey.pub` |

  The profile fields, not the `.pub` files, drive the rendered broker user list. Update the profile and matching `.pub` file to the new pair's public key as well as setting its encrypted seed, then run `make -s v2-render`. Before committing, run `(cd v2 && go test ./cmd/swhurl-v2 -run '^TestProfileStatesThePlatformsBroker$' -count=1)` to check profile/public-file drift, plus `make check-v2` and `make check` to check the rendered output and repository. The drift test compares public keys only; it does not decrypt or verify the seed. Editing only a `.pub` file leaves the broker accepting the old profile key.
- **When a change takes effect.** Flux upgrades the release as soon as `users.json` changes, but the server reads its configuration from a mounted file that Kubernetes refreshes within a minute or two. Until then a new app is refused ("Authorization Violation") and the stack templates' helper retries.
- **Network.** A NetworkPolicy admits app namespaces, the controller and the `console` namespace to port 4222, nothing else.
- **Logs** from both pods reach ClickStack like any container's (namespace `messaging`).

## Egress proxy

Every app instance reaches outside the cluster through one Squid proxy in `egress` (unit `platform-egress`), each instance on a **port of its own**, so the proxy knows which instance is asking without trusting anything the app sends. Each instance's grants ([reaching outside the cluster](apps.md#reaching-outside-the-cluster)) are the hosts it may reach, and they are **enforced**: a request to a host and port no grant of that instance names is refused with `403` and logged `granted=-` (the proxy's configuration, v2-rendered since 26 October 2026 — see the generated objects below).

```mermaid
flowchart LR
  subgraph demo-shop-staging
    shop["demo-shop<br/>HTTPS_PROXY=…egress…:30103"]
  end
  subgraph egress
    proxy["Squid, two replicas<br/>port 30103 = demo-shop-staging"]
  end
  shop -- "CONNECT api.example.com:443" --> proxy --> internet((internet))
  shop -- "in the cluster and the node: direct (NO_PROXY)" --> cluster[other apps, notify, NATS, OTLP]
```

- **What an instance is given** (v2 renders these): `HTTPS_PROXY` and `HTTP_PROXY` with its port, `NO_PROXY` (`localhost`, `127.0.0.1`, `.svc`, `.cluster.local` and the node's address, where the OTLP collector listens), `NODE_USE_ENV_PROXY=1` so Node's `fetch` and `http` use them, and `JAVA_TOOL_OPTIONS` with the same as JVM system properties (`java.net.http.HttpClient` and the OpenTelemetry agent use them). Curl, Go and Python's `requests` read the variables themselves. Seen through the proxy live: Node's `fetch`, `node:http` and `node:https`, and the JVM's `java.net.http.HttpClient` (what the Kotlin template's `platform.call` uses). Micronaut's own HTTP client uses no proxy unless configured (from its source); the [templates' READMEs](apps.md#reaching-outside-the-cluster) say how. A client that ignores all of these connects directly, unproxied, so the proxy's log cannot show it: the instance's NetworkPolicy admits only DNS, its proxy port and its callers, so such a client fails rather than escaping unseen. These names are reserved: an app Secret cannot use them.
- **The port is kept in the instance's `HTTPS_PROXY`**, so a regeneration never moves it; a new instance gets the lowest free port from 30101. Production gets its own port at its first promotion, never staging's.
- **Generated by v2:** the proxy's own configuration belongs to v2 ([the cutover](v2-status.md#where-it-stands)). [`allocation.json`](../platform/egress/allocation.json) pins one port per instance, kept from the previous allocation and seeded from the records, so an instance keeps its port; `swhurl-v2 records proxy` renders it into [`configmap.json`](../platform/egress/configmap.json) — the values its HelmRelease reads: Squid's configuration with a port per instance, and for each grant a `dstdomain` list and an `http_access allow`, then `http_access deny all` — and [`networkpolicy.json`](../platform/egress/networkpolicy.json), which admits each port from its instance's namespace only (port 3128 is for probes and refuses every request). Regenerate them from the records at `HEAD` with the one render (v2 runs outside the `make` catalogue, [v2 status](v2-status.md)); it writes this allocation, the proxy's two files, the resolution, every instance's compiled folder and unit, and the auth/`users`/`reloader` documents, and `--check` compares them all instead of writing:

```bash
cd v2 && go run ./cmd/swhurl-v2 records render --records ../v2-records \
     --profile profile.json --out .. --revision "$(git rev-parse HEAD)"
```

An instance's grants are the hosts its record declares plus, when its release keeps a database, the **platform's backup host** (the profile's bucket and `backup.region`), so a database instance never declares the bucket its nightly upload goes to. `make check-v2` runs `records render --check` over the working tree ([`check-rendered.sh`](../v2/check-rendered.sh)) and fails on any difference: the allocation and the resolution compared without the commit they record, so a changed grant, connection or new instance cannot be left un-rendered, and every compiled instance file and unit is compared too. CI runs the same target, and `make check-apps` runs it too, so a record change cannot leave its rendered files behind; `make verify-platform` (check `egress`) reports the proxy's replicas and every instance's own port. Do not edit them by hand.
- **A change restarts the proxy**, one replica at a time (two replicas, the chart's checksum of its configuration), so apps keep a way out meanwhile. Reloader is not involved.
- **Logs:** one line per request (connections that send none, such as the kubelet's probes, are not logged) on stdout, which reaches ClickStack like any container's (namespace `egress`): `instance=demo-shop-staging granted=yes client=10.42.0.31 method=CONNECT host=api.example.com:443 status=200/TCP_TUNNEL bytes=5223 ms=66` (`granted=-`: no grant covers it, and the request was refused with `403/TCP_DENIED`). For HTTPS only the host and port are seen, never the path or content, and the line is written when the tunnel closes: a kept-alive connection can appear minutes after its first request. Nothing is stored: no cache, no other files.
- **No credentials** and no admin interface. The image is Canonical's `ubuntu/squid` (Ubuntu 24.04 LTS), pinned by digest, run as its `proxy` user with a read-only root.

## Alerts

### Notification expectations

Every managed app environment (staging and production), the console and the authorised app-template fixtures use the same lifecycle/health contract. For example, `demo-shop/staging deployed` means Helm completed the install/upgrade with its readiness checks; pushing the image pin to Git does not notify. Application error rates, latency, business events and other app-specific alerts belong to the operator's ClickStack rules.

| Event | Send when | Message and priority |
| --- | --- | --- |
| Deployed | Helm emits `InstallSucceeded` or `UpgradeSucceeded`, the release is current and Ready, and the requested image is running. The app's Flux unit need not be Ready: any push to `main` has it wait on its dependencies for a few seconds. A pass that holds the message logs why (`Holding <app>/<env> deployed: ...`) | `<app>/<env> deployed`; chart revision and requested image when the current release condition matches the event; normal |
| Rolled back | Helm emits `RollbackSucceeded` after a failed upgrade | `<app>/<env> rolled back`; high because the requested upgrade failed. A healthy remediated rollback can subsequently recover the availability incident; this does not claim the requested image deployed |
| Uninstalled | Helm emits `UninstallSucceeded`, or a previously observed managed release disappears after its unit is removed | `<app>/<env> uninstalled`; normal. The latter uses Helm's uninstall finalizer as completion evidence when namespace deletion has already removed the Events. Retained storage is named as retained; uninstall never means data was deleted |
| Deployment/removal failed | Helm emits `InstallFailed`, `UpgradeFailed`, `RollbackFailed` or `UninstallFailed`; or the app/console unit emits `ReconciliationFailed`, `BuildFailed`, `ValidationFailed`, `ArtifactFailed` or `PruneFailed` and still exists a minute later (removing an instance makes its unit fail on the missing folder for a few seconds before Flux deletes it; that is announced as uninstalled instead) | `<app>/<env> deployment failed` or `uninstall failed`, reason and console link; high. Retry events for the same action are grouped |
| Unhealthy too long | Desired main workloads remain below their desired Ready replicas continuously for 5 minutes; console allowance 10 minutes | `<app>/<env> unhealthy`, counts and pod waiting reasons; high. The allowance includes startup/rollout time, rather than being added after it |
| Deployment stalled | The release is not current/Ready, its requested digest is not running or its Flux unit remains blocked beyond the same allowance, even when the old workload is healthy | `<app>/<env> deployment stalled`; high. Unrelated repository revisions do not restart the clock |
| Recovered | An alerted health/deployment incident clears for 2 continuous minutes | `<app>/<env> recovered`; normal. No recovery for an incident that was never notified. Missing/unreadable health evidence cannot establish recovery |

The console's title is `console`. A successful Git revert or promotion of an older digest is a Helm upgrade and receives a deployment notification; the distinct rollback title covers Helm's explicit rollback action. Routine no-op reconciliation, Helm tests, image pin pushes and pod restarts are silent. Desired scale-to-zero stops health tracking without a recovery message. Suspension suppresses stalled-deployment alerts but still checks the desired running workload's health. An action-failure/rollback message starts one incident and postpones related health reminders for an hour. Other continuing health incidents also remind hourly; recovery and recurrence start a new incident.

### Current notification behavior

**Checker:** [`swhurl-v2 notifications-check`](../v2/cmd/swhurl-v2/notifications_check.go) reads Kubernetes once a minute as `console/notification-check`, through the bounded `console-notifications` CronJob in the [console HelmRelease](../platform/console/helmrelease.yaml). The scheduled command is `timeout 50 swhurl-v2 notifications-check --in-cluster`. It discovers instances from app Flux paths (`./v2-apps/instances/<app>/<env>`, legacy `./apps/<app>/<env>` and authorised app-template fixtures), not a manually maintained app list. It reads release events, desired/current release status, main-workload replicas and running images. It never reads Secrets, pod logs or GitHub credentials and cannot modify workloads. Its dedicated [RBAC](../platform/console/notification-rbac.yaml) permits list-only discovery and get/patch of one ConfigMap. It hands every message about an app to the [notify service](#notify-service) as well, which knows the [channels](#notification-channels) of the app's team.

**Host preview and direct invocation:** [`make notifications-check`](commands.md#deploy-and-verify) always runs Go
with `--dry-run`, reading and evaluating the same version-1 state without posting or saving. It needs no topic or
notify token. Direct callers use `swhurl-v2 notifications-check [--dry-run] (--kubeconfig KUBECONFIG.json | --in-cluster)`;
the kubeconfig is the existing Go commands' **JSON** format. Supply `CONSOLE_URL` explicitly; a real pass also needs
`NTFY_PLATFORM_URL`. `SWHURL_NOTIFY_URL` enables app copies, authenticated with the freshly read
`SWHURL_NOTIFY_TOKEN_FILE` (default `/var/run/swhurl/tokens/notify/token`). No address, token or response body is logged.
Without `--dry-run` the direct command **does** patch incident state and deliver notices: it is not an offline simulator.

The checker reads only Deployments/StatefulSets and filters core Events by
`involvedObject.kind=HelmRelease` and `Kustomization` (field selectors, not labels); it has no scheduled-job path.
Its state read is a **named GET**, matching the named get/patch-only Role. Failed app copies stay present in
**every** saved checkpoint while later platform messages proceed. The Python checker and its entry point are
retired after live deployed/uninstalled readback on both the platform and team destinations
([acceptance](current-state.md#notification-checker-lifecycle-acceptance-and-python-retirement-7-november-2026)).
The [fixture/case map](../v2/notifications/rules/incident/testdata/README.md) records retained behavior and intentional differences.

```mermaid
flowchart LR
    git[Git image or config change] --> flux[Flux and Helm]
    flux -->|lifecycle Events and release status| checker[Kubernetes notification checker]
    pods[Main workload replicas and images] --> checker
    checker -->|incident clocks and pending messages| state[notification-state ConfigMap]
    checker -->|JSON publish| ntfy[ntfy push notification]
    pods --> otel[OTel collectors]
    otel --> clickstack[ClickStack app-specific rules]
```

**State and delivery:** `console/notification-state` keeps incident clocks and a durable pending-message list across image updates and console restarts. Flux owns the ConfigMap metadata; the checker owns `data.state.json`, which is absent from its Git manifest. The ConfigMap uses Flux’s `ssa: Merge` policy and the checker patches with its own field manager so reconciliation preserves that field. Delivered-event deduplication and retired app identities expire after two hours; action-failure history retains the latest 16 signatures per instance. The state has a 700 KB ceiling and refuses overflow/corruption rather than discarding history. No database or backup is needed for this transient operational history; losing the ConfigMap creates a fresh baseline and loses existing clocks/pending messages. On its first run it does not replay historical events. Kubernetes Event retention still limits historical lifecycle coverage after an extended checker outage; workload health is checked from current state even without Events. Apps created and removed entirely between successful discovery passes can be missed.

Pending messages are checkpointed before posting and removed only after ntfy accepts them. Failed posts stop the job and retry on the next minute, with no secret URL or response body in the error. Delivery is **at least once**: a crash after acceptance but before the checkpoint can repeat a message. Acceptance proves ntfy received the post, not that a phone displayed it. Incident messages can be delayed while delivery is unavailable. The 50-second job timeout, `Forbid` concurrency, zero in-job retries and one successful/failed Job retained bound the checker workload; JSON logs reach ClickStack through the existing node collector. The image shares the console's pinned tag/digest and publication workflow. The platform ntfy destination is copied into [the checker's SOPS Secret](../platform/console/notification-secret.sops.yaml); every new Job reads the current values, and `make check-secrets` compares the two copies by hash. Topic rotation needs updating both the provider and checker copies ([Secrets](operations.md#secrets)).

**Infrastructure/source failures:** the [shared Flux failure Alert](../platform/alerts/alerts.yaml) still sends high-priority errors for infrastructure units, Git/Helm repositories, image repositories/policies and image automation. Infrastructure Kustomizations opt in with the `platform.swhurl.com/alert: failures` label; apps and `platform-console` stay out and are handled by the checker. A wiring test enforces that boundary. The expected image-policy messages `no tags in database` and `referenced ImageRepository does not exist` are excluded. These native Flux notifications have the controller's default [five-minute duplicate limit](https://fluxcd.io/flux/components/notification/events/#rate-limiting), separate from checker incident grouping.

**Coupling and heartbeat:** the checker runs from the console image and release, so a broken or unpublished console image stops its app/console messages. The host's `swhurl-notification-heartbeat.timer` checks the CronJob every five minutes; it alerts if the Job is missing or suspended, or has no success in the last 10 minutes, reminds hourly, and reports recovery after a successful Job. The host's `make verify-platform` check reports an inactive timer or a service run that did not succeed within 15 minutes. The heartbeat still depends on the host, Kubernetes API, the checker's existing `notification-ntfy` Secret and ntfy. If Kubernetes or the host is unreachable, it cannot send an alert; a checker failure can silence its own lifecycle notifications for up to 15 minutes plus one second. The ntfy destination exists in two Secrets, [`platform/alerts/secret-platform.sops.yaml`](../platform/alerts) and the checker's, kept equal by `make check-secrets`.

**Verify:** `make notifications-check` reads and evaluates without sending or saving; `make verify-platform` and the console's Platform checks fail if the checker is suspended, missing or has no successful job within five minutes. A successful pass establishes that the snapshot and outbox processing finished; it does not prove subscriber delivery. A snapshot read failure retains app clocks, cancels recovery stability and sends a monitor failure after five minutes if state storage and ntfy are still reachable. If the state cannot be read/written, the scheduler never runs, or the whole cluster is down, the checker cannot reliably notify about itself; verification shows it stale. The existing [console deployment checks](console.md#deploy-a-new-console) establish the running version.

**Remaining boundaries:** HTTP errors and failed console actions, expired tokens, dashboard-job failure, Validate workflow failure (including the console's build and deploy), stale backups, disk pressure, certificates and external availability need their own rules/checks. `/healthz` only answers `ok`; workload readiness does not exercise GitHub, sign-in or all application functions. External availability needs a monitor outside this cluster. App-specific ClickStack rules belong to the operator.

- **One topic:** the Flux Alert, the checker, the heartbeat and ClickStack's `ntfy: platform` webhook all post to the same platform topic; each message carries its own priority (high for failures, normal for deployments and recoveries).
- **Subscribe** (once per phone or browser): install the ntfy app, then subscribe to the topic. The topic name is the credential (anyone who knows it can read and post), so it is only in SOPS; show the topic name in your own terminal with `SOPS_AGE_KEY_FILE=./age.agekey sops decrypt --extract '["stringData"]["address"]' platform/alerts/secret-platform.sops.yaml | sed 's|https://ntfy.sh/||; s|?.*||'` (from the repository root; the key file is not in Git).
- **Native Flux provider:** it posts event JSON through a generic provider and ntfy renders it with the template in the address. The checker uses [ntfy's JSON publish API](https://docs.ntfy.sh/publish/#publish-as-json) directly so lifecycle titles differ by action and identify the environment. Tapping opens the relevant app page, Activity for uninstall, or Platform for console/monitor failures.

### Notification channels

A team's apps can also notify the team. A **channel** is a named destination, and a team names the one channel that gets a copy of its apps' [lifecycle and health messages](#notification-expectations). For example, giving team `payments` its own ntfy topic:

```
make team-channel NAME=payments          # prompts for https://ntfy.sh/<topic>, not shown
```

On the console's [Teams page](console.md#use-it), **Channel** on the team's card does the same as a pull request; its **Generate** button makes a random topic in your browser and shows the link to subscribe with before you submit. The same command and button give a team that has a channel a new address, and `REMOVE=true` or **Remove the channel** takes it away. The channel is named after the team, so there is nothing to name or pick, and a channel belongs to one team. Both run `swhurl-v2 team`, which owns the registry and everything rendered from it.

```mermaid
flowchart LR
    teams[v2-records/teams.json<br/>payments: channel payments] -->|swhurl-v2 records render| routes[notify/notification-routes]
    cmd[swhurl-v2 team --action channel] -->|encrypts| secret[notify/channel-payments]
    cmd -->|writes| teams
    checker[Notification checker] -->|every message| platform[platform topic]
    checker -->|"copy, about orders/staging"| notify[Notify service]
    routes --> notify
    secret --> notify
    ns[App namespace<br/>team label] --> notify
    notify --> phone[payments topic]
```

| Part | Where | Notes |
| --- | --- | --- |
| Channel | [`platform/notify/channels/channel-<name>.sops.yaml`](../platform/notify/channels): Secret `notify/channel-<name>` | Its transport is a plain label (`ntfy` is the only one); its address is the credential and is encrypted, to the profile's SOPS recipient. One file per channel, so adding one decrypts nothing. v2 writes it before anything that lists it and deletes it after nothing does |
| Team's channel | `channel` on the team in [`v2-records/teams.json`](../v2-records/teams.json) | At most one per team, for every app of the team in every environment, and a channel belongs to one team (v2 refuses a second). A team without a channel gets no copy |
| Routes | [`platform/notify/routes.json`](../platform/notify/routes.json): ConfigMap `notify/notification-routes`, and [`channels/kustomization.yaml`](../platform/notify/channels/kustomization.yaml) | Rendered by v2 from the registry, names only: never edit them. `swhurl-v2 records render --check` (what `make check-v2` runs) fails when they differ from the registry, when a registered channel has no Secret file or a Secret file is no team's channel, and when an app record or a `team:` grant names a team the registry does not hold |

**Channels are write-only.** Whoever creates a channel supplies its address and subscribes to it themselves; the platform stores it and never shows it again, in the tooling, the console or a log. A new app in a team gets the team's channel, so nothing secret changes hands. A lost or leaked address is replaced by running `make team-channel NAME=<team>` again (or **Channel** on the console).

**What a channel receives.** A copy of each message about the team's apps, with the same title, priority and link. The platform topic still receives every message, and the console's own messages, the notification monitor and the [Flux failure Alert](#current-notification-behavior) go only there. The [notify service](#notify-service) reads each app's team from its namespace label and the channel addresses from the `notify` namespace, whose only other Secret is Helm's record of the service's own release (chart values, no credential).

**When a channel cannot be reached.** Its copy stays in the notify service's outbox and is retried for two hours, then dropped with an error in the service's logs; it never delays other channels or the platform topic. The same happens to a channel whose Secret is missing. `make verify-platform` (check `channels`) fails when the routes in the cluster are not Git's or a channel has no Secret, and warns about each team that owns apps and has no channel, since their alerts and messages reach nobody. This Git ownership inventory reads checked App records, including instances whose records are merged but not rendered yet, rather than generated namespace labels; unreadable records fail the check instead of hiding apps.

### Notify service

One small service, `notify` in the `notify` namespace, turns a message about an app into deliveries to the channels of the app's team. It runs `swhurl-v2 notify-serve` from the console's image ([Go command](../v2/cmd/swhurl-v2/notify.go), [use cases](../v2/notifications/notify.go)); its callers are the notification checker, the [apps themselves](apps.md#notifications) and ClickStack, for every app's [default alerts](apps.md#alerts).

```
POST http://notify.notify.svc.cluster.local:8080/v1/notify      Authorization: Bearer <token for the audience notify>
{"app": "orders", "env": "staging", "key": "event:abc@notify", "title": "orders/staging deployed",
 "message": "Flux UpgradeSucceeded ...", "priority": "normal", "click": "https://console.../apps/orders/staging"}
```

| Answer | Meaning |
| --- | --- |
| `202 {"channels": ["payments-phone"]}` | Saved in the outbox for these channels and delivered from there. An empty list is normal: the app's team notifies no channel, the app is unknown, or this `key` was already accepted |
| `400`, `413` | The body is not what the table below allows; the reason is in `error` |
| `401` | No token, or one Kubernetes does not vouch for with the audience `notify` |
| `403` | A real token of a caller that may not send (a person, the console, any service account that is not an app's own), or an app naming another app or environment |
| `429` | An app instance has had 30 messages accepted in the last hour |
| `503` | The token, the routes or the outbox could not be read or saved: nothing was accepted, so send it again |

| Field | Rule |
| --- | --- |
| `app`, `env` | The app the message is about; `env` is `staging` or `prod`. Its namespace's team label decides the channels. An app leaves them out: they come from its token, and naming anything else is refused |
| `key` | The same key is delivered once per channel, so a retry is harmless (remembered for two hours after delivery). Required from the checker; optional from an app, which gets a random one |
| `title`, `message` | A title of at most 250 characters; a message of at most 3,500. An app's title is delivered as `<app>/<env>: <title>`, so the team sees who sent it |
| `priority` | `normal` (default) or `high` |
| `click` | Optional `https://` link opened from the notification |

**Who a caller is.** The service asks Kubernetes (a `TokenReview`, restricted to the audience `notify`) whose token it was given; nothing in the body is trusted for identity. The checker's pod carries such a token as a file, valid ten minutes and for this audience only, so the Kubernetes API and every other service refuse it. Two kinds of caller are accepted. The checker (`console/notification-check`) says which app a message is about. An app's own service account, `<app>` in the namespace `<app>-<env>`, sends about itself only: every instance carries such a token ([apps](apps.md#notifications)). A NetworkPolicy admits only the checker's pods and app namespaces.

**Outbox.** An accepted message is one entry per channel in the `notify/notify-outbox` ConfigMap, written before 202 is answered and before anything is sent (Flux owns the object, the service owns its `state.json`, as for the [checker's state](#current-notification-behavior)). Delivery starts at once and is retried every 30 seconds; a new pod sends what the last one accepted. Delivery is at least once. The outbox holds at most 500 entries and 700,000 encoded bytes and answers 503 beyond those bounds. Delivered or abandoned keys are remembered for two hours. Failed copies remain in every saved checkpoint, including when another copy succeeds; a mid-pass restart retries them. Routes, the app's team and channel addresses are read when a message arrives and when it is sent, never cached, so a new channel works as soon as Flux has applied it.

**When the service is down.** The checker keeps each copy in its own outbox and offers it again every minute for two hours; the platform topic is unaffected because the checker posts there itself. After five minutes of refusals the operator gets `notify service unreachable` on the platform topic, a reminder every hour, and `notify service recovered` when a copy is accepted again. `make verify-platform` (check `notify-service`, also on the console's Platform page) fails when the Deployment is not running and warns when it runs another image than the console.

**Alerts from ClickStack** arrive at `POST /v1/alert` from the one HyperDX webhook `swhurl notify`. A HyperDX webhook cannot present a token that rotates, or a header, so it proves itself with a shared secret in its body: 64 random hex characters in [`secret-alerts.sops.yaml`](../platform/notify/secret-alerts.sops.yaml) (Secret `notify/notify-alerts`), which the service reads when an alert arrives and compares in constant time. A NetworkPolicy also admits only ClickStack's app pod for this. The [dashboard job](#clickstack-and-otel) keeps the webhook with that secret; HyperDX stores it in MongoDB, where anyone who can manage ClickStack webhooks can read it. The service takes the app from the alert's name (`swhurl:<app>:<preset>`) and the environment from the namespace the alert fired for, and refuses anything else with 400; a wrong or missing secret gets 401. To change the secret: in your own terminal `sops platform/notify/secret-alerts.sops.yaml`, then commit, push, `make flux-reconcile` and wait for the next successful dashboard job (or run `make clickstack-dashboards`).

**Access.** Its ServiceAccount may list ConfigMaps and Secrets in `notify`, read and patch its outbox, read a namespace and create TokenReviews ([`rbac.yaml`](../platform/notify/rbac.yaml)). It holds no GitHub token and cannot change a workload. Logs reach ClickStack through the node collector: one JSON line per accepted message (title, app, sender, number of channels), per delivery and per refusal, never a token or an address. Kubernetes calls have a ten-second round-trip limit; ntfy posts have their own ten-second limit and follow no redirects. Each request and delivery pass rereads the mounted ServiceAccount credentials, so token rotation needs no restart. One pod owns the version-1 outbox (`Recreate` strategy); SIGTERM stops without a graceful drain, so a send interrupted before its checkpoint can be repeated. The Python notify service, checker and notice helpers are deleted. A Python rollback requires both a pre-retirement image containing the old service and its former command—not just a command change on the current image ([rollback contract](iteration-2-plan.md#12-the-notify-service-in-go-approved-5-november-2026)).

## Incident reviewer

The reviewer is removed from the platform configuration. Its prior collect-only run and the rollback evidence are recorded in [current state](current-state.md).

## Push webhook

GitHub calls `https://flux-webhook.<BASE_DOMAIN>/hook/<path>` on every push to this repository; the Flux `Receiver` then fetches `main` at once, instead of within the `GitRepository`'s 1-minute interval. Pushes to other branches, such as the console's `console/*` PR branches, are ignored (`resourceFilter`).

- **Token:** a random shared secret (`openssl rand -hex 32`) in [`platform/flux-webhook/secret.sops.yaml`](../platform/flux-webhook/secret.sops.yaml) and, with the same value, as the webhook's secret in the repository settings on GitHub. GitHub signs each request with it; the receiver rejects anything else. It is not a GitHub credential. Rotate it: [operations](operations.md#secrets).
- **Route:** the only platform Ingress without sign-in (GitHub cannot sign in); it serves only `/hook/` and only Flux's `webhook-receiver` Service (`make check` enforces both). A NetworkPolicy admits Traefik to cert-manager's HTTP-01 solver in `flux-system`, which Flux's own policy would block.
- **GitHub side:** Settings → Webhooks → `flux-webhook.<BASE_DOMAIN>`, content type `application/json`, events: push. Recent Deliveries shows each call and its response.
- If GitHub cannot reach it, nothing breaks: Flux still polls every minute.

## Image webhook

The repository of each app with automatic deploys calls `https://flux-webhook.<BASE_DOMAIN>/hook/<path>` when its workflow publishes an image to GHCR. The Flux `Receiver` `app-images` then scans the apps' image repositories at once, and the rest of the [deploy chain](apps.md#deploy-a-new-image) follows from events:

```text
image published → GitHub webhook (package events) → Receiver app-images
  → ImageRepository scan → ImagePolicy picks the tag → image-dispatch Alert → the v2 Deploy workflow commits the pin
  → push webhook → Flux applies
```

- **Scope:** the receiver can only start a scan of `ImageRepository` objects labelled `platform.swhurl.com/managed` (`make check` enforces it). One delivery scans all of them, one registry call each: the receiver sees only an object's metadata, so it cannot match a package to the image an object scans.
- **Fallback:** each `ImageRepository` still scans hourly (`interval: 1h`, written by v2's compiler), and the [v2 Deploy workflow](../.github/workflows/deploy-v2.yml) runs hourly reading the registry itself, so a missed delivery or dispatch delays a deploy by up to an hour instead of losing it.
- **Token:** a second random shared secret, in [`platform/flux-webhook/image-secret.sops.yaml`](../platform/flux-webhook/image-secret.sops.yaml), in every app repository's webhook, and as `IMAGE_WEBHOOK_TOKEN` in the console's Secret so [the console](console.md#github-tokens) can create the webhook on a new repository. `make check-secrets` fails unless the two SOPS copies match. It is separate from the push webhook's token: whoever holds it can start image scans and nothing else. The receiver's path is a hash of the token, so rotating it changes the URL too ([operations](operations.md#secrets)).
- **Route:** the same Ingress as the push webhook.
- **GitHub side:** one webhook per app repository, content type `application/json`, events: packages and registry packages. `make app-repo` and the console's **Start a new app** create it; `make app-hooks` (`swhurl-v2 app-hooks`) creates or repoints it for every app whose staging release publishes its own image, and never deletes one (idempotent), which is how an app whose webhook could not be created at the time gets one. `make verify-platform` lists each app's webhook and its latest delivery.

If a published image is waiting while its `ImageRepository` scan predates the publication, inspect the app repository's **Settings → Webhooks → Recent Deliveries**. Check the event and delivery time alongside its HTTP status: the latest successful delivery reported by `make verify-platform` can be an earlier publication or a `ping`. Redelivering a signed package event, or requesting a GitHub ping, starts the existing scan; the policy then chooses the newest registry tag and image automation commits it to Git. Recurring missing package events need separate investigation; the hourly fallback still operates.

## Certificates, ingress and storage

- **NetworkPolicy and HTTP-01:** cert-manager runs its challenge solver pods in the Ingress's namespace (port 8089); a policy selecting every pod there (`podSelector: {}`) blocks issuance with a 502. Select the workload's pods only (`make check-apps` rule `network-policy`). A pod can always reach itself, so test a policy from a different pod.

- **Issuers:** `selfsigned`, `letsencrypt-staging` and `letsencrypt-prod` (HTTP-01 through Traefik), plain manifests with no settings substituted. `infra-issuers` waits for cert-manager, so a fresh bootstrap cannot race its CRDs.
- **Traefik:** k3s owns the Traefik install; this repo owns only its `HelmChartConfig`: NodePorts `31514` (HTTP) and `30313` (HTTPS), and a permanent HTTP→HTTPS redirect set with `ports.web.redirections.entryPoint` (chart 38 silently ignores the older `redirectTo`; `make verify-platform` checks the redirect). Let's Encrypt follows the redirect, so HTTP-01 still works.
- **Storage classes:** `local-path` (k3s default, `Delete`: deleting a claim deletes its data) and `local-path-retain` (`Retain`: the volume and its directory under `/var/lib/rancher/k3s/storage` survive). Use `local-path-retain` for anything irreplaceable; the app generator does.
