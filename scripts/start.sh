#!/usr/bin/env bash
# Starts Life Graph on this device: SilverBullet (this device's own server) + Syncthing, restarting them if they stop.
# Usage: scripts/start.sh            (uses $LG_HOME, default ~/lifegraph)
# Env: LG_HOME, LG_PORT (SilverBullet port, default 3000), LG_LISTEN (default 127.0.0.1),
#      LG_SB_PROOT=1 (Termux: run SilverBullet inside proot-distro Ubuntu).
set -uo pipefail
LG_HOME="${LG_HOME:-$HOME/lifegraph}"
LG_PORT="${LG_PORT:-3000}"
LG_LISTEN="${LG_LISTEN:-127.0.0.1}"
SB="$LG_HOME/bin/silverbullet"
ST="$LG_HOME/bin/syncthing"
LOCK="$LG_HOME/.start.lock"
mkdir -p "$LG_HOME/logs"

if [ -e "$LOCK" ] && kill -0 "$(cat "$LOCK")" 2>/dev/null; then
  echo "Life Graph is already running (pid $(cat "$LOCK"))."; exit 0
fi
echo $$ > "$LOCK"
# Stop only what this script started (never the whole process group: a boot script may run other things too).
stop_all() {
  trap - EXIT INT TERM
  local j kids
  for j in $(jobs -p); do
    kids=$(pgrep -P "$j" 2>/dev/null || true)
    kill "$j" 2>/dev/null
    [ -n "$kids" ] && kill $kids 2>/dev/null
  done
  rm -f "$LOCK"
  exit 0
}
trap stop_all EXIT INT TERM

run_sb() {
  if [ "${LG_SB_PROOT:-0}" = 1 ]; then
    # Termux's home is bound at the same path inside Ubuntu, so the space path in spaces.json works in both.
    proot-distro login ubuntu --bind "$HOME:$HOME" -- "$SB" -L "$LG_LISTEN" -p "$LG_PORT" "$LG_HOME/sbdata"
  else
    "$SB" -L "$LG_LISTEN" -p "$LG_PORT" "$LG_HOME/sbdata"
  fi
}
run_api() { "$LG_HOME/bin/lifegraph" api --home "$LG_HOME"; }
run_st() { "$ST" serve --home "$LG_HOME/syncthing" --no-browser --gui-address=127.0.0.1:8384; }

keep_running() {  # keep_running <name> <function>
  local name=$1 fn=$2 delay=2
  while true; do
    "$fn" >> "$LG_HOME/logs/$name.log" 2>&1
    echo "$(date -Is) $name stopped, restarting in ${delay}s" >> "$LG_HOME/logs/start.log"
    sleep "$delay"; delay=$(( delay < 60 ? delay * 2 : 60 ))
  done
}

keep_running silverbullet run_sb &
keep_running syncthing run_st &
# widget API for the Life Graph app and widgets (built by install-termux.sh)
[ -x "$LG_HOME/bin/lifegraph" ] && keep_running widget-api run_api &
echo "Life Graph running: notes at http://$LG_LISTEN:$LG_PORT  ·  Syncthing at http://127.0.0.1:8384"
wait
