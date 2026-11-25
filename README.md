# halufka

App for friends playing hall ball in the spare time. Developed used agent-loop and hosted on Azure.

Current state: the auth module is being built (spec: `docs/spec/auth.md`). The frontend has
the route shell with placeholder pages; the health status page has been removed. The Go API
still serves `GET /api/v1/health`, which checks PostgreSQL. There is no application schema
yet; the migration runner is in place and ships a no-op baseline.

```
browser -> web (nginx, :3000 HTTP and :3443 HTTPS, serves the SPA, proxies /api/) -> api (Go, :8080) -> db (PostgreSQL 17)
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

Then open <http://localhost:3000>. The page is a placeholder until the auth screens are
built. The health endpoint <http://localhost:3000/api/v1/health> shows the database state.
Stop with Ctrl+C. `docker compose down -v` removes the containers and the database
volume (`halufka-pgdata`), so the next start has an empty database.

Defaults work without any configuration. To override ports, credentials and so on,
copy `.env.example` to `.env` (git-ignored); every variable is documented there.

## HTTPS for phone testing (LAN)

The stack also serves the app over HTTPS on port 3443 (`WEB_HTTPS_PORT`), so a phone on
the same network can reach it. HTTP on port 3000 stays available. The certificate is
self-signed. The one-off `certgen` service makes it with openssl inside a container and
writes it to `certs/` at the repo root (git-ignored). Nothing is installed on Windows.
`certgen` runs as part of `docker compose up`.

One-time setup:

1. Find this PC's LAN IPv4 address (`ipconfig`: the IPv4 address of the Wi-Fi adapter).
2. Set it in the shell that runs compose. Do not put it in `.env`.

   PowerShell: `$env:LAN_IP = "192.168.1.20"`

   Git Bash: `export LAN_IP=192.168.1.20`

3. Start the stack: `docker compose up --build`.
4. Copy `certs/tls.crt` to the phone and install it. Copy only this file; `certs/tls.key`
   stays on the PC. On iOS, install the profile under Settings > General > VPN & Device
   Management, then turn on full trust under Settings > General > About > Certificate Trust
   Settings. On Android the menu name depends on the vendor; look for installing a CA certificate.
5. On the phone, open `https://192.168.1.20:3443` (your LAN_IP and `WEB_HTTPS_PORT`). Use
   exactly the LAN_IP address: the certificate covers only `localhost`, `127.0.0.1` and LAN_IP.

Renewal, and a changed LAN_IP:

The certificate is valid for 825 days. certgen never overwrites an existing certificate, so
renewal and a changed LAN_IP both mean making a new one:

1. Stop and remove the containers, keeping the database: `docker compose down`. Do not add
   `-v`, which deletes the database volume. Stopping first matters: nginx reads the
   certificate only when it starts.
2. Delete the `certs/` folder.
3. Set LAN_IP again if it changed (step 2 above), then run `docker compose up --build`.
4. On the phone, remove the old certificate profile, then install and trust the new
   `certs/tls.crt` (step 4 above).

If the stack was started without LAN_IP, the certificate covers `localhost` and `127.0.0.1`
only. Setting LAN_IP later needs the same steps. The script is `deploy/certgen/certgen.sh`.

## One-time setup for tests and smoke (Windows)

The Go tests read their configuration from user-level environment variables. There are
no defaults in the code and no `.env` loader: a missing variable makes the test fail with
a message naming it (it is never skipped). Run once, in PowerShell or cmd:

```
setx TEST_DATABASE_URL "postgres://halufka:halufka@localhost:5432/halufka?sslmode=disable"
setx SMOKE_BASE_URL "http://localhost:3000"
setx SMOKE_API_URL "http://localhost:8080"
```

The auth smoke cases (a later step) also need `SMOKE_HTTPS_BASE_URL` (for example
`https://localhost:3443`) and `SMOKE_CA_CERT`, the absolute path to `certs\tls.crt` in this
repo. Set them with `setx` the same way, once the stack has created `certs/`.

`setx` only affects processes started afterwards: restart all terminals and the IDE.
If you override `DB_HOST_PORT`, `API_PORT`, `WEB_PORT` or `WEB_HTTPS_PORT`, update the
matching variable (`WEB_HTTPS_PORT`: `SMOKE_HTTPS_BASE_URL`).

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
- Gate 7 needs `SMOKE_BASE_URL` and `SMOKE_API_URL`; from the auth smoke step on it also
  needs `SMOKE_HTTPS_BASE_URL` and `SMOKE_CA_CERT`. `up -d --wait` only waits for the
  containers to run (and the one-shot `migrate` and `certgen` to finish); the smoke test itself polls the health
  endpoint and the page for up to 60 s before it asserts anything. Run `down -v` even
  when the smoke test fails.
- Run gate 4 before gate 7, never in parallel: both use the host database port, and
  gate 7 ends with `down -v`.
- Plain unit tests (no database): `go -C backend test ./...`.
- Nothing in the gates runs a browser. The smoke test checks HTTP only (page served,
  health through the nginx proxy, error envelope, CORS headers). The page itself is
  checked by eye (below) and by the frontend unit tests.

## Manual check: database down

With the stack running:

```
curl.exe -i http://localhost:3000/api/v1/health
docker compose stop db
curl.exe -i http://localhost:3000/api/v1/health
```

The first call returns 200. After the stop, the same call returns 503 with the error
envelope (the database is unreachable). Compose shows no unhealthy state: the local stack
has no api or web healthchecks, only `db` has one. Then:

```
docker compose start db
```

After a few seconds the health call returns 200 again.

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
