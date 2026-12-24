# `cmd/`

This directory contains Go executable entry points. Application behavior is implemented in the `internal/` packages; each `main` wires dependencies and starts one process.

```mermaid
flowchart LR
    APIEntry[cmd/api main] --> APIPkg[internal/api]
    APIEntry --> DBPkg[internal/db]
    WorkerEntry[cmd/worker main] --> WorkerPkg[internal/worker]
    WorkerEntry --> DBPkg
    APIPkg --> Services[(PostgreSQL and Redis)]
    WorkerPkg --> Services
```

| Path | Responsibility |
| --- | --- |
| [`api/main.go`](api/main.go) | Loads optional `.env`, connects PostgreSQL and Redis, chooses API settings, and starts the Gin server. |
| [`worker/main.go`](worker/main.go) | Loads optional `.env`, connects PostgreSQL, builds worker configuration, and runs the Asynq processor. |

Run from the repository root with `go run ./cmd/api` and `go run ./cmd/worker`. These are separate long-running processes.
