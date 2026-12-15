.PHONY: fmt lint test build tools

fmt:
	gofmt -w .

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run

test:
	go test ./...

build:
	go build ./...

tools:
	cd tools && go mod tidy
