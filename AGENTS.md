# pago Development Guidelines

## Active Technologies

- Go 1.26, GORM with PostgreSQL, OpenAI-compatible LLM (internal/ai)
- Sign-in: Google (only way to sign up) and passkeys, nothing else. The Telegram
  bot and the old email and Telegram login codes were removed.
- Frontend: React + Vite + TypeScript (frontend/)

## Project Structure

```text
cmd/web/      web server entry point (API, legacy dashboard, recurring job)
cmd/          also migrate, seed
internal/     app code (ai, db, model, repository, scheduler, web, ...)
frontend/     React app
specs/        feature specs (001-003)
```

## Commands

- `make test` runs lint, then tests with -race
- `make lint` runs golangci-lint
- `make build-web` / `make run-web` build / run the web server
- `make run-dev` + `make run-dev-frontend` run locally in dev mode, with a
  "Dev sign-in" button that skips Google and passkeys. The server side needs
  both `-tags dev` and `PAGO_DEV_AUTH=1` (see internal/web/dev_auth.go);
  release builds do not contain it.

## Code Style

Code must pass `make lint` (config in golangci.yml).
