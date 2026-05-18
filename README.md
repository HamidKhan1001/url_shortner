# Highly Available URL Shortener

This is a scalable, highly available (99% SLA target) URL Shortener built as a portfolio project demonstrating software engineering best practices. 

## Features
- **Clean Architecture**: Separation of concerns (Domain, UseCases, Repository, Delivery) making the codebase testable and maintainable.
- **High Availability**: Utilizes PostgreSQL for persistent storage and Redis for read caching to ensure fast lookups and high uptime.
- **Scalable ID Generation**: Uses a cryptographically secure random string generation algorithm (Base62) that handles massive scale while avoiding predictable patterns.
- **Dockerized**: Fully containerized with `docker-compose` for a seamless local development and deployment experience.

## Tech Stack
- **Language**: Go 1.23
- **Framework**: Gin (HTTP Web Framework)
- **Database**: PostgreSQL (via GORM)
- **Cache**: Redis
- **Infrastructure**: Docker & Docker Compose

## API Endpoints

### 1. Shorten URL
`POST /api/v1/shorten`

**Request:**
```json
{
    "url": "https://www.example.com/some/long/path"
}
```

**Response:**
```json
{
    "short_url": "http://localhost:8080/abC123x",
    "short_code": "abC123x",
    "long_url": "https://www.example.com/some/long/path"
}
```

### 2. Resolve URL
`GET /:shortCode`
- Redirects (302 Found) to the original long URL.
- Cached in Redis for blazing-fast redirects.

## How to Run Locally

### Prerequisites
- Docker and Docker Compose installed.

### Steps
1. Clone the repository:
   ```bash
   git clone https://github.com/HamidKhan1001/url_shortner.git
   cd url_shortner
   ```
2. Start the services:
   ```bash
   docker-compose up -d --build
   ```
3. The API will be available at `http://localhost:8080`.

## Testing
Run the unit and integration tests using Go:
```bash
go test ./... -v
```

## Architecture Design Decisions

This project follows principles from **"Clean Architecture"** (Robert C. Martin) and **"Designing Data-Intensive Applications"** (Martin Kleppmann):
1. **Caching Strategy**: The Repository layer transparently handles Redis caching. When a short code is resolved, we first check Redis. If there's a cache miss, we query PostgreSQL and populate the cache. This ensures >99% read availability even under high load.
2. **Shortening Algorithm**: We use a cryptographically secure 7-character Base62 string (yielding ~3.5 trillion combinations). This avoids the need for an external Snowflake ID generator for this scale while preventing ID guessing.
