# Makefile for wizardprogressbar
#
# Targets:
#   make build      Build all packages
#   make test       Run tests with race detector
#   make lint       Run golangci-lint
#   make check      build + test + lint (full pre-commit check)
#   make demo       Run the demo application
#   make fmt        Format all Go source files
#   make fmt-check  Check formatting without modifying files
#   make tidy       Run go mod tidy
#   make clean      Remove build artefacts and test cache

# ── Configuration ──────────────────────────────────────────────────────────

GO           := go
GOFMT        := gofmt
GOLANGCI     := golangci-lint
LINT_TIMEOUT := 5m
LINT_VERSION := v1.64.8

# ── Build ──────────────────────────────────────────────────────────────────

.PHONY: build
build: ## Build all packages.
	$(GO) build ./...

# ── Test ──────────────────────────────────────────────────────────────────

.PHONY: test
test: ## Run tests with race detector.
	$(GO) test -v -count=1 -race ./...

# ── Lint ──────────────────────────────────────────────────────────────────

.PHONY: lint
lint: ## Run golangci-lint.
	$(GOLANGCI) run --timeout=$(LINT_TIMEOUT) ./...

.PHONY: lint-fix
lint-fix: ## Auto-fix lint issues where possible.
	$(GOLANGCI) run --fix --timeout=$(LINT_TIMEOUT) ./...

# ── Format ────────────────────────────────────────────────────────────────

.PHONY: fmt
fmt: ## Format all Go source files.
	$(GOFMT) -w .

.PHONY: fmt-check
fmt-check: ## Check formatting without modifying files (exit 1 if unformatted).
	@out=$$($(GOFMT) -l .); \
	if [ -n "$$out" ]; then \
		echo "Unformatted files:"; \
		echo "$$out"; \
		exit 1; \
	fi

# ── Full check (mirrors CI) ────────────────────────────────────────────────

.PHONY: check
check: fmt-check build test lint ## Full pre-commit check — matches CI.

# ── Demo ──────────────────────────────────────────────────────────────────

.PHONY: demo
demo: ## Run the demo application.
	$(GO) run ./cmd/demo

# ── Dependencies ──────────────────────────────────────────────────────────

.PHONY: tidy
tidy: ## Run go mod tidy.
	$(GO) mod tidy

# ── Install tools ─────────────────────────────────────────────────────────

.PHONY: install-lint
install-lint: ## Install the pinned version of golangci-lint.
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@$(LINT_VERSION)

# ── Clean ─────────────────────────────────────────────────────────────────

.PHONY: clean
clean: ## Remove build artefacts and test cache.
	$(GO) clean -testcache
	$(GO) clean -cache

# ── Help ──────────────────────────────────────────────────────────────────

.PHONY: help
help: ## Show this help message.
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
