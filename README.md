# GZ Heritage

GZ Heritage is a production-oriented Go backend for operating a historic exhibition. It coordinates exhibition approvals, venue and display-case allocation, museum-to-museum loans, conservation checks, transport handoffs, incidents, returns, audit events, and durable notification delivery.

The public article that inspired the product theme is [广州建城2240年得名1800年专题展展出一级文物51件](https://www.chinanews.com/cul/2026/08-22/10682423.shtml). The product is intentionally a general exhibition operations system rather than a replica of the article.

## Run

```bash
cp .env.example .env
go run ./cmd/server
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

The service uses a real SQLite database, applies versioned migrations on startup, creates a seeded supervisor account on a new database, and runs cancellable workers for overdue loans and outbox delivery. Configuration is supplied through `GZHERITAGE_ADDR`, `GZHERITAGE_DB`, `GZHERITAGE_WORKER_INTERVAL`, `GZHERITAGE_SESSION_TTL`, and `GZHERITAGE_BUS_TIMEOUT`.

## Main flows

- Curators create and approve an exhibition, allocate venues and display cases, and publish a layout.
- Registrars create a loan request, accept a transport handoff, record condition checks, and return the artifact after incidents are resolved.
- Conservators claim inspection leases, open and complete conservation cases, and attach review evidence.
- Security staff open, escalate, resolve, and close environmental or seal incidents.
- Auditors query tenant-scoped timelines and immutable action records.

## Validation

```bash
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go build ./...
go run ../../.agents/skills/go-base-project-create/scripts/measure_project.go -root . -enforce
docker build -t gzheritage:local .
```

The Docker image runs as a non-root user and exposes the health and readiness endpoints on port 8080.
