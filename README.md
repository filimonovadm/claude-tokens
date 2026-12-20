# claude-tokens

[![CI](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml/badge.svg)](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Your Claude usage limits, always visible in the macOS menu bar.

[Русская версия](README.ru.md)

<p align="center">
  <img src="docs/screenshot.png" width="220" alt="claude-tokens menu: session 3%, weekly limit 91%, resets Mon 19:00">
</p>

## Why

Claude has a 5-hour session limit and a weekly one, and you usually notice them only when Claude stops answering mid-task. Claude Desktop does show usage in its tray menu, but the icon itself says nothing, the first click often shows stale numbers, and reset times are rounded to whole hours.

Here the icon is the indicator: two bars, session on top and week below, going from green to red. Click for exact percentages and reset times to the minute, plus the day and time of the weekly reset.

Take the screenshot: the session is at 3%, but the week is at 91% with a day and a half to go. That's when you want to know before spending the rest on something minor.

No setup if Claude Desktop is signed in, no restart after you sign in again, no telemetry. One 10 MB binary that only talks to claude.ai.

> [!NOTE]
> This is an unofficial tool, not affiliated with or endorsed by Anthropic. It reads the same
> usage endpoint the claude.ai web app uses. That endpoint is undocumented and may change or
> break at any time.

## Install

You need macOS on Apple Silicon or Intel. Building from source also needs Go (version in `go.mod`) and the Xcode Command Line Tools.

### Prebuilt binary

Download the universal binary from [Releases](https://github.com/filimonovadm/claude-tokens/releases) or from the terminal:

```bash
curl -fsSLO https://github.com/filimonovadm/claude-tokens/releases/latest/download/claude-tokens-darwin-universal.tar.gz
tar -xzf claude-tokens-darwin-universal.tar.gz
./claude-tokens
```

#### First launch and Gatekeeper

The binary isn't signed with an Apple Developer ID or notarized. That costs $99 a year, which is a lot for a small open-source tool. If you downloaded it in a browser, macOS will refuse to open it with a message that it can't verify the developer. Two ways around it:

- Run it once, then go to System Settings → Privacy & Security and click **Open Anyway** next to the message about claude-tokens.
- Or remove the quarantine flag in the terminal: `xattr -d com.apple.quarantine claude-tokens`

`curl` doesn't set that flag, so the terminal route above works without either step. To check what you downloaded, compare `shasum -a 256 claude-tokens-darwin-universal.tar.gz` with `checksums.txt` from the release. Or build it from source, which avoids the question entirely.

### From source

```bash
git clone https://github.com/filimonovadm/claude-tokens.git
cd claude-tokens
make install     # builds, copies to ~/.local/bin, starts at login via launchd
```

`make uninstall` removes the binary and the LaunchAgent. To try it without installing, run `make build && ./claude-tokens`.

## Authentication

### Claude Desktop (default)

If [Claude Desktop](https://claude.ai/download) is installed and signed in, you're done. On first launch macOS asks whether `security` may access "Claude Safe Storage". Click **Always Allow**, otherwise the prompt comes back every time the app needs to re-read the session.

### Manual cookie

Without Claude Desktop, put the session cookie in the config file using one of these fields:

| Field          | Meaning                                                              |
|----------------|----------------------------------------------------------------------|
| `cookies_file` | Path to a file with the raw `Cookie` header from claude.ai (DevTools → Network). Relative paths are resolved against the config directory. The file is re-read on every refresh. |
| `session_key`  | Value of the `sessionKey` cookie, optionally with `session_key_lc`.  |
| `cookies`      | Raw `Cookie` header inline.                                          |

## Configuration

The config is optional. The first file found wins:

1. `~/Library/Application Support/claude-tokens/config.json`
2. `config.json` next to the binary

```json
{
  "refresh_interval": 60
}
```

`refresh_interval` is in seconds: 60 by default, 10 at minimum. Logs go to stderr, or to `/tmp/claude-tokens.log` when the app runs under launchd.

## How it works

```
 Keychain ("Claude Safe Storage")         ~/Library/Application Support/Claude/Cookies
            │ password                                  │ SQLite snapshot
            ▼                                           ▼
   PBKDF2-SHA1 → AES-128 key  ──────────►  AES-CBC decrypt, verify SHA-256(domain)
                                                        │ sessionKey
                                                        ▼
                      GET claude.ai/api/organizations → /api/organizations/{id}/usage
                                                        │
                                                        ▼
                                        menu bar icon + menu (fyne.io/systray)
```

Claude Desktop is an Electron app, so it stores cookies the way Chromium does: in an SQLite database, encrypted with a key derived from a password in the macOS Keychain. Since schema version 24, each value is also prefixed with a SHA-256 hash of its domain. The app verifies that hash, so a wrong key or a cookie from another domain fails loudly instead of producing garbage.

| Package            | What it does                                                         |
|--------------------|----------------------------------------------------------------------|
| `internal/cookies` | Reads and decrypts Chromium/Electron cookies.                        |
| `internal/claude`  | HTTP client: finds the organization, fetches usage, re-authenticates on 401/403. |
| `internal/config`  | Finds the config and picks the cookie source.                        |
| `main`             | Menu bar UI. One goroutine owns all refreshes, so they never overlap. |

## Security and privacy

The session cookie is sent only to `https://claude.ai`. Only two cookies are read, `sessionKey` and `sessionKeyLC` for `claude.ai`. The cookie database is copied into a private temp directory with `0600` permissions, read, and deleted. Nothing else touches the disk. Requests identify themselves as `claude-tokens/<version>` rather than pretending to be a browser.

Keep in mind that the session cookie gives full access to your Claude account. Don't commit `config.json` or `cookies.txt`. Both are in `.gitignore`.

## Development

```bash
make test        # go test -race ./...
make lint        # golangci-lint
make universal   # arm64 + x86_64 binary in dist/
```

CI runs vet, the tests with the race detector, the linter and a universal build on every push. Pushing a `v*` tag publishes a GitHub release with a checksummed archive.

## License

[MIT](LICENSE)
