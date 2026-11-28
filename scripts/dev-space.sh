#!/usr/bin/env bash
# Starts SilverBullet on a space folder for development and tests.
# Usage: scripts/dev-space.sh <space-dir> [port]   (default port 3123). Prints READY when it answers.
#
# How it runs without a login (SilverBullet 3.0.1, docs: Dashboard "Servers without accounts"):
# a data folder whose users.json is exactly {} has no accounts; the space's "access" in spaces.json
# decides what visitors may do, here "write". revisions are "disabled" so no .git appears in the space.
# The server listens on 127.0.0.1 only.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SPACE="$(mkdir -p "$1" && cd "$1" && pwd)"
PORT="${2:-3123}"
BIN="$("$ROOT/scripts/get-silverbullet.sh")"
DATA="$SPACE/../.$(basename "$SPACE")-sbdata"
mkdir -p "$DATA"
umask 077
echo '{}' > "$DATA/users.json"
cat > "$DATA/spaces.json" <<JSON
{"dev":{"name":"Life Graph","folder":"$SPACE","binding":{"prefix":""},"access":"write","readOnly":false,
"shell":{"enabled":false,"whitelist":[]},"indexPage":"index","description":"","themeColor":"#fcfcfd",
"headHtml":"","spaceIgnore":"","logPush":false,"revisions":"disabled"}}
JSON
mkdir -p "$SPACE/Library"
rm -rf "$SPACE/Library/LifeGraph"
cp -R "$ROOT/library/LifeGraph" "$SPACE/Library/LifeGraph"
rm -rf "$SPACE/Library/LifeGraph/Starter" "$SPACE/Library/LifeGraph/.stignore" "$SPACE/Library/LifeGraph/lifegraph.plug.js.map"
"$BIN" -L 127.0.0.1 -p "$PORT" "$DATA" > "$DATA/server.log" 2>&1 &
echo $! > "$DATA/pid"
for _ in $(seq 1 60); do
  if curl -sf "http://127.0.0.1:$PORT/.ping" > /dev/null; then echo READY; exit 0; fi
  sleep 0.5
done
echo "SilverBullet did not start, see $DATA/server.log" >&2
exit 1
