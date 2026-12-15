.PHONY: fmt lint test build run tools

fmt:
	gofmt -w .

lint:
	go tool -modfile=tools/go.mod golangci-lint run

test:
	go test ./...

build:
	go build -o go-model ./cmd/go-model

run:
	go run ./cmd/go-model

tools:
	cd tools && go mod tidy
