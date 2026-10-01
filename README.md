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
- **Same URL, same code.** Shortening a URL that already exists returns its existing code.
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

Covered: use-case logic (dedupe, validation, retry on code collision, giving up after 5 collisions, propagating storage errors), HTTP handlers (status codes, redirects, no leaking of internal errors), and the code generator.

Not covered: the PostgreSQL and Redis repository layer. It needs real services and has no integration tests yet.

## Known limitations

- **No benchmarks.** I have not load-tested it, so I make no throughput or availability claims.
- **`long_url` is not indexed.** The "does this URL already exist" lookup is a table scan once the table grows. Indexing a hash of the URL is the fix, since long URLs can exceed index size limits.
- **Duplicate submissions can race.** Two concurrent requests for the same new URL can each create a code, because `long_url` has no unique constraint.
- **Cache keys contain the full long URL.** Very long URLs make large keys.
- **No expiry, deletion, auth, or rate limiting** on the API.
- **Schema via GORM `AutoMigrate`.** Fine for a demo, but production should use versioned migrations.
- **Base URL is derived from the request `Host`** and `X-Forwarded-Proto`, which is only safe behind a trusted proxy.
