# Life Graph

Open-source notes for your life, built on [SilverBullet](https://silverbullet.md): life areas, note types, an
Unsorted inbox, daily/weekly/quarterly reviews, a 3D graph of your notes, and skills so Claude can add and sort
notes. Every device keeps its own copy and runs its own SilverBullet; Syncthing shares the notes between them.

## Get it

| Where | How |
|---|---|
| Computer (Windows, Mac, Linux) | One file from Releases: `docs/computer.md` |
| Android phone | Termux setup `docs/android-quickstart.md` + app & widgets `docs/android-app.md` |
| iPhone | App & widgets built on your Mac: `docs/iphone.md` |
| Several devices, home base, Claude | `docs/install.md` |

Design: `docs/superpowers/specs/2026-11-28-life-graph-design.md`

## Develop

```bash
npm install
npm run build          # builds library/LifeGraph/lifegraph.plug.js
npm test               # unit tests
npm run check:browser  # browser tests against a real SilverBullet
npm run check:sync     # two devices syncing through Syncthing
go test ./... && bash tests/launcher-e2e.sh   # the lifegraph program
(cd android && gradle :app:testDebugUnitTest :app:assembleRelease)   # Android app
bash scripts/dev-space.sh tmp/space   # a dev space at http://127.0.0.1:3123
```

License: MIT.
