.DEFAULT_GOAL := help

.PHONY: help setup build test lint lint-go lint-docs lint-repo lint-shell fmt hooks release-snapshot clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Install dependencies, sync Vale styles, and install git hooks
	./scripts/setup.sh

build: ## Build the cli-capture binary
	./scripts/build.sh

test: ## Run Go tests with the race detector
	./scripts/test.sh

lint: ## Run all linters (Go, alint, Vale, ShellCheck)
	./scripts/lint.sh

lint-go: ## Run Go linters (go vet, golangci-lint)
	./scripts/lint.sh go

lint-repo: ## Run repository structure linter (alint)
	./scripts/lint.sh repo

lint-docs: ## Run prose linter (Vale)
	./scripts/lint.sh docs

lint-shell: ## Run shell script linter (ShellCheck)
	./scripts/lint.sh shell

fmt: ## Format Go sources and apply safe alint fixes
	./scripts/fmt.sh

hooks: ## Run all prek hooks across the repository
	prek run --all-files

release-snapshot: ## Validate .goreleaser.yaml and build a local snapshot release
	./scripts/release.sh

clean: ## Remove build and release artifacts
	rm -rf cli-capture dist
