#!/data/data/com.termux/files/usr/bin/sh
# Termux:Boot: starts Life Graph when the phone boots.
# Install: mkdir -p ~/.termux/boot && cp ~/Life-graph/scripts/termux-boot.sh ~/.termux/boot/lifegraph && chmod +x ~/.termux/boot/lifegraph
termux-wake-lock
set -a; . "$HOME/lifegraph/device.env"; set +a
exec bash "$HOME/Life-graph/scripts/start.sh"
