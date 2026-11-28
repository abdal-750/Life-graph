# Life Graph Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A SilverBullet library (`Library/LifeGraph/`) that adds life areas, note types, an Unsorted inbox, reviews, a 3D graph, a Conflicts page and Claude skill pages, plus scripts that run it on every device with Syncthing.

**Architecture:** Everything we ship lives inside the space, so Syncthing carries it to every device with the notes. A TypeScript plug (`lifegraph.plug.js`) holds the 3D graph, conflict handling and commands; the logic is pure functions in `plug/src/core/` with unit tests, and thin SilverBullet glue in `plug/src/sb/`. Templates, queries and skills are Markdown/Space Lua pages.

**Tech Stack:** SilverBullet 3.0.1 (pinned), TypeScript, SilverBullet plug compiler (from `silverbullet-plug-template`), `3d-force-graph` (bundled), `yaml`, Vitest, Syncthing, Bash, Playwright (pre-installed Chromium) for checks.

**Spec:** `docs/superpowers/specs/2026-11-28-life-graph-design.md`

## Global Constraints

- SilverBullet version: **3.0.1**, pinned in `scripts/versions.env` (`SB_VERSION=3.0.1`); Syncthing version pinned in the same file.
- Plugs load only from `Library/`: the build writes `library/LifeGraph/lifegraph.plug.js`.
- The plug makes **no network requests**: every dependency is bundled; no CDN URLs anywhere in `plug/` or `library/`.
- No note titles or note text in any log line (`console.log` in the plug logs counts and kinds only).
- Note data (`space/`, test spaces) is never committed; `.gitignore` covers `space/`, `tmp/`, `node_modules/`.
- Frontmatter keys exactly: `type` (`journal|project|person|decision|note`), `area`, `suggested_area`, `private`.
- Default areas and colors: Health `#2e7d32`, Work `#1565c0`, Money `#f9a825`, Relationships `#c2185b`, Learning `#6a1b9a`, Home `#6d4c41`, Fun `#ef6c00`. Unsorted/unknown: `#9e9e9e`.
- Settings live in the `Life Areas` page frontmatter under `lifegraph:` (`areas`, `auto_accept: false`, `node_cap: 500`).
- Journal pages: `Journal/YYYY-MM-DD`.
- License: MIT (my call, stated in the README).

## Review Focus

1. A page with no frontmatter or broken YAML: treated as unsorted note, never throws (Task 2 test `parseNoteMeta tolerates broken yaml`).
2. A note whose `area` is not in `Life Areas` (renamed or deleted area): grey node, counted under "unknown area", not dropped (Task 3 test `unknown area is grey and kept`).
3. Arabic names and names with spaces in pages, links and conflict filenames (Task 3 test `arabic page names`, Task 5 test `parses arabic conflict name`).
4. A space bigger than `node_cap` on a phone: cap honored, most-linked kept, hidden count reported (Task 3 test `cap keeps most linked`).
5. Links to pages that don't exist, self-links and duplicate links: dropped/deduplicated, no phantom nodes (Task 3 test `drops dangling self and duplicate links`).

---

### Task 1: Repo scaffold, plug build and dev space

**Files:**
- Create: `README.md`, `LICENSE`, `.gitignore`, `package.json`, `tsconfig.json`, `vitest.config.ts`
- Create: `plug/lifegraph.plug.yaml`, `plug/src/sb/hello.ts`
- Create: `scripts/versions.env`, `scripts/get-silverbullet.sh`, `scripts/build.sh`, `scripts/dev-space.sh`
- Create: `library/LifeGraph/README.md` (library page: what it is)
- Test: `tests/smoke.spec.ts` (Playwright, run with `npm run check:browser`)

**Interfaces:**
- Produces: `npm run build` → `library/LifeGraph/lifegraph.plug.js`; `npm test` (Vitest, `plug/src/core/**/*.test.ts`); `bash scripts/dev-space.sh <dir>` starts SilverBullet 3.0.1 on `<dir>` at `http://localhost:3123` with `library/` copied to `<dir>/Library/`, no accounts, write access for local visitors, and prints `READY` when `/.ping` answers; `scripts/get-silverbullet.sh` downloads `silverbullet-server-<os>-<arch>.zip` for `SB_VERSION` into `tmp/bin/` (cached).

- [ ] **Step 1:** Copy the build setup from `silverbulletmd/silverbullet-plug-template` (package.json scripts, plug compiler dependency) into this repo, renamed to `lifegraph`; manifest output path `library/LifeGraph/lifegraph.plug.js`.
- [ ] **Step 2:** Add command `Life Graph: About` in `plug/src/sb/hello.ts` that flashes `Life Graph loaded`.
- [ ] **Step 3:** Write `scripts/dev-space.sh`: find out from the 3.0.1 docs (`Administration/Server/Configuration`, `Dashboard#Servers without accounts`) how to start a space with no accounts and write access without the first-run wizard; record the exact flags/files in a comment.
- [ ] **Step 4:** Write `tests/smoke.spec.ts`: start dev space on a temp dir, open it in Chromium, run `Life Graph: About` from the command palette, expect text `Life Graph loaded`.
- [ ] **Step 5:** Run `npm run build && npm run check:browser`. Expected: 1 passed.
- [ ] **Step 6:** Commit `chore: scaffold life graph plug and dev space`.

### Task 2: Note metadata and areas

**Files:**
- Create: `plug/src/core/meta.ts`, `plug/src/core/meta.test.ts`

**Interfaces:**
- Produces:
  - `type NoteType = "journal" | "project" | "person" | "decision" | "note"`
  - `interface NoteMeta { type: NoteType; area?: string; suggestedArea?: string; private: boolean }`
  - `interface Area { name: string; color: string }`
  - `interface Settings { areas: Area[]; autoAccept: boolean; nodeCap: number }`
  - `parseNoteMeta(frontmatter: unknown): NoteMeta` (missing/invalid `type` → `"note"`)
  - `splitFrontmatter(pageText: string): { data: Record<string, unknown>; body: string; ok: boolean }`
  - `parseSettings(lifeAreasPageText: string): Settings` (falls back to the defaults in Global Constraints)
  - `setArea(pageText: string, area: string): string` (sets `area`, removes `suggested_area`, keeps every other key and the body byte-for-byte)
  - `setSuggestedArea(pageText: string, area: string): string`
  - `UNSORTED_COLOR = "#9e9e9e"`

- [ ] **Step 1: Write failing tests**: `parseNoteMeta reads all fields`; `parseNoteMeta tolerates broken yaml` (`splitFrontmatter("---\na: [\n---\nbody")` → `ok: false`, body kept; `parseNoteMeta({})` → `{type:"note", private:false}`); `parseSettings defaults` (empty page → 7 default areas, `autoAccept:false`, `nodeCap:500`); `setArea adds frontmatter to a page without it`; `setArea removes suggested_area and keeps other keys and body`; `setArea keeps arabic body intact`.
- [ ] **Step 2:** `npm test -- meta` → FAIL (module missing).
- [ ] **Step 3:** Implement with the `yaml` package; preserve key order.
- [ ] **Step 4:** `npm test -- meta` → PASS.
- [ ] **Step 5:** Commit `feat: note metadata, settings and area edits`.

### Task 3: Graph builder

**Files:**
- Create: `plug/src/core/graph.ts`, `plug/src/core/graph.test.ts`

**Interfaces:**
- Consumes: `NoteMeta`, `Settings`, `UNSORTED_COLOR` (Task 2)
- Produces:
  - `interface PageInfo { name: string; meta: NoteMeta }`
  - `interface LinkInfo { from: string; to: string }`
  - `interface GraphOptions { areas?: string[]; types?: NoteType[]; cap: number }` (`areas` may include `"Unsorted"`)
  - `interface GraphNode { id: string; area: string | null; color: string; degree: number; type: NoteType; unknownArea: boolean }`
  - `interface GraphData { nodes: GraphNode[]; links: { source: string; target: string }[]; hidden: number }`
  - `buildGraph(pages: PageInfo[], links: LinkInfo[], settings: Settings, opts: GraphOptions): GraphData`

- [ ] **Step 1: Write failing tests**: `colors by area`; `unsorted is grey`; `unknown area is grey and kept` (`unknownArea: true`); `drops dangling self and duplicate links` (link to missing page, A→A, A→B twice, A→B + B→A count as one edge); `degree counts unique neighbours`; `filters by area including Unsorted`; `filters by type`; `cap keeps most linked` (600 pages, cap 500 → 500 nodes, `hidden: 100`, the 500 highest-degree kept, ties by name); `links to hidden nodes are removed`; `arabic page names` (`"مشروع/خطة"` ids survive unchanged).
- [ ] **Step 2:** `npm test -- graph` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `npm test -- graph` → PASS.
- [ ] **Step 5:** Commit `feat: graph builder with filters and node cap`.

### Task 4: 3D graph view

**Files:**
- Create: `plug/src/sb/graph3d.ts` (command + data loading), `plug/src/ui/graph3d.html`, `plug/src/ui/graph3d.client.ts` (runs in the panel; bundled with `3d-force-graph`)
- Modify: `plug/lifegraph.plug.yaml` (command `Life Graph: 3D Graph`, key `Ctrl-Alt-g`)
- Test: `tests/graph3d.spec.ts`

**Interfaces:**
- Consumes: `buildGraph`, `parseNoteMeta`, `parseSettings` (Tasks 2–3); SilverBullet syscalls `space.listPages`, `index.pages()`, `index.links()` (or `index.queryLuaObjects`), `space.readPage("Life Areas")`, `editor.showPanel("modal", 1, html, script)`, `editor.navigate`.
- Produces: command `Life Graph: 3D Graph`; panel element ids `lg-graph`, `lg-filter-area`, `lg-filter-type`, `lg-search`, `lg-hidden` (Task 8 docs and tests reference them).

- [ ] **Step 1:** Write `tests/graph3d.spec.ts`: dev space with 3 pages (`A` area Work linking `B`, `B` area Health, `C` no area), run the command, expect `canvas` inside `#lg-graph`, `#lg-hidden` text `0 hidden`, choosing `Work` in `#lg-filter-area` leaves 1 node (read from `window.__lgGraph.nodes.length`, a test hook the client sets), typing `B` in `#lg-search` + Enter focuses `B`, clicking a node navigates (assert the editor URL becomes `/B` when `window.__lgOpen("B")` is called).
- [ ] **Step 2:** `npm run build && npm run check:browser -- graph3d` → FAIL.
- [ ] **Step 3:** Implement: plug loads pages + links, builds `GraphData`, injects it and the bundled client into the panel. Node size `1 + log2(1 + degree)`; labels on hover; touch rotate/zoom come from the library defaults. Hidden-count text: `<n> hidden (cap <cap>)`.
- [ ] **Step 4:** `npm run check:browser -- graph3d` → PASS. Take a screenshot to `tmp/graph3d.png` and look at it.
- [ ] **Step 5:** Commit `feat: 3D graph view`.

### Task 5: Sync conflicts

**Files:**
- Create: `plug/src/core/conflicts.ts`, `plug/src/core/conflicts.test.ts`, `plug/src/sb/conflicts.ts`
- Modify: `plug/lifegraph.plug.yaml` (command `Life Graph: Conflicts`)
- Test: `tests/conflicts.spec.ts`

**Interfaces:**
- Produces:
  - `interface Conflict { original: string; copy: string; date: string; device: string }` (paths with `.md`)
  - `findConflicts(paths: string[]): Conflict[]` — matches Syncthing's `<name>.sync-conflict-<YYYYMMDD>-<HHMMSS>-<DEVICEID7>.md`
  - `type Resolution = "keep-original" | "keep-copy" | "keep-both"`
  - `resolutionOps(c: Conflict, r: Resolution, copyText: string): { write?: { path: string; text: string }; delete?: string[] }` — keep-original: delete copy; keep-copy: write copy text to original, delete copy; keep-both: write copy to `<name> (conflict <date> <device>).md`, delete copy. Never deletes the original.
  - `conflictCount(paths: string[]): number`

- [ ] **Step 1: Write failing tests**: `finds a syncthing conflict`; `ignores normal files that contain sync-conflict elsewhere in the name`; `parses arabic conflict name` (`مذكرة.sync-conflict-20261128-101500-ABCDEFG.md`); `parses names in folders`; each of the three `resolutionOps` cases; `never deletes the original`.
- [ ] **Step 2:** `npm test -- conflicts` → FAIL.
- [ ] **Step 3:** Implement core; then `plug/src/sb/conflicts.ts`: command opens a modal listing conflicts, each with both texts side by side and three buttons (`Keep this device's`, `Keep other device's`, `Keep both`), applying ops with `space.writeFile`/`space.deleteFile`. Empty state text: `No sync conflicts`.
- [ ] **Step 4:** `tests/conflicts.spec.ts`: dev space containing `Note.md` and `Note.sync-conflict-20261128-101500-ABCDEFG.md`; run command, click `Keep both`; expect `Note.md` unchanged and `Note (conflict 20261128 ABCDEFG).md` present via `GET /.fs`. Run `npm test -- conflicts && npm run check:browser -- conflicts` → PASS.
- [ ] **Step 5:** Commit `feat: sync conflict review`.

### Task 6: Area commands and suggestion bar

**Files:**
- Create: `plug/src/sb/areas.ts`, `library/LifeGraph/Suggestion Bar.md` (Space Lua top widget)
- Modify: `plug/lifegraph.plug.yaml` (commands `Life Graph: Set Area`, `Life Graph: Accept Suggestion`, `Life Graph: Open Unsorted`, `Life Graph: New Note`)
- Test: `tests/areas.spec.ts`

**Interfaces:**
- Consumes: `setArea`, `parseSettings`, `parseNoteMeta` (Task 2); syscalls `editor.filterBox`, `editor.getText`/`editor.setText` (or `space.writePage`), `editor.navigate`.
- Produces: the four commands; `Life Graph: New Note` asks type then title, creates the page from `Library/LifeGraph/Templates/<Type>` with `type` set, opens it.

- [ ] **Step 1:** Write `tests/areas.spec.ts`: page with `suggested_area: Work` shows a bar reading `Suggested area: Work` with buttons `Accept` and `Change`; `Accept` → frontmatter has `area: Work`, no `suggested_area`, bar gone; `Set Area` on a page with none → picker lists the 7 default areas, choosing `Health` writes `area: Health`; `New Note` → `Project` + `Garden` creates `Garden` with `type: project`.
- [ ] **Step 2:** `npm run build && npm run check:browser -- areas` → FAIL.
- [ ] **Step 3:** Implement commands and the top widget (the widget only reads frontmatter and calls the commands).
- [ ] **Step 4:** `npm run check:browser -- areas` → PASS.
- [ ] **Step 5:** Commit `feat: area commands and suggestion bar`.

### Task 7: Life OS pages and Claude skills

**Files:**
- Create in `library/LifeGraph/`: `Templates/Journal.md`, `Templates/Project.md`, `Templates/Person.md`, `Templates/Decision.md`, `Templates/Note.md`, `Templates/Weekly Review.md`, `Templates/Quarterly Review.md`, `Queries.md` (Space Lua: `lifegraph.unsorted()`, `lifegraph.changedSince(days)`, `lifegraph.byArea()`), `Starter/Life Areas.md`, `Starter/Unsorted.md`, `Starter/index.md`, `Skills/Add a Note.md`, `Skills/Journal.md`, `Skills/Sort the Inbox.md`, `Skills/Weekly Review.md`, `.stignore`
- Create: `scripts/new-space.sh` (copies `library/` to `<space>/Library/`, `Starter/*` to the space root if missing, `.stignore` to the space root)
- Test: `tests/library.spec.ts`

**Interfaces:**
- Consumes: frontmatter keys and settings format (Global Constraints).
- Produces: pages `Life Areas`, `Unsorted`, `index` in a new space; skill pages tagged `meta/skill` with a `description` each; `lifegraph.*` Lua functions used by the review templates.

Content rules: Unsorted = pages outside `Library/` and `Journal/` with no `area`, newest first, showing `suggested_area`. Daily journal template sections: `## Today`, `## Tasks` (`- [ ]`), `## Notes`, plus a line with the Unsorted and conflict counts. Weekly review: pages changed in the last 7 days grouped by area, Unsorted count, open tasks. Quarterly: same over 90 days plus count per area. `Sort the Inbox` skill: list Unsorted via `search`/`read`, skip `private: true`, write `suggested_area` (or `area` when `auto_accept: true`) using only names from `Life Areas`, never change the body, report what was done. `Add a Note`/`Journal`: which template and frontmatter to use, journal path `Journal/YYYY-MM-DD`, append under `## Notes`. `.stignore`: ignore SilverBullet cache/index folders found in Task 1 (list them), `*.tmp`.

- [ ] **Step 1:** Write `tests/library.spec.ts`: `new-space.sh` on a temp dir, start dev space; `GET /.help` (no auth in dev) lists the 4 skills by name; in Chromium, `Unsorted` lists a page without area and not one with an area or one under `Journal/`; a page with `area: Work` changed today appears under `Work` on a page rendered from `Weekly Review`.
- [ ] **Step 2:** `npm run check:browser -- library` → FAIL.
- [ ] **Step 3:** Write the pages and script.
- [ ] **Step 4:** `npm run check:browser -- library` → PASS.
- [ ] **Step 5:** Commit `feat: life OS templates, reviews and Claude skills`.

### Task 8: Sync check, device scripts and install guide

**Files:**
- Create: `scripts/test-sync.sh`, `scripts/install-termux.sh`, `scripts/install-base.sh`, `scripts/start.sh`, `docs/install.md`
- Modify: `README.md`, `package.json` (`check:sync`)

**Interfaces:**
- Consumes: `get-silverbullet.sh`, `new-space.sh`, `versions.env`, `findConflicts` (via `node --import tsx -e`).
- Produces: `bash scripts/start.sh <space>` (starts SilverBullet on localhost and Syncthing, restart loop, lock file, same pattern as the owner's WhatsApp bot `termux/start.sh`); `install-termux.sh` (pkg upgrade, `pkg install syncthing nodejs`, downloads SB linux-arm64; if it can't execute under Termux, installs it inside `proot-distro` Ubuntu and makes `start.sh` launch it there); `install-base.sh` (Linux; SilverBullet with an account listening on the Tailscale address, Syncthing, optional `tailscale funnel` instructions for claude.ai).

- [ ] **Step 1:** Write `scripts/test-sync.sh`: two temp spaces A/B, two SilverBullet servers (ports 3201/3202), two Syncthing instances with separate homes and GUI ports, paired via their REST API on localhost, sharing the space folders with the `.stignore`. Checks, each printing `PASS <name>` or `FAIL <name>` and exiting non-zero on any fail: `note travels` (PUT `/.fs/Travel.md` on A appears in B's `GET /.fs` within 60 s); `index picks it up` (B's `POST /.search/query {"query":"Travel"}` finds it within 60 s — if not, record it: this is the spec's open question and needs a fix before continuing); `conflict appears` (pause folder on both, edit `Clash.md` on A and B, resume; within 60 s B has a file `findConflicts` recognises); `library syncs` (A's `Library/LifeGraph/lifegraph.plug.js` present on B).
- [ ] **Step 2:** Run `npm run check:sync`. Expected: 4 PASS lines. Fix and rerun until they pass.
- [ ] **Step 3:** Write `start.sh`, `install-termux.sh`, `install-base.sh`; run `bash -n` on each and `shellcheck` if available. Run `install-base.sh --dry-run` in the container (prints steps, changes nothing).
- [ ] **Step 4:** Write `docs/install.md`: laptop (SilverBullet Desktop app, open the synced folder, Syncthing, turn on MCP and the exact `claude mcp add --transport http silverbullet http://127.0.0.1:3999/.mcp`, the note that Desktop's MCP has no sign-in), phone (Termux steps, phone-keyboard quote warning, battery settings for Syncthing, opening `http://localhost:<port>` and adding it to the home screen, Claude Code in Ubuntu), home base (install-base, account, Tailscale, Funnel for claude.ai connector), pairing devices in Syncthing, what a conflict looks like and where to resolve it. Ends with the owner's live checklist: SB runs in Termux or Ubuntu; offline edit syncs after reconnect; conflict shows on Conflicts page; Claude adds a journal entry; `Sort the Inbox` writes suggestions.
- [ ] **Step 5:** Run the whole suite: `npm test && npm run check:browser && npm run check:sync`. Expected: all pass.
- [ ] **Step 6:** Commit `feat: device scripts, sync check and install guide`.
