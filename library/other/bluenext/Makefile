.PHONY: build test test-bluenext coverage coverage-gate lint install install-mcp clean build-mcp build-all

# UCA Printing Press CLI coverage standard:
# - Threshold: 95% statement coverage on bluenext_*.go (BlueNext-specific endpoints)
# - 100% remains the architectural target; current generated defensive branches
#   such as impossible JSON marshal errors are tracked instead of hidden.
COVERAGE_THRESHOLD := 95
COV_TESTS := 'Bluenext'
COVERAGE_PROFILE := /tmp/bluenext-cov-$(shell pwd | shasum | awk '{print substr($$1,1,8)}').out

build:
	go build -o bin/bluenext-pp-cli ./cmd/bluenext-pp-cli

test:
	go test ./...

test-bluenext:
	go test ./internal/cli/ -run $(COV_TESTS) -v

coverage:
	go test ./internal/cli/ -run $(COV_TESTS) -coverprofile=$(COVERAGE_PROFILE)
	go tool cover -func=$(COVERAGE_PROFILE) | grep 'bluenext_'
	@echo ""
	@echo "HTML: go tool cover -html=$(COVERAGE_PROFILE) -o /tmp/coverage.html && open /tmp/coverage.html"

coverage-gate: coverage
	@echo ""
	@echo "Enforcing coverage threshold: $(COVERAGE_THRESHOLD)% per BlueNext-specific file"
	@go tool cover -func=$(COVERAGE_PROFILE) | grep 'bluenext_' | awk -v th=$(COVERAGE_THRESHOLD) ' \
		{ \
			pct = $$NF; gsub(/%/, "", pct); pct += 0; \
			if (pct < th) { \
				printf "FAIL: %s = %s%% (below %s%%)\n", $$1, pct, th; \
				fail = 1; \
			} else { \
				printf "OK:   %s = %s%%\n", $$1, pct; \
			} \
		} \
		END { exit fail+0 }'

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
