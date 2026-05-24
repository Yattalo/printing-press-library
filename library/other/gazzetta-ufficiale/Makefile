.PHONY: build test lint install clean

build:
	go build -o bin/gazzetta-ufficiale-pp-cli ./cmd/gazzetta-ufficiale-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/gazzetta-ufficiale-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/gazzetta-ufficiale-pp-mcp ./cmd/gazzetta-ufficiale-pp-mcp

install-mcp:
	go install ./cmd/gazzetta-ufficiale-pp-mcp

build-all: build build-mcp
