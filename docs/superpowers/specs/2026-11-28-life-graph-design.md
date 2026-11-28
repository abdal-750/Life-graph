# Life Graph: design

Date: 2026-11-28. Status: draft, waiting for the owner's approval.

## Intent

The owner saw a paid notes app with a 3D view of the note graph and wants a free, open-source version they
control. They also want it to work as a "life OS": notes grouped by area of life, with simple review
routines. Every device (laptop, phone, and optionally an always-on base at home) runs its own server on its own
copy of the notes, and the devices share the Markdown files with each other, so each device keeps working on
its own when the others are off or out of reach. No paid cloud, no third party holding the notes. Claude should be able to add and organize
notes too.

Success looks like this: the owner writes a note on their phone, sees it on the laptop a moment later, finds it
in the right place in a 3D map of their life, and can ask Claude to add a note or tidy up the inbox.

## Goals (version 1)

1. **Notes app with sync**: Markdown notes with `[[links]]`, editable on laptop and phone, working offline.
2. **Every device is its own server**: each device runs SilverBullet on its own copy of the notes folder and
   opens it at `localhost`. The folders sync peer to peer between all devices whenever two of them can reach
   each other. An optional **home base** (an always-on PC, old laptop or mini computer) is just another peer
   that is always on, so changes still travel when laptop and phone are never on at the same time.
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
- The owner's own Life OS items (skipped for now at the owner's request).
- Connecting the Claude phone app / claude.ai (needs the server exposed to the internet; later, if wanted).
- Native phone app; multiple users; end-to-end encrypted sync; automatic backups (recommended next step).

## Anti-goals (failure even if it works)

- A heavy system the owner stops opening. Capture must stay one tap away; sorting is never required.
- Notes leaving the owner's devices beyond what the owner switched on (only the AI suggestion, see Privacy).
- Silently losing an edit when the same note was changed on two devices while apart.
- Anything that needs a paid subscription or a hosted server.

## Constraints

- Open source; the owner's own private repo `abdal-750/Life-graph`.
- Runs on a laptop (OS not confirmed; the owner's other project ran on Windows) and on Android in Termux.
- Devices share the notes folder with **Syncthing** (free, open source, encrypted, peer to peer; on the phone
  it runs inside Termux). Each app talks only to its own device's server at `localhost`, so no HTTPS setup is
  needed. **Tailscale** (free) is optional: it helps devices find each other outside the home network.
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

The owner picked 1. For sharing the notes, the owner chose "every device is its own server, sharing the
Markdown files" over "one server, other devices as clients". That leaves one sensible tool: **Syncthing**
syncs a folder between any number of devices, keeps working when some are off, and keeps both copies when a
note was edited in two places. Git-based sync was ruled out (not continuous, merge conflicts on every clash);
SilverBullet's own sync only works against a single server.

For the Claude connection, MCP was picked over a custom API because it is the standard
way to give Claude tools; Claude Code connects to it locally (stdio), so nothing is exposed to the internet.

## Design

### Parts

```
 every device (laptop, phone, home base) runs the same stack:

 ┌───────────────────────────────────────────┐
 │ browser / home-screen app ── localhost     │
 │ SilverBullet server ── space/ (notes)      │
 │   + Life Graph plug, starter pages         │
 │ Life Graph helper (Node)                   │
 │   - MCP server (stdio) ◄── Claude Code     │
 │   - sorter (only on the device chosen)     │
 │ Syncthing ── shares space/ with the others │
 └───────────────────────────────────────────┘
        ▲                ▲                ▲
        └── laptop ◄──► phone ◄──► home base ──┘   (any pair that can reach each other)
```

1. **SilverBullet server** on every device, unmodified, pinned version, serving that device's copy of the notes
   folder (`space/`) on `localhost` only (my call: nothing on the network can open it; the home base may also
   serve it to the home network with a password, for devices without their own server).
2. **Life Graph plug** (TypeScript, built with SilverBullet's plug compiler, loaded from the space): the 3D
   graph view, the "suggested area: Accept / Change" bar on a note, and commands (open graph, set area,
   open Unsorted, new note of a type).
3. **Starter pages** (copied into a new space on install): `Life Areas` (the editable list of areas and their
   colors), `Unsorted`, templates for each note type, daily journal, weekly and quarterly review pages. Lists
   on those pages are live queries (Space Lua) over note frontmatter.
4. **Syncthing** on every device, sharing `space/` with the other devices (setup by pairing device ids once).
5. **Life Graph helper** (Node, runs on each device next to SilverBullet): the MCP server and the sorter.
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
- **App suggests**: on the one device chosen as sorter (the home base if there is one, otherwise the laptop;
  setting in the helper's `.env`, my call, so two devices never write suggestions to the same note), the helper
  looks for notes with no `area` and no `suggested_area` (on a timer, every few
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

### Sync between devices

- Each device has a full copy of `space/` and its own SilverBullet. Syncthing copies every change to every
  other device it can reach, directly on the home network or over the internet (encrypted, through Syncthing's
  relays or Tailscale).
- A device that was off catches up when it next reaches any other device. A home base that is always on means
  changes always have somewhere to go.
- SilverBullet must notice files changed on disk by Syncthing and update its index (checked in the spike; if it
  only rescans on a timer, the helper nudges it).
- **Conflicts**: when one note was changed on two devices while apart, Syncthing keeps both, saving the other
  version as `Note.sync-conflict-<date>-<device>.md`. The plug lists these on a **Conflicts** page (and the daily
  review shows the count), shows the two versions side by side, and lets the owner keep one or merge them.
  Nothing is ever deleted automatically.
- Syncthing ignores SilverBullet's own cache/index files (a `.stignore` in the template), so only notes sync.
- Adding a device later = install the stack, pair it in Syncthing, wait for the copy.

### Privacy

- Notes live in `space/` on each of the owner's devices; Syncthing traffic is encrypted end to end between
  them. `space/` is not in the code
  repo (`.gitignore`).
- The only data that leaves the devices: note title and text sent to Anthropic for area suggestions, only when
  a key is set, never for `private: true` notes or notes that already have an area.
- Helper logs carry no note titles or text, only counts and ids.
- Each SilverBullet listens on `localhost` only; nothing is exposed to the public internet.

### Repo layout

```
plug/            Life Graph plug (TypeScript) + its tests
helper/          MCP server + sorter (Node) + tests (fake SilverBullet API)
space-template/  starter pages copied into a new space
scripts/         install-termux.sh, install-laptop.sh, install-base.sh, start.sh (SilverBullet + helper + Syncthing)
docs/            install guide (phone, laptop, home base, pairing devices), this design
```

### Testing

- Helper: unit tests against a fake SilverBullet HTTP API (create, append, search, sort, private notes skipped,
  no-key mode).
- Plug: the graph-building logic (pages + links + areas → nodes/edges, cap, filters) is plain functions with
  unit tests; the 3D view itself is checked by hand and with a browser screenshot.
- End to end: a script that starts SilverBullet on a temp space, runs the helper, and checks that a note created
  through MCP appears with the right area.
- Sync: two SilverBullet + Syncthing pairs on one machine (two temp folders): a note made in one appears in the
  other's index; an edit on both while "apart" produces a conflict that shows on the Conflicts page.

## First step: a spike

Before building, a short throwaway test of the two unproven points:
1. SilverBullet's Linux arm64 server binary runs in Termux (or inside Ubuntu via proot, as Claude Code does).
   If neither works, the phone can't be its own server and would use the laptop's or home base's instead; the
   owner decides.
2. SilverBullet picks up files that Syncthing changes on disk, and the app works at `localhost` on the phone.
3. Syncthing from Termux keeps syncing reliably on Android (battery settings).

## What the owner still needs

- Termux on the phone (already installed for the WhatsApp bot); Syncthing is installed by the script.
- Optional: a home base, any always-on computer at home (old laptop, mini PC, Raspberry Pi).
- Optional: Tailscale (free) if devices have trouble finding each other away from home.
- An Anthropic API key for suggestions (optional; a separate key from the WhatsApp bot is recommended).
- Confirm the laptop's OS.

## Left to the builder

Exact SilverBullet and Syncthing versions to pin; how the plug reads frontmatter and links (index queries vs. syscalls);
sorter timer interval; graph styling and layout parameters; install-script details; whether the helper is
plain JavaScript or TypeScript.

## My calls (owner, please check)

- The helper writes through SilverBullet's HTTP API, not directly to files.
- Suggestions by default, auto-accept off.
- Default area list above.
- `private: true` opt-out from AI sorting.
- Syncthing for sharing the notes; SilverBullet on `localhost` only on each device.
- Conflicts are shown for the owner to resolve, never auto-merged or deleted.
- Only one device runs the AI sorter (home base, else laptop).
- Claude app / claude.ai connection deferred.
