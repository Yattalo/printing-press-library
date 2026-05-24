.PHONY: build test lint install clean

build:
	go build -o bin/bluenext-pp-cli ./cmd/bluenext-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/bluenext-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/bluenext-pp-mcp ./cmd/bluenext-pp-mcp

install-mcp:
	go install ./cmd/bluenext-pp-mcp

build-all: build build-mcp
