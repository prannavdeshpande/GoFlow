# `internal/`

Private application packages shared by the API and worker. The Go `internal` boundary prevents packages outside this module's parent tree from importing them.

```mermaid
flowchart TD
    API[api] --> DB[db]
    API --> Tasks[tasks]
    Worker[worker] --> DB
    Worker --> Tasks
    Worker --> Webhook[webhook]
    DBTests[dbtest] --> Migrations[(migrations)]
    Mailer[mailer placeholder]
```

| Package | Responsibility |
| --- | --- |
| [`api/`](api/README.md) | Authenticated HTTP endpoints, CSV parsing, and response types |
| [`db/`](db/README.md) | PostgreSQL models, queries, and transactions |
| [`dbtest/`](dbtest/README.md) | Isolated-schema PostgreSQL test helper |
| [`mailer/`](mailer/README.md) | Placeholder package; sending is currently implemented in `worker/` |
| [`tasks/`](tasks/README.md) | Asynq task definition and serialized payload |
| [`webhook/`](webhook/README.md) | Completion callback format and sender |
| [`worker/`](worker/README.md) | Queue consumption, per-recipient email, and job completion |
