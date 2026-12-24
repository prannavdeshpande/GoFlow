# `internal/tasks/`

[`tasks.go`](tasks.go) defines the Asynq task identifier `email:batch`, the JSON payload (`job_id`, `csv_path`, and `webhook_url`), and `NewEmailBatchTask`, which serializes a payload into an `asynq.Task`.

```mermaid
flowchart LR
    API[API] -->|job ID, CSV path, webhook URL| Builder[NewEmailBatchTask]
    Builder -->|email:batch + JSON payload| Redis[(Asynq / Redis)]
    Redis -->|task payload| Worker[Worker handler]
    Worker -->|load recipients by job ID| DB[(PostgreSQL)]
```

The API enqueues this task after persisting a job. The worker registers a handler for the same task type. The worker reads recipient records from PostgreSQL; the CSV path is retained in the payload and job record.
