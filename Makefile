.PHONY: build test lint eval

build:
	go build -o bin/devops-mcp ./cmd/devops-mcp

test:
	go vet ./...
	go test -race ./...

lint:
	golangci-lint run

# Needs OPENROUTER_API_KEY; MODEL=... to pick another model.
MODEL ?= anthropic/claude-haiku-5.5
eval:
	go run ./cmd/devops-eval -model $(MODEL)
