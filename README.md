# GoFlow

GoFlow is a small Go service for accepting CSV-based bulk email jobs, queuing them for background processing, tracking job and recipient status in PostgreSQL, and notifying a caller when a job finishes.

The repository contains two independently run processes:

- **API** (`cmd/api`): exposes an authenticated HTTP API, validates and stores uploaded CSV files, persists recipient rows, and enqueues work in Redis.
- **Worker** (`cmd/worker`): consumes queued tasks, sends email through SMTP, updates recipient/job status, and posts a completion webhook.

## Architecture

```mermaid
flowchart LR
    Caller[API client] -->|JWT-protected HTTP| API[GoFlow API<br/>Gin]
    API -->|CSV upload| Uploads[Local uploads/ directory]
    API -->|create job + recipients| DB[(PostgreSQL<br/>jobs + job_recipients)]
    API -->|enqueue email:batch| Redis[(Redis<br/>Asynq queue)]
    Worker[GoFlow worker<br/>Asynq processor] -->|consume task| Redis
    Worker -->|load recipients + update status| DB
    Worker -->|send messages| SMTP[SMTP server]
    Worker -->|completion POST| Hook[Caller webhook]
    Caller -->|GET /jobs, GET /jobs/:id| API
    Caller -->|DELETE /jobs/:id<br/>pending jobs only| API
```

### Job lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant P as PostgreSQL
    participant R as Redis / Asynq
    participant W as Worker
    participant S as SMTP
    participant H as Webhook

    C->>A: POST /jobs (webhook_url + CSV)
    A->>A: Validate URL and CSV email column/rows
    A->>P: Transaction: create job and recipient records
    A->>R: Enqueue email:batch(job ID)
    A-->>C: 201 Created (job_id, status)
    R->>W: Deliver email:batch task
    W->>P: Read recipient rows
    W->>P: Atomically claim pending job
    loop Each recipient not already sent
        W->>P: Set recipient processing / attempts
        W->>S: Send email (up to 3 attempts)
        W->>P: Set recipient sent or failed
    end
    W->>P: Set overall job done or failed
    opt Configured webhook URL
        W->>H: POST completion payload
    end
    C->>A: GET job status
    A->>P: Read job
    A-->>C: Job status and metadata
```

## API

All `/jobs` routes require `Authorization: Bearer <JWT>`. The middleware accepts HMAC-signed JWTs; this service does not provide an endpoint to issue tokens. `/health` is public.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/health` | Liveness response (`{"status":"ok"}`), no authentication |
| `POST` | `/jobs` | Create a job using multipart fields `webhook_url` and `csv_file` |
| `GET` | `/jobs` | List jobs; optional `page` (default `1`) and `limit` (default `20`, maximum `100`) |
| `GET` | `/jobs/:id` | Retrieve one job |
| `DELETE` | `/jobs/:id` | Cancel a job only while its status is `pending` |

The CSV must have a header row containing an `email` column (case-insensitive, surrounding whitespace ignored) and at least one data row. Each row is stored in PostgreSQL as recipient data. Emails are currently generated as plain text with the job ID, recipient address, and row data; there is no template engine.

Job statuses are `pending`, `processing`, `done`, `failed`, and `cancelled`. Recipient statuses are `pending`, `processing`, `sent`, and `failed`. Claiming and cancelling use conditional PostgreSQL updates so only one operation can win while a job is pending.

## Run locally

Requirements: Go 1.23+, Docker Compose, and an SMTP service/account for actual email delivery.

1. Start the development dependencies:

   ```sh
   docker compose up -d
   ```

   Compose starts PostgreSQL 16 and Redis 7 only; the Go API and worker run as separate processes.

2. Set up local configuration and apply the SQL migrations:

   ```sh
   cp .env.example .env
   docker compose exec -T postgres psql -U emailworker -d emailworker < migrations/001_create_jobs.sql
   docker compose exec -T postgres psql -U emailworker -d emailworker < migrations/002_create_job_recipients.sql
   ```

   Update `.env` with a long random `JWT_SECRET` and working SMTP values. The Compose database password and `.env.example` values are development examples, not production credentials.

3. In separate terminals, start the API and worker:

   ```sh
   go run ./cmd/api
   go run ./cmd/worker
   ```

The API listens on port `8080` by default. Supply an HMAC-signed JWT from your own issuer to call the protected endpoints.

## Configuration

| Variable | Used by | Default / requirement |
| --- | --- | --- |
| `DATABASE_URL` | API and worker | Required PostgreSQL connection URL |
| `REDIS_ADDR` | API and worker | Defaults to `localhost:6379` |
| `PORT` | API | Defaults to `8080` |
| `JWT_SECRET` | API | Required in production; currently falls back to an insecure development value if unset |
| `WORKER_COUNT` | Worker | Defaults to `5`; if set, must be a positive integer |
| `SMTP_HOST` | Worker | Required |
| `SMTP_PORT` | Worker | Defaults to `587` |
| `SMTP_USERNAME` | Worker | Optional; used for SMTP auth when credentials are configured |
| `SMTP_PASSWORD` | Worker | Optional; used for SMTP auth when credentials are configured |
| `SMTP_FROM` | Worker | Defaults to `SMTP_USERNAME`; one of these must be set |
| `TEST_DATABASE_URL` | Integration tests | Optional; PostgreSQL integration tests skip when unset |

Both entry points attempt to load `.env`; environment variables already present in the process are also used. The API saves an uploaded copy under `uploads/`, while recipient data is separately persisted in PostgreSQL and is what the worker processes. Upload retention and cleanup are not currently automated.

## Repository map

| Directory | Contents |
| --- | --- |
| [`cmd/`](cmd/README.md) | Executable entry points |
| [`internal/api/`](internal/api/README.md) | HTTP routes, handlers, JWT middleware, and API types |
| [`internal/db/`](internal/db/README.md) | PostgreSQL connection and job/recipient persistence |
| [`internal/dbtest/`](internal/dbtest/README.md) | Isolated PostgreSQL integration-test setup |
| [`internal/mailer/`](internal/mailer/README.md) | Reserved package; SMTP delivery currently lives in `internal/worker` |
| [`internal/tasks/`](internal/tasks/README.md) | Asynq task type and payload |
| [`internal/webhook/`](internal/webhook/README.md) | Completion webhook payload and HTTP sender |
| [`internal/worker/`](internal/worker/README.md) | Asynq worker, email delivery, retries, and tests |
| [`migrations/`](migrations/README.md) | SQL schema migrations |

Root-level Go module metadata is in `go.mod` and `go.sum`; local settings are illustrated by `.env.example` and excluded from version control by `.gitignore`. See the README in each directory for its file-by-file responsibilities.

## Tests

Run all packages with:

```sh
go test ./...
```

The PostgreSQL integration tests require `TEST_DATABASE_URL`. When configured, the test helper creates a uniquely named schema, applies the migrations, and drops the schema during cleanup. Without it, those integration tests are skipped.

## Current scope

- The Compose file provisions local PostgreSQL and Redis, not the application processes.
- The worker creates a simple plain-text email from each recipient row; `internal/mailer` is an unimplemented placeholder.
- JWT token issuance, upload lifecycle management, and webhook retries are not implemented here.
