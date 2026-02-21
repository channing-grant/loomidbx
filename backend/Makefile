GO ?= go

.PHONY: lint test build

lint:
	$(GO) fmt ./...
	$(GO) vet ./...

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/server
