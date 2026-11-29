# Life Graph on a computer: one file

1. Open the repository's **Releases** page on GitHub and download the file for your computer
   (see the table on the release). Windows: `lifegraph-windows-amd64.exe`. Mac with Apple chip: `lifegraph-darwin-arm64`.
2. Run it:
   - **Windows:** double-click it. If Windows says "Windows protected your PC", choose **More info → Run anyway**
     (the file isn't signed with a paid certificate).
   - **Mac:** in Terminal: `chmod +x ~/Downloads/lifegraph-darwin-arm64 && xattr -d com.apple.quarantine ~/Downloads/lifegraph-darwin-arm64`,
     then double-click it (or run it from Terminal). macOS blocks unsigned downloads until you do this.
   - **Linux:** `chmod +x lifegraph-linux-amd64 && ./lifegraph-linux-amd64`
3. The first run downloads SilverBullet and Syncthing (about 40 MB) into `~/lifegraph`, prepares your notes
   folder, starts everything and opens `http://127.0.0.1:3000` in your browser.
4. Leave its window open while you use Life Graph. Close it (or press Ctrl+C) to stop.

Everything lives in `~/lifegraph` (on Windows `C:\Users\<you>\lifegraph`): `space` holds your notes as Markdown files.

## Options

Run from a terminal: `lifegraph run [options]`

| Option | What it does |
|---|---|
| `--join` | Another device already has your notes: don't add starter pages (pair it in Syncthing to get them). |
| `--claude` | Asks for a username and password, then the notes need a sign-in and Claude can connect (MCP). |
| `--no-browser` | Don't open the browser. |
| `--port 3000` / `--api-port 3001` | Change ports. |

Other commands: `lifegraph token` prints this computer's widget token, `lifegraph version`.

## Claude

Run once with `--claude`, then in Claude Code:
`claude mcp add --transport http silverbullet http://127.0.0.1:3000/.mcp` and `/mcp` to sign in and press **Allow**.

## Syncing with your phone

Open Syncthing at `http://127.0.0.1:8384` and pair it with the phone (see `docs/install.md`, "Pairing devices"):
share the folder `~/lifegraph/space` with folder ID `lifegraph`. Install whichever device comes second with
`--join`.
