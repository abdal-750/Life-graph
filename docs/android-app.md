# Life Graph Android app and widgets

The app shows your notes (SilverBullet) and adds five home-screen widgets. It talks to Life Graph running on the
same phone (Termux, see `android-quickstart.md`) or, later, to a home base over Tailscale.

## Install

1. Life Graph must be installed and running in Termux (`install-termux.sh` also builds the widget helper; after
   updating, run it once more or `cd ~/Life-graph && go build -o ~/lifegraph/bin/lifegraph ./cmd/lifegraph`).
2. Download **LifeGraph-android.apk** from the repository's Releases page on the phone (signed in to GitHub in
   Chrome), open it and allow "install unknown apps" for Chrome when asked.
3. Open **Life Graph** → menu ⋮ → **Settings**:
   - Notes address: `http://127.0.0.1:3000` (default)
   - Widget address: `http://127.0.0.1:3001` (default)
   - Token: in Termux run `~/lifegraph/bin/lifegraph token` and copy what it prints.
   - **Save and test** should say "Connected".
4. Long-press the home screen → **Widgets** → **Life Graph**, and add the ones you want.

## The widgets

| Widget | What it does |
|---|---|
| Quick note | **✎ Note** opens a small box to type a note; **🎤 Voice** opens it listening. Saved notes go to **Unsorted**. Voice is recognised **on the phone only** (Android 12+); if your language's offline speech pack isn't downloaded the app tells you where to get it instead of sending audio anywhere. |
| Today | Today's journal. Tap to open it, **+** to add a line under *Notes* (typed or spoken). |
| Inbox | How many notes are unsorted and how many sync conflicts there are. Tap to open **Unsorted**. |
| To-do | Open `- [ ]` tasks from all your notes. Tap one to tick it off in its note. ↻ refreshes. |
| Roulette | Spins through the life areas and notes you write about most and suggests one. **🎲 Spin** for another; tap the suggestion to open it. |

Widgets refresh when you open the app, after you save or tick something, when you tap ↻/Spin, and every 30
minutes. Without a connection they show the last data they had.

## Privacy

Everything stays on the phone: the app talks only to `127.0.0.1`. The token stops other apps on the phone from
using the widget service. Plain `http` is allowed only to `127.0.0.1`/`localhost`.

## Updates

The APK is signed with the same key every release, so a new version installs over the old one and your widgets
stay.
