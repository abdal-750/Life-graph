#!/usr/bin/env bash
# Downloads the pinned SilverBullet server for this OS/arch into tmp/bin/ (cached).
# Usage: scripts/get-silverbullet.sh [dest-dir]   prints the path of the binary.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
. "$ROOT/scripts/versions.env"
DEST="${1:-$ROOT/tmp/bin}"
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "unsupported OS" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) arch=x86_64 ;; aarch64|arm64) arch=aarch64 ;; *) echo "unsupported arch" >&2; exit 1 ;; esac
BIN="$DEST/silverbullet"
if [ -x "$BIN" ] && "$BIN" version 2>/dev/null | grep -q "^$SB_VERSION"; then echo "$BIN"; exit 0; fi
mkdir -p "$DEST"
url="https://github.com/silverbulletmd/silverbullet/releases/download/$SB_VERSION/silverbullet-server-$os-$arch.zip"
curl -sSLf -o "$DEST/sb.zip" "$url"
unzip -o -q "$DEST/sb.zip" -d "$DEST"
rm -f "$DEST/sb.zip"
chmod +x "$BIN"
echo "$BIN"
