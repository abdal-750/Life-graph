# Life Graph: design

Date: 2026-11-28. Status: draft, waiting for the owner's approval.

## Intent

The owner saw a paid notes app with a 3D view of the note graph and wants a free, open-source version they
control. They also want it to work as a "life OS": notes grouped by area of life, with simple review
routines. Notes must sync between their laptop and phone, with one of those two devices acting as the
server, with no paid cloud and no third party holding the notes. Claude should be able to add and organize
notes too.

Success looks like this: the owner writes a note on their phone, sees it on the laptop a moment later, finds it
in the right place in a 3D map of their life, and can ask Claude to add a note or tidy up the inbox.

## Goals (version 1)

1. **Notes app with sync**: Markdown notes with `[[links]]`, editable on laptop and phone, working offline and
   syncing when back in reach of the server.
2. **Either device can be the server**: laptop or phone (Android, Termux).
3. **Life areas as categories**: every note has one life area (Health, Work, …) or is unsorted.
4. **Three ways a note gets sorted**: the owner picks the area; the app suggests one (and can be set to accept
   it automatically); or the note stays on the **Unsorted** page until later.
5. **Note types with templates**: journal, project, person, decision, plain note.
6. **Reviews**: daily journal page, weekly and quarterly review pages that collect what changed and what is
   still unsorted.
7. **3D graph**: every note is a node, links are edges, colored by life area (unsorted = grey), sized by number
   of links, filterable to one area, capped in node count so it stays fast on a phone, fully offline.
8. **Claude connection**: an MCP server so Claude Code can create notes, add to the journal, search, read, list
   unsorted notes and set areas.

## Non-goals (version 1)

- Goals→projects→tasks tracking, habit streaks, game elements (XP/levels).
- "Related but not linked" suggestions, splitting long notes into topics, asking questions across all notes.
- The owner's own Life OS items (they come in a second round, each one asked about first).
- Connecting the Claude phone app / claude.ai (needs the server exposed to the internet; later, if wanted).
- Native phone app; multiple users; end-to-end encrypted sync; automatic backups (recommended next step).

## Anti-goals (failure even if it works)

- A heavy system the owner stops opening. Capture must stay one tap away; sorting is never required.
- Notes leaving the owner's devices beyond what the owner switched on (only the AI suggestion, see Privacy).
- Anything that needs a paid subscription or a hosted server.

## Constraints

- Open source; the owner's own private repo `abdal-750/Life-graph`.
- Runs on a laptop (OS not confirmed; the owner's other project ran on Windows) and on Android in Termux.
- Phone and laptop reach each other over **Tailscale** (free), which also gives HTTPS, required for the app's
  offline mode.
- Privacy rules as in the owner's other project: no note text, names or secrets in logs; never commit `.env`
  or note data to the code repo.

## Approaches considered

1. **SilverBullet as the base (picked).** Open-source Markdown notes app: a server (Rust binary) plus a browser
   client that installs to the home screen, works offline and syncs with the server. Extended with "plugs"
   (TypeScript) and Space Lua scripts, so our features are add-ons, not a fork. Trade-offs: not a native app;
   needs HTTPS for offline mode; running its server in Termux is not yet proven.
2. **Fork Logseq.** Real desktop and mobile apps and a 2D graph already, but no self-hostable sync (its sync
   is paid), a large Clojure codebase in the middle of a rewrite; sync would be the hardest part to build.
3. **Our own app on a Markdown folder + Syncthing.** Most control, Obsidian-compatible, but we would build the
   editor too. Most work for the same result.

The owner picked 1. For the Claude connection, MCP was picked over a custom API because it is the standard
way to give Claude tools; Claude Code connects to it locally (stdio), so nothing is exposed to the internet.

## Design

### Parts

```
 laptop or phone (the "server device")                other devices
 ┌──────────────────────────────────────────┐        ┌──────────────────┐
 │ SilverBullet server  ── space/ (notes)   │◄──────►│ browser / home-  │
 │   + Life Graph plug (3D graph, sorting UI)│ Tail-  │ screen app       │
 │   + starter pages (areas, templates,     │ scale  │ (offline + sync) │
 │     reviews, Unsorted)                   │ HTTPS  └──────────────────┘
 │ Life Graph helper (Node)                 │
 │   - MCP server (stdio) ◄── Claude Code   │
 │   - sorter: suggests areas via Claude API│
 └──────────────────────────────────────────┘
```

1. **SilverBullet server**, unmodified, pinned version, serving the notes folder (`space/`) with a username and
   password.
2. **Life Graph plug** (TypeScript, built with SilverBullet's plug compiler, loaded from the space): the 3D
   graph view, the "suggested area: Accept / Change" bar on a note, and commands (open graph, set area,
   open Unsorted, new note of a type).
3. **Starter pages** (copied into a new space on install): `Life Areas` (the editable list of areas and their
   colors), `Unsorted`, templates for each note type, daily journal, weekly and quarterly review pages. Lists
   on those pages are live queries (Space Lua) over note frontmatter.
4. **Life Graph helper** (Node, runs on the server device next to SilverBullet): the MCP server and the sorter.
   It talks to SilverBullet only through SilverBullet's HTTP file API (my call: keeps SilverBullet's index and
   every device's sync consistent, instead of writing files behind its back).

### Note format

Plain Markdown with frontmatter. Example:

```markdown
---
type: project        # journal | project | person | decision | note
area: Work           # one of the names on the Life Areas page; missing = unsorted
suggested_area: Work # written by the sorter; removed when accepted or changed
private: true        # optional: never sent to the AI sorter
---
```

Default areas (the owner edits them on the `Life Areas` page; my proposal): Health, Work, Money,
Relationships, Learning, Home, Fun. Journal pages live at `Journal/YYYY-MM-DD`.

### Sorting

- **Owner sorts**: "Set area" command or edit `area:` directly.
- **App suggests**: the helper looks for notes with no `area` and no `suggested_area` (on a timer, every few
  minutes, and when asked through MCP), sends the note title and text to a small, cheap Claude model with the
  list of areas, and writes `suggested_area`. The plug shows a bar on the note: Accept / Change. A setting on
  `Life Areas` (`auto_accept: false` by default) makes the helper write `area` directly instead.
- **Unsorted**: anything with no `area` is listed on the `Unsorted` page (with its suggestion, if any), and the
  daily and weekly reviews show how many are waiting.

The sorter is off until an Anthropic API key is put in the helper's `.env`. Without it the app works fully;
only suggestions are missing.

### 3D graph

- Built with the open-source `3d-force-graph` library (three.js), bundled into the plug: no network requests.
- Nodes = pages, edges = `[[links]]` from SilverBullet's link index. Color = area color from `Life Areas`;
  unsorted = grey. Size = number of links.
- Controls: filter to one or more areas, filter by note type, search box to fly to a note, click a node to
  open the page.
- Node cap (default 500, setting on `Life Areas`): when there are more notes, keep the most-linked ones and say
  how many are hidden.
- Works with touch (rotate, zoom) on the phone.

### Claude connection (MCP)

The helper runs as an MCP server over stdio. Tools:

| Tool | Does |
|------|------|
| `create_note(title, body, type?, area?)` | creates a page from the type's template; refuses to overwrite |
| `append_journal(text, date?)` | adds to that day's journal page, creating it if needed |
| `search_notes(query, area?, type?)` | finds notes by text and filters; returns titles and short excerpts |
| `read_note(title)` | returns a note's text and frontmatter |
| `list_unsorted()` | notes with no area, with any suggestion |
| `set_area(title, area)` | sets the area, removes the suggestion |
| `list_areas()` | the current areas |

Claude Code on the laptop, or inside Ubuntu on the phone, is configured with a one-line `claude mcp add`
command that the install script prints. The helper finds SilverBullet's address and password in its own
`.env`.

### Sync and switching the server

SilverBullet's own sync: each device keeps a full offline copy and syncs with the server. Only one device is
the server at a time. Moving the server to the other device = copy `space/` there and start it there; the
install guide covers this. (Running both as servers at once is out of scope.)

### Privacy

- Notes live in `space/` on the server device and in each device's offline copy. `space/` is not in the code
  repo (`.gitignore`).
- The only data that leaves the devices: note title and text sent to Anthropic for area suggestions, only when
  a key is set, never for `private: true` notes or notes that already have an area.
- Helper logs carry no note titles or text, only counts and ids.
- Tailscale carries the traffic between devices (encrypted); nothing is exposed to the public internet.

### Repo layout

```
plug/            Life Graph plug (TypeScript) + its tests
helper/          MCP server + sorter (Node) + tests (fake SilverBullet API)
space-template/  starter pages copied into a new space
scripts/         install-termux.sh, install-laptop.sh, start.sh
docs/            install guide (phone + laptop + Tailscale), this design
```

### Testing

- Helper: unit tests against a fake SilverBullet HTTP API (create, append, search, sort, private notes skipped,
  no-key mode).
- Plug: the graph-building logic (pages + links + areas → nodes/edges, cap, filters) is plain functions with
  unit tests; the 3D view itself is checked by hand and with a browser screenshot.
- End to end: a script that starts SilverBullet on a temp space, runs the helper, and checks that a note created
  through MCP appears with the right area.

## First step: a spike

Before building, a short throwaway test of the two unproven points:
1. SilverBullet's Linux arm64 server binary runs in Termux (or inside Ubuntu via proot, as Claude Code does).
   If neither works, the phone is a client only and the laptop is the server; the owner decides.
2. Offline mode works on the phone over Tailscale HTTPS.

## What the owner still needs

- Tailscale on the laptop and phone (free account).
- Termux on the phone (already installed for the WhatsApp bot).
- An Anthropic API key for suggestions (optional; a separate key from the WhatsApp bot is recommended).
- Confirm the laptop's OS.

## Left to the builder

Exact SilverBullet version to pin; how the plug reads frontmatter and links (index queries vs. syscalls);
sorter timer interval; graph styling and layout parameters; install-script details; whether the helper is
plain JavaScript or TypeScript.

## My calls (owner, please check)

- The helper writes through SilverBullet's HTTP API, not directly to files.
- Suggestions by default, auto-accept off.
- Default area list above.
- `private: true` opt-out from AI sorting.
- One server at a time; moving it is a manual copy.
- Claude app / claude.ai connection deferred.
