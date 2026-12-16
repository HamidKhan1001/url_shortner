# url_shortner

[![CI](https://github.com/HamidKhan1001/url_shortner/actions/workflows/ci.yml/badge.svg)](https://github.com/HamidKhan1001/url_shortner/actions/workflows/ci.yml)

A URL shortening service in Go. It exposes an HTTP API backed by PostgreSQL for storage and Redis as a read-through cache, and runs locally with Docker Compose.

## API

`POST /api/v1/shorten`

```json
{ "url": "https://www.example.com/some/long/path" }
```

Returns `201` with:

```json
{
  "short_url": "http://localhost:8080/abC123x",
  "short_code": "abC123x",
  "long_url": "https://www.example.com/some/long/path"
}
```

`GET /:shortCode` responds `302` with the original URL in `Location`, or `404` if the code is unknown. `GET /health` returns `{"status":"UP"}`. Invalid input returns `400`. Unexpected errors return a generic `500` and are logged server-side, not exposed to the client.

## Architecture

```
cmd/server        wiring, config, graceful shutdown
delivery/http     Gin handlers (request/response only)
usecase           business rules: validation, dedupe, short-code allocation
domain            entities, interfaces, sentinel errors
repository        PostgreSQL (GORM) + Redis cache
pkg/base62        random Base62 code generator
```

Dependencies point inward: handlers depend on use cases, use cases depend on repository interfaces, and only `main` knows the concrete types. That lets the use-case and handler tests run without a database.

## Design decisions

- **Random 7-character Base62 codes** from `crypto/rand`: 62^7, about 3.5 trillion codes, and codes are not guessable or sequential. The unique index is the source of truth. If an insert hits a duplicate, the use case retries with a new code, up to 5 attempts, then returns an error.
- **Read-through cache.** A resolve checks Redis, falls back to PostgreSQL on a miss, and then populates Redis with a 24 hour TTL. Redis errors fall back to the database, so a cache outage costs latency, not availability.
- **Same URL, same code, even under concurrency.** The table has a unique index on the SHA-256 of the long URL. If two requests shorten the same new URL at once, one insert wins, the other gets a unique violation, and the use case returns the winner's code. (An earlier version checked first and inserted second, and 50 concurrent callers could end up with two rows and two codes. The integration test reproduced it about 1 run in 30 before the fix.) The hash is indexed instead of the URL because long URLs can exceed PostgreSQL's index row size limit.
- **302, not 301.** Browsers do not cache a 302, so every visit reaches the server and a link's target can change.
- **Server hardening.** Read, write, and idle timeouts are set, and the server drains in-flight requests on SIGINT/SIGTERM.

## Running it

Requires Docker and Docker Compose.

```bash
git clone https://github.com/HamidKhan1001/url_shortner.git
cd url_shortner
docker compose up --build

curl -s -X POST localhost:8080/api/v1/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/a/long/path"}'
```

Without Docker, set `DATABASE_URL`, `REDIS_URL`, and `PORT` (defaults: local Postgres and Redis, port 8080).

## Tests

```bash
go vet ./...
go test -race ./...
```

Covered by unit tests: use-case logic (dedupe, validation, retry on code collision, giving up after 5 collisions, propagating storage errors), HTTP handlers (status codes, redirects, no leaking of internal errors), and the code generator.

Covered by integration tests against real PostgreSQL and Redis (skipped when `TEST_DATABASE_URL` is not set; CI runs them with service containers):

```bash
docker run -d --rm -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=urlshortener postgres:15-alpine
docker run -d --rm -p 6379:6379 redis:7-alpine
export TEST_DATABASE_URL="host=localhost user=postgres password=postgres dbname=urlshortener port=5432 sslmode=disable"
export TEST_REDIS_URL=localhost:6379
go test -race ./repository/
```

They check create and resolve, duplicate short codes, resolving while Redis is down (served from PostgreSQL), and 50 concurrent requests for the same URL producing exactly one row and one code. The tests use Redis database 15 and flush it, so do not point them at a Redis you care about.

## Benchmarks

`go test ./repository/ -run xxx -bench . -benchtime=3s -cpu 4`, Go 1.27, Intel i9-9980HK, PostgreSQL 15 and Redis 7 in Docker Desktop on macOS (so every call crosses the VM network and absolute times are higher than on a single host):

| Benchmark | Time per resolve |
|---|---:|
| Cache hit (Redis) | 0.24 ms |
| Cache miss (Redis delete, PostgreSQL read, Redis set) | 1.84 ms |

A hit is about 7.6x faster than a miss in this setup. This measures the repository layer only, with 4 parallel callers. It is not an end-to-end HTTP load test, so I make no requests-per-second claim.

## Known limitations

- **No HTTP-level load test.** The benchmarks above cover the repository layer only. I make no requests-per-second or availability claims.
- **Rows created before the hash column existed** have `NULL` there. Lookups fall back to matching `long_url` for them, but two such legacy rows for the same URL would not be merged.
- **Cache keys contain the full long URL.** Very long URLs make large keys.
- **No expiry, deletion, auth, or rate limiting** on the API.
- **Schema via GORM `AutoMigrate`.** Fine for a demo, but production should use versioned migrations.
- **Base URL is derived from the request `Host`** and `X-Forwarded-Proto`, which is only safe behind a trusted proxy.
