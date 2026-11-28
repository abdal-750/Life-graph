#!/usr/bin/env bash
# Prepares a space folder for Life Graph: copies the library and, if missing, the starter pages and .stignore.
# Usage: scripts/new-space.sh <space-dir>
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SPACE="$1"
mkdir -p "$SPACE/Library"
rm -rf "$SPACE/Library/LifeGraph"
cp -R "$ROOT/library/LifeGraph" "$SPACE/Library/LifeGraph"
rm -f "$SPACE/Library/LifeGraph/lifegraph.plug.js.map" "$SPACE/Library/LifeGraph/.stignore"
rm -rf "$SPACE/Library/LifeGraph/Starter"
for f in "$ROOT/library/LifeGraph/Starter/"*.md; do
  [ -e "$SPACE/$(basename "$f")" ] || cp "$f" "$SPACE/"
done
[ -e "$SPACE/.stignore" ] || cp "$ROOT/library/LifeGraph/.stignore" "$SPACE/.stignore"
echo "Space ready: $SPACE"
