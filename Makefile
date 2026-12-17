.PHONY: fmt lint test build run run-dependencies perf-smoke perf-load tools

fmt:
	go tool -modfile=tools/go.mod golangci-lint fmt

lint:
	go tool -modfile=tools/go.mod golangci-lint run

test:
	go test ./...

build:
	go build -o go-model ./cmd/go-model

run-dependencies:
	docker compose --file compose.yml up --detach

run: run-dependencies
	go run ./cmd/go-model

K6_IMAGE := grafana/k6:1.4.0
K6_ENV := -e BASE_URL -e K6_ISSUER -e K6_CLIENT_ID -e K6_CLIENT_SECRET

perf-smoke:
	docker run --rm --network host \
		-v $(PWD)/tests/performance:/scripts:ro \
		$(K6_ENV) \
		$(K6_IMAGE) run /scripts/smoke.js

perf-load:
	docker run --rm --network host \
		-v $(PWD)/tests/performance:/scripts:ro \
		$(K6_ENV) \
		$(K6_IMAGE) run /scripts/load.js

tools:
	cd tools && go mod tidy
