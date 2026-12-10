GO ?= go
PY ?= python3
HARNESS := bench/ts

.PHONY: all build test corpus oracle bench install clean charts charts-check charts-test verify

all: build test

build:
	cd port && $(GO) build -trimpath -o bin/slots ./cmd/slots
	cd port && $(GO) build -trimpath -o bin/bench ./cmd/bench

test:
	cd port && $(GO) test ./...

corpus: test

install:
	cd $(HARNESS) && npm ci --no-audit --no-fund

oracle: install
	for f in testdata/corpus/*.json; do \
	  b=$$(basename $$f .json); \
	  (cd $(HARNESS) && TZ=UTC npx tsx oracle.ts "../../$$f") > "testdata/expected/$$b.out"; \
	done

bench: build
	./bench/run.sh

clean:
	rm -f port/bin/slots port/bin/bench bench/results.json

charts:
	$(PY) scripts/charts.py

charts-check:
	$(PY) scripts/charts.py --check

charts-test:
	PYTHONDONTWRITEBYTECODE=1 $(PY) -m unittest discover -s tests -p 'test_charts.py'

verify: charts-check charts-test
	./verify.sh
