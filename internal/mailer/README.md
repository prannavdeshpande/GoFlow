# `internal/mailer/`

[`mailer.go`](mailer.go) currently contains only the `mailer` package declaration and a note reserving the package for SMTP logic. It has no implementation yet. SMTP message construction and delivery currently live in [`internal/worker/processor.go`](../worker/processor.go).

```mermaid
flowchart LR
    Mailer[internal/mailer<br/>placeholder; no sender yet] -. intended future responsibility .-> SMTP[SMTP delivery]
    Worker[internal/worker/processor.go<br/>current implementation] --> SMTP
```
