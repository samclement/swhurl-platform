# Platform health

An operator sees what needs attention, drills into a Flux unit and compares the console's limited cluster checks with the fuller terminal verification. [Console](../../../../docs/console.md#use-it) and [operations](../../../../docs/operations.md) own the verdicts and check scope.

## Sub-features

- `health-overview`: show the overall verdict and links to failing/updating evidence.
- `health-platform`: show check results and Flux unit states, preserving unavailable versus healthy.
- `health-unit`: open a unit's state, dependencies and revision without running an action.
- `health-terminal`: run the fuller read-only platform verification.

## How to get to it (user POV)

- Console: Overview (`/`) → **Platform** (`/platform`) → an expanded unit row or `/units/platform-console`.
- Terminal: `make verify-platform`.

## Driving it with Pi bash, HTTP and an available browser

Preconditions: explicit live-read approval, the existing cluster reachable, approved credentials and a console instance with a single driver. Follow the skill's optional console launch and doctor, not merely its offline doctor. The terminal verification may read Secrets or exec checks inside pods; its output is redacted but its access scope is wider than a console GET. Never decrypt or capture Secret values.

- **Read overview.** `drive health-overview curl --fail-with-body --max-time 60 http://127.0.0.1:18080/`; require the normal page and its verdict, not an unavailable page or a login redirect presented as content. Capture a screenshot and accessible-tree snapshot when proving the browser entry point.
- **Read platform.** `drive health-platform curl --fail-with-body --max-time 60 http://127.0.0.1:18080/platform`; inspect checks, unit state and reasons. In a browser expand the platform-console row and capture its dependency/revision evidence. Do not click Reconcile/Suspend/Resume.
- **Read unit.** `drive health-unit curl --fail-with-body --max-time 60 http://127.0.0.1:18080/units/platform-console`; require the named unit and the observed condition/revision, not just HTTP 200.
- **Terminal verification.** From the real checkout, with `export KUBECONFIG=$HOME/.kube/config`, run `drive health-terminal make verify-platform`. Success requires exit 0 and `Validation passed.`; preserve failing checks rather than changing expectations. The full command's scope differs from the console's six cluster-only checks.
- **Prove authentication separately.** On the deployed HTTPS URL, check a signed-out browser is sent through real sign-in and a signed-in browser reaches the pages. Also check the HTTP entry redirects to HTTPS. Do not forge an identity header or store login cookies in evidence.

## Gotchas

- A check can honestly fail on the current platform: record its evidence and fail the health journey; do not turn it into a successful rendering test.
- A response from `/healthz` proves only the probe. Unknown/unavailable data does not establish usable readiness.
- There is no disposable local health fixture that proves the live cluster. Without live-read approval this feature is blocked, not verified by the offline render check.
- HTTP content is not proof of expand/collapse, screenshots, authentication or navigation. Record these entry points independently.
