# Instance configuration

A user scales an eligible instance, sees the desired setting saved in its record and generated release, and receives explicit refusals for unsafe or repeated changes. [Apps](../../../../docs/apps.md) defines the product contract; a file change alone does not mean replicas are running.

## Sub-features

- `scale-database-refusal`: refuse a second SQLite writer without changing any files.
- `scale-cli`: persist a changed replica count for the database-free demo-notifier through the real CLI.
- `scale-repeat`: refuse a repeated value with exit 2 and no file changes.
- `scale-render`: the changed record and generated files agree.
- `scale-console`: open Scale, submit a PR and follow its actual outcome (live, separately approved).

## How to get to it (user POV)

- Terminal: `swhurl-v2 app scale --replicas 2`, followed by whole-tree rendering when necessary (`make v2-render` in the normal working tree).
- Console: Deployments → demo-notifier → Staging → Operate → **Scale**; demo-orders reaches the database refusal case.

## Driving it with Pi bash and the real CLI

Preconditions: complete the skill's fresh Launch and Doctor. Both instances must have one replica, demo-orders must use SQLite, and demo-notifier must have no database. All commands below are in that same Bash process. This recipe never runs `make v2-render` against the real checkout.

- **Protect the database.** Attempt replicas=2 on demo-orders; require exit 2, the one-writer diagnostic and an identical complete scratch-tree file manifest.
- **Establish scalable baseline.** Capture demo-notifier's non-secret replica count; require the expected seed value.
- **Scale.** Run the actual `app scale` command inside the isolated network namespace. Require a successful `v2-edit` report, changed identity and record/release values of 2.
- **Repeat.** Submit the same value again; require exit 2, the `already_set` refusal, empty stdout and an identical complete scratch-tree file manifest.
- **Render and re-read.** Run the complete-tree render, then a fresh `records render --check` to establish that all generated files agree. Save the assertions, then run the skill's Cleanup.

```bash
printf 'feature=scale-database-refusal,scale-cli,scale-repeat,scale-render\nentry=CLI scale + render --check\n' > "$EVIDENCE/feature.txt"
jq -e '.configuration.replicas == 1' "$RECORDS/demo-orders/staging/instance.json" > "$EVIDENCE/database.instance.precondition.txt"
jq -e '.database == "sqlite"' "$RECORDS/demo-orders/staging/release.json" > "$EVIDENCE/database.release.precondition.txt"
(cd "$SCRATCH" && find . -type f -print0 | sort -z | xargs -0 sha256sum) > "$EVIDENCE/database.before.sha256"
if drive scale-database unshare -Urn "$BIN" app scale --records "$RECORDS" --app demo-orders --env staging \
  --replicas 2 --profile "$PROFILE" --calls "$RECORDS/calls.json" \
  --egress "$SCRATCH/platform/egress/allocation.json" --out "$SCRATCH"; then
  echo 'FAIL: second database writer accepted' >&2; exit 1
fi
test "$(< "$EVIDENCE/scale-database.exit")" = 2
grep -Fx 'invalid: configuration.replicas: a database admits one writer' "$EVIDENCE/scale-database.stderr"
test ! -s "$EVIDENCE/scale-database.stdout"
(cd "$SCRATCH" && find . -type f -print0 | sort -z | xargs -0 sha256sum) > "$EVIDENCE/database.after.sha256"
cmp "$EVIDENCE/database.before.sha256" "$EVIDENCE/database.after.sha256"
jq -e '.configuration.replicas == 1' "$RECORDS/demo-notifier/staging/instance.json" > "$EVIDENCE/scale.precondition.txt"
jq -e '.database == null' "$RECORDS/demo-notifier/staging/release.json" > "$EVIDENCE/scale.release.precondition.txt"
jq '{replicas: .configuration.replicas}' "$RECORDS/demo-notifier/staging/instance.json" > "$EVIDENCE/scale.before.json"
drive scale unshare -Urn "$BIN" app scale --records "$RECORDS" --app demo-notifier --env staging \
  --replicas 2 --profile "$PROFILE" --calls "$RECORDS/calls.json" \
  --egress "$SCRATCH/platform/egress/allocation.json" --out "$SCRATCH"
jq -e '.kind == "v2-edit" and .change == "replicas" and .application == "demo-notifier" and .environment == "staging" and .before != .after' \
  "$EVIDENCE/scale.stdout" > "$EVIDENCE/scale.report.assertion.txt"
jq '{replicas: .configuration.replicas}' "$RECORDS/demo-notifier/staging/instance.json" > "$EVIDENCE/scale.after.json"
jq -e '.replicas == 2' "$EVIDENCE/scale.after.json" > "$EVIDENCE/scale.record.assertion.txt"
jq '{replicas: .spec.values.controllers.main.replicas}' "$SCRATCH/v2-apps/instances/demo-notifier/staging/helmrelease.json" > "$EVIDENCE/scale.rendered.json"
jq -e '.replicas == 2' "$EVIDENCE/scale.rendered.json" > "$EVIDENCE/scale.rendered.assertion.txt"
(cd "$SCRATCH" && find . -type f -print0 | sort -z | xargs -0 sha256sum) > "$EVIDENCE/repeat.before.sha256"
if drive scale-repeat unshare -Urn "$BIN" app scale --records "$RECORDS" --app demo-notifier --env staging \
  --replicas 2 --profile "$PROFILE" --calls "$RECORDS/calls.json" \
  --egress "$SCRATCH/platform/egress/allocation.json" --out "$SCRATCH"; then
  echo 'FAIL: repeated scale succeeded' >&2; exit 1
fi
test "$(< "$EVIDENCE/scale-repeat.exit")" = 2
grep -Fx 'refused: replicas: already_set' "$EVIDENCE/scale-repeat.stderr"
test ! -s "$EVIDENCE/scale-repeat.stdout"
(cd "$SCRATCH" && find . -type f -print0 | sort -z | xargs -0 sha256sum) > "$EVIDENCE/repeat.after.sha256"
cmp "$EVIDENCE/repeat.before.sha256" "$EVIDENCE/repeat.after.sha256"
drive scale-render unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --revision "$REVISION"
drive scale-check unshare -Urn "$BIN" records render --records "$RECORDS" --profile "$PROFILE" --out "$SCRATCH" --check
jq -e '.check == true and (.differences | length) == 0' "$EVIDENCE/scale-check.stdout" > "$EVIDENCE/scale.check.assertion.txt"
```

For a separately approved browser journey, GET `/apps/demo-notifier/staging`, expand Operate → Scale, capture the accessible form, edit replicas, and submit its PR-opening button. Capture the action, job output and actual PR diff; do not merge or reconcile without authorisation. A successful job proves a PR opened, not a rollout. Cancel/back and repeat-submit behaviour need separate browser evidence.

## Gotchas

- demo-orders replicas=2 must fail with `invalid: configuration.replicas: a database admits one writer`. That instance cannot seed the successful scale case; its refusal is a required safety case, not a skipped check.
- If either seed no longer matches the stated preconditions, fail the journey; do not silently turn this into a no-op test or invent a new app.
- Pass the shared calls and egress inputs explicitly to preserve subscription/proxy configuration during `app scale`. Run the whole-tree render before final equality; never treat a differing check as success.
- Only replicas are covered here; memory, access and team edits need additional assertions before claiming coverage.
- The CLI uses real writes to the scratch tree, not a dry run. No live resource changes, PRs or kubeconfig reads are required.
- Offline success does not prove Helm applied the release, the browser form works, or the requested pods are Ready.
