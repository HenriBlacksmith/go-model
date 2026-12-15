# go-model

Go equivalent of [python-model](https://github.com/HenriBlacksmith/python-model): HTTP API with stdlib `net/http`, GORM for persistence.

## Current state

Skeleton:

- `GET /health` liveness route (stdlib `net/http`, Go 1.22+ method patterns)
- `internal/health` package with handler and unit test
- `tools` module (`tools/go.mod`) pinning golangci-lint via the [tools pattern](https://github.com/golang/go/wiki/Modules#how-can-i-track-tool-dependencies-for-a-module)
- Makefile: `fmt`, `lint`, `test`, `build`, `tools`
- CI: golangci-lint + `go test ./...` on push main and PRs

## Roadmap (parity with python-model)

- Users CRUD with GORM + Postgres
- Auth via Ory Hydra (JWT validation)
- Audit logging middleware, correlation ID
- SSE user-events route
- ETag conditional requests
- k6 performance tests
