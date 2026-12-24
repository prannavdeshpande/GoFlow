# `internal/webhook/`

[`webhook.go`](webhook.go) defines the JSON completion payload and `Send`, which posts it to the supplied URL with `Content-Type: application/json`. Non-2xx responses and request errors are returned to the caller.

```mermaid
sequenceDiagram
    participant W as Worker
    participant DB as PostgreSQL
    participant H as Configured webhook
    W->>DB: Update final job status
    W->>H: POST JSON completion payload
    H-->>W: HTTP response
    Note over W: Non-2xx or network errors are returned and logged
```

The worker invokes this after updating the overall job status. A failed webhook is logged by the worker; it does not cause the completed email task to be retried.
