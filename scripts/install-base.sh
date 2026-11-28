#!/usr/bin/env bash
# Home base (an always-on Linux computer): SilverBullet with an account, Syncthing, optional claude.ai access.
# Usage: bash scripts/install-base.sh [--dry-run]
# Env: LG_HOME (default ~/lifegraph), LG_ADMIN=user:password (otherwise asked).
set -euo pipefail
[ "${1:-}" = "--dry-run" ] && DRY=1
. "$(dirname "$0")/lib-install.sh"

step "Downloading SilverBullet and Syncthing into $LG_HOME/bin"
run bash "$ROOT/scripts/get-silverbullet.sh" "$LG_HOME/bin"
run bash "$ROOT/scripts/get-syncthing.sh" "$LG_HOME/bin"
prepare_space

step "Creating the SilverBullet account (needed because the home base is reachable from your other devices)"
if [ "$DRY" = 1 ]; then
  echo "    (dry run) silverbullet setup --admin <you>:<password> --space 'Life Graph' --space-folder $LG_HOME/space $LG_HOME/sbdata"
elif [ ! -e "$LG_HOME/sbdata/users.json" ]; then
  if [ -z "${LG_ADMIN:-}" ]; then
    read -r -p "    Username: " u; read -r -s -p "    Password: " p; echo; LG_ADMIN="$u:$p"
  fi
  "$LG_HOME/bin/silverbullet" setup --admin "$LG_ADMIN" --space "Life Graph" --space-folder "$LG_HOME/space" "$LG_HOME/sbdata" > /dev/null
  chmod 600 "$LG_HOME/sbdata/"*.json
fi
setup_syncthing

TS_IP="$(tailscale ip -4 2>/dev/null | head -1 || true)"
cat <<MSG

Done. Start it with:
  LG_LISTEN=${TS_IP:-<your-tailscale-ip>} bash $ROOT/scripts/start.sh

Then, from any of your devices on Tailscale: http://${TS_IP:-<tailscale-ip>}:3000
Claude (optional, see docs/install.md):
  * turn on MCP in the SilverBullet Dashboard (Settings → APIs)
  * claude.ai / Claude app: run 'tailscale funnel 3000' and add https://<this machine>.<tailnet>.ts.net/.mcp as a custom connector
MSG
