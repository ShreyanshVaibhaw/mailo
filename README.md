# Mailo

Lightweight, secure, universal mail client for Windows.

Mailo is a privacy-first desktop email client that connects to any IMAP/SMTP provider. All data stays local, encrypted on disk with an app-level password lock.

## Features

- **Universal** — works with any IMAP/SMTP email provider (Gmail, Outlook, ProtonMail Bridge, self-hosted, etc.)
- **Privacy-first** — all data stored locally, encrypted with AES-256-GCM, app password protected with Argon2id
- **Lightweight** — under 40 MB RAM at idle, single executable
- **Multi-theme** — Light, Dark, Nord, Dracula, and Solarized themes
- **Full mail management** — compose, reply, forward, search (full-text), labels, folders
- **Multi-account** — manage multiple email accounts with color-coded indicators
- **Offline capable** — read and search cached mail without a connection

## Quick Start

### Prerequisites

- Go 1.22+
- Windows 10/11

### Build

```bash
git clone https://github.com/user/mailo.git
cd mailo
go mod tidy
go build -ldflags="-s -w -H windowsgui" -o mailo.exe .
```

### Run

```bash
# Native window mode (default)
./mailo.exe

# Headless mode (opens in browser)
set MAILO_HEADLESS=1
./mailo.exe
```

On first launch, you'll be asked to create an app password. This encrypts all stored data.

### Add an Email Account

1. Open Mailo and unlock with your password
2. Click the user icon in the sidebar footer or navigate to Accounts
3. Click "Add Account"
4. Enter your IMAP/SMTP server details and credentials
5. Click "Add Account" — Mailo encrypts your credentials locally

### Provider Examples

| Provider | IMAP Host | IMAP Port | SMTP Host | SMTP Port |
|----------|-----------|-----------|-----------|-----------|
| Gmail | imap.gmail.com | 993 | smtp.gmail.com | 587 |
| Outlook | outlook.office365.com | 993 | smtp.office365.com | 587 |
| Yahoo | imap.mail.yahoo.com | 993 | smtp.mail.yahoo.com | 587 |
| ProtonMail | 127.0.0.1 | 1143 | 127.0.0.1 | 1025 |

> For Gmail and other providers with 2FA, use an [App Password](https://support.google.com/accounts/answer/185833).

## Architecture

```
Go backend (HTTP server)  <-->  WebView2 / Browser frontend
    |
    ├── IMAP sync engine
    ├── SMTP send engine
    ├── SQLite storage (FTS5 search)
    └── AES-256-GCM encryption (Argon2id key derivation)
```

- **Backend**: Go HTTP API serving on localhost
- **Frontend**: Vanilla HTML/CSS/JS embedded in the binary
- **Database**: SQLite with WAL mode and full-text search
- **Encryption**: AES-256-GCM for credentials, Argon2id for password hashing

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `c` | Compose new email |
| `r` | Refresh / sync |
| `/` | Focus search |
| `Esc` | Back to inbox |
| `Ctrl+Enter` | Send (in compose) |

## Development

```bash
# Run in development mode
set MAILO_HEADLESS=1
go run .

# Run tests
go test ./... -v

# Build release binary
scripts\build.bat
```

## Security

- App password is never stored — only a salted Argon2id hash
- Email credentials are encrypted with AES-256-GCM using the master key
- Master key is derived from the app password and held in memory only while unlocked
- All data stored in `%APPDATA%\Mailo\`
- Auto-lock after configurable inactivity period
- No telemetry, no analytics, no external connections except to your mail servers

## License

MIT License — see [LICENSE](LICENSE) for details.
