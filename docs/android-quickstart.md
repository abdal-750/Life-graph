# Try Life Graph on your Android phone (no PC needed)

This sets up Life Graph on the phone alone: the phone runs its own SilverBullet and keeps the notes in
`~/lifegraph/space`. Syncing with other devices can be added later. Nothing is lost when you do.

Type the commands in **Termux**. Phone keyboards turn `'` and `"` into curly quotes, which breaks commands, so
type them carefully. Every command below works without quotes.

## 1. Let your GitHub token read this repo

The repo is private. The token you made for the WhatsApp bot may only cover that repo:
GitHub → Settings → Developer settings → Fine-grained tokens → your token → **Repository access** → add
**Life-graph** (Contents: read-only) → Save. (Or create a new token the same way.)

## 2. Download Life Graph

```
cd ~
git clone -b main https://github.com/abdal-750/Life-graph.git
```

Username: your GitHub username. Password: the token.

## 3. Install

```
cd ~/Life-graph
bash scripts/install-termux.sh --claude
```

`--claude` also asks you to choose a username and password: the notes then need a sign-in (Chrome stays signed
in for 30 days) and Claude can be connected (step 8). Leave `--claude` out if you don't want that; you can add it
later with `bash scripts/claude-account.sh`.

It takes a few minutes: it updates Termux, installs Syncthing, downloads SilverBullet and checks that it runs.
If SilverBullet can't run directly in Termux, it runs it inside the Ubuntu you already have for Claude Code
(it installs Ubuntu if it's missing). It ends with **Done**.

## 4. Start it

```
termux-wake-lock
set -a; . ~/lifegraph/device.env; set +a
bash ~/Life-graph/scripts/start.sh
```

Leave Termux open (you can switch away from it). To stop: come back and press **Ctrl+C** (Termux's extra-keys
row: CTRL, then c).

## 5. Open it

1. In **Chrome**, open `http://127.0.0.1:3000`.
2. Chrome menu (⋮) → **Add to Home screen** → Install. From now on use the icon.
3. If you used `--claude`, sign in with your username and password.
4. On the home page you'll see the inbox line, **Unsorted** and **Life Areas**.

Things to try:
- **Run a command**: tap the command button in the top bar (or the `>` icon), type `Life Graph`.
- **Life Graph: New Note**: pick a type (Project, Person…) and a title.
- **Life Graph: Set Area**: give the open note a life area.
- Link notes by typing `[[` and a note's name.
- **Life Graph: 3D Graph**: drag to rotate, pinch to zoom, tap a dot to open that note.
- **Life Areas**: edit the list of areas and colors at the top of that page.

## 5b. The Life Graph app and widgets (optional)

Install **LifeGraph-android.apk** from the repository's Releases page and connect it with your token
(`~/lifegraph/bin/lifegraph token`). Then add the widgets: quick note (typed or voice), today's journal, inbox,
to-do and roulette. Details: `docs/android-app.md`.

## 6. Keep it running

- Settings → Apps → Termux → Battery → **Unrestricted**, so Android doesn't stop it.
- Start automatically after a reboot (needs the **Termux:Boot** app, which you have for the WhatsApp bot):

```
mkdir -p ~/.termux/boot
cp ~/Life-graph/scripts/termux-boot.sh ~/.termux/boot/lifegraph
chmod +x ~/.termux/boot/lifegraph
```

## 7. Updating later

```
cd ~/Life-graph && git pull
bash scripts/new-space.sh --join ~/lifegraph/space
```

Your notes and any templates you edited are kept.

## 8. Let Claude add notes (Claude Code on this phone)

If you installed without `--claude`: stop Life Graph (Ctrl+C), run `bash ~/Life-graph/scripts/claude-account.sh`,
choose a username and password, and start Life Graph again.

Then in Claude Code on the phone (inside Ubuntu, where you run it for the WhatsApp bot):

```
claude mcp add --transport http silverbullet http://127.0.0.1:3000/.mcp
```

Type `/mcp` in Claude Code, choose **silverbullet**, and sign in. A browser page opens; log in and press
**Allow**. Now try: "add to my journal: …", "create a project note for …", "sort my inbox".

What Claude reads through this connection goes to Anthropic like any Claude conversation. Notes with
`private: true` in their frontmatter are skipped when sorting.

## If something goes wrong

- Logs (they hold no note text from Life Graph itself): `tail -n 30 ~/lifegraph/logs/silverbullet.log` and
  `~/lifegraph/logs/start.log`.
- "already running": `rm ~/lifegraph/.start.lock`, then start again.
- Tell Claude what the last lines of the log say.

## Not on the phone yet

- **claude.ai / the Claude app** (not Claude Code): needs an always-on home base reachable from the internet;
  see `docs/install.md`.
- **Syncing**: once you have a laptop or home base, see `docs/install.md` ("Pairing devices"), and install the
  other devices with `--join`.
