.PHONY: fmt lint test build run run-dependencies tools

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

tools:
	cd tools && go mod tidy
