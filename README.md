# Summer Screening Operations

Summer Screening Operations coordinates licensed international film releases for planners and reviewers. It is a production-style Go HTTP service with real SQLite persistence, versioned migrations, transactional release planning, approval state transitions, sessions, audit records, idempotency, and a recoverable worker.

## Runtime

`go 1.23` with `GOTOOLCHAIN=local`. Configuration uses `ADDR`, `DATABASE_URL`, `SESSION_TTL`, and `WORKER_INTERVAL`. The service exposes `/healthz`, `/readyz`, `/v1/auth/login`, `/v1/auth/logout`, `/v1/films`, `/v1/plans`, `/v1/plans/{id}/submit`, `/v1/plans/{id}/approve`, and `/v1/jobs`.

Two roles are seeded on first migration: `planner` can create plans and submit them; `reviewer` can approve or reject submitted plans. Passwords are stored as salted SHA-256 hashes for this self-contained baseline. Sessions are opaque, hashed in the database, expire, and are revoked on logout.

## Domain boundaries

Films are linked to territories and partner companies through release plans. A plan owns release windows and moves `draft -> submitted -> approved|rejected`; only reviewers may approve. Plan creation, windows, audit event and outbox job are committed in one transaction. A unique idempotency key makes retries safe, while `version` provides optimistic concurrency control. The worker claims pending jobs with a lease, retries transient failures, records permanent failures, and resumes after process restart.

## Verification

```text
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
```

The Docker image is built for both `linux/amd64` and `linux/arm64`; the default command serves the same health and readiness endpoints.
