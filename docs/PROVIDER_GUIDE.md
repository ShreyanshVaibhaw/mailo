# Email Provider Configuration Guide

## General Setup

Most email providers support IMAP and SMTP with TLS. You'll need:

1. **IMAP server** hostname and port (usually 993 for TLS)
2. **SMTP server** hostname and port (usually 587 for STARTTLS or 465 for TLS)
3. **Username** (usually your email address)
4. **Password** (may require an app-specific password)

## Provider-Specific Instructions

### Gmail

| Setting | Value |
|---------|-------|
| IMAP Host | `imap.gmail.com` |
| IMAP Port | `993` |
| SMTP Host | `smtp.gmail.com` |
| SMTP Port | `587` |
| Username | Your full Gmail address |
| Password | App Password (see below) |

**Important**: Gmail requires an App Password if you have 2-Step Verification enabled:
1. Go to [Google Account Security](https://myaccount.google.com/security)
2. Under "Signing in to Google", click "App passwords"
3. Generate a new app password for "Mail" on "Windows Computer"
4. Use the generated 16-character password in Mailo

### Outlook / Microsoft 365

| Setting | Value |
|---------|-------|
| IMAP Host | `outlook.office365.com` |
| IMAP Port | `993` |
| SMTP Host | `smtp.office365.com` |
| SMTP Port | `587` |
| Username | Your full email address |
| Password | Your account password or app password |

### Yahoo Mail

| Setting | Value |
|---------|-------|
| IMAP Host | `imap.mail.yahoo.com` |
| IMAP Port | `993` |
| SMTP Host | `smtp.mail.yahoo.com` |
| SMTP Port | `587` |
| Username | Your full Yahoo email address |
| Password | App Password |

Generate an app password at: Account Settings > Account Security > Generate app password

### ProtonMail (via ProtonMail Bridge)

ProtonMail requires the ProtonMail Bridge application running locally.

| Setting | Value |
|---------|-------|
| IMAP Host | `127.0.0.1` |
| IMAP Port | `1143` |
| SMTP Host | `127.0.0.1` |
| SMTP Port | `1025` |
| Username | From Bridge settings |
| Password | From Bridge settings |

### Fastmail

| Setting | Value |
|---------|-------|
| IMAP Host | `imap.fastmail.com` |
| IMAP Port | `993` |
| SMTP Host | `smtp.fastmail.com` |
| SMTP Port | `587` |
| Username | Your full email address |
| Password | App Password |

Generate at: Settings > Privacy & Security > App Passwords

### iCloud Mail

| Setting | Value |
|---------|-------|
| IMAP Host | `imap.mail.me.com` |
| IMAP Port | `993` |
| SMTP Host | `smtp.mail.me.com` |
| SMTP Port | `587` |
| Username | Your full iCloud email |
| Password | App-specific password |

Generate at: appleid.apple.com > Sign-In and Security > App-Specific Passwords

### Self-Hosted (Dovecot / Postfix)

| Setting | Value |
|---------|-------|
| IMAP Host | Your server hostname |
| IMAP Port | `993` (TLS) or `143` (STARTTLS) |
| SMTP Host | Your server hostname |
| SMTP Port | `587` (STARTTLS) or `465` (TLS) |
| Username | As configured on your server |
| Password | As configured on your server |

## Troubleshooting

### "Login failed" error
- Verify your username and password
- Check if your provider requires an app-specific password
- Ensure IMAP is enabled in your provider's settings

### "TLS handshake failed"
- Check that the hostname and port are correct
- Port 993 uses implicit TLS; port 143 uses STARTTLS
- Self-signed certificates are not supported by default

### "Connection refused"
- Verify the server hostname and port
- Check your firewall settings
- For ProtonMail Bridge, ensure the Bridge app is running

### Messages not syncing
- Check the "Sync History" setting (defaults to 30 days)
- Try manual sync via the refresh button
- Check if the account is enabled in account settings
