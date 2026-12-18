# shortcode-pool-service

Standalone worker/service for managing the short-code pool.

It is separate from `url-service` so batch/background work does not affect the hot create/resolve path.

## Responsibilities

- `generate`: generate fixed-length random short codes and store them in `short_code_pool`.
- `sweep`: periodically expire timed-out links, move their codes to cooldown, and release codes after cooldown.

Migrations are owned by `url-service`. This service uses the existing schema and does not run migrations.

## Generate behavior

- Generates codes with the Base62 alphabet (`0-9A-Za-z`) using `crypto/rand`.
- Code length is fixed (default `6`), which avoids the sequence-based length-growth issue.
- Inserts in batches:
  - `INSERT INTO short_code_pool (code, status) VALUES ... ON CONFLICT (code) DO NOTHING`
- Re-running is safe (idempotent): duplicate codes are skipped.
- Prints a summary log when finished.

## Sweep behavior

- Finds active links with `expires_at < NOW()`, sets `is_active = false`, and sets `disabled_at = COALESCE(disabled_at, expires_at)`.
- Moves affected codes to `cooldown` with `released_at = expires_at` (or keeps the existing `released_at`).
- Releases cooldown codes back to `available` only when:
  - `status = 'cooldown'`
  - `released_at <= NOW() - cooldown`
  - no active link currently uses that code (`NOT EXISTS` on `links`)
- `released_at` is not reset on release.
- Runs once on startup, then repeats every `-interval`.
- Exits cleanly on `SIGINT`/`SIGTERM`.

## Prerequisites

- PostgreSQL is reachable.
- `url-service` migrations have been applied (`short_code_pool` table exists).
- DB environment variables are configured.

## Configuration

DB environment variables (same style as other services):

| Variable | Default |
|---|---|
| `PGHOST` | `localhost` |
| `PGPORT` | `5432` |
| `PGUSER` | `postgres` |
| `PGPASSWORD` | `postgres` |
| `PGDATABASE` | `test_api` |
| `PGSSLMODE` | `disable` |

Flags / env:

| Flag | Env | Default | Description |
|---|---|---:|---|
| `-mode` | `POOL_MODE` | `generate` | `generate` or `sweep` |
| `-count` | `POOL_GENERATE_COUNT` | `1000000` | Number of codes to generate |
| `-length` | `POOL_CODE_LENGTH` | `6` | Short code length |
| `-batch` | `POOL_BATCH_SIZE` | `10000` | Insert batch size |
| `-interval` | `POOL_SWEEP_INTERVAL` | `5m` | Sweep interval |
| `-cooldown` | `POOL_RELEASE_COOLDOWN` | `168h` | Cooldown before a code can be reused |

## Run locally

Generate:

```bash
go run . -mode=generate -count=1000000 -length=6 -batch=10000
```

Sweep:

```bash
go run . -mode=sweep -interval=5m -cooldown=168h
```

## Run with Docker

### Generate (one-off)

```bash
docker compose -f deployment/docker-compose.yml run --rm pool-worker
```

`pool-worker` runs generation and exits.

### Sweep (long-running)

```bash
docker compose -f deployment/docker-compose.yml up -d shortcode-sweeper
```

`shortcode-sweeper` runs continuously with `-mode=sweep -interval=5m -cooldown=168h`.

## Notes

- If the pool is empty, `url-service` create-link requests fail with `short code pool exhausted`.
- `pool-worker` is one-off (`restart: "no"`). `shortcode-sweeper` is long-running (`restart: unless-stopped`).
