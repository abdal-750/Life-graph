# Life Graph

Open-source notes for your life, built on [SilverBullet](https://silverbullet.md): life areas, note types, an
Unsorted inbox, daily/weekly/quarterly reviews, a 3D graph of your notes, and skills so Claude can add and sort
notes. Every device keeps its own copy and runs its own SilverBullet; Syncthing shares the notes between them.

- Design: `docs/superpowers/specs/2026-11-28-life-graph-design.md`
- Install: `docs/install.md`

## Develop

```bash
npm install
npm run build          # builds library/LifeGraph/lifegraph.plug.js
npm test               # unit tests
npm run check:browser  # browser tests against a real SilverBullet
npm run check:sync     # two devices syncing through Syncthing
bash scripts/dev-space.sh tmp/space   # a dev space at http://127.0.0.1:3123
```

License: MIT.
