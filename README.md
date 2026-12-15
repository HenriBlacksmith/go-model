# go-model

Go equivalent of [python-model](https://github.com/HenriBlacksmith/python-model): HTTP API with stdlib `net/http`, GORM for persistence.

## Layout

- `cmd/go-model` : binary entrypoint (server setup, `ADDR` env var, default `:8080`)
- `internal/api` : HTTP routes and handlers (`GET /health` for now)
- `tools` : separate module pinning golangci-lint v2 via the [tools pattern](https://github.com/golang/go/wiki/Modules#how-can-i-track-tool-dependencies-for-a-module)

## Makefile

`fmt`, `lint`, `test`, `build`, `run`, `tools`

## CI

golangci-lint + `go test ./...` on push main and PRs.

## Roadmap (parity with python-model)

- Users CRUD with GORM + Postgres
- Auth via Ory Hydra (JWT validation)
- Audit logging middleware, correlation ID
- SSE user-events route
- ETag conditional requests
- k6 performance tests
