# Deployments

A user finds an app by environment or team, reads its running image and state, and follows its dependencies without confusing desired configuration with observed rollout. The [console page contract](../../../../docs/console.md#use-it) defines the available states and map.

## Sub-features

- `deployments-list`: list apps with independent staging/production facts.
- `deployments-filter`: filter by Team and Show: not healthy.
- `deployments-map`: navigate calls/events for one environment.
- `deployments-details`: open an environment's Use, Connect and Operate evidence.
- `deployments-terminal`: inspect instances through `make app-status`.

## How to get to it (user POV)

- Console navigation → **Deployments** (`/apps`); open an app row, choose **Map**, or use Team and Show filters.
- Follow the staging image tag to `/apps/demo-orders/staging`; use its environment tab for production.
- Terminal: `make app-status APP=demo-orders ENV=staging` (both selectors are required).

## Driving it with Pi bash, HTTP and an available browser

Preconditions: the skill's approved live-console setup and doctor, actual demo instances and a browser tool for interactive coverage. The offline CLI setup alone is insufficient.

- **List.** `drive deployments-list curl --fail-with-body --max-time 60 http://127.0.0.1:18080/apps`; require actual app rows, staging/prod states and image links. Capture action and resulting content, not merely status 200.
- **Filter.** In a browser open `/apps`, click the Team link `demo`, then the Show link `not healthy`. Capture the active links and resulting rows or explicit empty result. Clear each filter and prove the rows return. An all-healthy cluster legitimately has no not-healthy rows; unavailable data is not that empty state.
- **Map.** `drive deployments-map curl --fail-with-body --max-time 60 'http://127.0.0.1:18080/apps?view=map'`; in a browser choose staging and follow the demo-orders box. Require the linked instance page. Check lines against current calls/events, not fixed coordinates.
- **Details.** `drive deployments-details curl --fail-with-body --max-time 60 http://127.0.0.1:18080/apps/demo-orders/staging`; read Use, Connect and Operate, then in a browser follow the production tab and capture both identities, image/state and the revision reason. Do not press action buttons.
- **Terminal view.** From the real checkout with `export KUBECONFIG=$HOME/.kube/config`, run `drive deployments-terminal make app-status APP=demo-orders ENV=staging`. Capture its state and reasons; cross-check image/revision and freshness against the page. A successful command can still report an unhealthy instance.

## Gotchas

- Missing demo instances block those seeded journeys. Do not create a real app to satisfy the test precondition.
- Other commits and reconciliations can change live facts between reads. Record timestamps/revisions; do not assume an atomic snapshot across commands and pages.
- Map/list GETs do not prove client-side filtering or navigation. Without a browser those sub-features remain unverified.
- Do not use Reconcile/Resume as a way to make a read-only journey green.
