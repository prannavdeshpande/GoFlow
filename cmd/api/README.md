# `cmd/api/`

`main.go` is the HTTP API process entry point. It loads `.env` when present, opens the PostgreSQL pool, creates an Asynq client for Redis, reads `JWT_SECRET` and `PORT`, constructs `internal/api.Server`, and starts the server. Defaults are port `8080`, Redis at `localhost:6379`, and a development-only JWT secret fallback.

```mermaid
flowchart LR
    Env[Environment and optional .env] --> Main[main.go]
    Main --> DB[PostgreSQL pool]
    Main --> Queue[Asynq client / Redis]
    Main --> Server[internal/api.Server]
    Server --> HTTP[HTTP listener]
    Server --> DB
    Server --> Queue
```

The API requires `DATABASE_URL`, and its PostgreSQL and Redis services must be reachable. Start it from the repository root with `go run ./cmd/api`. Route behavior is documented in [`internal/api/`](../../internal/api/README.md).
