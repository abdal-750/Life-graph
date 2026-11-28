# Shared by the install scripts. Sourced, not run.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LG_HOME="${LG_HOME:-$HOME/lifegraph}"
DRY="${DRY:-0}"
step() { echo "==> $*"; }
run() { if [ "$DRY" = 1 ]; then echo "    (dry run) $*"; else "$@"; fi; }

# Writes the no-account SilverBullet config for a device that serves only itself on localhost.
write_local_sbdata() {
  run mkdir -p "$LG_HOME/sbdata"
  if [ "$DRY" = 1 ]; then echo "    (dry run) write $LG_HOME/sbdata/{users,spaces}.json"; return; fi
  [ -e "$LG_HOME/sbdata/users.json" ] && return
  ( umask 077
    echo '{}' > "$LG_HOME/sbdata/users.json"
    cat > "$LG_HOME/sbdata/spaces.json" <<JSON
{"lifegraph":{"name":"Life Graph","folder":"$LG_HOME/space","binding":{"prefix":""},"access":"write","readOnly":false,
"shell":{"enabled":false,"whitelist":[]},"indexPage":"index","description":"","themeColor":"#fcfcfd","headHtml":"",
"spaceIgnore":"","logPush":false,"revisions":"disabled"}}
JSON
  )
}

prepare_space() {
  step "Preparing the notes folder $LG_HOME/space"
  run mkdir -p "$LG_HOME/space"
  run bash "$ROOT/scripts/new-space.sh" "$LG_HOME/space"
}

setup_syncthing() {
  step "Setting up Syncthing (pair devices later at http://127.0.0.1:8384)"
  [ -e "$LG_HOME/syncthing/config.xml" ] || run "$LG_HOME/bin/syncthing" generate --home "$LG_HOME/syncthing" --no-port-probing
}
