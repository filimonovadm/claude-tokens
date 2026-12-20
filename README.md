# claude-tokens

[![CI](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml/badge.svg)](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A tiny macOS menu bar app that shows how much of your Claude usage limits you have used, so you don't hit the wall in the middle of a task.

[Русская версия](README.ru.md)

The icon shows two progress bars, going from green to red:

- **top**: current session (5-hour rolling window)
- **bottom**: weekly limit (7-day rolling window)

Click the icon for exact percentages and the time until each window resets.

> [!NOTE]
> This is an unofficial tool, not affiliated with or endorsed by Anthropic. It reads the same
> usage endpoint the claude.ai web app uses. That endpoint is undocumented and may change or
> break at any time.

## Install

Requirements: macOS on Apple Silicon or Intel. To build from source you also need Go (see `go.mod`) and the Xcode Command Line Tools.

**Prebuilt binary**: download the universal binary from [Releases](https://github.com/filimonovadm/claude-tokens/releases).

**From source**:

```bash
git clone https://github.com/filimonovadm/claude-tokens.git
cd claude-tokens
make install     # builds, copies to ~/.local/bin and starts it at login via launchd
```

`make uninstall` removes the binary and the LaunchAgent. To just run it: `make build && ./claude-tokens`.

## Authentication

### Claude Desktop (default, zero config)

If the [Claude Desktop](https://claude.ai/download) app is installed and you are signed in, nothing needs to be configured. On first launch macOS asks whether `security` may access **Claude Safe Storage**. Click **Always Allow**.

If the session expires or you sign in again, the app picks up the new cookie automatically.

### Manual cookie

Without Claude Desktop, put the session cookie in a config file (see below), using one of:

| Field            | Meaning                                                              |
|------------------|----------------------------------------------------------------------|
| `cookies_file`   | Path to a file with the raw `Cookie` header from claude.ai (DevTools → Network). Relative paths are resolved against the config directory. The file is re-read on every refresh. |
| `session_key`    | Value of the `sessionKey` cookie (optionally with `session_key_lc`). |
| `cookies`        | Raw `Cookie` header inline.                                          |

## Configuration

Optional. The first file found is used:

1. `~/Library/Application Support/claude-tokens/config.json`
2. `config.json` next to the binary

```json
{
  "refresh_interval": 60
}
```

`refresh_interval` is in seconds (default 60, minimum 10). Logs go to stderr, or to `/tmp/claude-tokens.log` when the app runs as a LaunchAgent.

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

| Package            | Responsibility                                                       |
|--------------------|----------------------------------------------------------------------|
| `internal/cookies` | Reads and decrypts Chromium/Electron cookies (schema v24 domain hash, strict PKCS#7). |
| `internal/claude`  | HTTP client: org discovery, usage, transparent re-auth on 401/403.  |
| `internal/config`  | Config lookup and choosing the cookie source.                        |
| `main`             | Menu bar UI. A single worker goroutine owns refreshes, so they never overlap. |

## Security & privacy

- The session cookie is only sent to `https://claude.ai`. There is no telemetry and no other network traffic.
- Nothing is written to disk except a temporary copy of the cookie database, which is created with `0600` permissions in a private temp directory and deleted right after it is read.
- Only the `sessionKey` and `sessionKeyLC` cookies for `claude.ai` are read.
- Requests identify themselves honestly as `claude-tokens/<version>`.
- Your session cookie grants full access to your Claude account. Never commit `config.json` or `cookies.txt` (both are in `.gitignore`).

## Development

```bash
make test    # go test -race ./...
make lint    # golangci-lint
make universal
```

CI runs vet, tests with the race detector, lint, and a universal build on every push. Pushing a `v*` tag publishes a GitHub release.

## License

[MIT](LICENSE)
