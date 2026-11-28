#!/usr/bin/env bash
# Prepares a space folder for Life Graph.
# Usage: scripts/new-space.sh [--join] <space-dir>
#   Installs/updates the library in <space>/Library/LifeGraph: the plug and system pages are replaced;
#   templates, skills and any other files you added or edited there are kept.
#   Without --join (first device): also adds the starter pages (index, Life Areas, Unsorted) if missing.
#   With --join (a device joining an existing setup): no starter pages; they arrive through Syncthing.
#   Always adds this device's .stignore if missing (Syncthing doesn't sync it).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
JOIN=0
if [ "${1:-}" = "--join" ]; then JOIN=1; shift; fi
SPACE="${1:?usage: new-space.sh [--join] <space-dir>}"
SRC="$ROOT/library/LifeGraph"
DST="$SPACE/Library/LifeGraph"
mkdir -p "$DST"

# Managed files: always replaced with this version.
for f in lifegraph.plug.js PLUG.md Queries.md "Suggestion Bar.md"; do cp "$SRC/$f" "$DST/$f"; done
# Owner-editable files: copied only when missing.
for dir in Templates Skills; do
  mkdir -p "$DST/$dir"
  for f in "$SRC/$dir/"*.md; do [ -e "$DST/$dir/$(basename "$f")" ] || cp "$f" "$DST/$dir/"; done
done

if [ "$JOIN" = 0 ]; then
  for f in "$SRC/Starter/"*.md; do [ -e "$SPACE/$(basename "$f")" ] || cp "$f" "$SPACE/"; done
fi
[ -e "$SPACE/.stignore" ] || cp "$SRC/.stignore" "$SPACE/.stignore"
echo "Space ready: $SPACE"
