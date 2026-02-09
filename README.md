# Mailo

A fast, secure, and lightweight desktop mail client for Windows.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go](https://img.shields.io/badge/Go-1.22+-00ADD8.svg)
![Platform](https://img.shields.io/badge/platform-Windows-0078D6.svg)

## Features

- **Universal** — Connect any IMAP/SMTP account: Gmail, Outlook, Yahoo, ProtonMail, Fastmail, and more
- **Lightweight** — Under 40 MB RAM, single binary, no Electron bloat
- **Secure** — AES-256-GCM encrypted local storage, Argon2id password hashing, auto-lock
- **Beautiful** — 6 handcrafted themes including Light, Dark, Grey Cappuccino, Midnight Blue, Forest Green, and Rose Gold
- **Private** — All data stored locally on your device. Zero telemetry. No external tracking.
- **Full-featured** — Send, receive, search, label, group, delete, star, and organize your email

## Quick Start

### Prerequisites
- Windows 10/11 with WebView2 runtime (pre-installed on most systems)
- For building from source: Go 1.22+

### Install
Download the latest release from [Releases](../../releases) or build from source:
```bash
git clone https://github.com/ShreyanshVaibhaw/mailo.git
cd mailo
go build -ldflags="-s -w -H windowsgui" -trimpath -o mailo.exe
```

### Supported Providers
| Provider | IMAP | SMTP | Notes |
|----------|------|------|-------|
| Gmail | imap.gmail.com:993 | smtp.gmail.com:587 | App Password required |
| Outlook | outlook.office365.com:993 | smtp.office365.com:587 | Standard login |
| Yahoo | imap.mail.yahoo.com:993 | smtp.mail.yahoo.com:465 | App Password required |
| ProtonMail | 127.0.0.1:1143 | 127.0.0.1:1025 | ProtonMail Bridge required |
| iCloud | imap.mail.me.com:993 | smtp.mail.me.com:587 | App-Specific Password |
| Custom | User-configured | User-configured | Any IMAP/SMTP server |

## Architecture
- **Backend:** Go — handles IMAP/SMTP, encryption, local SQLite database
- **Frontend:** Vanilla HTML/CSS/JS — rendered in native WebView2 (no bundled browser)
- **Storage:** SQLite with WAL mode, AES-256-GCM encrypted sensitive fields
- **Security:** Argon2id key derivation, app-level password lock, auto-lock timeout

## Themes
Light • Dark • Grey Cappuccino • Midnight Blue • Forest Green • Rose Gold

## Keyboard Shortcuts
| Key | Action |
|-----|--------|
| Ctrl+N | New email |
| Ctrl+R | Refresh |
| Ctrl+F | Search |
| Ctrl+L | Lock app |
| J / K | Navigate mail list |
| Delete | Delete selected |
| ? | Show all shortcuts |

## Building
```bash
# Standard build
go build -o mailo.exe

# Optimized release build
go build -ldflags="-s -w -H windowsgui" -trimpath -o mailo.exe

# Run tests
go test ./...
```

## Contributing
See [CONTRIBUTING.md](CONTRIBUTING.md)

## License
MIT — see [LICENSE](LICENSE) for details.
