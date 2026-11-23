GO ?= go
HARNESS := bench/ts

.PHONY: all build test corpus oracle bench install clean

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
