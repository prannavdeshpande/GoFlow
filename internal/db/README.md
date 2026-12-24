# `internal/db/`

Provides PostgreSQL connectivity and persistence operations using `pgxpool`. Schema definitions live in [`migrations/`](../../migrations/README.md).

```mermaid
flowchart LR
    Connect[db.go<br/>connection pool] --> PostgreSQL[(PostgreSQL)]
    JobOps[jobs.go<br/>job operations] --> Connect
    RecipientOps[job_rows.go<br/>recipient operations] --> Connect
    JobOps --> JobsTable[(jobs)]
    RecipientOps --> RecipientsTable[(job_recipients)]
    Tests[jobs_test.go] --> TestHelper[internal/dbtest]
```

| File | Responsibility |
| --- | --- |
| [`db.go`](db.go) | Creates and verifies a PostgreSQL connection pool from `DATABASE_URL` |
| [`jobs.go`](jobs.go) | Job model and create/read/list/status-update operations; atomically claims and cancels pending jobs |
| [`job_rows.go`](job_rows.go) | Recipient models, transactional job-plus-recipient creation, lookup, and per-recipient status updates |
| [`jobs_test.go`](jobs_test.go) | PostgreSQL integration tests for claim/cancel state changes and concurrency |

Job claim and cancellation are conditional updates on `status = 'pending'`, so they contend safely in PostgreSQL. Recipient rows store their CSV fields as JSONB. Integration tests use `internal/dbtest` and `TEST_DATABASE_URL`.
