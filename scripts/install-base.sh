#!/usr/bin/env bash
# Home base (an always-on Linux computer): SilverBullet with an account, Syncthing, optional claude.ai access.
# Usage: bash scripts/install-base.sh [--join] [--claude] [--dry-run]
#   --join: another device already has your notes   --claude: login + Claude (MCP) connection
# Env: LG_HOME (default ~/lifegraph), LG_ADMIN=user:password (otherwise asked).
set -euo pipefail
. "$(dirname "$0")/lib-install.sh"
parse_flags "$@"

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
setup_claude

cat <<'MSG'

Done. Start it with:
  bash scripts/start.sh            (SilverBullet listens on 127.0.0.1:3000 only)

Reach it from your other devices through Tailscale (HTTPS, tailnet only):
  tailscale serve --bg 3000        then open https://<this-machine>.<your-tailnet>.ts.net
  tailscale serve --bg --https=8443 3001   (widget service for the iPhone/Android apps)
Claude (optional, see docs/install.md):
  * turn on MCP in the SilverBullet Dashboard (Settings -> APIs)
  * claude.ai / Claude app: 'tailscale funnel --bg 3000' and add https://<this-machine>.<your-tailnet>.ts.net/.mcp
    as a custom connector (this makes the base reachable from the internet, behind SilverBullet's login)
MSG
