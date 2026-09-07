# NiTrade

Production-grade Go backend for **NiTrade**, a Nigerian business directory platform.

Stack: **Go 1.22** · **Viper** (config) · **Zerolog** (logging) · **GORM** (PostgreSQL) · **go-redis** · **Elasticsearch** (config ready).

## Project layout

```
├── cmd/
│   ├── api/              # HTTP API entrypoint (graceful shutdown, health checks)
│   └── migrate/          # Schema migrations via GORM AutoMigrate
├── internal/
│   ├── cache/            # Redis client + pool tuning
│   ├── config/           # Viper config: defaults < YAML < .env < environment
│   └── database/         # GORM/PostgreSQL connection, pooling, zerolog adapter
├── pkg/
│   └── logger/           # Zerolog sink (json in prod, console in dev)
├── .env.example          # All configuration knobs
├── Makefile              # build / run / test / vet / migrate / docker …
├── Dockerfile            # Multi-stage, distroless, non-root
└── docker-compose.yml    # api + postgres + redis + elasticsearch
```

> Change the module path to your real location once you have one:
> `go mod edit -module github.com/<you>/nitrade` — then update imports
> (`github.com/yourusername/nitrade` → the new path) and re-run `go mod tidy`.

## Quick start (local)

```sh
cp .env.example .env     # defaults already match the local quick start
make run                 # starts the API on :8080
```

Health endpoints:

```sh
curl :8080/health/live    # liveness  — {"status":"ok"}
curl :8080/health/ready   # readiness — pings PostgreSQL + Redis, else 503
```

## Configuration

Everything is configurable through environment variables (see `.env.example`).
Precedence: **built-in defaults < `config.yaml` < `.env` < environment**.
Nested Viper keys map to env vars via `group_key`, e.g. `database.host` ↔ `DATABASE_HOST`.

## Full stack (Docker)

```sh
cp .env.example .env
docker compose up --build    # postgres :5433, redis :6380, elasticsearch :9200, api :8080
```

Apply migrations against the compose stack:

```sh
docker compose run --rm --entrypoint /app/nitrade-migrate api
```

## Common tasks

```sh
make build     # compile API to ./bin
make test      # race-enabled unit tests
make vet       # go vet
make migrate   # apply migrations (local)
make lint      # golangci-lint (if installed)
make docker-up
```

## Roadmap / next steps

- Register domain models (Business, Category, Reviews) in `internal/` and wire them into `cmd/migrate`.
- Add an HTTP router layer (`internal/api/…`) with validation and middleware (request-id, logging, recovery).
- Add an Elasticsearch client + indexer for full-text search.
- Add repository/service layering and an auth module.
