# `internal/dbtest/`

[`dbtest.go`](dbtest.go) provides the shared PostgreSQL integration-test fixture used by database and worker tests. It skips tests when `TEST_DATABASE_URL` is unset. When enabled, it creates a uniquely named schema, configures a dedicated pool's `search_path`, applies sorted SQL migrations, then closes the pool and drops the schema through test cleanup.

```mermaid
flowchart LR
    Test[PostgreSQL integration test] --> Helper[dbtest.New]
    Helper -->|TEST_DATABASE_URL| PostgreSQL[(Test PostgreSQL)]
    Helper -->|create isolated schema| Schema[Temporary schema]
    Migrations[migrations/*.sql] -->|apply in order| Schema
    Test -->|cleanup| Drop[Close pool and drop schema]
```

The test helper deliberately uses `TEST_DATABASE_URL`, not the application's `DATABASE_URL`, to avoid running integration tests against the normal application database by accident.
