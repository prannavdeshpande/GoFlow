# `internal/worker/`

Implements the asynchronous email-processing service.

```mermaid
flowchart TD
    Redis[(Redis / Asynq)] --> Handler[handleEmailBatch]
    Handler --> Recipients[(PostgreSQL recipient rows)]
    Handler --> Claim{Claim pending job?}
    Claim -->|No| Ack[Acknowledge and skip]
    Claim -->|Yes| Loop[Process each unsent recipient]
    Loop --> Status[Update attempt and recipient status]
    Loop --> SMTP[Send email via SMTP]
    SMTP --> Loop
    Loop --> Final[Set job done or failed]
    Final --> Hook[Send completion webhook]
```

| File | Responsibility |
| --- | --- |
| [`processor.go`](processor.go) | Configures and runs the Asynq server, claims jobs, sends recipient messages, applies retries, and sends completion webhooks |
| [`worker.go`](worker.go) | Package declaration; processor implementation is currently in `processor.go` |
| [`processor_test.go`](processor_test.go) | Integration test ensuring non-pending jobs are acknowledged without sending or touching recipients |

`NewProcessorFromEnv` requires `SMTP_HOST`, accepts optional `SMTP_USERNAME`/`SMTP_PASSWORD`, defaults `SMTP_PORT` to `587`, defaults `SMTP_FROM` to the username, and uses `WORKER_COUNT` (default `5`) for Asynq concurrency. The worker loads saved recipient rows from PostgreSQL, atomically claims only pending jobs, skips rows already marked `sent`, and attempts each SMTP send up to three times with 1- and 2-second delays. It marks the job `failed` if any recipient fails; otherwise it marks it `done`. Email content is plain text built from the recipient row data.

Set `TEST_DATABASE_URL` to run the package's PostgreSQL integration test; otherwise it is skipped.
