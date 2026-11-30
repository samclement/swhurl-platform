# Connections

A user declares or removes an app's call and regenerates the shared relationship resolution and enforcement configuration. The caller's record owns the request; consent and the resulting connection are different facts. [Calling another app](../../../../docs/apps.md#calling-another-app) owns those semantics.

## Sub-features

- `connections-remove-cli`: remove demo-shop/staging's existing call to demo-orders.
- `connections-render`: refresh the stale resolution and prove the call is gone from generated configuration.
- `connections-console`: add via Connect or Catalogue, or remove a declared connection, as a reviewable PR.
- `connections-live`: prove actual request authorisation/enforcement (separate live journey).

## How to get to it (user POV)

- Console `/apps/demo-shop/staging` → Connect → **Connect to an app** or **Remove** on a declared call.
- Console `/catalogue?env=staging#api-demo-orders` → **Add an app** → **Open connection PR**.
- Terminal: `swhurl-v2 app connect --call ...` and `swhurl-v2 app disconnect --call ...`, then `make v2-render` for shared derived files.

## Driving it with Pi bash and the real CLI

Preconditions: fresh skill Launch and Doctor; the committed demo-shop/staging calls list is exactly `["demo-orders"]`. This removes only the disposable copy's call, never a live connection. Run the blocks in the same Bash process, then the skill's Cleanup.

```bash
printf 'feature=connections-remove-cli,connections-render\nentry=CLI disconnect + render\n' > "$EVIDENCE/feature.txt"
jq -e '.calls == ["demo-orders"]' "$RECORDS/demo-shop/staging/instance.json" > "$EVIDENCE/calls.precondition.txt"
jq '{calls}' "$RECORDS/demo-shop/staging/instance.json" > "$EVIDENCE/calls.before.json"
drive calls-remove unshare -Urn "$BIN" app disconnect --records "$RECORDS" --app demo-shop --env staging \
  --call demo-orders --profile "$PROFILE" --calls "$RECORDS/calls.json" \
  --egress "$SCRATCH/platform/egress/allocation.json" --out "$SCRATCH"
jq -e '.resolutionStale == true' "$EVIDENCE/calls-remove.stdout" > "$EVIDENCE/calls.stale.assertion.txt"
jq '{calls}' "$RECORDS/demo-shop/staging/instance.json" > "$EVIDENCE/calls.after.json"
jq -e '(.calls // []) == []' "$EVIDENCE/calls.after.json" > "$EVIDENCE/calls.record.assertion.txt"
drive calls-render unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --revision "$REVISION"
jq '{pairs, waiting, refused}' "$RECORDS/calls.json" > "$EVIDENCE/calls.resolved.json"
jq -e '[.pairs[] | select(.caller == "demo-shop" and .callee == "demo-orders" and .environment == "staging")] | length == 0' \
  "$EVIDENCE/calls.resolved.json" > "$EVIDENCE/calls.resolution.assertion.txt"
jq '.spec.values.controllers.main.containers.main.env | with_entries(select(.key | startswith("SWHURL_SERVICE_")))' \
  "$SCRATCH/v2-apps/instances/demo-shop/staging/helmrelease.json" > "$EVIDENCE/calls.env.json"
jq -e 'has("SWHURL_SERVICE_DEMO_ORDERS_URL") | not' "$EVIDENCE/calls.env.json" > "$EVIDENCE/calls.env.assertion.txt"
drive calls-check unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --check
```

For an approved browser run, drive each listed entry point separately, capture its selected caller/callee and PR-opening action, then verify the job and actual PR diff. **Remove** must ask for confirmation; cancel once and prove no job/PR was created before testing submission. Do not merge automatically. Prove live enforcement only after an authorised deployment using the documented app-call journey, not a test-only endpoint or a hand-set auth header.

## Gotchas

- If the seeded list differs, fail with the actual precondition; clearing every call without checking the baseline could hide unrelated changes.
- Supply the existing calls and egress allocation explicitly: this database-backed caller refuses without its backup proxy allocation. `resolutionStale` is a required intermediate signal, not final success. Rendering is necessary before claiming the generated tree agrees.
- An absent generated URL is not proof the live network denies traffic; this recipe covers desired files only.
- Events, caller consent and egress are distinct connection types and need additional recipes before claiming their coverage.
