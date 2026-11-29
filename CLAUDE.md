# Life Graph: notes for Claude sessions

Open-source "second brain" for the owner: SilverBullet 3.0.1 + a Life Graph library (3D graph, life areas,
Unsorted inbox, reviews, Claude skills), synced between devices with Syncthing, plus one-file computer program,
Android app and iPhone app with widgets. Design: `docs/superpowers/specs/2026-11-28-life-graph-design.md`.

## Layout
- `plug/` TypeScript SilverBullet plug (3D graph, conflicts, area commands) → built into `library/LifeGraph/lifegraph.plug.js` (committed; rebuild with `npm run build`).
- `library/LifeGraph/` what gets copied into a notes folder: plug, Space Lua (`Queries.md`), templates, skills, starter pages, `.stignore`.
- `cmd/lifegraph` + `internal/` Go: the single-file program (`launcher`), the widget API (`api`), notes logic shared by widgets (`notes`, mirrors `Queries.md` rules), folder setup (`space`, mirrors `scripts/new-space.sh`).
- `scripts/` bash for Termux / home base (`install-termux.sh`, `install-base.sh`, `start.sh`, `claude-account.sh`, `new-space.sh`).
- `android/` native Android app + 5 widgets (no third-party libs). `ios/` SwiftUI app + WidgetKit, shared `LifeGraphKit` package; built on GitHub macOS runners only.
- Docs for the owner: `docs/android-quickstart.md`, `docs/android-app.md`, `docs/computer.md`, `docs/iphone.md`, `docs/install.md`.

## Tests (all must pass)
`npm test` · `npx playwright test --trace off` · `bash scripts/test-sync.sh` · `bash tests/scripts.sh` ·
`go test ./...` · `bash tests/launcher-e2e.sh` · `cd android && gradle :app:testDebugUnitTest :app:lintRelease` ·
iOS: GitHub workflow "iPhone app".

## Rules
- Privacy: notes never leave the owner's devices except what Claude reads through MCP when asked. No note titles/text in logs. Never commit notes, `api-token`, `sbdata/`.
- Rules for "unsorted", "note", conflicts must stay identical in `Queries.md` (Lua), `plug/src/core` (TS) and `internal/notes` (Go).
- Versions are pinned in `scripts/versions.env` and `internal/launcher` (a test checks they match).
- `android/keystore/lifegraph-sideload.jks` is a deliberate sideload key (private repo) so APK updates install over old ones.
