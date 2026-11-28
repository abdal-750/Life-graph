#!/usr/bin/env bash
# Downloads the pinned Syncthing for this OS/arch into tmp/bin/ (cached). Prints the binary path.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
. "$ROOT/scripts/versions.env"
DEST="${1:-$ROOT/tmp/bin}"
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=macos ;; *) echo "unsupported OS" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; *) echo "unsupported arch" >&2; exit 1 ;; esac
BIN="$DEST/syncthing"
if [ -x "$BIN" ] && "$BIN" --version 2>/dev/null | grep -q "v$SYNCTHING_VERSION "; then echo "$BIN"; exit 0; fi
mkdir -p "$DEST"
name="syncthing-$os-$arch-v$SYNCTHING_VERSION"
ext=tar.gz; [ "$os" = macos ] && ext=zip
curl -sSLf -o "$DEST/st.$ext" "https://github.com/syncthing/syncthing/releases/download/v$SYNCTHING_VERSION/$name.$ext"
if [ "$ext" = zip ]; then unzip -o -q "$DEST/st.$ext" -d "$DEST"; else tar xzf "$DEST/st.$ext" -C "$DEST"; fi
cp "$DEST/$name/syncthing" "$BIN"
rm -rf "$DEST/st.$ext" "$DEST/$name"
chmod +x "$BIN"
echo "$BIN"
