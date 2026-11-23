# halufka

App for friends playing hall ball in the spare time. Developed used agent-loop and hosted on Azure.

Current state: a walking skeleton. A React page calls `GET /api/v1/health`, the Go API
checks PostgreSQL, and the page shows Backend and Database status. There is no
application schema yet; the migration runner is in place and ships a no-op baseline.

```
browser -> web (nginx, :3000, serves the SPA, proxies /api/) -> api (Go, :8080) -> db (PostgreSQL 17)
```

The design is in `docs/plans/structure-agreement.md`.

## Prerequisites

- Docker with Compose v2 (`docker compose`). Nothing else is needed to run the stack:
  no Node, no Go, no make.
- Go (see `backend/go.mod`) only for the Go tests, the smoke test, lint and the fast loop.

## Quickstart

```
docker compose up --build
```

Then open <http://localhost:3000>. The page shows Backend ok and Database ok.
Stop with Ctrl+C. `docker compose down -v` removes the containers and the database
volume (`halufka-pgdata`), so the next start has an empty database.

Defaults work without any configuration. To override ports, credentials and so on,
copy `.env.example` to `.env` (git-ignored); every variable is documented there.

## One-time setup for tests and smoke (Windows)

The Go tests read their configuration from user-level environment variables. There are
no defaults in the code and no `.env` loader: a missing variable makes the test fail with
a message naming it (it is never skipped). Run once, in PowerShell or cmd:

```
setx TEST_DATABASE_URL "postgres://halufka:halufka@localhost:5432/halufka?sslmode=disable"
setx SMOKE_BASE_URL "http://localhost:3000"
setx SMOKE_API_URL "http://localhost:8080"
```

`setx` only affects processes started afterwards: restart all terminals and the IDE.
If you override `DB_HOST_PORT`, `API_PORT` or `WEB_PORT`, update the matching variable.

## Quality gates

Run from the repository root. Each command must exit 0.

| # | Gate | Command |
|---|---|---|
| 1 | Go format | enforced by gate 3 (gofmt formatter in `backend/.golangci.yml`) |
| 2 | Go vet | `go -C backend vet ./...` |
| 3 | Go lint | `go -C backend tool golangci-lint run` |
| 4 | Go tests + coverage | `docker compose up -d --wait db`, then `go -C backend run ./tools/gatecheck` |
| 5 | Frontend check | `docker build --target check ./frontend` |
| 6 | Frontend build | `docker build --target runtime ./frontend` |
| 7 | Compose smoke | `docker compose build`, `docker compose up -d --wait`, `go -C backend test -tags=smoke -count=1 ./smoke/...`, `docker compose down -v` |

Notes:

- Gate 4 needs `TEST_DATABASE_URL`. `gatecheck` runs the unit and integration tests with
  coverage and fails on any skipped test, any failure, or total coverage below 80%.
- Gate 7 needs `SMOKE_BASE_URL` and `SMOKE_API_URL`. `up -d --wait` only waits for the
  containers to run (and `migrate` to finish); the smoke test itself polls the health
  endpoint and the page for up to 60 s before it asserts anything. Run `down -v` even
  when the smoke test fails.
- Run gate 4 before gate 7, never in parallel: both use the host database port, and
  gate 7 ends with `down -v`.
- Plain unit tests (no database): `go -C backend test ./...`.
- Nothing in the gates runs a browser. The smoke test checks HTTP only (page served,
  health through the nginx proxy, error envelope, CORS headers). The page itself is
  checked by eye (below) and by the frontend unit tests.

## Manual check: database down

With the stack running and the page open at <http://localhost:3000>:

```
docker compose stop db
```

Click "Check again": Backend ok, Database unavailable (the health call returns the
503 error envelope). Compose shows no unhealthy state: the local stack has no api or
web healthchecks, only `db` has one. Then:

```
docker compose start db
```

After a few seconds "Check again" shows Database ok again.

## Fast loop (Go on the host)

Run the database and migrations in Docker, the API on the host:

```
docker compose up -d db migrate
go -C backend run ./cmd/halufka serve
```

`serve` needs `DATABASE_URL` in the shell that runs it (at `localhost`, not `db`).
Compose never reads `DATABASE_URL` from your shell, so this does not affect the containers.

PowerShell:

```
$env:DATABASE_URL = "postgres://halufka:halufka@localhost:5432/halufka?sslmode=disable"
go -C backend run ./cmd/halufka serve
```

Git Bash:

```
export DATABASE_URL="postgres://halufka:halufka@localhost:5432/halufka?sslmode=disable"
go -C backend run ./cmd/halufka serve
```

The API then listens on `:8080` (`HTTP_ADDR`). Stop the compose `api` container first
if it is running, or set `HTTP_ADDR` to another port.

## Configuration

Backend variables: `DATABASE_URL` (required), `HTTP_ADDR` (default `:8080`),
`CORS_ALLOWED_ORIGINS` (bare origins, comma-separated; compose default
`http://localhost:3000`), `DB_MAX_CONNS` (default 5, at least 2), `DB_MIN_CONNS`
(default 0), `LOG_LEVEL` (default `info`). The frontend takes one build argument,
`VITE_API_BASE_URL` (empty = same origin); it is baked into the bundle, so the page is
rebuilt per environment. See `.env.example`.
