<div align="center">

# Stitch

Stitch is a self-hostable catalogue for sewing-pattern libraries.

Too many patterns across an unending number of magazines and books?\
Stitch helps you get organized, browse what is available, and find the right pattern in seconds.

[🚀 Demo](https://nitzaneilon.github.io/stitch)

</div>

## Development

In VS Code, select **Stitch: Development (Vite + Go)** in Run and Debug and
press F5. It opens Vite and the Go API in side-by-side tmux panes. You can also run the same command directly:

```sh
./scripts/dev.sh
```

Vite hot-reloads frontend changes, while the Go API rebuilds and restarts when Go files change.
The first API launch downloads a pinned copy of Air into Go's module cache; no global installation is required.
Use `Ctrl-b d` to detach, rerun `./scripts/dev.sh` to reattach, and run `tmux kill-session -t stitch-dev` to stop both services.

To run the processes separately instead:

```sh
go run ./backend/cmd/server
```

```sh
cd frontend
npm ci
npm run dev
```

Vite runs at its displayed local address and proxies `/api` requests to the Go
server at `http://localhost:8080`. The initial health endpoint is available at
`http://localhost:8080/api/v1/health`.

To produce a standalone binary, build the frontend before building Go:

```sh
cd frontend && npm run build
cd .. && go build ./backend/cmd/server
```

The generated frontend files are embedded in the binary. They are deliberately
not committed to the repository.

## GitHub Pages preview

Pushes to `main` deploy an interactive, static preview to GitHub Pages.
The app loads its sample response from `frontend/public/patterns.json` and does not use a backend or persist changes.
The fixture is included in every frontend build until the catalogue API is implemented.

## Container

Build and run the production image locally:

```sh
docker compose up --build
```

The `stitch-data` volume is reserved for the database and uploaded media that
will be introduced in a later iteration.

## Releases

Pushing a tag such as `v0.1.0` triggers GitHub Actions to publish Linux amd64
and arm64 archives as a GitHub Release and a container image to GitHub Container
Registry.
