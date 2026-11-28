SHELL := /bin/bash

.DEFAULT_GOAL := build

.PHONY: build zen zen-help help test fmt fmt-check lint ci tools

BIN_DIR := $(CURDIR)/bin
BIN := $(BIN_DIR)/zen
CMD := ./cmd/zen

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT := $(shell git rev-parse --short=12 HEAD 2>/dev/null || echo "")
LDFLAGS := -X github.com/ngutman/zencli/internal/cmd.version=$(VERSION) -X github.com/ngutman/zencli/internal/cmd.commit=$(COMMIT)
GO_TEST_FLAGS ?=
TEST_FLAGS ?=
TEST_PKGS ?= ./...

TOOLS_DIR := $(CURDIR)/.tools
GOFUMPT := $(TOOLS_DIR)/gofumpt
GOIMPORTS := $(TOOLS_DIR)/goimports
GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint
TOOLS_STAMP := $(TOOLS_DIR)/.versions
TOOLS_VERSION := gofumpt=v0.9.2;goimports=v0.42.0;golangci-lint=v2.10.1

ifneq ($(filter zen,$(MAKECMDGOALS)),)
RUN_ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
$(eval $(RUN_ARGS):;@:)
endif

build:
	@mkdir -p $(BIN_DIR)
	@go build -ldflags "$(LDFLAGS)" -o $(BIN) $(CMD)

zen: build
	@if [ -n "$(RUN_ARGS)" ]; then \
		$(BIN) $(RUN_ARGS); \
	elif [ -z "$(ARGS)" ]; then \
		$(BIN) --help; \
	else \
		$(BIN) $(ARGS); \
	fi

zen-help: build
	@$(BIN) --help

help: zen-help

tools:
	@mkdir -p $(TOOLS_DIR)
	@if [ -x "$(GOFUMPT)" ] && [ -x "$(GOIMPORTS)" ] && [ -x "$(GOLANGCI_LINT)" ] && [ "$$(cat $(TOOLS_STAMP) 2>/dev/null)" = "$(TOOLS_VERSION)" ]; then \
		echo "tools up to date"; \
	else \
		GOBIN=$(TOOLS_DIR) go install mvdan.cc/gofumpt@v0.9.2; \
		GOBIN=$(TOOLS_DIR) go install golang.org/x/tools/cmd/goimports@v0.42.0; \
		GOBIN=$(TOOLS_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.10.1; \
		printf '%s\n' "$(TOOLS_VERSION)" > "$(TOOLS_STAMP)"; \
	fi

fmt: tools
	@$(GOIMPORTS) -local github.com/ngutman/zencli -w .
	@$(GOFUMPT) -w .

fmt-check: tools
	@$(GOIMPORTS) -local github.com/ngutman/zencli -w .
	@$(GOFUMPT) -w .
	@git diff --exit-code -- '*.go' go.mod go.sum

lint: tools
	@$(GOLANGCI_LINT) run

test:
	@go test $(GO_TEST_FLAGS) $(TEST_FLAGS) $(TEST_PKGS)

ci: fmt-check test lint build
