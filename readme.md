# URL Shortener

An **event-driven** URL shortening platform built in Go, split into independent services that collaborate over a shared PostgreSQL database and a message broker:

- **`url-service`** — public HTTP/REST API: user auth, link CRUD, resolve + caching, and per-user click reporting.
- **`analytics-service`** — background consumer that ingests click events from RabbitMQ and persists them for analytics.
- **`shortcode-pool-service`** — background worker that pre-generates short codes and sweeps expired/cooldown codes.

`url-service` and `analytics-service` communicate **only** through RabbitMQ. The pool worker and sweeper have no HTTP surface and interact only with PostgreSQL.

---

## Table of Contents

- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Services](#services)
- [Event-Driven Flow](#event-driven-flow)
- [Resilience & Degradation](#resilience--degradation)
- [Database Schema](#database-schema)
- [Repository Layout](#repository-layout)
- [Layering & Code Style](#layering--code-style)
- [API Reference](#api-reference)
- [Configuration](#configuration)
- [How to Run](#how-to-run)
- [Performance](#performance)
- [Local Development & Testing](#local-development--testing)
- [Documentation](#documentation)
- [Known Gaps & Roadmap](#known-gaps--roadmap)

---

## Architecture

[![Architecture diagram](https://gitdiagram.com/diagram-badge.svg)](https://gitdiagram.com/brillianttreasure1/url-shortener-system?utm_source=readme&utm_medium=badge)

```text
URL SHORTENER — DATA FLOW

  Client
    │  HTTP :8080
    ▼
  url-service
    ├─ POST /users/register  |  POST /users/login          → JWT auth
    ├─ POST /links  |  GET /links  |  PATCH /links/:code   → PostgreSQL
    ├─ GET /:short_code   (cache: Redis → fallback DB)     → 302 redirect
    │     └── publish "link.clicked"  →  RabbitMQ
    │            exchange: link.events (topic)   queue: link.clicks (durable)
    │                                                │
    │                                                ▼
    └─ GET /reports/overview  →  PostgreSQL  ◀── analytics-service (consumer)
              ▲                                         │
              │                                         ▼
  shortcode-pool-service                           click_events table
    ├─ generate (one-off) → INSERT short_code_pool
    └─ sweep (interval)   → expire links / cooldown / release codes
```

**Traffic flow at a glance**

1. A user registers/logs in; every protected route requires a JWT (`Authorization: Bearer <token>`).
2. Creating a link atomically claims a pre-generated code from `short_code_pool` and persists the link assignment.
3. Resolving `GET /:short_code` checks the Redis cache first (fallback: DB), then 302-redirects and **publishes a `link.clicked` event** (including `link_id`).
4. The analytics consumer declares the same topic exchange + queue, ingests the event, and upserts it into `click_events` (idempotent via event id).
5. `GET /reports/overview` returns total/active links and total clicks in **one** aggregated SQL query — the report reads `click_events` directly because both services share the database.
6. The pool sweeper expires timed-out links, moves codes to cooldown, and releases them back to `available` only when no active assignment exists.

---

## Tech Stack

| Concern                | Choice                                   | Where                                  |
|------------------------|------------------------------------------|----------------------------------------|
| Language               | Go 1.25 (separate modules per service)   | `url-service/go.mod`, `analytics-service/go.mod` |
| HTTP framework         | Gin                                  | `url-service/controller/**`            |
| Auth                   | JWT (HS256) + bcrypt                | `url-service/middleware`, `application/user` |
| Database driver        | pgx v5 (via `database/sql`)         | `*/config/db.go`                       |
| Cache                  | Redis 7 (go-redis v9)               | `url-service/repository/cache`         |
| Message broker         | RabbitMQ 3 (amqp091-go) **topic exchange** | `*/message-queue`                      |
| DB migrations          | Idempotent DDL at startup (no tool)  | `*/database/migrate.go`                |
| Observability          | OpenTelemetry SDK (OTLP/HTTP) → Jaeger | `url-service/config/telemetry.go`, `performance/` |
| Load balancing         | Nginx 1.27 (upstream keepalive)  | `performance/gateway/nginx.conf`       |
| Load testing           | k6 (constant-arrival-rate)       | `performance/resolve`                  |

---

## Services

### `url-service` (port 8080)

Public REST API. Owns `users`/`links` schema and migrations (including `short_code_pool`), and serves the click-report endpoint.

- **Auth:** registration (bcrypt-hashed passwords, unique email) and login (24h JWT).
- **Link management:** create (atomic claim from `short_code_pool`), paginated list, disable (invalidates cache and moves code to cooldown).
- **Resolve:** Redis-first lookup, DB fallback, availability check (active + not expired), then **publish a click event** with `link_id`.
- **Report:** one query aggregating total links, active links, and total clicks per user.

### `analytics-service` (no public port)

Single-responsibility worker that consumes `link.clicked` events and persists them.

- Declares the topic exchange and durable queue idempotently at startup.
- Validates payloads into the `ClickEvent` entity; writes with **idempotent dedupe** (`ON CONFLICT (event_id) DO NOTHING`).
- Stores `link_id` (nullable for backward compatibility with older payloads).
- Graceful shutdown on `SIGINT`/`SIGTERM` via `signal.NotifyContext`.

### `shortcode-pool-service` (no public port)

Standalone worker for short-code pool management (separate Go module).

- **`generate` (one-off):** generates fixed-length Base62 codes with `crypto/rand` and inserts them in batches (`ON CONFLICT (code) DO NOTHING`).
- **`sweep` (long-running):** expires active links past `expires_at`, moves their codes to cooldown, and releases cooldown codes after the configured delay only when no active assignment exists.
- Exits after generate; sweep runs once on startup, then on an interval and stops cleanly on `SIGINT`/`SIGTERM`.

---

## Event-Driven Flow

|                 | Detail                                              |
|-----------------|-----------------------------------------------------|
| Exchange        | `link.events` (topic, durable)                     |
| Routing key     | `link.clicked`                                      |
| Queue           | `link.clicks` (durable)                            |
| Message model   | `link_clicked_event` DTO — `event_id`, `link_id` (nullable), `user_id`, `short_code`, `original_url`, `clicked_at` |
| Concurrency     | Single consumer goroutine at startup               |
| Delivery        | `DeliveryMode: Persistent`, 1s publish timeout     |

**Handler contract (`MessageHandler func(payload []byte) error`)**

- Valid JSON + valid entity → insert (duplicate `event_id` is a no-op) → **ACK**.
- Invalid payload/entity → wrapped as `ErrInvalidPayload` → logged as "dropping invalid click event" → **ACK** (poison message skipped).
- Any other error (DB/repo failure) → propagates → **NACK with requeue**.

The consumer safely exits when the parent context is cancelled; `ErrQueueUnavailable` (no RabbitMQ connection) disables consumption gracefully rather than crashing.

---

## Resilience & Degradation

Everything is environment-driven and **degrades instead of failing fast** when a dependency is unavailable.

- **Database connection** — required. Startup fails if PostgreSQL is unreachable; migrations run before any request is served.
- **Redis** — optional. A ping failure logs `warn: redis unavailable, continuing without cache` and sets the client to `nil`; the resolve use case transparently falls back to the DB.
- **RabbitMQ** — optional with a bounded retry: 5s dial timeout, up to **15 attempts × 3s delay (~45s window)**, then degrades to `nil` (publisher stays usable, publishes return `ErrQueueUnavailable`; the consumer disables itself). There is **no runtime auto-reconnect** — this is a deliberate scope decision (see Roadmap).
- **Startup ordering (Docker Compose)** — both services wait on the `rabbitmq` **healthcheck** (`</dev/tcp` + `rabbitmq-diagnostics ping`, `start_period: 45s`) so the compose-managed boot-race is avoided.
- **Publish failures during resolve** are non-blocking: the redirect still succeeds, the event is dropped (loss is acceptable per design).
- **Redis circuit breaker** — a failed cache operation trips a **30-second cooldown** (`redisReconnectCooldown`) that short-circuits further cache calls before auto re-enabling, preventing retry storms against a down cache.
- **Resolve request coalescing** — in-process `singleflight` on cache miss (including Redis down / breaker open). Fast-path cache hits stay outside the flight. For one hot `short_code` on one instance, concurrent resolvers share **one** DB lookup and **one** Redis `SET`; each request still publishes its own `link.clicked` event. Across `N` replicas the cluster bound is `≤ N` queries, not `N×Q`. Negative lookups are **not** cached; a transient DB error is shared with the waiting batch.
- **Database pool** — bounded (max-open 20 / max-idle 10 / lifetime 2m / idle 1m) so load queues in the app rather than saturating PostgreSQL; pool stats (`Open/InUse/Idle/WaitCount`) are logged periodically.
- **Low-overhead logging** — only responses with status ≥ 400 are logged, keeping logging cost negligible under load.

---

## Database Schema

```text
DATABASE SCHEMA (PostgreSQL 16 — shared DB "test_api")

users (1) ────── owns ──────▶ (0..N) links ────── counted by ──────▶ click_events
                                  ▲                                      │
                                  │  (no FK — deliberately decoupled)    │

users
  id            serial       PK
  username      varchar(255)
  email         varchar(255) UK
  phonenumber   varchar(20)
  password      varchar(255)   -- bcrypt hash
  created_at    timestamptz    -- DEFAULT NOW()

links
  id            serial       PK
  user_id       integer      FK → users (ON DELETE CASCADE)
  original_url  text
  short_code    varchar(64)  UK   -- base-62 code
  created_at    timestamptz  DEFAULT NOW()
  expires_at    timestamptz  nullable
  is_active     boolean      DEFAULT true
  disabled_at   timestamptz  nullable

  INDEX idx_links_user_id (user_id)
  PARTIAL UNIQUE idx_links_short_code_active_unique (short_code) WHERE is_active = true

short_code_pool
  code          varchar(64)  PK
  status        varchar(16)        -- available | assigned | cooldown
  generated_at  timestamptz  DEFAULT NOW()
  assigned_at   timestamptz  nullable
  released_at   timestamptz  nullable

  PARTIAL INDEX idx_short_code_pool_available (code) WHERE status = 'available'

click_events            -- written by analytics-service consumer
  event_id      varchar(36)  PK        -- idempotent dedupe
  link_id       integer      nullable  -- assignment identity (nullable for backward compat)
  user_id       integer               -- no FK
  short_code    varchar(64)
  original_url  text
  clicked_at    timestamptz
  consumed_at   timestamptz  DEFAULT NOW()

  INDEX idx_click_events_link_id (link_id)
  INDEX idx_click_events_user_id (user_id)
  INDEX idx_click_events_short_code (short_code)

link_code_seq -- legacy sequence kept in schema
```

Additional objects / notes:

- `short_code_pool` stores pre-generated codes. `url-service` claims one atomically on create; the sweeper moves codes through `assigned -> cooldown -> available`.
- `links.short_code` remains unique only among active rows (`idx_links_short_code_active_unique`), so the same code can be reused for a future assignment after cooldown/release.
- `click_events` — **no FK** (deliberately decoupled from transactional core). `link_id` identifies the link assignment; it is nullable to accept older payloads.
- `link_code_seq` exists as a legacy object from the previous generation approach; the current create path uses `short_code_pool`.

| Metric                                    | Query shape (per user)                                                      |
|-------------------------------------------|-----------------------------------------------------------------------------|
| Total links                               | `COUNT(*)` over `links` filtered by `user_id`                               |
| Active links                              | `COUNT(*)` where `is_active = true AND (expires_at IS NULL OR expires_at > NOW())` |
| Total clicks                              | `COUNT(*)` over `click_events` filtered by `user_id`                        |

All three aggregates are computed in **a single `SELECT`** with scalar subqueries — one round trip, one consistent snapshot.

---

## Repository Layout

```
.
├── deployment/
│   └── docker-compose.yml        # Postgres + Redis + RabbitMQ + url/analytics + pool worker/sweeper
├── performance/                  # isolated load-testing stack (compose project: url-shortener-perf)
│   ├── docker-compose.yml        # 3× url-service + Nginx gateway + Jaeger + k6 + pool services, resource-capped
│   ├── gateway/nginx.conf        # load balancer: upstream replicas, keepalive, access_log off
│   ├── resolve/                  # k6 resolve load test + performance articles (doc/)
│   └── test_contract.md          # version under test + per-service resource table
├── url-service/                  # module: url-shortener
│   ├── main.go                   # wiring, routes, graceful shutdown
│   ├── Dockerfile
│   ├── application/              # use cases (business rules, no I/O deps exposed)
│   │   ├── link/                 # create / resolve / list / disable + click-event publish
│   │   ├── report/               # per-user overview aggregation (+ dto/)
│   │   └── user/                 # register / login (+ dto/)
│   ├── config/                   # env-driven DB / Redis / RabbitMQ / JWT / cache TTL
│   ├── container/                # manual DI: construct repositories→usecases→controllers
│   ├── controller/               # Gin handlers (request binding, status codes)
│   ├── database/                 # idempotent migrations
│   ├── doc/                      # design notes
│   ├── entities/                 # JSON-free domain objects (unexported fields)
│   ├── message-queue/            # RabbitMQ publisher + interface
│   ├── middleware/               # JWT auth middleware
│   ├── repository/               # cache/ (Redis), link/, report/, user/ (Postgres)
│   └── service/                  # legacy shortcode-generator (kept; create path uses pool)
├── analytics-service/            # module: analytics-service
│   ├── main.go                   # consumer runner + handler wiring + graceful shutdown
│   ├── Dockerfile
│   ├── application/click/        # ConsumeClickEvent use case (+ dto/)
│   ├── config/                   # DB + RabbitMQ (same retry policy)
│   ├── container/                # manual DI
│   ├── database/                 # click_events migration
│   ├── entities/                 # ClickEvent domain object
│   ├── message-queue/            # RabbitMQ consumer + interfaces & constants
│   └── repository/click-event/   # idempotent Postgres writer
└── shortcode-pool-service/       # module: shortcode-pool-service
    ├── main.go                   # generate/sweep worker entrypoint
    ├── Dockerfile
    ├── config/                   # DB + pool mode/size/interval/cooldown config
    ├── database/                 # DB connection
    ├── application/              # generate/sweep use cases
    ├── repository/               # pool SQL operations
    ├── service/                  # Base62 random code generator
    └── README.md                 # service-specific docs
```

---

## Layering & Code Style

The codebase follows a strict **onion-ish / clean-architecture-lite** layering. Dependencies point downward, never across siblings.

**Dependency rule**

```
Controller → Use Case → (Repo Interface) → Repository Impl → SQL/Redis
                          ↘  Service / Message Queue
```

Key conventions a reviewer will notice (and should preserve):

- **Entities are JSON-free.** They expose `unexported` fields with getters and validating constructors (e.g. `entities.NewLink`, `NewClickEvent`). No `json`/`db` tags on the domain — every violation is rejected by design.
- **DTOs and entities are separated.** Requests bind into inline anonymous structs at the controller; responses and cross-service messages use DTO packages (`application/*/dto`).
- **Interfaces live at the consuming side.** `application/link.ShortCodeGenerator`, `messagequeue.Rabbitmq` / `messagequeue.Consumer`, `repository/*` interfaces — each dependency is defined where it is used, which keeps tests cheap (hand-rolled mocks, no mock frameworks).
- **Manual DI in `container/`.** Each service composes its own object graph (`*Container` per bounded context + a root `Container`), making construction explicit and unit-testing trivial.
- **Repository implementations** return domain entities directly, use `RETURNING` clauses, handle `sql.ErrNoRows` explicitly, and are runtime-checked with `var _ Interface = (*Impl)(nil)`.
- **Zero-comment policy.** Code is self-documenting; doc-level intent lives in `url-service/doc/`.
- **Module discipline.** The two services are **independent Go modules** (no cross-module `replace`/imports); sharing only happens at the messaging/SQL level.

---

## API Reference

Base URL: `http://localhost:8080`

| Method | Path                     | Auth        | Description                                   | Success |
|--------|--------------------------|-------------|-----------------------------------------------|---------|
| POST   | `/users/register`        | —           | Register a user (`username`, `email`, `phonenumber`, `password`) | `201` |
| POST   | `/users/login`           | —           | Login, returns JWT                            | `200`  |
| GET    | `/:short_code`           | —           | Resolve link → `302 Location: original_url`   | `302`  |
| POST   | `/links`                 | Bearer      | Create short link (`original_url`)            | `201`  |
| GET    | `/links`                 | Bearer      | List links, `?offset=&limit=` (defaults `0,15`) | `200` |
| PATCH  | `/links/:short_code`     | Bearer      | Disable a link                                | `200`  |
| GET    | `/reports/overview`      | Bearer      | `{total_links, active_links, total_clicks}`   | `200`  |
| GET    | `/ping`                  | Bearer      | Auth probe (`user_id` echo)                   | `200`  |

**Sample contract — report overview**

```http
GET /reports/overview
Authorization: Bearer <jwt>

200
{"total_links": 3, "active_links": 2, "total_clicks": 10}
```

`user_id` is always sourced from the verified JWT claim (set by `middleware/auth.go`), never from the body or query — so reports are scoped to the authenticated caller.

---

## Configuration

All settings come from environment variables, with sane local defaults.

| Service          | Variable        | Default             | Notes                          |
|------------------|-----------------|---------------------|--------------------------------|
| url-service      | `JWT_SECRET`    | `your-secret-key`   | **must change in production**  |
| url-service / analytics-service / shortcode-pool-service | `PGUSER/PGPASSWORD/PGHOST/PGPORT/PGDATABASE` | `postgres/postgres/localhost/5432/test_api` | PostgreSQL connection |
| url-service      | `REDISHOST/REDISPORT/REDISPASSWORD` | `localhost/6379/redis` | optional cache |
| url-service / analytics-service | `RABBITMQUSER/RABBITMQPASSWORD/RABBITMQHOST/RABBITMQPORT/RABBITMQVHOST` | `guest/guest/localhost/5672/` | retry 15×3s |
| url-service      | `CACHETTL`      | `3600` (seconds)    | resolve-cache TTL              |
| url-service      | `OTEL_OTLP_ENDPOINT` | `http://localhost:4318/v1/traces` | OTLP/HTTP trace export (optional) |
| url-service      | `OTEL_SERVICE_NAME`  | `url-service`       | `service.name` trace resource  |
| shortcode-pool-service | `POOL_MODE` / `-mode` | `generate` | `generate` or `sweep` |
| shortcode-pool-service | `POOL_GENERATE_COUNT` / `-count` | `1000000` | codes to generate per run |
| shortcode-pool-service | `POOL_CODE_LENGTH` / `-length` | `6` | fixed short-code length |
| shortcode-pool-service | `POOL_BATCH_SIZE` / `-batch` | `10000` | insert batch size |
| shortcode-pool-service | `POOL_SWEEP_INTERVAL` / `-interval` | `5m` | sweep interval |
| shortcode-pool-service | `POOL_RELEASE_COOLDOWN` / `-cooldown` | `168h` | cooldown before reuse |

---

## How to Run

### Docker Compose (recommended)

```bash
cd deployment
docker compose up -d --build
```

Containers orchestrated:

| Container                    | Image              | Port(s)                              |
|------------------------------|--------------------|--------------------------------------|
| `postgres` (url-shortener-db)| `postgres:16`      | `5432`                               |
| `redis`                      | `redis:7-alpine`   | `6379`                               |
| `rabbitmq`                   | `rabbitmq:3-management` | `5672` (AMQP), `15672` (Management UI) |
| `url-service`                | built from `url-service/Dockerfile` | `8080`               |
| `analytics-service`          | built from `analytics-service/Dockerfile` | — (no exposed port) |
| `pool-worker`                | built from `shortcode-pool-service/Dockerfile` | — (one-off, exits) |
| `shortcode-sweeper`          | built from `shortcode-pool-service/Dockerfile` | — (long-running) |

Compose creds: Postgres `postgres/postgres` (DB `test_api`), Redis password `redis`, RabbitMQ `rabbitmq/rabbitmq` (management UI at `http://localhost:15672`).

> **Why the RabbitMQ healthcheck matters:** both services bind to RabbitMQ at startup. If `depends_on` only waited for container start, they could dial before the broker exposes its AMQP listener, hit the ~15-attempt retry window, and permanently degrade. The healthcheck (`</dev/tcp` probe + `rabbitmq-diagnostics ping`, `start_period: 45s`) guarantees a ready broker before either service resolves.

> **Pool bootstrap:** `pool-worker` runs once and generates short codes (`-count=1000000` by default). Create-link requests fail with `short code pool exhausted` until codes are available. To generate more codes manually:
> ```bash
> docker compose -f deployment/docker-compose.yml run --rm pool-worker
> ```

Services are built as **static binaries in scratch-like `alpine:3.21` images** via multi-stage Dockerfiles (`CGO_ENABLED=0`).

### Smoke test

```bash
export BASE=http://localhost:8080

# Ensure the one-off pool worker has finished generating codes.
# docker compose -f deployment/docker-compose.yml logs pool-worker

curl -s -X POST $BASE/users/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"demo","email":"demo@example.com","phonenumber":"09123456789","password":"secret123"}'

TOKEN=$(curl -s -X POST $BASE/users/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@example.com","password":"secret123"}' | jq -r .token)

CODE=$(curl -s -X POST $BASE/links -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://example.com"}' | jq -r .short_code)

curl -sI $BASE/$CODE          # expect: 302 Location: https://example.com
curl -s  $BASE/reports/overview -H "Authorization: Bearer $TOKEN"
# {"total_links":1,"active_links":1,"total_clicks":1}  (once the consumer persists the event)
```

If `POST /links` returns `short code pool exhausted`, wait for `pool-worker` to finish or run it manually.

---

## Performance

The services are load-tested in an **isolated, containerized stack** under `performance/`
(compose project `url-shortener-perf`), so benchmark runs never touch development data. The
current setup runs **three `url-service` replicas behind an Nginx load balancer**, with k6 as the
load generator and Jaeger for request tracing. The stack also includes `pool-worker` (one-off
code generation) and `shortcode-sweeper` (cooldown/release), because create-link depends on the
pre-generated pool.

```text
k6  →  Nginx gateway (:8081)  →  url-service ×3  →  PostgreSQL / Redis
                                         │
                                         └── OTLP traces → Jaeger (:16686)
```

### Latest baseline (v1.4.1)

With three replicas behind Nginx, the resolve endpoint sustained **10,000 RPS at a 0.00% error
rate**. Horizontal scaling moved the ceiling well beyond the single-instance baseline.

| RPS | P50 | P90 | P99 | Errors |
|---:|---:|---:|---:|---:|
| 7,000 | 865.57 µs | 1.22 ms | **46.88 ms** | 0.00% |
| 8,000 | 943.17 µs | 9.06 ms | 66.59 ms | 0.00% |
| 9,000 | 33.73 ms | 95.76 ms | 156.76 ms | 0.00% |
| 10,000 | 77.22 ms | 136.20 ms | 170.34 ms | 0.00% |

At 7,000 RPS the P99 latency dropped from **1.76 s** with a single instance (`001`) to
**46.88 ms** here (`002`). Latency starts climbing sharply around 9,000 RPS, so the next step is
probing beyond 10,000 RPS to locate the new ceiling.

### Running the load test

```bash
cd performance
docker compose up -d --build --scale url-service=3
docker compose run --rm k6
```

> Make sure `pool-worker` has completed before create-link load scenarios. The performance compose
> currently starts k6 independently, so for create-heavy tests run/gate generation first if needed.

Jaeger UI: <http://localhost:16686> · Through the load balancer: <http://localhost:8081>

### Further reading

The full methodology, resource contract, and results live in [`performance/`](performance/README.md):

- [`performance/test_contract.md`](performance/test_contract.md) — version under test and per-service resource limits
- [`performance/resolve/doc/001-resolve-performance-test.md`](performance/resolve/doc/001-resolve-performance-test.md) — single-instance baseline (1,000–7,000 RPS)
- [`performance/resolve/doc/002-resolve-performance-test.md`](performance/resolve/doc/002-resolve-performance-test.md) — horizontal scaling with Nginx (1,000–10,000 RPS)

New here? Start with these documents to understand how the numbers were produced and how to
reproduce them.

---

## Local Development & Testing

All modules target Go 1.25 locally; commands are run from each service directory.

```bash
cd url-service        # or analytics-service / shortcode-pool-service
GOTOOLCHAIN=go1.25.0 go build ./...
GOTOOLCHAIN=go1.25.0 go vet ./...
GOTOOLCHAIN=go1.25.0 go test ./...
```

- Use cases are unit-tested with **hand-rolled mocks** (no mockgen/stretchr): e.g. `mock_link_repo_test.go`, `mock_link_cache_test.go`, `mock_click_repo_test.go`, `mock_report_repo_test.go`.
- Covered today: create/resolve/list/disable link use cases, click-event consuming (valid/invalid/duplicate/repo-error), report overview, RabbitMQ publisher (nil-connection → `ErrQueueUnavailable`), and shortcode-pool generate/sweep use cases.

> `GOTOOLCHAIN=go1.25.0` pins against a cached toolchain when the default Go on the machine is older.

---

## Documentation

- [README](readme.md) — architecture, API reference, and project conventions (this document).
- [Shortcode pool service](shortcode-pool-service/README.md) — generate/sweep worker behavior and configuration.
- [Performance testing](performance/README.md) — reproducible load-testing setup and baselines.
  - [Test contract](performance/test_contract.md) — version under test + resource budget.
  - [001 — single-instance baseline](performance/resolve/doc/001-resolve-performance-test.md).
  - [002 — horizontal scaling with Nginx](performance/resolve/doc/002-resolve-performance-test.md).

If you are contributing to performance work, please read the test contract first — it defines the
fixed environment that makes results comparable across runs.

---

## Known Gaps & Roadmap

Deliberate scope decisions and the next things worth building:

1. **Observability** — request tracing is already in place (OpenTelemetry SDK → Jaeger; see
   [Performance](#performance)). Still missing: a Prometheus `/metrics` endpoint, structured
   logs, and consumer-lag visibility (RabbitMQ management API).
2. **RabbitMQ resilience** — startup retry only; no runtime auto-reconnect or publisher-confirms. Add connection monitoring + channel recovery for long-lived deploys.
3. **Secrets** — `JWT_SECRET` is a placeholder. Move to secrets injection (docker secrets / vault).
4. **Migrations** — current DDL is app-start idempotent; adopt a versioned migration tool (golang-migrate) for many environments.
5. **Dedupe persistence** — event id dedupe relies on the PK; would prefer an outbox pattern (transactional publish) for exactly-once windowed guarantees.
6. **Report pagination/rollups** — `reports/overview` is point-in-time; hourly/daily rollup tables become useful at volume.
7. **Resolve disable race** — a resolve leader may read an active link, a concurrent disable may persist inactivity and delete the cache key, then the leader may `SET` the stale active value until TTL. Coalescing does not change this; versioning or tombstones are out of scope.
8. **Cluster-wide coalesce** — flights are per process. Exactly one DB query for a key across all replicas would need a distributed lock, which is out of scope.
9. **Pool operations** — pool generation is manual/one-off by default (`pool-worker`), and create fails when the pool is exhausted. Add pool-size monitoring/alerts and an automated top-up strategy.
10. **Link-level analytics** — `link_id` is now propagated and stored in `click_events`, but reporting is still per-user aggregate. Add per-link/per-assignment analytics and backfill strategy for legacy rows where `link_id` is null.

---

## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Abolfazl Ganjtabesh

Contributions are welcome — see the repository's contributing flow. By submitting a pull request, you agree that your contributions are licensed under the same MIT terms.
