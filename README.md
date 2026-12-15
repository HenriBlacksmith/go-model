# go-model

Go equivalent of [python-model](https://github.com/HenriBlacksmith/python-model), using `net/http` and GORM with PostgreSQL.

## Layout

- `cmd/go-model`: server entrypoint
- `internal/api`: HTTP route registration
- `internal/api/handlers`: HTTP handlers
- `internal/api/models`: request and response models
- `internal/core`: user model, service, and repository port
- `internal/adapters/database`: PostgreSQL/GORM adapter and schema migration
- `tools`: separate module pinning golangci-lint v2

## Running

Run `make run` to start the server using `config.yaml`. `CONFIG_FILE_PATH` selects another YAML settings file. Existing environment variables override the corresponding YAML values: `ADDR`, `DATABASE_URL`, `API_BASE_URL`, and `RELEASE_ID`. The config includes API defaults, PostgreSQL pool settings, authentication metadata, and audit settings; authentication metadata is loaded but auth enforcement is not yet ported. The schema is migrated at startup.

The API provides `GET /health` and `GET /api/v1/health`; both accept `check_type=liveness` (the default) or `check_type=readiness`. Readiness pings PostgreSQL and returns 503 when unavailable; schema version reporting is omitted. User create, retrieve, list, update, and delete routes are under `/api/v1/users`. User reads and writes are currently unauthenticated, as requested; authentication is not yet ported from the Python app. Usernames are unique and must contain 2–100 lowercase letters or underscores, starting and ending with a letter. Listing requires a positive `page`; `page_size` defaults to 10 and is capped at 100.

`GET /api/v1/user-events` streams user creation, update, and deletion events as Server-Sent Events (`text/event-stream`). Each event includes a generated UUID `id`, an `event` name, and matching `data`. PostgreSQL triggers publish the events through `LISTEN`/`NOTIFY`.

Invalid requests and unmatched routes return `application/problem+json`; unhandled panics are logged and return a generic 500 problem response. User retrieval and listing support `ETag` / `If-None-Match` conditional requests. The Makefile provides `fmt`, `lint`, `test`, `build`, `run`, and `tools` targets.

HTTP requests receive an `X-Correlation-ID` header; incoming IDs are propagated and missing IDs are generated. HTTP audit events are written as structured JSON to stdout, excluding `/api/v1/health`.
