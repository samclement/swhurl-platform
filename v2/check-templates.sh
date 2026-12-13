#!/usr/bin/env bash
# Check every stack/type pair using the production creator's verified Go preparation, without GitHub writes.
set -Eeuo pipefail
if [ "$#" -ne 0 ]; then
  echo 'usage: check-templates.sh (no arguments; checks every stack)' >&2
  exit 2
fi
cd "$(git rev-parse --show-toplevel)"
stacks=v2/contract/stacks.json
names=v2/contract/names.json
app=contract-check

# Refuse a catalogue that would silently leave a stack or type unchecked.
matrix=$(jq -er '
  . as $catalogue
  | (.stacks | keys) as $stacks
  | (.types | keys) as $types
  | if ($stacks | length) == 0 or ($types | length) == 0 then
      error("the catalogue must list stacks and app types")
    elif any(.types[]; (.stacks | length) == 0 or any(.stacks[]; . as $s | $stacks | index($s) == null)) then
      error("every app type must name at least one known stack")
    elif any($stacks[]; . as $s | all($catalogue.types[]; .stacks | index($s) == null)) then
      error("every stack must offer at least one app type")
    else
      $stacks[] as $stack | $types[] as $type
      | [$stack, $type, ($catalogue.types[$type].stacks | index($stack) != null)] | @tsv
    end' "$stacks")

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
v2=${SWHURL_V2:-}
if [ -z "$v2" ]; then
  echo '[INFO] SWHURL_V2 names no binary: building swhurl-v2 from v2/'
  v2="$work/swhurl-v2"
  (cd v2 && GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off CGO_ENABLED=0 go build -o "$v2" ./cmd/swhurl-v2)
fi
team=$(jq -er '.teams | keys_unsorted | .[0] // error("no registered team for the declaration check")' v2-records/teams.json)

while IFS=$'\t' read -r stack type offered; do
  label="$stack/$type"
  dir="$work/$stack-$type"
  prepare=("$v2" app-template prepare --contract "$stacks" --stack "$stack" --type "$type" --app "$app" --out "$dir")
  if [ "$offered" = false ]; then
    status=0
    "${prepare[@]}" >"$work/refusal" 2>&1 || status=$?
    if [ "$status" -ne 2 ] || ! grep -Fq "type \"$type\" is not offered for stack \"$stack\"" "$work/refusal" ||
      [ -e "$dir" ] || [ -L "$dir" ]; then
      echo "[BAD] $label: an unoffered pair was not refused as such" >&2
      cat "$work/refusal" >&2
      exit 1
    fi
    echo "[OK] $label: unoffered pair refused"
    continue
  fi

  echo "[INFO] $label: preparing the pinned template"
  "${prepare[@]}"
  # The released seed readers match these bare key/value lines, not parsed YAML.
  jq -er --arg s "$stack" --arg t "$type" '
    .stacks[$s].revision as $revision | .types[$t].answers
    | "_commit: \($revision)\nkind: \(.kind)\ndatabase: \(.database)\napi: \(.api)\nfrontend: \(.frontend // "none")"' \
    "$stacks" >"$work/provenance"
  diff -u "$work/provenance" "$dir/.copier-answers.yml"
  "$v2" names --catalogue "$names" --app-dir "$dir"
  "$v2" image-declaration --app-dir "$dir" >"$work/label"
  "$v2" declaration --label "$work/label" --app "$app" --team "$team" --exposure private >/dev/null
  echo "[OK] $label: seed metadata, names and instance declaration"
done <<<"$matrix"
