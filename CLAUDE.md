# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Kvízovník is a web quiz application. The Go backend (GoFiber) serves both the REST API and the pre-built Svelte frontend as static files. PostgreSQL is used for persistence, managed via GORM auto-migrations.

## Development Setup

**Database** (Podman, run once):
```bash
./scripts/init_db.sh
```

**Backend**:
```bash
cd backend
go run ./cmd/server -config config.json
```
Or with Swagger doc generation + build:
```bash
./scripts/start_backend.sh
```

**Frontend** (separate terminal, dev only):
```bash
cd frontend
npm install
npm run dev   # proxies /api/* to localhost:3000
```

Dev access: frontend at `http://localhost:5173`, API + Swagger at `http://localhost:3000`.

## Build

**Frontend** (outputs to `backend/public/`):
```bash
cd frontend && npm run build
```

**Backend binary**:
```bash
cd backend && go build -o server ./cmd/server
```

**Docker image** (full production build):
```bash
docker build -t kvizovnik:latest .
```

## Type Checking / Linting

```bash
cd frontend && npm run check        # TypeScript type check
cd backend && go vet ./...
```

## Architecture

### Backend (`backend/`)

- **Entry**: `cmd/server/main.go` — loads config, connects DB, runs GORM auto-migrations, registers routes, serves on port 3000
- **Layers**: `internal/models/` → `internal/repository/` → `internal/handlers/` → `internal/routes/`
- **Config**: `config.json` — DB credentials, upload path, server port
- **Media uploads**: stored on disk at `upload_path` from config; served at `/api/content/:id/:filename`
- **Swagger**: generated via `swag init` into `docs/`; served at `/api/docs/*`
- **Static serving**: GoFiber serves `public/` for all non-API routes (SPA fallback to `index.html`)

### Frontend (`frontend/`)

- **Framework**: SvelteKit with static adapter — builds to `../backend/public/`
- **API client**: `src/lib/api.ts` — all fetch calls go here
- **Types**: `src/lib/types.ts` — TypeScript interfaces mirroring backend models
- **Routes**: file-based; `/quizzes`, `/quizzes/new`, `/quizzes/[id]`, `/quizzes/[id]/take`, `/folders`
- **Dev proxy**: Vite proxies `/api/*` to `localhost:3000`

### Data Model

Core entities: `Folder` (hierarchical) → `Media` (images/audio); `Quiz` → `Question` → `Answer`/`Gap`/`GapChoice`; `QuizStat`. All use GORM soft deletes (`deleted_at`).

Quiz types: `standard` | `cross`. Question types: `text` | `image` | `gaps`. Answer types: `text` | `image` | `free`.

## Internationalisation (i18n)

All user-facing strings live in `frontend/src/lib/i18n/en.ts`, organised by namespace:

| Namespace | Used in |
|-----------|---------|
| `nav` | `+layout.svelte` |
| `confirm` | `ConfirmModal.svelte` and callers |
| `folders` | `routes/folders/+page.svelte` |
| `quizzes` | `routes/quizzes/+page.svelte` |
| `quizNew` | `routes/quizzes/new/+page.svelte` |
| `quizEdit` | `routes/quizzes/[id]/+page.svelte` |
| `quizTake` | `routes/quizzes/[id]/take/+page.svelte` |

**Adding a new string:**
1. Add the key to the appropriate namespace in `frontend/src/lib/i18n/en.ts` (and any other language files).
2. Use `{$t('namespace.key')}` in Svelte templates, or `tr('namespace.key')` inside async/JS functions.
3. For interpolation use `{placeholder}` syntax in the string value and pass `{ placeholder: value }` as the second argument.

**Adding a new language:**
1. Create `frontend/src/lib/i18n/<code>.ts` mirroring the structure of `en.ts`.
2. In `frontend/src/lib/i18n/index.ts`, import it and add it to both `translations` and `languages`.
3. The nav bar language dropdown will pick it up automatically.

## Known Incomplete Features

- `POST /api/quizzes` and `PUT /api/quizzes/:id` return 501 — not yet implemented in `internal/handlers/quiz_handler.go`
