# Developer Setup Guide

## Prerequisites

- **Go 1.22+**: [Download](https://go.dev/dl/)
- **Git**: [Download](https://git-scm.com/)
- **Windows 10/11** (primary target)

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/user/mailo.git
cd mailo
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Run in Development Mode

```bash
set MAILO_HEADLESS=1
go run .
```

This starts the server and prints the local URL. Open it in your browser.

### 4. Run Tests

```bash
go test ./... -v -count=1
```

### 5. Build Release Binary

```bash
scripts\build.bat
```

Or manually:

```bash
go build -ldflags="-s -w -H windowsgui" -o mailo.exe .
```

The `-H windowsgui` flag hides the console window on Windows.

## Project Structure

```
mailo/
├── main.go              # Entry point
├── internal/
│   ├── server/          # HTTP API (chi router, handlers, middleware)
│   ├── mail/            # IMAP/SMTP clients, MIME parser, connection pool
│   ├── store/           # SQLite database, CRUD operations, FTS5
│   ├── crypto/          # Argon2id vault, AES-256-GCM, keyring
│   └── config/          # App configuration
├── ui/                  # Frontend (embedded in binary)
│   ├── index.html
│   ├── css/             # Themes and components
│   ├── js/              # Vanilla JS SPA
│   └── assets/          # Icons and fonts
├── scripts/             # Build scripts
└── docs/                # Documentation
```

## Key Design Decisions

- **No CGo**: Uses `modernc.org/sqlite` (pure Go SQLite) to avoid CGo complexity
- **No frameworks**: Vanilla JS frontend for minimal memory and bundle size
- **Embedded assets**: `go:embed` bundles the UI into the binary
- **WAL mode**: SQLite WAL journal for better concurrent read performance
- **Connection pooling**: Reuses IMAP connections to reduce handshake overhead

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `MAILO_HEADLESS` | Set to `1` to skip WebView and use browser | `0` |

## Data Directory

All app data is stored in `%APPDATA%\Mailo\`:

- `mailo.db` — SQLite database (messages, accounts, labels)
- `config.json` — App settings (theme, sync interval, etc.)
