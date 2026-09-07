# ==============================================================================
# NiTrade Makefile
# ==============================================================================
SHELL      := /bin/bash
GO         ?= go
BINARY     := bin/nitrade-api
PKG        := ./cmd/api
MIGRATE_PKG := ./cmd/migrate
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS    := -s -w

# Static flags shared by build/migrate so output runs in scratch images.
BUILD_FLAGS := CGO_ENABLED=0 GOOS=linux

.PHONY: help all build run migrate test vet fmt tidy lint \
        docker-build docker-up docker-down clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

all: lint vet test build ## Run the full quality gate

# -----------------------------------------------------------------------------
# Local development
# -----------------------------------------------------------------------------
build: ## Compile the API binary into ./bin
	@mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) $(PKG)
	@echo "built $(BINARY)"

run: ## Run the API from source (reads .env when present)
	$(GO) run $(PKG)

migrate: ## Apply schema migrations (see cmd/migrate)
	$(GO) run $(MIGRATE_PKG)

# -----------------------------------------------------------------------------
# Quality
# -----------------------------------------------------------------------------
test: ## Run unit tests with the race detector
	$(GO) test -race -count=1 ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Check formatting (no write)
	@test -z "$$(gofmt -l .)" || (gofmt -l .; echo "run: gofmt -w ."; exit 1)

tidy: ## Tidy go.mod/go.sum
	$(GO) mod tidy

lint: ## Run golangci-lint (if installed)
	command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || \
		(echo "golangci-lint not installed — skipping"; exit 0)

# -----------------------------------------------------------------------------
# Docker
# -----------------------------------------------------------------------------
docker-build: ## Build the API image
	docker build --build-arg VERSION=$(VERSION) -t $(BINARY) .

docker-up: ## Build and start the full stack (api + postgres + redis + es)
	docker compose up --build -d

docker-down: ## Stop the stack
	docker compose down

clean: ## Remove build artifacts
	rm -rf bin
