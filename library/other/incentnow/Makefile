.PHONY: build test test-incentnow coverage coverage-gate lint install install-mcp clean build-mcp build-all

# UCA Printing Press CLI coverage standard:
# - Threshold: 95% statement coverage on incentivemanager_*.go (incentnow-specific)
# - Rationale: 100% blocked by defensive dead-code in wrapWithProvenance
#   (json.Marshal on validated RawMessage never fails). See
#   UCA-Vault/specs/incentnow-test-coverage-report.md.
COVERAGE_THRESHOLD := 95
COV_TESTS := 'Incentivemanager|ListRegions|ListAteco|ListAllAteco|ListFilteringParams|ListCustomer|ListGetNotif|GetId|CreateFiltered|AllInc|AllSimple|AllList|NewClient'
COVERAGE_PROFILE := /tmp/incentnow-cov-$(shell pwd | shasum | awk '{print substr($$1,1,8)}').out

build:
	go build -o bin/incentnow-pp-cli ./cmd/incentnow-pp-cli

test:
	go test ./...

# Run only incentnow-specific tests (fast, deterministic).
test-incentnow:
	go test ./internal/cli/ -run $(COV_TESTS) -v

# Generate coverage profile for incentnow-specific files.
coverage:
	go test ./internal/cli/ -run $(COV_TESTS) -coverprofile=$(COVERAGE_PROFILE)
	go tool cover -func=$(COVERAGE_PROFILE) | grep incentivemanager
	@echo ""
	@echo "HTML: go tool cover -html=$(COVERAGE_PROFILE) -o /tmp/coverage.html && open /tmp/coverage.html"

# CI gate: fail if any incentivemanager_*.go file falls below threshold.
coverage-gate: coverage
	@echo ""
	@echo "Enforcing coverage threshold: $(COVERAGE_THRESHOLD)% per incentnow-specific file"
	@go tool cover -func=$(COVERAGE_PROFILE) | grep incentivemanager | awk -v th=$(COVERAGE_THRESHOLD) ' \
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
	go install ./cmd/incentnow-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/incentnow-pp-mcp ./cmd/incentnow-pp-mcp

install-mcp:
	go install ./cmd/incentnow-pp-mcp

build-all: build build-mcp
