# `internal/api/`

Implements the Gin HTTP API and owns the server wiring.

```mermaid
flowchart LR
    Routes[routes.go<br/>server and endpoints] --> Middleware[middleware.go<br/>JWT validation]
    Routes --> Handlers[handlers.go<br/>request processing]
    Handlers --> Types[types.go<br/>API structures]
    Handlers --> DB[internal/db]
    Handlers --> Tasks[internal/tasks]
    Client[HTTP client] --> Routes
```

| File | Responsibility |
| --- | --- |
| [`routes.go`](routes.go) | `Server`, dependency wiring, `/health`, and protected `/jobs` routes |
| [`middleware.go`](middleware.go) | Validates `Authorization: Bearer` HMAC JWTs and places claims in request context |
| [`handlers.go`](handlers.go) | Creates jobs from multipart CSV uploads, parses CSV rows, and gets/lists/cancels jobs |
| [`types.go`](types.go) | Request binding and JSON response envelopes |

`POST /jobs` validates a URL and CSV with a non-empty `email` column, stores the file under `uploads/`, persists the job and recipients transactionally, and enqueues an Asynq task. `GET /jobs` is paginated; `DELETE /jobs/:id` only cancels pending jobs. `/health` does not require a JWT. Token issuing is outside this package and is not provided by the repository.
