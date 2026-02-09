# Contributing to Mailo

Thanks for your interest in contributing!

## Development Setup
1. Install Go 1.22+
2. Clone the repo: `git clone https://github.com/ShreyanshVaibhaw/mailo.git`
3. Install dependencies: `go mod tidy`
4. Build: `go build -o mailo.exe`
5. Run: `./mailo.exe`

## Code Style
- Follow standard Go conventions (`gofmt`, `go vet`)
- Keep functions small and focused
- Write tests for new features
- Use meaningful variable names

## Commit Messages
Use conventional commits:
- `feat: add IMAP idle support`
- `fix: resolve connection timeout on Outlook`
- `docs: update provider setup guide`
- `refactor: simplify mail parser`
- `test: add encryption roundtrip tests`

## Pull Requests
- One feature per PR
- Include tests
- Update CHANGELOG.md
