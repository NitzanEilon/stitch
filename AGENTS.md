# Repository Guidelines

## Project Structure & Module Organization

`frontend/` contains the Svelte 5 and TypeScript progressive web app, with entry points in `src/`, reusable UI in `src/lib/components/`, and images or icons in `src/lib/assets/`.
`frontend/public/` holds static files, including the GitHub Pages sample API response at `api/v1/patterns.json`.
`backend/cmd/server/` is the Go application entry point, while `backend/internal/web/` embeds and serves the production frontend bundle.
Keep future schema contracts in `api/`, migrations in `backend/migrations/`, source-specific imports in `scraper/`, and architectural notes in `docs/`.
Generated `frontend/dist/` files and embedded `backend/internal/web/static/` assets are ignored and must not be committed.

## Build, Test, and Development Commands

Run `./scripts/dev.sh` to start Vite with hot reload and the watched Go API together.
Run `cd frontend && npm ci && npm run dev` to work on the frontend separately.
Run `go run ./backend/cmd/server` to start the API at `http://localhost:8080`, then check `GET /api/v1/health`.
Run `cd frontend && npm run check` before committing frontend changes to type-check Svelte and TypeScript.
Run `cd frontend && npm run build && cd .. && go build ./backend/cmd/server` to produce and compile the embedded production bundle.
Run `docker compose up --build` to validate the containerized application.

## Coding Style & Naming Conventions

Use Go's standard formatting with `gofmt`, lower-case package names, and conventional exported Go identifiers.
Use two-space indentation in Svelte, TypeScript, CSS, YAML, and JSON files, matching the existing code.
Name Svelte components in PascalCase, such as `PatternCard.svelte`, and use camelCase for TypeScript values and functions.
Keep frontend styles in Tailwind utility classes where practical, with shared tokens defined in `frontend/src/app.css`.
Place browser-facing routes under `/api/v1/` and register API routes before the SPA handler.

## Testing Guidelines

There is no automated Go test suite yet, so add focused `*_test.go` tests alongside backend code when adding server behavior.
For frontend changes, run `npm run check` and manually verify loading, filtering, navigation, and the Pages fixture build with `npm run build:pages`.
Name Go tests `TestBehavior` and keep fixtures small and deterministic.

## Commit & Pull Request Guidelines

Recent history uses short, imperative summaries, for example `Add pattern detail page` or `Move generated files out`.
Keep each commit focused and avoid committing generated bundles, local data, or editor settings.
Pull requests should explain the user-visible change, link the relevant issue when applicable, list validation commands run, and include screenshots for UI changes.
