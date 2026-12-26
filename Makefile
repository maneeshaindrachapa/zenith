GO ?= go
GOCACHE ?= $(CURDIR)/.cache/go-build
COVERAGE_PROFILE ?= coverage.out
COVERPKG ?= ./...
COVERAGE_THRESHOLD ?= 90
FUZZ_TIME ?= 10s
BENCH_TIME ?= 1s
BENCH_COUNT ?= 5

.PHONY: test test-unit test-regression test-smoke test-race bench benchmark coverage check-coverage fuzz setup-hooks test-hooks

test:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) test -cover ./...

test-unit: test

test-regression:
	mkdir -p $(GOCACHE)
	@set -e; tests=$$(GOCACHE=$(GOCACHE) $(GO) test -list '^TestRegression' ./...); \
		printf '%s\n' "$$tests" | grep -q '^TestRegression' || { echo "No regression tests found" >&2; exit 1; }
	GOCACHE=$(GOCACHE) $(GO) test -count=1 -v -run '^TestRegression' ./...

test-smoke:
	mkdir -p $(GOCACHE)
	@set -e; tests=$$(GOCACHE=$(GOCACHE) $(GO) test -list '^TestSmoke' ./...); \
		printf '%s\n' "$$tests" | grep -q '^TestSmoke' || { echo "No smoke tests found" >&2; exit 1; }
	GOCACHE=$(GOCACHE) $(GO) test -count=1 -v -run '^TestSmoke' ./...

test-race:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) test -race -count=1 ./...

benchmark:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) test -run '^$$' -bench . -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) ./...

coverage:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) test -count=1 -coverpkg=$(COVERPKG) -coverprofile=$(COVERAGE_PROFILE) ./...
	GOCACHE=$(GOCACHE) $(GO) tool cover -func=$(COVERAGE_PROFILE)
	$(MAKE) check-coverage

check-coverage:
	@awk -v threshold="$(COVERAGE_THRESHOLD)" '\
		NR > 1 { counts[$$1] = $$2; if ($$3 > 0) hits[$$1] = 1 } \
		END { \
			if (threshold !~ /^[0-9]+([.][0-9]+)?$$/ || threshold > 100) { \
				print "Coverage threshold must be a number between 0 and 100"; exit 1 \
			} \
			for (block in counts) { total += counts[block]; if (hits[block]) covered += counts[block] } \
			if (total == 0) { print "Coverage profile contains no statements"; exit 1 } \
			printf "Statement coverage: %.4f%% (%d/%d); required: %s%%\n", 100 * covered / total, covered, total, threshold; \
			if (100 * covered < threshold * total) { print "Coverage is below the required threshold"; exit 1 } \
		}' "$(COVERAGE_PROFILE)"

fuzz:
	mkdir -p $(GOCACHE)
	@for format in json yaml toml dotenv; do \
		GOCACHE=$(GOCACHE) $(GO) test ./internal/adapters/codec/$$format \
			-run='^$$' -fuzz='^FuzzEndecDecode$$' -fuzztime=$(FUZZ_TIME) -parallel=2 || exit $$?; \
	done

setup-hooks:
	git config --local core.hooksPath .githooks

test-hooks:
	sh scripts/commit-msg.test.sh
