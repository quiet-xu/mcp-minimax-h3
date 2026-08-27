.PHONY: build run test tidy

build:
	GOWORK=off /usr/local/go/bin/go build -o bin/mcp-minimax-h3 ./cmd/mcp-minimax-h3

run:
	GOWORK=off /usr/local/go/bin/go run ./cmd/mcp-minimax-h3 -config config.yaml

test:
	GOWORK=off /usr/local/go/bin/go test ./...

tidy:
	GOWORK=off /usr/local/go/bin/go mod tidy
