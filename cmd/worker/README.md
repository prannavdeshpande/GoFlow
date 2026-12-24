# `cmd/worker/`

`main.go` starts the background worker process. It loads `.env` if present, connects to PostgreSQL, builds an `internal/worker.Processor` from environment configuration, and runs it until shutdown.

```mermaid
flowchart LR
    Env[Environment and optional .env] --> Main[main.go]
    Main --> DB[PostgreSQL pool]
    Main --> Processor[internal/worker.Processor]
    Processor --> Queue[Asynq server / Redis]
    Processor --> DB
    Processor --> SMTP[SMTP server]
```

The worker requires `DATABASE_URL` and `SMTP_HOST`; Redis defaults to `localhost:6379`. Start it independently from the repository root with `go run ./cmd/worker`. See [`internal/worker/`](../../internal/worker/README.md) for processing behavior and the complete SMTP settings.
