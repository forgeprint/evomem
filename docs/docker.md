# Running evomem continuously

Three containers: PostgreSQL, the server, and the web app. `compose.yaml` is
at the root of the repository.

```bash
cp .env.example .env
```

Fill in three values. The rest have working defaults.

| | |
| - | - |
| `POSTGRES_PASSWORD` | any long random string |
| `EVOMEM_API_TOKEN` | what the web app and the phone put in their settings |
| `EVOMEM_SECRET_KEY` | **exactly 32 bytes**; what seals the API tokens and model keys the panel stores |

A way to generate the first two, and a key of the right length:

```bash
openssl rand -base64 24
openssl rand -hex 16
```

Then:

```bash
docker compose up -d
```

- the web app on <http://localhost:8080>
- the server on <http://localhost:8787>
- PostgreSQL on `127.0.0.1:5432`

All three are published on loopback. Nothing here is reachable from the
network until you change that deliberately, and `evomem serve` offers no TLS
(ADR-0010) — put a tunnel or a reverse proxy in front of it if it has to be.

In the web app's settings, the server URL is `http://localhost:8787` and the
token is `EVOMEM_API_TOKEN`.

Better, once it is running: make the app its own token, so losing a device
costs that device rather than everything (ADR-0030).

```bash
docker compose exec server evomem tokens -add browser
```

The secret is printed once — the server keeps only a hash. The panel's
**Devices** screen does the same thing, and is where you revoke one.

## What runs where

**The server keeps its memory in PostgreSQL** (ADR-0028). Notes, search,
clusters, the sealed connections and the tombstones all live there; the
server's volume holds only the recordings, which are files a note stands for
rather than rows.

The phone keeps SQLite so it works with no network, and pressing sync on the
phone pushes what it holds up to the server.

`EVOMEM_STORE_DSN` is where the notes live. It is **not**
`EVOMEM_POSTGRES_DSN`, which means the mirror `evomem sync` pushes to — a
different database in a different role. Compose sets the first and not the
second.

**`EVOMEM_SECRET_KEY` is worth keeping.** Losing it does not lose the notes,
but every API token and model key entered in the panel becomes unreadable and
has to be entered again.

## Pointing Claude at the same memory

This is the one that bites silently. `evomem mcp` opens a store the same way
every other command does: a PostgreSQL DSN if one is set, otherwise the
SQLite file at `~/.evomem/evomem.db`. So an MCP server configured with no
environment reads the laptop's file while the server writes to PostgreSQL —
two memories, and the agent sees the empty one, which looks exactly like
somebody who has not written anything.

Give the MCP server the same DSN:

```json
"evomem": {
  "type": "stdio",
  "command": "/path/to/evomem",
  "args": ["mcp"],
  "env": {
    "EVOMEM_STORE_DSN": "postgres://evomem:PASSWORD@127.0.0.1:5432/evomem?sslmode=disable"
  }
}
```

The password is the one in `.env`, and 5432 is where compose publishes the
database on loopback.

`evomem mcp` and `evomem serve` both print which store they opened — without
the password — so this is visible rather than guessed at:

```
store: postgres://127.0.0.1:5432/evomem
```

## Things to know

```bash
docker compose logs -f server                  # what it is serving, and what failed
docker compose exec server evomem tokens       # which devices can get in
docker compose exec server evomem search -query x
docker compose exec db psql -U evomem evomem
docker compose down                # stop; the volumes stay
docker compose down -v             # stop and delete the data
```

`docker compose down -v` deletes the notes. There is no undo: a compose
volume is where the data is, not a copy of it. Take a backup first.

## Backing up and restoring

Two things hold your data: the notes, in PostgreSQL, and the recordings, in
the server's `/data` volume. A backup is both.

```sh
day=$(date +%F)
docker compose exec -T db pg_dump -U evomem -d evomem -Fc > evomem-$day.dump
docker compose cp server:/data ./evomem-recordings-$day
```

`-Fc` is PostgreSQL's custom format: compressed, and what `pg_restore`
reads. `pg_dump` runs inside the `db` container, so its version is the
server's. If you changed `POSTGRES_USER` or `POSTGRES_DB` in `.env`, use
those names instead of `evomem`.

To restore, stop the server so nothing writes while the notes are replaced,
then put both back:

```sh
docker compose stop server
docker compose exec -T db pg_restore -U evomem -d evomem --clean --if-exists --no-owner < evomem-2026-12-12.dump
docker compose cp ./evomem-recordings-2026-12-12/. server:/data
docker compose start server
```

`--clean --if-exists` drops what the dump is about to recreate, so the
restore works over an existing store and over an empty one alike.
`--no-owner` keeps the restored tables owned by whoever restores them.

Tried on 2026-12-12 against a throwaway `postgres:17-alpine` holding an
evomem store: a note added after the dump was gone after the restore, a
restore into an empty database gave back every note, and word and part-of-a-
word search both worked afterwards. The recordings step was not exercised.
Tried means once, by hand: take a backup and restore it somewhere harmless
before you need it.

## The web image takes a while the first time

It downloads the Flutter SDK — checked against the sha256 Google publishes in
its release metadata — and builds the app. Google ships the Linux SDK for
**x64 only**, so on an arm64 machine that stage runs emulated and is slow.
Only that stage: the image that actually runs is nginx, and it is native. The
layer caches, so this is a once-per-SDK-bump cost.
