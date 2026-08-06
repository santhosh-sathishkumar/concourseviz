.DEFAULT_GOAL := help
.PHONY: help build install run test cover fmt fmt-check vet lint tidy verify clean

BINARY  := concourseviz
CMD_PKG := ./cmd/concourseviz

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-25s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ===========================
# Build & Run
# ===========================

build: ## Build the concourseviz binary into bin/
	go build -o bin/$(BINARY) $(CMD_PKG)

install: ## Install the binary onto your GOPATH/bin
	go install $(CMD_PKG)

run: build ## Build and render the basic example pipeline
	./bin/$(BINARY) render ./examples/pipeline-basic.yml

# ===========================
# Test & Quality
# ===========================

test: ## Run the test suite
	go test ./...

cover: ## Run tests with coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

fmt: ## Format all Go sources with gofmt
	gofmt -w .

fmt-check: ## Fail if any Go source is not gofmt-formatted
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then \
		echo "gofmt needed on:"; echo "$$out"; exit 1; \
	fi

vet: ## Run go vet
	go vet ./...

lint: fmt-check vet ## Run gofmt check, go vet, and golangci-lint (if installed)
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed; skipped (install: https://golangci-lint.run/welcome/install/)"; \
	fi

tidy: ## Sync go.mod/go.sum with source imports
	go mod tidy

verify: lint test build ## Full pre-commit gate — lint, test, build
	@echo "All checks passed."

# ===========================
# Housekeeping
# ===========================

clean: ## Remove build artifacts and coverage output
	@rm -rf bin/ dist/ coverage.out
