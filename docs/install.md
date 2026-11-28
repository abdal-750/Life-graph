# Installing Life Graph

Every device keeps its own copy of your notes in `~/lifegraph/space` and runs its own SilverBullet. Syncthing
copies changes between devices whenever two of them can reach each other. An always-on **home base** is
optional, but it means changes always have somewhere to go.

| Device | Runs | Open notes at |
|---|---|---|
| Laptop | SilverBullet Desktop app + Syncthing | the Desktop app |
| Android phone | SilverBullet server + Syncthing in Termux | `http://127.0.0.1:3000` (add to home screen) |
| Home base (optional) | SilverBullet server with an account + Syncthing | `https://<base>.<tailnet>.ts.net` (Tailscale) |

Get the code on each device (the repo is private, so use a GitHub token with read access as the password):

```bash
git clone https://github.com/abdal-750/Life-graph.git ~/Life-graph
cd ~/Life-graph
```

> Phone keyboards turn `'` into `‘` and `"` into `“`, which breaks pasted commands. Type quotes by hand or paste
> from a computer.

**First device or not?** Install the first device normally. On every device after that, add `--join`: it skips
the starter pages (`index`, `Life Areas`, `Unsorted`) so your own versions arrive through Syncthing instead of
being overwritten by fresh copies.

## Android phone (Termux)

```bash
bash scripts/install-termux.sh          # add --join if another device already has your notes
set -a; . ~/lifegraph/device.env; set +a; bash scripts/start.sh
```

- The script runs `pkg upgrade`, installs Syncthing, downloads SilverBullet 3.0.1 for arm64 and checks that it
  runs. If it can't run directly in Termux, it runs it inside Ubuntu with `proot-distro` (reusing the Ubuntu you
  already have for Claude Code, or installing it), with Termux's home mounted at the same path
  (`device.env` remembers which).
- Open `http://127.0.0.1:3000` in Chrome → menu → **Add to Home screen**.
- Android may stop Termux in the background: Settings → Apps → Termux → Battery → **Unrestricted**, and keep
  Termux's notification ("acquire wakelock").
- To start it after a reboot, use Termux:Boot like the WhatsApp bot: a script in `~/.termux/boot/` that runs the
  two lines above.

## Laptop

1. Install **SilverBullet Desktop** (silverbullet.md → Install → Desktop) for your OS.
2. Install **Syncthing** (syncthing.net → Downloads; on Windows "SyncTrayzor" or the official installer).
3. Pair the laptop with the phone (below) so `~/lifegraph/space` (or any folder you choose) gets the notes, then in
   SilverBullet Desktop choose **Open folder** and pick that folder.
   - On a brand-new setup with no other device yet, run `bash scripts/new-space.sh ~/lifegraph/space` first
     (Git Bash on Windows), then open the folder. After pulling a Life Graph update, run
     `bash scripts/new-space.sh --join ~/lifegraph/space` to update the library (your edited templates and skills
     are kept).

## Home base (optional, any always-on Linux computer)

```bash
bash scripts/install-base.sh          # asks for a username and password; add --join if notes exist elsewhere
bash scripts/start.sh
tailscale serve --bg 3000             # HTTPS for your own devices only
```

SilverBullet listens on `127.0.0.1` only; Tailscale serves it to your devices at
`https://<base>.<tailnet>.ts.net`, and it needs your login. Install Tailscale (free) on the base, laptop and phone.

## Pairing devices in Syncthing

On each device open Syncthing (`http://127.0.0.1:8384` on phone/base, the app on the laptop):

1. **Add Remote Device** with the other device's ID (Actions → Show ID on the other device).
2. Share the folder: on the first device **Add Folder** with path `~/lifegraph/space` and folder ID `lifegraph`,
   tick the other devices. Accept it on the others, pointing it at their own `~/lifegraph/space`.
3. Keep `.stignore` (it is created in the folder) so only notes sync.

Pair every device with the home base, and with each other if you like. Any pair that can reach each other syncs.

## Sync conflicts

If the same note was edited on two devices while they were apart, Syncthing keeps both: the other version
appears as `Note.sync-conflict-<date>-<device>.md`. The home page shows how many there are. Run
**Life Graph: Conflicts** to see both versions side by side and choose **Keep this device's**, **Keep other
device's** or **Keep both**. Nothing is deleted without you choosing.

## Claude

SilverBullet has a built-in MCP server; our skill pages (`Library/LifeGraph/Skills/`) teach Claude how to add notes,
write the journal, sort the inbox and prepare the weekly review.

- **Claude Code on the laptop:** SilverBullet Desktop → Settings → Advanced → MCP → on. Then
  `claude mcp add --transport http silverbullet http://127.0.0.1:3999/.mcp`.
  Note: Desktop's MCP has no sign-in; any program on the laptop can use it while it's on.
- **Claude Code on the phone:** install with `--claude` (or run `bash scripts/claude-account.sh` later), then
  `claude mcp add --transport http silverbullet http://127.0.0.1:3000/.mcp` and `/mcp` to sign in.
  See `docs/android-quickstart.md`, step 8.
- **Claude Code against the home base:** install it with `--claude` (or run `bash scripts/claude-account.sh`), then
  `claude mcp add --transport http silverbullet https://<base>.<tailnet>.ts.net/.mcp`, then `/mcp` to sign in.
- **claude.ai / Claude app:** only through the home base. Run `tailscale funnel --bg 3000` there (instead of
  `serve`) and add `https://<base>.<tailnet>.ts.net/.mcp` as a custom connector (Settings → Connectors). This makes
  the base reachable from the internet, protected by SilverBullet's login and consent page.

Try: "add to my journal: …", "create a project note for …", "sort my inbox", "prepare my weekly review".
Notes with `private: true` in their frontmatter are skipped when sorting.

## Live checklist

- [ ] SilverBullet runs on the phone (directly in Termux or in Ubuntu) and opens at `http://127.0.0.1:3000`.
- [ ] A note written on the phone appears on the laptop, and the other way round.
- [ ] Edit a note offline on the phone and on the laptop, reconnect: it shows on **Life Graph: Conflicts**.
- [ ] **Life Graph: 3D Graph** opens and is smooth on the phone.
- [ ] Claude adds a journal entry, and "sort my inbox" writes suggested areas you can accept.
