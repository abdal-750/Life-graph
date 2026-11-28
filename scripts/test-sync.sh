#!/usr/bin/env bash
# Two "devices" on one machine: each has its own space, SilverBullet and Syncthing, paired over localhost only
# (no discovery, no relays). Prints PASS/FAIL per check and exits non-zero if any check fails.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ST="$("$ROOT/scripts/get-syncthing.sh")"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/lg-sync-XXXXXX")"
FAILS=0
PIDS=()
cleanup() { for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done; for d in "$WORK"/.*-sbdata; do [ -f "$d/pid" ] && kill "$(cat "$d/pid")" 2>/dev/null; done; sleep 1; rm -rf "$WORK"; }
trap cleanup EXIT

pass() { echo "PASS $1"; }
fail() { echo "FAIL $1${2:+: $2}"; FAILS=$((FAILS + 1)); }
# wait_for <seconds> <command...>: retries until the command succeeds
wait_for() { local t=$1; shift; for _ in $(seq 1 "$t"); do "$@" > /dev/null 2>&1 && return 0; sleep 1; done; return 1; }

declare -A SBPORT=([a]=3201 [b]=3202) GUI=([a]=8391 [b]=8392) SYNC=([a]=22101 [b]=22102) KEY ID
for d in a b; do
  mkdir -p "$WORK/$d"
  bash "$ROOT/scripts/new-space.sh" "$WORK/$d" > /dev/null
  bash "$ROOT/scripts/dev-space.sh" "$WORK/$d" "${SBPORT[$d]}" > /dev/null || { echo "SilverBullet $d did not start"; exit 1; }
  "$ST" generate --home "$WORK/st-$d" --no-port-probing > /dev/null 2>&1
  KEY[$d]=$(sed -n 's:.*<apikey>\(.*\)</apikey>.*:\1:p' "$WORK/st-$d/config.xml")
  ID[$d]=$("$ST" device-id --home "$WORK/st-$d")
  STNODEFAULTFOLDER=1 "$ST" serve --home "$WORK/st-$d" --no-browser --gui-address="127.0.0.1:${GUI[$d]}" > "$WORK/st-$d.log" 2>&1 &
  PIDS+=($!)
done

api() { local d=$1 method=$2 path=$3 body=${4:-}; curl -sf -X "$method" -H "X-API-Key: ${KEY[$d]}" -H 'Content-Type: application/json' ${body:+-d "$body"} "http://127.0.0.1:${GUI[$d]}$path"; }
for d in a b; do wait_for 30 api "$d" GET /rest/system/ping || { echo "Syncthing $d did not start"; exit 1; }; done

for d in a b; do
  o=$([ "$d" = a ] && echo b || echo a)
  api "$d" PATCH /rest/config/options "{\"listenAddresses\":[\"tcp://127.0.0.1:${SYNC[$d]}\"],\"globalAnnounceEnabled\":false,\"localAnnounceEnabled\":false,\"relaysEnabled\":false,\"natEnabled\":false,\"urAccepted\":-1,\"crashReportingEnabled\":false,\"autoUpgradeIntervalH\":0}" > /dev/null
  api "$d" POST /rest/config/devices "{\"deviceID\":\"${ID[$o]}\",\"name\":\"$o\",\"addresses\":[\"tcp://127.0.0.1:${SYNC[$o]}\"]}" > /dev/null
  api "$d" POST /rest/config/folders "{\"id\":\"lifegraph\",\"label\":\"Life Graph\",\"path\":\"$WORK/$d\",\"devices\":[{\"deviceID\":\"${ID[a]}\"},{\"deviceID\":\"${ID[b]}\"}],\"rescanIntervalS\":5,\"fsWatcherEnabled\":true,\"fsWatcherDelayS\":1}" > /dev/null
done

sb() { local d=$1; shift; curl -sf -H 'X-Sync-Mode: true' "$@" ; }
ls_b() { sb b "http://127.0.0.1:${SBPORT[b]}/.fs"; }
has_b() { ls_b | grep -q "\"name\":\"$1\""; }

# 1. A note written on A shows up on B
sb a -X PUT --data-binary $'---\narea: Work\n---\nkiwiplanet travels\n' "http://127.0.0.1:${SBPORT[a]}/.fs/Travel.md" > /dev/null
if wait_for 90 has_b Travel.md; then pass "note travels"; else fail "note travels"; fi

# 2. B's SilverBullet indexes the file Syncthing wrote
search_b() { sb b -X POST -H 'Content-Type: application/json' -d '{"query":"kiwiplanet"}' "http://127.0.0.1:${SBPORT[b]}/.search/query" | grep -q '"page":"Travel"'; }
if wait_for 60 search_b; then pass "index picks it up"; else fail "index picks it up"; fi

# 3. The library travels too
if has_b "Library/LifeGraph/lifegraph.plug.js"; then pass "library syncs"; else fail "library syncs"; fi

# 4. Editing the same note on both while apart makes a conflict copy that Life Graph recognises
for d in a b; do api "$d" PATCH /rest/config/folders/lifegraph '{"paused":true}' > /dev/null; done
sleep 2
sb a -X PUT --data-binary $'from device a\n' "http://127.0.0.1:${SBPORT[a]}/.fs/Clash.md" > /dev/null
sleep 2
sb b -X PUT --data-binary $'from device b\n' "http://127.0.0.1:${SBPORT[b]}/.fs/Clash.md" > /dev/null
sleep 2
for d in a b; do api "$d" PATCH /rest/config/folders/lifegraph '{"paused":false}' > /dev/null; done
conflict_seen() {
  for d in a b; do
    ls "$WORK/$d" | (cd "$ROOT" && node --import tsx -e '
      import { findConflicts } from "./plug/src/core/conflicts.ts";
      import { readFileSync } from "node:fs";
      const names = readFileSync(0, "utf8").split("\n").filter(Boolean);
      process.exit(findConflicts(names).some((c) => c.original === "Clash.md") ? 0 : 1);') && return 0
  done
  return 1
}
if wait_for 90 conflict_seen; then pass "conflict appears"; else fail "conflict appears" "$(ls "$WORK/a" "$WORK/b" | tr '\n' ' ')"; fi

[ "$FAILS" -eq 0 ] && echo "ALL PASS" || echo "$FAILS FAILED"
exit "$FAILS"
