.PHONY: build test lint

build:
	go build -o bin/devops-mcp ./cmd/devops-mcp

test:
	go vet ./...
	go test -race ./...

lint:
	golangci-lint run
