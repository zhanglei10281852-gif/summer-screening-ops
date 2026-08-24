# Foundation specification freeze

| Area | Frozen baseline decision | Capacity / verification boundary |
|---|---|---|
| Business boundary | Coordinate licensed international-film release plans, territories, partners, release windows and reviewer approvals; no ticket sales, viewing history or media streaming | 10 independent runtime boundaries: film creation, film listing, plan creation, window validation, draft submission, approval, rejection, session login, session revocation/expiry, worker job recovery |
| Persistence | SQLite through `database/sql` and `modernc.org/sqlite`, WAL, foreign keys, busy timeout | Versioned migration `001_initial.sql`; 11 related tables including users, sessions, films, territories, partners, release_plans, release_windows, audit_events, outbox_jobs, idempotency_keys, schema_migrations |
| Transactions | Plan + windows + audit + outbox job are inserted in one transaction | Any insert failure rolls back all entities; tests assert no partial rows |
| State machine | `draft -> submitted -> approved|rejected`; illegal transitions return conflict | Planner submits own draft; reviewer alone approves/rejects; optimistic `version` update guards concurrent writes |
| Concurrency | SQLite WAL, bounded pool, transaction predicates, version column and unique constraints | Race suite passes; stale version is rejected without state mutation |
| Context | HTTP request context flows through service, repository and worker | Cancellation tests and graceful shutdown use propagated context |
| Worker | Outbox jobs are leased, retried with attempt count, permanently failed after three attempts, and expired leases are recoverable | Worker ticker, lease reset, retry and shutdown tests; restart reads durable pending jobs |
| Error propagation | Domain sentinel errors map to stable JSON codes and HTTP statuses; wrapped SQL errors retain cause | HTTP tests cover 400/401/403/404/409/500 paths; `go vet` clean |
| HTTP | JSON API with request IDs, security headers, health/readiness, pagination, auth bearer tokens | `/healthz` and `/readyz` return 200 in the default container; API handlers are role checked |
| Identity | Seeded planner and reviewer roles; salted password hash; opaque token hash in DB; logout revokes; expiry enforced | Login, wrong password, role denial, revocation and expiration tests |
| Docker | Multi-stage Go 1.23 image, real `cmd/server` path, embedded migrations and `/app/screening` entrypoint | `linux/amd64` and `linux/arm64` images built and inspected; amd64 container health/readiness checked |
| Tests | Unit, repository/migration, transactional, HTTP contract, race and worker recovery coverage | `go test`, `go test -race`, `go vet`, `go build` all exit 0; test source exceeds 1500 physical lines |
| Scale | `compact_10` frozen for this batch | >=2000 non-test production lines, >=20 production files, >=10 packages, >=1500 test lines; actual measure is recorded, no padding-only files |
| Forbidden topics | Excludes ticket commerce, viewing history, streaming, CLI-first utilities, generic CRUD demos and other listed prohibited themes | Product is a release-coordination back office with concrete film licensing workflow |
| Future authoring capacity | Each boundary above is independent and observable through service/database/HTTP or worker behavior | No Bug, task branch, private test, answer material or intake record is created in FOUNDATION |
