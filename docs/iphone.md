# Life Graph on iPhone (app + widgets)

An iPhone can't run the notes server in the background, so the iPhone app connects to a computer that runs
Life Graph: your laptop (`lifegraph` program) or a home base, through **Tailscale** (free, private, HTTPS).

## 1. On the computer

1. Run Life Graph (`docs/computer.md`). For Claude and a sign-in, run it once with `--claude`.
2. Install Tailscale on the computer and the iPhone and sign in to both with the same account.
3. On the computer, publish Life Graph to your own devices only:
   ```
   tailscale serve --bg 3000
   tailscale serve --bg --https=8443 3001
   ```
   The first is your notes, the second the widget service. Both are HTTPS and only reachable from your devices.
4. Note the computer's Tailscale name, e.g. `https://my-laptop.your-tailnet.ts.net`, and its widget token:
   `lifegraph token`.

## 2. Install the app (needs your Mac)

1. On the Mac: install Xcode and XcodeGen (`brew install xcodegen`).
2. `cd Life-graph/ios && xcodegen generate && open LifeGraph.xcodeproj`
3. In Xcode, for both targets (**LifeGraph** and **LifeGraphWidgets**) → Signing & Capabilities: choose your Team.
   If Xcode says the App Group `group.app.lifegraph` is taken, change it to something unique (e.g.
   `group.<your-name>.lifegraph`) in both targets **and** in `LifeGraphKit/Sources/LifeGraphKit/Store.swift`.
   The bundle ids `app.lifegraph` / `app.lifegraph.widgets` may also need your own prefix.
4. Connect the iPhone, pick it as the run destination, press ▶︎. With a free Apple account the app works for 7
   days before Xcode must install it again; a paid developer account ($99/year) removes that limit.

## 3. Connect

Open Life Graph → ⚙︎ Settings:
- Notes address: `https://my-laptop.your-tailnet.ts.net`
- Widget address: `https://my-laptop.your-tailnet.ts.net:8443`
- Token: from `lifegraph token`
- **Save and test** → "Connected".

Then add widgets: long-press the Home Screen → **+** → **Life Graph**: Quick note, Today, Inbox, To-do, Roulette.
The To-do widget ticks tasks right on the Home Screen; Roulette has a Spin button.

When the computer is off or out of reach, the widgets show the last data they had.
