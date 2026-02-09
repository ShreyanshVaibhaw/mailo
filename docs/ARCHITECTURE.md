# Architecture

## Overview

Mailo is a desktop mail client built as a Go backend + HTML/JS frontend served via WebView2 (or system browser).

```
┌─────────────────────────────────────────────────────┐
│                    WebView2 / Browser                │
│  ┌──────────────────────────────────────────────┐   │
│  │              HTML/CSS/JS Frontend             │   │
│  │  ┌─────────┐ ┌──────────┐ ┌──────────────┐  │   │
│  │  │ Sidebar │ │ Mail List│ │ Reader/Compose│  │   │
│  │  └─────────┘ └──────────┘ └──────────────┘  │   │
│  └──────────────────────────────────────────────┘   │
│                        │ HTTP API                    │
│  ┌──────────────────────────────────────────────┐   │
│  │                Go HTTP Server                 │   │
│  │  ┌────────┐ ┌────────┐ ┌─────────┐          │   │
│  │  │ Router │ │  Auth  │ │ Handlers│          │   │
│  │  └────────┘ └────────┘ └─────────┘          │   │
│  │        │           │           │              │   │
│  │  ┌─────────┐ ┌──────────┐ ┌────────────┐    │   │
│  │  │  IMAP   │ │  SQLite  │ │   Crypto   │    │   │
│  │  │  SMTP   │ │  Store   │ │   Vault    │    │   │
│  │  └─────────┘ └──────────┘ └────────────┘    │   │
│  └──────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────┘
```

## Backend (Go)

### HTTP Server (`internal/server/`)
- Uses `chi` router for lightweight routing
- Session-based auth with random tokens
- JSON API for all frontend interactions
- Serves embedded static files

### Mail Engine (`internal/mail/`)
- **IMAP Client**: Connects to mail servers, syncs folders and messages
- **SMTP Client**: Sends mail with MIME composition (attachments, HTML, quoted-printable)
- **Parser**: Extracts headers, bodies, and attachments from raw messages using `go-message`
- **Connection Pool**: Reuses IMAP connections with idle timeout and health checks

### Storage (`internal/store/`)
- Pure Go SQLite via `modernc.org/sqlite` (no CGo)
- WAL journal mode for concurrent reads
- FTS5 virtual table for full-text search across subject, sender, and body
- Triggers keep FTS index in sync with message table
- Foreign keys enforce referential integrity

### Crypto (`internal/crypto/`)
- **Vault**: Manages the app password lifecycle
  - Password → Argon2id → 32-byte master key
  - Separate verification hash for password validation
  - Master key held in memory only while unlocked
- **Encrypt**: AES-256-GCM with random nonces for credential encryption
- **Keyring**: In-memory store for decrypted credentials, cleared on lock

## Frontend (Vanilla JS)

### Structure
- Single-page app with client-side routing
- No build step, no bundler, no npm
- Loaded via `<script>` tags in dependency order
- Total JS < 30 KB uncompressed

### Key Components
- **Virtual Scroll**: Efficiently renders thousands of mail items
- **HTML Sanitizer**: Strips dangerous elements from email HTML
- **Theme Engine**: Five themes via CSS custom properties

### State Management
- Simple pub/sub store (`State.get/set/on`)
- Views re-render on state changes
- No virtual DOM — direct DOM manipulation

## Security Model

1. User creates app password on first launch
2. Argon2id derives 32-byte master key from password
3. Master key encrypts/decrypts email credentials via AES-256-GCM
4. Session token (random 64 hex chars) authenticates API requests
5. Auto-lock clears master key from memory after inactivity
6. All data stays on disk at `%APPDATA%\Mailo\`

## Memory Budget

| Component | Budget |
|-----------|--------|
| Go runtime + HTTP server | ~8 MB |
| SQLite + query cache | ~5 MB |
| IMAP connections (2-3) | ~3 MB |
| WebView2 (shared with OS) | ~15-20 MB |
| JS heap + DOM | ~5 MB |
| **Total** | **~36-41 MB** |
