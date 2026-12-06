GOLANGCI_LINT := go tool -modfile=tools/go.mod golangci-lint
TYGO := go tool -modfile=tools/go.mod tygo
GOVULNCHECK := go tool -modfile=tools/go.mod govulncheck
GENERATED_TS := web/src/api/types.gen.ts
GO_COVERAGE_MIN := 85
GO_COVERPROFILE := bin/coverage.out
DOCKER_IMAGE := predictably:dev
E2E_PORT ?= 18080

.PHONY: help install dev build build-web build-go format format-check lint typecheck generate \
	generate-check test test-e2e test-e2e-docker e2e-browser docker vulncheck audit linkcheck \
	release-notes precommit clean

help: ## Show this help
	@awk -F ':.*## ' '/^[a-zA-Z0-9_-]+:.*## / { printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

install: web/node_modules ## Install Go and npm dependencies
	go mod download
	go mod download -modfile=tools/go.mod

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	touch web/node_modules

# Go API on PORT (default 8080), Vite with hot reload on VITE_PORT (default 5173).
# An empty DATA_DIR (default data) first gets one example session in each state.
dev: web/node_modules ## Run the API and Vite dev server with hot reload
	@export ADMIN_PASSWORD=$${ADMIN_PASSWORD:-dev} DATA_DIR=$${DATA_DIR:-data}; \
	go run ./cmd/devseed || exit 1; \
	trap 'kill 0' EXIT; \
	go run ./cmd/predictably & \
	cd web && npx vite

build: build-web build-go ## Build the frontend and the Go binary

build-web: web/node_modules ## Build the frontend
	cd web && npx vite build

build-go: ## Build the Go binary into bin/
	go build -trimpath -o bin/predictably ./cmd/predictably

format: web/node_modules ## Format Go and frontend code
	$(GOLANGCI_LINT) fmt
	go mod tidy
	cd tools && go mod tidy
	cd web && npx prettier --write --log-level warn .

format-check: web/node_modules ## Check formatting without changes
	$(GOLANGCI_LINT) fmt --diff
	go mod tidy -diff
	cd tools && go mod tidy -diff
	cd web && npx prettier --check --log-level warn .

lint: web/node_modules ## Lint Go and frontend code
	$(GOLANGCI_LINT) run
	cd web && npx eslint . --max-warnings 0
	cd web && npx depcruise --config .dependency-cruiser.cjs src

typecheck: web/node_modules ## Type-check Go and TypeScript
	go vet ./...
	cd web && npx tsc -b

generate: ## Generate TypeScript API types from Go
	$(TYGO) generate

generate-check: ## Fail if the generated API types are stale
	@set -e; before=$$(mktemp); trap 'rm -f "$$before"' EXIT; \
	cp $(GENERATED_TS) "$$before"; \
	$(TYGO) generate; \
	if ! diff -u "$$before" $(GENERATED_TS); then \
		echo "$(GENERATED_TS) was stale and is now regenerated: commit it."; exit 1; \
	fi

# Test helpers are not product code; cmd/ is the composition root, which E2E covers.
test: web/node_modules ## Run Go and frontend unit tests with coverage
	@mkdir -p bin
	go test -race -coverpkg=./internal/... -coverprofile=$(GO_COVERPROFILE) ./...
	@grep -v -E '/internal/(fake|store/storetest)/' $(GO_COVERPROFILE) > $(GO_COVERPROFILE).app
	@go tool cover -func=$(GO_COVERPROFILE).app | awk -v min=$(GO_COVERAGE_MIN) '/^total:/ { \
		pct = $$3 + 0; printf "Go coverage: %.1f%% (minimum %d%%)\n", pct, min; \
		if (pct < min) { print "Add tests for the new code; see go tool cover -html=$(GO_COVERPROFILE).app"; exit 1 } }'
	cd web && npx vitest run --coverage

# A fresh database per run; set E2E_PORT to run checkouts in parallel.
test-e2e: build e2e-browser ## Run the E2E suite against a local build
	cd web && E2E_PORT=$(E2E_PORT) npx playwright test

# Runs the E2E suite against E2E_IMAGE, or against a fresh local build without it.
test-e2e-docker: $(if $(E2E_IMAGE),,docker) e2e-browser ## Run the E2E suite against a Docker image
	@docker rm -f predictably-e2e-$(E2E_PORT) >/dev/null 2>&1 || true
	cd web && E2E_PORT=$(E2E_PORT) \
		E2E_SERVER_COMMAND="docker run --rm --name predictably-e2e-$(E2E_PORT) -p 127.0.0.1:$(E2E_PORT):8080 -e ADMIN_PASSWORD=e2e $(or $(E2E_IMAGE),$(DOCKER_IMAGE))" \
		npx playwright test

# Set PLAYWRIGHT_CHROMIUM_EXECUTABLE to use an installed Chromium instead.
e2e-browser: web/node_modules ## Install the Playwright Chromium browser
	@if [ -z "$$PLAYWRIGHT_CHROMIUM_EXECUTABLE" ]; then cd web && npx playwright install $(if $(CI),--with-deps) chromium; fi

docker: ## Build the Docker image
	docker build -t $(DOCKER_IMAGE) .

vulncheck: ## Scan Go dependencies for known vulnerabilities
	$(GOVULNCHECK) ./...

audit: ## Audit npm dependencies
	cd web && npm audit --audit-level=high

linkcheck: ## Check links in the docs
	lychee --no-progress .

release-notes: ## Print the changelog section for VERSION
	@test -n "$(VERSION)" || { echo "Set VERSION, for example: make release-notes VERSION=0.1.0" >&2; exit 1; }
	@awk -v head='## [$(VERSION)]' ' \
		index($$0, head) == 1 { found = 1; next } \
		found && /^(## \[|\[.*\]: )/ { exit } \
		found && !body && $$0 == "" { next } \
		found { body = 1; print } \
		END { if (!body) { print "CHANGELOG.md has no section \"" head "\" with entries: add it before tagging." > "/dev/stderr"; exit 1 } }' \
		CHANGELOG.md

precommit: format lint typecheck generate-check test test-e2e ## Run all checks required before a commit

# Keeps web/node_modules: reinstalling it is slow and it is not build output.
clean: ## Remove build output, test reports and the dev database
	rm -rf bin data internal/webui/dist/app web/test-results web/playwright-report
