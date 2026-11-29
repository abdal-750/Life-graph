#!/usr/bin/env bash
# End to end: the single lifegraph program on a fresh folder (real downloads), its widget API, clean stop,
# then the --claude login. Prints PASS/FAIL lines; exits non-zero on failure.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
W="$(mktemp -d "${TMPDIR:-/tmp}/lg-e2e-XXXXXX")"
BIN="$W/lifegraph"
FAILS=0; PID=""
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1${2:+: $2}"; FAILS=$((FAILS + 1)); }
cleanup() { [ -n "$PID" ] && kill "$PID" 2>/dev/null; sleep 1; rm -rf "$W"; }
trap cleanup EXIT
wait_for() { local t=$1; shift; for _ in $(seq 1 "$t"); do "$@" > /dev/null 2>&1 && return 0; sleep 1; done; return 1; }
(cd "$ROOT" && go build -o "$BIN" ./cmd/lifegraph) || { echo "build failed"; exit 1; }
H="$W/home"
start() { "$BIN" run --home "$H" --port 3411 --api-port 3412 --syncthing-gui 127.0.0.1:8411 --no-browser "$@" > "$W/run.out" 2>&1 & PID=$!; }

start
if wait_for 240 curl -sf http://127.0.0.1:3411/.ping; then pass "starts from nothing (downloads, setup)"; else fail "starts from nothing" "$(tail -5 "$W/run.out")"; fi
if [ -e "$H/space/Life Areas.md" ] && [ -e "$H/space/Library/LifeGraph/lifegraph.plug.js" ]; then pass "notes folder prepared"; else fail "notes folder prepared"; fi
if wait_for 30 curl -sf http://127.0.0.1:8411/rest/noauth/health; then pass "syncthing running"; else fail "syncthing running"; fi
TOK="$(cat "$H/api-token")"
w=$(curl -sf -H "Authorization: Bearer $TOK" http://127.0.0.1:3412/api/widgets)
if echo "$w" | grep -q '"unsorted":0'; then pass "widget API answers"; else fail "widget API answers" "$w"; fi
curl -sf -X POST -H "Authorization: Bearer $TOK" -d '{"text":"zebrafinch idea from the widget"}' http://127.0.0.1:3412/api/capture > /dev/null
found() { curl -sf -X POST -H 'X-Sync-Mode: true' -H 'Content-Type: application/json' -d '{"query":"zebrafinch"}' http://127.0.0.1:3411/.search/query | grep -q '"page":"Capture '; }
if wait_for 30 found; then pass "captured note appears in SilverBullet"; else fail "captured note appears in SilverBullet"; fi
if grep -q zebrafinch "$H/logs/"*.log "$W/run.out" 2>/dev/null; then fail "no note text in logs"; else pass "no note text in logs"; fi
kill -TERM "$PID"; wait "$PID" 2>/dev/null; PID=""
sleep 2
if pgrep -f "$H/bin/" > /dev/null; then fail "stop ends SilverBullet and Syncthing" "$(pgrep -af "$H/bin/")"; pkill -f "$H/bin/"; else pass "stop ends SilverBullet and Syncthing"; fi

LG_ADMIN="me:pass-word-123" start --claude
wait_for 60 curl -sf http://127.0.0.1:3411/.ping
fs=$(curl -s -o /dev/null -w '%{http_code}' -H 'X-Sync-Mode: true' http://127.0.0.1:3411/.fs)
meta=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3411/.well-known/oauth-protected-resource/.mcp)
if [ "$fs" = 401 ] && [ "$meta" = 200 ]; then pass "--claude: login required, Claude MCP on"; else fail "--claude" "fs=$fs meta=$meta"; fi
if ls "$H/space" | grep -q "^Capture "; then pass "--claude keeps the notes"; else fail "--claude keeps the notes"; fi

[ "$FAILS" -eq 0 ] && echo "ALL PASS" || echo "$FAILS FAILED"
exit "$FAILS"
