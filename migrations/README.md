# `migrations/`

Contains ordered SQL schema migrations applied to PostgreSQL. They are plain SQL scripts; the application does not currently run migrations automatically.

```mermaid
erDiagram
    JOBS ||--o{ JOB_RECIPIENTS : contains
    JOBS {
        uuid id PK
        text status
        text webhook_url
        text csv_path
        int total_rows
        text error_msg
        timestamptz created_at
        timestamptz updated_at
    }
    JOB_RECIPIENTS {
        uuid id PK
        uuid job_id FK
        text email
        jsonb data
        text status
        int attempts
        text error_msg
        timestamptz created_at
        timestamptz updated_at
    }
```

| File | Schema |
| --- | --- |
| [`001_create_jobs.sql`](001_create_jobs.sql) | Creates `jobs`, including status constraint, webhook/file metadata, timestamps, and status/creation-time indexes |
| [`002_create_job_recipients.sql`](002_create_job_recipients.sql) | Creates `job_recipients`, related to jobs with cascading deletion, with JSONB row data, delivery state, attempts, and indexes |

Apply the files in numeric order before starting the API and worker. For the local Compose database, run from the repository root:

```sh
docker compose exec -T postgres psql -U emailworker -d emailworker < migrations/001_create_jobs.sql
docker compose exec -T postgres psql -U emailworker -d emailworker < migrations/002_create_job_recipients.sql
```
