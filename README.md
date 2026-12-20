# claude-tokens

[![CI](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml/badge.svg)](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Your Claude usage limits, always visible in the macOS menu bar.

[Русская версия](README.ru.md)

<p align="center">
  <img src="docs/screenshot.png" width="220" alt="claude-tokens menu: session 3%, weekly limit 91%, resets Mon 19:00">
</p>

## Why

Claude has two limits: a 5-hour session window and a weekly one. You usually learn you've hit one of them when Claude stops answering, halfway through a refactor or a long debugging session.

Claude Desktop does show usage in its own menu bar menu, but I kept tripping over how it works. The icon itself tells you nothing, so you have to right-click it. The first right-click often shows stale numbers, and you need a second one to get the current ones. And it rounds the reset time to whole hours: "resets in 1 hour" can mean 61 minutes or nearly two hours.

So I made the icon itself the indicator. It's two small bars: the top one is the current session, the bottom one is the week. Both go from green to red as you use them up, so a glance tells you where you stand. Click and you get exact percentages and the reset time down to the minute, like "58m" or "1h 7m". For the weekly window you also see the day and time it resets, say "Mon 19:00". Data is refreshed every minute, when you open a menu that's more than 30 seconds old, or right away with "Refresh now".

The screenshot above is a real case. The session is at just 3%, so Claude feels free, but the weekly limit is at 91% and resets in a day and a half. Without the bar I'd have spent that last 9% on something minor and sat out the next day and a half. With it, I save what's left for the task that actually needs it.

Other things worth knowing:

- With Claude Desktop installed and signed in, there is nothing to configure. It reads the session from the app.
- When the session expires or you sign in again, it picks up the new one on its own. No restart.
- It's a single 10 MB binary with no telemetry. The only network requests go to claude.ai.

> [!NOTE]
> This is an unofficial tool, not affiliated with or endorsed by Anthropic. It reads the same
> usage endpoint the claude.ai web app uses. That endpoint is undocumented and may change or
> break at any time.

## Install

You need macOS on Apple Silicon or Intel. Building from source also needs Go (version in `go.mod`) and the Xcode Command Line Tools.

Prebuilt universal binaries are on the [Releases](https://github.com/filimonovadm/claude-tokens/releases) page. To build it yourself:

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
