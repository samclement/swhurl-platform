# Promotion

A user reviews the exact staging release before moving production to it, preserving production's independent configuration. A console job opening a PR is not a deployed promotion. The [promotion journey](../../../../docs/apps.md#console-promotion-what-happens-and-when) owns review, merge and rollout behaviour.

## Sub-features

- `promotion-review`: show selected staging and production images and readiness, including refusals.
- `promotion-records`: select staging's release in an existing production using the real offline CLI.
- `promotion-preserve`: keep production instance settings unchanged and update its rendered image.
- `promotion-live`: review, open a PR, merge and observe rollout (separate authorisations). T6 is offline-complete only; its live acceptance is unexercised. Follow the canonical [operator-run acceptance procedure](../../../../docs/console.md#t6-live-promotion-acceptance) on an operator-named target, not this recipe’s example app.

## How to get to it (user POV)

- Console Deployments row → **Review promotion**.
- App `/apps/demo-orders/staging` → Operate → **Review promotion** (`/apps/demo-orders/staging/promotion`) → **Promote to production**.
- Terminal: `swhurl-v2 promote --app demo-orders --env prod ... --expect REVISION`.

## Driving it with Pi bash and the real CLI

Preconditions: fresh skill Launch and Doctor; both demo-orders/staging and demo-orders/prod records exist and select different releases. This recipe covers an existing production, not first-production provisioning. A missing target or identical releases blocks this changed-release journey; do not fabricate a new release to pass it. Run the blocks in the same Bash process, then the skill's Cleanup.

```bash
printf 'feature=promotion-records,promotion-preserve\nentry=CLI promote\n' > "$EVIDENCE/feature.txt"
drive promotion-expect unshare -Urn "$BIN" instance id "$RECORDS/demo-orders/prod/instance.json"
EXPECT=$(< "$EVIDENCE/promotion-expect.stdout")
jq -e -s '.[0].releaseId != .[1].releaseId' "$RECORDS/demo-orders/staging/release.json" \
  "$RECORDS/demo-orders/prod/release.json" > "$EVIDENCE/promotion.precondition.txt"
jq -S 'del(.release)' "$RECORDS/demo-orders/prod/instance.json" > "$EVIDENCE/promotion.settings.before.json"
jq '{releaseId, artifact}' "$RECORDS/demo-orders/prod/release.json" > "$EVIDENCE/promotion.release.before.json"
jq '{releaseId, artifact}' "$RECORDS/demo-orders/staging/release.json" > "$EVIDENCE/promotion.staging.json"
drive promotion unshare -Urn "$BIN" promote --records "$RECORDS" --app demo-orders --env prod \
  --profile "$PROFILE" --expect "$EXPECT" --calls "$RECORDS/calls.json" \
  --egress "$SCRATCH/platform/egress/allocation.json" --out "$SCRATCH"
jq -e '.kind == "v2-promote" and .changed == true' "$EVIDENCE/promotion.stdout" > "$EVIDENCE/promotion.report.assertion.txt"
jq -S 'del(.release)' "$RECORDS/demo-orders/prod/instance.json" > "$EVIDENCE/promotion.settings.after.json"
cmp "$EVIDENCE/promotion.settings.before.json" "$EVIDENCE/promotion.settings.after.json"
jq -e --slurpfile target "$EVIDENCE/promotion.staging.json" '.release == $target[0].releaseId' \
  "$RECORDS/demo-orders/prod/instance.json" > "$EVIDENCE/promotion.selection.assertion.txt"
jq '{releaseId, artifact}' "$RECORDS/demo-orders/prod/release.json" > "$EVIDENCE/promotion.release.after.json"
cmp "$EVIDENCE/promotion.staging.json" "$EVIDENCE/promotion.release.after.json"
jq '.spec.values.controllers.main.containers.main.image' \
  "$SCRATCH/v2-apps/instances/demo-orders/prod/helmrelease.json" > "$EVIDENCE/promotion.rendered.json"
jq -e --slurpfile target "$EVIDENCE/promotion.staging.json" \
  '.repository == $target[0].artifact.image and .digest == $target[0].artifact.digest' \
  "$EVIDENCE/promotion.rendered.json" > "$EVIDENCE/promotion.image.assertion.txt"
# Refresh all shared documents from the changed tree before checking equality.
drive promotion-render unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --revision "$REVISION"
drive promotion-check unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --check
```

For approved browser coverage, reach review once from the Deployments link and once from the app page, capturing the reviewed digest, readiness and destination before submitting. Require a real refusal to stay refused when staging is unready; never bypass it. Submit only with PR-creation approval; capture job output and inspect the opened PR's record/release diff. Merge/reconcile is a further gate, and rollout proof requires the live production status and running digest. Cancellation, already-open promotion reuse and stale-reviewed-digest refusal are additional browser cases, not proved by this offline path.

## Gotchas

- Pass the existing calls and egress allocation explicitly; a database instance's backup needs its assigned proxy port.
- The CLI record operation does not prove console readiness, live staging health, browser review or any running production image.
- The instance's `release` field must change to staging's selected release; all other instance fields must remain equal. Comparing the entire instance byte-for-byte would incorrectly reject a real promotion.
- Equal releases are a valid no-op product state, but do not satisfy this recipe's changed-release precondition.
- A newer-looking tag is not proof of build order; promoting an older artifact can be a rollback. Database migrations are not reversed by record selection.
- Never create production storage or a real repository merely to satisfy this offline recipe.
