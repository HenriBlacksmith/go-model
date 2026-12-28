# go-model

Go equivalent of [python-model](https://github.com/HenriBlacksmith/python-model), using `net/http` and GORM with PostgreSQL.

## Layout

- `cmd/go-model`: server entrypoint
- `internal/api`: HTTP route registration
- `internal/api/handlers`: HTTP handlers
- `internal/api/middlewares`: authentication, audit, correlation ID, and error middlewares
- `internal/api/models`: request and response models
- `internal/core`: user model, service, and ports (repository, health, events, token verifier)
- `internal/adapters/auth`: Hydra JWKS token verifier
- `internal/adapters/database`: PostgreSQL/GORM adapter and schema migration
- `tools`: separate module pinning golangci-lint v2

## Running

Run `make run` to start the server using `config.yaml`. `CONFIG_FILE_PATH` selects another YAML settings file. Existing environment variables override the corresponding YAML values: `ADDR`, `DATABASE_URL`, `API_BASE_URL`, and `RELEASE_ID`. The schema is migrated at startup.

## Authentication

User routes require a bearer access token issued by Ory Hydra and validated as an RS256 JWT against the issuer's JWKS endpoint (`auth.enabled` in `config.yaml` toggles enforcement). Scopes are read from the `auth.scope_claim` claim (default `scp`):

- `POST /api/v1/users`, `PUT /api/v1/users/{id}`, `DELETE /api/v1/users/{id}`: `users:write`
- `GET /api/v1/users`, `GET /api/v1/users/{id}`: `users:read`

Missing or invalid tokens return a 401 problem response with `WWW-Authenticate: Bearer`; insufficient scopes return 403 with the required scope list. `/health`, `/api/v1/health`, and `/api/v1/user-events` are unauthenticated, mirroring the Python app. Set `auth.audience` to enforce an audience claim (empty disables the check, like the Python default).

The API provides `GET /health` and `GET /api/v1/health`; both accept `check_type=liveness` (the default) or `check_type=readiness`. Readiness pings PostgreSQL and returns 503 when unavailable. Usernames are unique and must contain 2–100 lowercase letters or underscores, starting and ending with a letter. Listing requires a positive `page`; `page_size` defaults to 10 and is capped at 100.

`GET /api/v1/user-events` streams user creation, update, and deletion events as Server-Sent Events (`text/event-stream`). Each event includes a generated UUID `id`, an `event` name, and matching `data`. PostgreSQL triggers publish the events through `LISTEN`/`NOTIFY`.

Invalid requests and unmatched routes return `application/problem+json`; unhandled panics are logged and return a generic 500 problem response. User retrieval and listing support `ETag` / `If-None-Match` conditional requests.

HTTP requests receive an `X-Correlation-ID` header; incoming IDs are propagated and missing IDs are generated. HTTP audit events are written as structured JSON to stdout, excluding `/api/v1/health`.
