GO ?= go
REPO_ROOT ?= $(shell git rev-parse --show-toplevel 2>/dev/null || echo "..")

.PHONY: lint test build lint-no-raw-console format

format:
	$(GO) run golang.org/x/tools/cmd/goimports@latest -w .

lint: lint-no-raw-console
	$(GO) fmt ./...
	$(GO) vet ./...

lint-no-raw-console:
	@cd $(REPO_ROOT) && node scripts/lint/no-raw-console.mjs

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/server
