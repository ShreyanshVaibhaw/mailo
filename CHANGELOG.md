# Changelog

All notable changes to Mailo will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [0.4.0] - 2026-02-12

### Added
- Label & group system: create/delete labels, assign to messages, smart groups (Unread, Starred, Attachments, This Week)
- Advanced mail operations: mark all read, empty trash/spam, move, undo delete, archive, bulk read/move/star/delete
- Real-time sync via IMAP IDLE with WebSocket push to UI
- Security hardening: body/attachment encryption with DEK (AES-256-GCM), auto-lock timer, failed password lockout, CSP headers
- Full settings view: theme picker, account management, label CRUD, change password, auto-lock config, sync toggle, storage stats
- Keyboard shortcuts: Ctrl+N compose, Ctrl+R sync, J/K nav, R reply, F forward, E archive, # delete, ? help
- System tray with unread count, sync, and quit actions
- WebSocket client with auto-reconnect
- Label picker in message reader
- Print message support
- Archive button in reader toolbar

## [0.3.0] - 2026-02-09

### Added
- Theme system with 6 themes (Light, Dark, Grey Cappuccino, Midnight Blue, Forest Green, Rose Gold)
- Full mail UI: sidebar, toolbar, inbox list, message reader, compose view
- Virtual scroll for efficient mail list rendering (72px rows, 5-row buffer)
- HTML email sanitization with DOMParser whitelist
- Remote image blocking with user-controlled reveal
- Rich text compose with bold, italic, underline, link
- Reply, reply-all, and forward with quoted content
- Context menu on messages (read/star/reply/forward/delete)
- Search with debounced input
- Toast notification system
- Sidebar with folder navigation, account switcher

## [0.2.0] - 2026-02-09

### Added
- IMAP sync engine with connection pooling
- SMTP send with TLS
- Email provider auto-detection
- Attachment download and storage
- Bulk sync across multiple accounts
- Message listing with folder/search/pagination filters

## [0.1.0] - 2026-02-09

### Added
- WebView2 native window (pure Go, no CGO)
- SQLite database with WAL mode and FTS5 full-text search
- AES-256-GCM encryption with Argon2id key derivation (KEK/DEK)
- Vault setup, unlock, lock API
- Session-based authentication middleware
- Account CRUD and label CRUD endpoints
- Embedded UI served from Go binary
- 127.0.0.1 only binding
- Initial project setup and repository structure
