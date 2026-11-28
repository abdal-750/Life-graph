#!/usr/bin/env bash
# Gives this device's SilverBullet a login account and turns on its Claude (MCP) connection.
# Works on a fresh install and on a phone that was installed without an account; your notes are not touched.
# Usage: bash scripts/claude-account.sh        (asks for a username and password)
# Env: LG_HOME (default ~/lifegraph), LG_ADMIN=user:password (skips the questions).
# Stop Life Graph (Ctrl+C in its Termux tab) before running this, then start it again.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LG_HOME="${LG_HOME:-$HOME/lifegraph}"
DATA="$LG_HOME/sbdata"
SB="$LG_HOME/bin/silverbullet"
PROOT=0
[ -f "$LG_HOME/device.env" ] && PROOT="$(sed -n 's/^LG_SB_PROOT=//p' "$LG_HOME/device.env")"

if [ -e "$LG_HOME/.start.lock" ] && kill -0 "$(cat "$LG_HOME/.start.lock")" 2>/dev/null; then
  echo "Life Graph is running. Stop it first (Ctrl+C in its Termux tab), then run this again."; exit 1
fi

sb() {
  if [ "${PROOT:-0}" = 1 ]; then proot-distro login ubuntu --bind "$HOME:$HOME" -- "$SB" "$@"; else "$SB" "$@"; fi
}

if [ -s "$DATA/users.json" ] && [ "$(tr -d ' \n' < "$DATA/users.json")" != "{}" ]; then
  echo "This device already has an account."
else
  if [ -z "${LG_ADMIN:-}" ]; then
    read -r -p "Choose a username: " u
    read -r -s -p "Choose a password (at least 8 characters): " p; echo
    LG_ADMIN="$u:$p"
  fi
  # 'setup' needs a data folder without users.json/spaces.json; the old no-account files are replaced.
  rm -f "$DATA/users.json" "$DATA/spaces.json"
  mkdir -p "$DATA" "$LG_HOME/space"
  sb setup --admin "$LG_ADMIN" --space "Life Graph" --space-folder "$LG_HOME/space" "$DATA" > /dev/null
  echo "Account created."
fi

# Turn on MCP (the Dashboard's Settings -> APIs switch) in server.json.
if grep -q '"mcp": *false' "$DATA/server.json" 2>/dev/null; then
  sed -i 's/"mcp": *false/"mcp": true/' "$DATA/server.json"
fi
grep -q '"mcp": *true' "$DATA/server.json" || { echo "Could not turn on MCP in $DATA/server.json" >&2; exit 1; }
chmod 600 "$DATA/"*.json
echo "Claude connection (MCP) is on."
cat <<'MSG'

Next:
  1. Start Life Graph again and sign in at http://127.0.0.1:3000 with the account you just made.
  2. In Claude Code on this phone (inside Ubuntu):
       claude mcp add --transport http silverbullet http://127.0.0.1:3000/.mcp
     then type /mcp, choose silverbullet, and sign in + Allow in the browser page that opens.
MSG
