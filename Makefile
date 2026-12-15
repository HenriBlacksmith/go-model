.PHONY: fmt lint test build run tools

fmt:
	gofmt -w .

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run

test:
	go test ./...

build:
	go build -o go-model ./cmd/go-model

run:
	go run ./cmd/go-model

tools:
	cd tools && go mod tidy
