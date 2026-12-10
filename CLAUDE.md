# CLAUDE.md — asistente facturación

## Project Context
- **Project:** asistente facturación — Sistema de facturación CFDI (México) con agente IA, tickets/PDF por Telegram, navegación web (Playwright/Chrome DevTools), Google Drive + Google Sheets, arquitectura hexagonal en Go
- **Stack:** Go (arquitectura hexagonal), Google ADK (agente), Playwright / Chrome DevTools, Docker, Google Drive API, Google Sheets API, Telegram Bot API
- **Repo:** {{REPO_URL}} (por definir)
- **Developer:** Edgar Coronel
- **Type:** api | desktop-app | worker

## AI Governance Rules

### Before any change
- Read `_Vault/00_Start_Here/Current_Build_Target.md` — what are we building right now
- Check the latest DevLog entry for context on recent decisions
- Never commit real secrets, API keys, or credentials

### Ownership (solo developer)
- You own all files — no coordination needed
- Still follow the Definition of Done in `_Vault/05_Engineering/Definition_of_Done.md`
- Every significant AI session must produce a DevLog entry before push

### Conventions
- Feature branches: `feat/description`, bug fixes: `fix/description`, docs: `docs/description`
- Commits: `type(scope): description` (feat, fix, docs, refactor, test, chore)
- All planning and documentation lives in `_Vault/`
- Never write code directly in the Vault — only docs and plans

### Setup Commands
```bash
# Adapt these to your actual stack:

# Install Go dependencies
go mod tidy

# Run dev server / worker
go run ./cmd/internal

# Run tests
go test ./...

# Lint
golangci-lint run
```

### Build & Deploy
```bash
# Build
docker build -t asistente-facturacion .

# Deploy via CI/CD (push to main triggers GitHub Actions)
git push origin main
```
