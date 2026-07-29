# Stitch

Stitch is a self-hostable catalogue for sewing-pattern libraries.

It ships as one Go binary or one container image. The binary serves both the
same-origin JSON API and the compiled progressive web app.

## Development

Use two terminals during frontend development:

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
