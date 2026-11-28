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
8. **Claude connection**: through SilverBullet's built-in MCP server (`/.mcp`), plus our own "skill" pages that
   teach Claude how to create typed notes, add to the journal, list Unsorted and set areas. Works from Claude
   Code on any device, and from claude.ai / the Claude app through the home base.

## Non-goals (version 1)

- Goals→projects→tasks tracking, habit streaks, game elements (XP/levels).
- "Related but not linked" suggestions, splitting long notes into topics, asking questions across all notes.
- The owner's own Life OS items (skipped for now at the owner's request).
- A background AI sorter (a helper with an API key that sorts without being asked); version 1 sorts when the
  owner asks Claude.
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

The owner picked 1. SilverBullet 3.0.1 (checked 2026-11-28) already ships an MCP server, a desktop app
(Windows/macOS/Linux), Linux arm64 server builds, a 2D graph, full-text and semantic search (with proper
Arabic support), revisions and git backup, and documents Syncthing as a supported way to sync a space. That
removed the need for our own MCP server and helper.

For sharing the notes, the owner chose "every device is its own server, sharing the
Markdown files" over "one server, other devices as clients". That leaves one sensible tool: **Syncthing**
syncs a folder between any number of devices, keeps working when some are off, and keeps both copies when a
note was edited in two places. Git-based sync was ruled out (not continuous, merge conflicts on every clash);
SilverBullet's own sync only works against a single server.

For the Claude connection, SilverBullet's own MCP was picked over writing our own: it already reads, writes,
edits and searches, signs in with OAuth, and exposes "skill" pages (tagged `meta/skill`) to Claude, so our
life-OS behaviour is written as skill pages instead of code.

## Design

### Parts

```
 every device holds a full copy of space/ and runs its own SilverBullet:

   laptop: SilverBullet Desktop app        (local folder, MCP on 127.0.0.1:3999)
   phone:  SilverBullet server in Termux   (or inside proot Ubuntu; opened at localhost)
   home base (optional, always on): SilverBullet server  (MCP for claude.ai, reachable over Tailscale)

   Syncthing on every device shares space/ with the others (any pair that can reach each other)

 space/ contains:  notes  +  Library/LifeGraph/ (our plug, Space Lua, skill pages, templates)
```

1. **SilverBullet 3.0.1** (pinned), unmodified: the Desktop app on the laptop, the server binary on the phone and
   home base. Servers listen on `localhost` only, except the home base, which listens on its Tailscale address
   with an account and password (my call) so claude.ai and devices without their own copy can reach it.
2. **Syncthing** on every device, sharing `space/` (pairing device ids once).
3. **Life Graph library**, stored inside the space under `Library/LifeGraph/` so it syncs to every device with
   the notes (SilverBullet 3 loads plugs only from `Library/`):
   - `lifegraph.plug.js`: the 3D graph view, the Conflicts page, and commands (open 3D graph, set area,
     open Unsorted, new note of a type).
   - Space Lua pages: area colors, live lists for Unsorted / reviews / conflict count.
   - Templates for each note type, daily journal, weekly and quarterly reviews; `Life Areas` and `Unsorted`
     pages are created on first run.
   - **Skill pages** (`meta/skill`) for Claude: *Add a note*, *Journal*, *Sort the inbox*, *Weekly review*.
     Each says which frontmatter to write, which template to use and which areas exist.

### Note format

Plain Markdown with frontmatter. Example:

```markdown
---
type: project        # journal | project | person | decision | note
area: Work           # one of the names on the Life Areas page; missing = unsorted
suggested_area: Work # written by Claude when sorting; removed when accepted or changed
private: true        # optional: the Sort skill tells Claude to skip it
---
```

Default areas (the owner edits them on the `Life Areas` page; my proposal): Health, Work, Money,
Relationships, Learning, Home, Fun. Journal pages live at `Journal/YYYY-MM-DD`.

### Sorting

- **Owner sorts**: "Set area" command or edit `area:` directly.
- **App suggests**: the owner asks Claude ("sort my inbox"). Following the *Sort the inbox* skill, Claude reads the
  Unsorted notes through MCP and writes `suggested_area` (or `area` directly when `auto_accept: true` on the
  `Life Areas` page). The plug shows a bar on the note: Accept / Change.
- **Unsorted**: anything with no `area` is listed on the `Unsorted` page (with its suggestion, if any), and the
  daily and weekly reviews show how many are waiting.

No API key is stored anywhere in the app; sorting uses whatever Claude the owner is already signed in to.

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

- **Claude Code on the laptop**: `claude mcp add --transport http silverbullet http://127.0.0.1:3999/.mcp`
  (Desktop's MCP, turned on in Settings → Advanced → MCP; it has no sign-in, so any program on the laptop can
  use it, which the install guide states).
- **Claude Code on the phone** (inside Ubuntu): the same command against the phone's own server at
  `http://localhost:<port>/.mcp`, signing in with `/mcp`.
- **claude.ai / Claude app**: custom connector to the home base's `/.mcp`. This needs the URL to be reachable
  from Anthropic's servers, so the home base is exposed with Tailscale Funnel; SilverBullet's OAuth sign-in and
  consent page protect it. Optional, and only if the owner has a home base.
- Built-in tools Claude gets: `help`, `read`, `write`, `edit`, `search` (`lua` and `screenshot` need the Runtime
  API and Chrome; not required).

### Sync between devices

- Each device has a full copy of `space/` and its own SilverBullet. Syncthing copies every change to every
  other device it can reach, directly on the home network or over the internet (encrypted, through Syncthing's
  relays or Tailscale).
- A device that was off catches up when it next reaches any other device. A home base that is always on means
  changes always have somewhere to go.
- SilverBullet must notice files changed on disk by Syncthing and update its index (checked in the spike; if it
  only rescans on a timer, the plug triggers a rescan when the space folder changes).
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
- The only data that leaves the devices: what Claude reads through MCP when the owner asks it to work on the
  notes. The *Sort* skill skips `private: true` notes.
- Each SilverBullet listens on `localhost` only; nothing is exposed to the public internet.

### Repo layout

```
plug/            Life Graph plug source (TypeScript) + tests; builds lifegraph.plug.js
library/         Library/LifeGraph/ pages: Space Lua, templates, skill pages (copied into a new space)
scripts/         install-termux.sh, install-base.sh, setup-laptop.md, start.sh, build.sh
docs/            install guide (phone, laptop, home base, pairing devices, Claude), this design
```

### Testing

- Plug: the graph-building logic (pages + links + areas → nodes/edges, cap, filters) and conflict-file
  detection are plain functions with unit tests; the 3D view is checked by hand and with a browser screenshot.
- Library: a script starts SilverBullet 3.0.1 on a temp space with the library, and checks the Unsorted and
  review queries and that `/.help` lists the skill pages.
- Sync: two SilverBullet + Syncthing pairs on one machine (two temp folders): a note made in one appears in the
  other's index; an edit on both while "apart" produces a conflict that shows on the Conflicts page.

## Later projects (each gets its own design round)

Agreed order: **1. this core**, **2. Android app with widgets**, **3. iPhone app with widgets** (the owner has an
iPhone and will get a Mac; building and installing needs Xcode and an Apple Developer account, $99/year, or a
free account with a reinstall every 7 days).

- **Both apps**: native shell showing the SilverBullet client, plus native widgets (Kotlin on Android, Swift
  WidgetKit on iPhone). No editor of our own.
- **Android**: tries to run the SilverBullet server inside the app (needs the server built for Android; spike
  first), else Termux, else the home base.
- **iPhone**: cannot be a server (iOS stops background apps); keeps an offline copy and syncs with the laptop or
  home base when reachable.
- **Widgets** (owner's list):
  1. Quick capture: type or speak; speech is transcribed on the phone (Android / iOS on-device speech
     recognition), the note lands in Unsorted.
  2. Today's journal: shows today's page, tap to add.
  3. Inbox counter: unsorted notes and sync conflicts.
  4. To-do checklist: open `- [ ]` tasks from the notes, tick them from the widget (written back to the note).
  5. Roulette: spins through the areas/topics the owner writes about most and suggests one to write about or
     revisit (interpretation to confirm in the apps' design round).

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
- Confirm the laptop's OS.

## Left to the builder

Exact Syncthing version to pin; how the plug reads frontmatter and links (index queries vs. syscalls); graph
styling and layout parameters; install-script details; wording of the skill pages.

## My calls (owner, please check)

- Suggestions by default, auto-accept off.
- Default area list above.
- `private: true` opt-out from AI sorting.
- Syncthing for sharing the notes; SilverBullet on `localhost` only on each device.
- Conflicts are shown for the owner to resolve, never auto-merged or deleted.
- Claude sorts on request (no background sorter, no stored API key).
- Home base is the only server reachable beyond its own device; claude.ai goes through it via Tailscale Funnel.
