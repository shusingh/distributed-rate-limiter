# Distributed Rate Limiter

A distributed rate limiter using Redis sorted sets with an atomic Lua-based sliding window algorithm. Designed to be used as either a standalone check service or as HTTP middleware.

## Architecture

- **Sliding Window Counter** — Uses Redis Sorted Sets (`ZADD`/`ZREMRANGEBYSCORE`/`ZCARD`) in a single atomic Lua script
- **Fail-Open** — On any Redis error (timeout, connection lost), requests are allowed through
- **50ms Timeout** — Redis calls have a hard 50ms deadline to prevent latency spikes

## Prerequisites

- Go 1.22+
- Docker & Docker Compose (for Redis)

## Quick Start

```bash
# Start Redis
docker-compose up -d

# Run the server
cp .env.example .env
go run ./cmd/server

# Check rate limit
curl -X POST localhost:8081/ratelimit/check \
  -H "Content-Type: application/json" \
  -d '{"client_id":"user-123"}'
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | (empty) | Redis password |
| `REDIS_DB` | `0` | Redis database number |
| `RATE_LIMIT_WINDOW_MS` | `60000` | Sliding window size in ms |
| `RATE_LIMIT_MAX_REQUESTS` | `20` | Max requests per window |
| `SERVER_PORT` | `8081` | HTTP server port |

## API

### POST /ratelimit/check

Request:
```json
{"client_id": "user-123"}
```

Response (200 OK):
```json
{"allowed": true, "remaining": 19, "retry_after_ms": 0, "reset_at": 1706745660000}
```

Response (429 Too Many Requests):
```json
{"allowed": false, "remaining": 0, "retry_after_ms": 45231, "reset_at": 1706745660000}
```

### GET /health

Response: `{"status":"ok"}`

## Middleware Usage

```go
rl := limiter.New(redisClient, 60000, 20)
wrapped := middleware.RateLimit(rl)(yourHandler)
http.ListenAndServe(":8080", wrapped)
```

## Testing

```bash
docker-compose up -d
go test ./... -v
```
