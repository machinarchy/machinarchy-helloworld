SHELL := /usr/bin/env bash
GO ?= go
APP_NAME := machinarchy-helloworld
BIN_DIR ?= bin
BINARY := $(BIN_DIR)/$(APP_NAME)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: help run build fmt fmt-check tidy-check vet test test-race coverage lint vuln check docker-build clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"}; /^[a-zA-Z0-9_-]+:.*##/ {printf "%-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the server
	$(GO) run -ldflags="$(LDFLAGS)" ./cmd/$(APP_NAME)

build: ## Build the binary
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -buildvcs=false -ldflags="-s -w $(LDFLAGS)" -o $(BINARY) ./cmd/$(APP_NAME)

fmt: ## Format Go sources
	$(GO) fmt ./...

fmt-check: ## Fail when Go sources are not gofmt formatted
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; echo "Run make fmt." >&2; exit 1; }

tidy-check: ## Fail when go.mod is not tidy or modules fail verification
	$(GO) mod verify && $(GO) mod tidy -diff

vet: ## Run go vet
	$(GO) vet ./...

test: ## Run tests
	$(GO) test -count=1 ./...

test-race: ## Run tests with the race detector
	$(GO) test -race -count=1 ./...

coverage: ## Run tests with the race detector and write coverage.out
	$(GO) test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

lint: ## Run golangci-lint (.golangci.yml)
	golangci-lint run --timeout=5m ./...

vuln: ## Run govulncheck
	govulncheck ./...

check: fmt-check tidy-check vet test-race lint build ## Run all local quality checks

docker-build: ## Build the container image
	docker build --build-arg VERSION=$(VERSION) -t $(APP_NAME):$(VERSION) .

clean: ## Remove build and test artifacts
	rm -rf $(BIN_DIR) dist coverage.out coverage.html
