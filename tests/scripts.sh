#!/usr/bin/env bash
# Offline checks for the device scripts. Prints PASS/FAIL per check; exits non-zero on any failure.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
W="$(mktemp -d "${TMPDIR:-/tmp}/lg-scripts-XXXXXX")"
trap 'rm -rf "$W"' EXIT
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1${2:+: $2}"; FAILS=$((FAILS + 1)); }

# new-space --join: library and .stignore, but no starter pages (they arrive from the other devices)
bash "$ROOT/scripts/new-space.sh" --join "$W/join" > /dev/null
if [ -e "$W/join/Library/LifeGraph/lifegraph.plug.js" ] && [ -e "$W/join/.stignore" ] \
   && [ ! -e "$W/join/Life Areas.md" ] && [ ! -e "$W/join/index.md" ] && [ ! -e "$W/join/Unsorted.md" ]; then
  pass "join mode skips starter pages"; else fail "join mode skips starter pages" "$(ls -A "$W/join" | tr '\n' ' ')"; fi

# re-running new-space keeps the owner's edited templates and skills, and their own files in the folder
bash "$ROOT/scripts/new-space.sh" "$W/space" > /dev/null
echo "my template" > "$W/space/Library/LifeGraph/Templates/Project.md"
echo "mine" > "$W/space/Library/LifeGraph/My Extra.md"
bash "$ROOT/scripts/new-space.sh" "$W/space" > /dev/null
if [ "$(cat "$W/space/Library/LifeGraph/Templates/Project.md")" = "my template" ] && [ -e "$W/space/Library/LifeGraph/My Extra.md" ] \
   && cmp -s "$ROOT/library/LifeGraph/lifegraph.plug.js" "$W/space/Library/LifeGraph/lifegraph.plug.js"; then
  pass "rerun keeps edits and updates the plug"; else fail "rerun keeps edits and updates the plug"; fi

# start.sh: stopping it stops its services and nothing else in its process group
H="$W/home"; mkdir -p "$H/bin"
printf '#!/bin/sh\nexec sleep 300\n' > "$H/bin/silverbullet"; printf '#!/bin/sh\nexec sleep 301\n' > "$H/bin/syncthing"; printf '#!/bin/sh\nexec sleep 300\n' > "$H/bin/lifegraph"
chmod +x "$H/bin/"*
bash -c "
  sleep 302 & SIB=\$!
  LG_HOME='$H' bash '$ROOT/scripts/start.sh' > '$W/start.out' 2>&1 & S=\$!
  sleep 2; kill -TERM \$S; sleep 2
  if kill -0 \$SIB 2>/dev/null; then echo sibling-alive > '$W/sib'; kill \$SIB; fi
" 2>/dev/null
sleep 1
if [ -e "$W/sib" ]; then pass "stop spares other processes"; else fail "stop spares other processes"; fi
if pgrep -f "sleep 30[01]" > /dev/null; then fail "stop ends its services" "$(pgrep -af 'sleep 30[01]')"; pkill -f "sleep 30[01]"; else pass "stop ends its services"; fi
if [ ! -e "$H/.start.lock" ]; then pass "lock removed"; else fail "lock removed"; fi

# claude-account.sh: turns a no-account phone install into one with a login and Claude's MCP switched on,
# keeping the notes folder as it is
SBBIN="$(bash "$ROOT/scripts/get-silverbullet.sh")"
A="$W/acct"; mkdir -p "$A/bin"; ln -s "$SBBIN" "$A/bin/silverbullet"
bash "$ROOT/scripts/new-space.sh" "$A/space" > /dev/null
echo "my note" > "$A/space/Mine.md"
mkdir -p "$A/sbdata"; echo '{}' > "$A/sbdata/users.json"; echo '{}' > "$A/sbdata/spaces.json"
echo "LG_SB_PROOT=0" > "$A/device.env"
if LG_HOME="$A" LG_ADMIN="me:pass-word-123" bash "$ROOT/scripts/claude-account.sh" > "$W/acct.out" 2>&1; then
  "$SBBIN" -L 127.0.0.1 -p 3290 "$A/sbdata" > "$W/acct-sb.log" 2>&1 & SBPID=$!
  for _ in $(seq 1 40); do curl -sf http://127.0.0.1:3290/.ping > /dev/null && break; sleep 0.5; done
  fs=$(curl -s -o /dev/null -w '%{http_code}' -H 'X-Sync-Mode: true' http://127.0.0.1:3290/.fs)
  meta=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3290/.well-known/oauth-protected-resource/.mcp)
  mcp=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:3290/.mcp)
  kill $SBPID 2>/dev/null
  if [ "$fs" = 401 ]; then pass "account: notes need a login"; else fail "account: notes need a login" "$fs"; fi
  if [ "$meta" = 200 ] && [ "$mcp" = 401 ]; then pass "account: Claude MCP is on and asks for sign-in"; else fail "account: Claude MCP is on and asks for sign-in" "meta=$meta mcp=$mcp"; fi
  if [ "$(cat "$A/space/Mine.md")" = "my note" ] && [ ! -e "$A/space/Journal" ]; then pass "account: notes folder untouched"; else fail "account: notes folder untouched" "$(ls -A "$A/space" | tr '\n' ' ')"; fi
  if [ "$(stat -c %a "$A/sbdata/users.json")" = 600 ]; then pass "account: config is private"; else fail "account: config is private"; fi
else
  fail "claude-account.sh runs" "$(tail -3 "$W/acct.out")"
fi

[ "$FAILS" -eq 0 ] && echo "ALL PASS" || echo "$FAILS FAILED"
exit "$FAILS"
