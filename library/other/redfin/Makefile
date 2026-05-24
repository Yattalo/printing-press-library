.PHONY: build test test-promoted coverage coverage-gate lint install clean build-mcp install-mcp build-all

# UCA Printing Press CLI coverage standard:
# - Threshold: 95% statement coverage on every Redfin promoted command function.
# - Tests use httptest/dry-run and never call Redfin hosts.
COVERAGE_THRESHOLD := 95
COV_TESTS := 'RedfinPromoted'
COVERAGE_PROFILE := /tmp/redfin-cov-$(shell pwd | shasum | awk '{print substr($$1,1,8)}').out
COVERAGE_FILES := 'promoted_homes|promoted_listing|promoted_market'

build:
	go build -o bin/redfin-pp-cli ./cmd/redfin-pp-cli

test:
	go test ./...

test-promoted:
	go test ./internal/cli/ -run $(COV_TESTS) -v

coverage:
	go test ./internal/cli/ -run $(COV_TESTS) -coverprofile=$(COVERAGE_PROFILE)
	go tool cover -func=$(COVERAGE_PROFILE) | grep -E $(COVERAGE_FILES)
	@echo ""
	@echo "HTML: go tool cover -html=$(COVERAGE_PROFILE) -o /tmp/coverage.html && open /tmp/coverage.html"

coverage-gate: coverage
	@echo ""
	@echo "Enforcing coverage threshold: $(COVERAGE_THRESHOLD)% per Redfin promoted function"
	@go tool cover -func=$(COVERAGE_PROFILE) | grep -E $(COVERAGE_FILES) | awk -v th=$(COVERAGE_THRESHOLD) ' \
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
	go install ./cmd/redfin-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/redfin-pp-mcp ./cmd/redfin-pp-mcp

install-mcp:
	go install ./cmd/redfin-pp-mcp

build-all: build build-mcp
