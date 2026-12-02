# halufka

App for friends playing hall ball in the spare time. Developed used agent-loop and hosted on Azure.

Current state: the auth module is being built (spec: `docs/spec/auth.md`). The frontend has
the route shell with placeholder pages; the health status page has been removed. The Go API
still serves `GET /api/v1/health`, which checks PostgreSQL. There is no application schema
yet; the migration runner is in place and ships a no-op baseline.

```
browser -> web (nginx, :3000 HTTP and :3443 HTTPS, serves the SPA, proxies /api/) -> api (Go, :8080) -> db (PostgreSQL 17)
```

The design is in `docs/spec/auth.md`.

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

For phone testing, set `INVITATION_BASE_URL` to `https://192.168.1.20:3443` in the same shell as LAN_IP, so that invitation links open on the phone (default `https://localhost:3443`, which the phone cannot reach).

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

## Admin account (admin script)

The app has one admin account. It is created from the command line, not in the browser.
Both commands run in a one-off `api` container against the compose database:

```
docker compose build
docker compose run --rm api admin create
docker compose run --rm api admin reset
```

`run` uses the image that is already built, so run `docker compose build` first after a code
change. It starts `db` and applies migrations when needed, and leaves `db` running.

- `admin create` asks for name, surname, login and password. The rules are those of
  registration: name and surname 2 to 50 letters, spaces, hyphens or apostrophes; login 5 to
  30 letters (A to Z), digits, dot, underscore or hyphen; password 8 to 128 characters with
  no spaces. The login, and the name and surname pair, must not belong to any account,
  deleted accounts included. If an admin already exists, it says so and changes nothing.
- `admin reset` is for a forgotten password. It finds the admin itself and asks only for a
  new password. It ends all of the admin's sessions and cancels any open password reset of
  the admin account.

The first refused value ends the command and nothing is changed; run it again. Exit codes:
0 done, 1 refused or failed, 2 wrong command line.

### Typing the values

Run the commands above in PowerShell, cmd or Windows Terminal, without `-T`. The password is
not shown while you type. It is asked once, so after a typing mistake run `admin reset`.

If the command prints `(input is not a terminal: it is not hidden if you type it)` while you
are about to type, press Ctrl+C: your password would be visible. This is what `-T` does. Git
Bash's own window (mintty) may need `winpty` in front of the command.

### Piped input

To feed the values from another program, add `-T` and send one value per line: name,
surname, login, password for `create`; the password alone for `reset`. Do not put a password
on a command line, where the shell history keeps it. These examples read the values from a
file that you delete afterwards.

Git Bash (`admin.txt` holds the four lines, in UTF-8):

```
docker compose run --rm -T api admin create < admin.txt
```

PowerShell (it has no `<`). Set both encodings first: Windows PowerShell 5.1 otherwise
replaces letters outside ASCII with `?`, and a password changed that way is accepted without
an error.

```
$OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 admin.txt | docker compose run --rm -T api admin create
```

## One-time setup for tests and smoke (Windows)

The Go tests read their configuration from user-level environment variables. There are
no defaults in the code and no `.env` loader: a missing variable makes the test fail with
a message naming it (it is never skipped). Run once, in PowerShell or cmd:

```
setx TEST_DATABASE_URL "postgres://halufka:halufka@localhost:5432/halufka?sslmode=disable"
setx SMOKE_BASE_URL "http://localhost:3000"
setx SMOKE_API_URL "http://localhost:8080"
```

The auth smoke cases also need `SMOKE_HTTPS_BASE_URL` (the HTTPS address,
`https://localhost:3443`) and `SMOKE_CA_CERT`, the absolute path to `certs\tls.crt` in this
repo. The test client trusts that certificate; certificate verification is never switched
off. `certs/` appears the first time the stack starts. From the repository root, in
PowerShell:

```
setx SMOKE_HTTPS_BASE_URL "https://localhost:3443"
setx SMOKE_CA_CERT "$PWD\certs\tls.crt"
```

To set them for one shell only, in Git Bash:

```
export SMOKE_HTTPS_BASE_URL=https://localhost:3443
export SMOKE_CA_CERT="$(pwd -W)/certs/tls.crt"
```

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
- Gate 7 needs `SMOKE_BASE_URL`, `SMOKE_API_URL`, `SMOKE_HTTPS_BASE_URL` and
  `SMOKE_CA_CERT`. A missing one fails the test with its name. `up -d --wait` only waits for
  the containers to run (and the one-shot `migrate` and `certgen` to finish); the smoke test
  itself polls the health endpoint and the page for up to 60 s before it asserts anything.
  Run `down -v` even when the smoke test fails.
- Gate 7 needs a fresh database (see "Auth smoke cases" below). If your local database holds
  accounts you want to keep, do not run it: the final `down -v` deletes them.
- Run gate 4 before gate 7, never in parallel: both use the host database port, and
  gate 7 ends with `down -v`.
- Plain unit tests (no database): `go -C backend test ./...`.
- Nothing in the gates runs a browser. The smoke test checks HTTP and HTTPS only (page
  served, health through the nginx proxy, error envelope, CORS headers, auth flows through
  the API). The screens are checked by eye and by the frontend unit tests.

### Auth smoke cases

`backend/smoke/auth_smoke_test.go` runs over `SMOKE_HTTPS_BASE_URL` and covers
registration, login, failed login, logout, the admin list, an admin-started reset, the
completion of a reset with its link, and the admin's delete. It creates the admin with
`docker compose run --rm -T api admin create`, with the values piped in, so the machine that
runs the test needs Docker and the address must be the local compose stack.

- It leaves its accounts behind, the admin included, with random passwords that are not
  saved. `docker compose down -v` removes them.
- A second run on the same database fails at once: the admin script refuses to create a
  second admin, and the test never changes an existing one. The tests that need no
  account still run. Run `docker compose down -v`, then `docker compose up -d --wait`.
- The rate limit applies: 5 failed attempts per 15 minutes per client address and endpoint.
  One run uses 4 on login, 2 on registration and 1 on the reset check. If you have tried
  wrong details by hand shortly before, the run can get HTTP 429; the counts are in the
  database, so `down -v` clears them.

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
(default 0), `LOG_LEVEL` (default `info`), `INVITATION_BASE_URL` (default `https://localhost:3443`:
the base address of the room invitation links, an http or https address with a host and no path;
see "HTTPS for phone testing (LAN)"). The frontend takes one build argument,
`VITE_API_BASE_URL` (empty = same origin); it is baked into the bundle, so the page is
rebuilt per environment. See `.env.example`.
