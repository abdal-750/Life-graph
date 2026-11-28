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
printf '#!/bin/sh\nexec sleep 300\n' > "$H/bin/silverbullet"; printf '#!/bin/sh\nexec sleep 301\n' > "$H/bin/syncthing"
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

[ "$FAILS" -eq 0 ] && echo "ALL PASS" || echo "$FAILS FAILED"
exit "$FAILS"
