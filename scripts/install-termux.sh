#!/usr/bin/env bash
# Android phone (Termux): this phone's own SilverBullet + Syncthing. Run inside Termux.
# Usage: bash scripts/install-termux.sh [--join] [--claude] [--dry-run]
#   --join: another device already has your notes   --claude: login + Claude (MCP) connection
set -euo pipefail
. "$(dirname "$0")/lib-install.sh"
parse_flags "$@"
. "$ROOT/scripts/versions.env"

step "Updating Termux packages (needed before Node and friends work)"
run pkg upgrade -y
run pkg install -y curl unzip procps syncthing proot-distro golang

step "Downloading SilverBullet $SB_VERSION (Linux arm64)"
run mkdir -p "$LG_HOME/bin"
run curl -sSLf -o "$LG_HOME/bin/sb.zip" "https://github.com/silverbulletmd/silverbullet/releases/download/$SB_VERSION/silverbullet-server-linux-aarch64.zip"
run unzip -o -q "$LG_HOME/bin/sb.zip" -d "$LG_HOME/bin"
run rm -f "$LG_HOME/bin/sb.zip"
run ln -sf "$(command -v syncthing || echo "${PREFIX:-/usr}/bin/syncthing")" "$LG_HOME/bin/syncthing"

PROOT=0
if [ "$DRY" != 1 ] && ! "$LG_HOME/bin/silverbullet" version > /dev/null 2>&1; then
  step "SilverBullet can't run directly in Termux; installing Ubuntu (proot-distro) to run it there"
  # Already installed (e.g. for Claude Code)? proot-distro keeps each distro's files here.
  [ -d "${PREFIX:-/data/data/com.termux/files/usr}/var/lib/proot-distro/installed-rootfs/ubuntu" ] || proot-distro install ubuntu
  proot-distro login ubuntu --bind "$HOME:$HOME" -- "$LG_HOME/bin/silverbullet" version > /dev/null \
    || { echo "SilverBullet doesn't run in Ubuntu either. Use the home base or laptop as this phone's server (docs/install.md)."; exit 1; }
  PROOT=1
fi
[ "$DRY" = 1 ] && echo "    (dry run) check SilverBullet runs; else fall back to proot-distro Ubuntu"

step "Building the lifegraph helper (widget API for the Android app)"
run sh -c "cd '$ROOT' && go build -o '$LG_HOME/bin/lifegraph' ./cmd/lifegraph"

prepare_space
step "Configuring SilverBullet for this phone only (localhost, no account)"
write_local_sbdata
setup_syncthing
run sh -c "echo LG_SB_PROOT=$PROOT > '$LG_HOME/device.env'"
setup_claude

cat <<MSG

Done. Start it with:
  set -a; . "$LG_HOME/device.env"; set +a; bash "$ROOT/scripts/start.sh"
Open http://127.0.0.1:3000 in Chrome and choose "Add to Home screen".
Life Graph app/widgets: install the APK, then paste this token in its settings:  $LG_HOME/bin/lifegraph token
Pair this phone with your other devices in Syncthing: http://127.0.0.1:8384 (see docs/install.md).
MSG
