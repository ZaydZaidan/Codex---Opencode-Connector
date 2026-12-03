SHELL := /bin/bash
GO ?= go
BIN_DIR ?= bin
BINARY := $(BIN_DIR)/codex-opencode-executor
PREFIX ?= $(HOME)/.local

.PHONY: all help build build-static test test-race vet fmt fmt-check check install verify clean

all: build

help:
	@echo "Targets:"
	@echo "  make build         Build $(BINARY)"
	@echo "  make build-static  Build a static binary (CGO_ENABLED=0)"
	@echo "  make test          Run unit tests"
	@echo "  make test-race     Run tests with the race detector"
	@echo "  make vet           Run go vet"
	@echo "  make fmt           Format Go sources"
	@echo "  make fmt-check     Fail if sources are not gofmt-ed"
	@echo "  make check         fmt-check + vet + test"
	@echo "  make install       Install to $(PREFIX)/bin"
	@echo "  make verify        Run the MCP health check against $(BINARY)"
	@echo "  make clean         Remove build output"

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -o $(BINARY) ./cmd/codex-opencode-executor
	@echo "Built $(BINARY)"

build-static:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/codex-opencode-executor
	@echo "Built static $(BINARY)"

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w cmd internal

fmt-check:
	@files="$$(gofmt -l cmd internal)"; \
	if [ -n "$$files" ]; then echo "not gofmt-ed:"; echo "$$files"; exit 1; fi

check: fmt-check vet test

install: build
	@mkdir -p $(PREFIX)/bin
	install -m 0755 $(BINARY) $(PREFIX)/bin/codex-opencode-executor
	@echo "Installed $(PREFIX)/bin/codex-opencode-executor"

verify:
	python3 scripts/verify-install.py $(BINARY)

clean:
	rm -rf $(BIN_DIR)
