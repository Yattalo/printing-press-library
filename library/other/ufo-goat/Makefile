.PHONY: build test test-local coverage coverage-gate lint install clean build-mcp install-mcp build-all

# UCA Printing Press CLI coverage standard:
# - Threshold: 95% statement coverage on local read-only UFO Goat command files.
# - Network sync and file download commands need a separate harness and are not
#   included in this local-store gate.
COVERAGE_THRESHOLD := 95
COV_TESTS := 'UFOLocalCommands|UFOFilesList|UFOFilesSearch|UFOFilesGet|UFOTimelinePairsLocationsAgenciesAndNew|UFONewFiles'
COVERAGE_PROFILE := /tmp/ufo-goat-cov-$(shell pwd | shasum | awk '{print substr($$1,1,8)}').out
COVERAGE_FILES := 'files_ufo|files_list_ufo|files_search_ufo|files_get_ufo|timeline|pairs|locations_cmd|agencies_ufo|new_files.go:17'

build:
	go build -o bin/ufo-goat-pp-cli ./cmd/ufo-goat-pp-cli

test:
	go test ./...

test-local:
	go test ./internal/cli/ -run $(COV_TESTS) -v

coverage:
	go test ./internal/cli/ -run $(COV_TESTS) -coverprofile=$(COVERAGE_PROFILE)
	go tool cover -func=$(COVERAGE_PROFILE) | grep -E $(COVERAGE_FILES)
	@echo ""
	@echo "HTML: go tool cover -html=$(COVERAGE_PROFILE) -o /tmp/coverage.html && open /tmp/coverage.html"

coverage-gate: coverage
	@echo ""
	@echo "Enforcing coverage threshold: $(COVERAGE_THRESHOLD)% per UFO Goat local command file"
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
	go install ./cmd/ufo-goat-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/ufo-goat-pp-mcp ./cmd/ufo-goat-pp-mcp

install-mcp:
	go install ./cmd/ufo-goat-pp-mcp

build-all: build build-mcp
