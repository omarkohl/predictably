GOLANGCI_LINT := go tool -modfile=tools/go.mod golangci-lint
TYGO := go tool -modfile=tools/go.mod tygo
GENERATED_TS := web/src/api/types.gen.ts

.PHONY: install dev build build-web build-go format format-check lint typecheck generate \
	generate-check test test-e2e e2e-browser precommit

install: web/node_modules
	go mod download
	go mod download -modfile=tools/go.mod

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	touch web/node_modules

# Go API on PORT (default 8080), Vite with hot reload on VITE_PORT (default 5173).
dev: web/node_modules
	@trap 'kill 0' EXIT; \
	ADMIN_PASSWORD=$${ADMIN_PASSWORD:-dev} go run ./cmd/predictably & \
	cd web && npx vite

build: build-web build-go

build-web: web/node_modules
	cd web && npx vite build

build-go:
	go build -trimpath -o bin/predictably ./cmd/predictably

format: web/node_modules
	$(GOLANGCI_LINT) fmt
	go mod tidy
	cd tools && go mod tidy
	cd web && npx prettier --write --log-level warn .

format-check: web/node_modules
	$(GOLANGCI_LINT) fmt --diff
	go mod tidy -diff
	cd tools && go mod tidy -diff
	cd web && npx prettier --check --log-level warn .

lint: web/node_modules
	$(GOLANGCI_LINT) run
	cd web && npx eslint . --max-warnings 0
	cd web && npx depcruise --config .dependency-cruiser.cjs src

typecheck: web/node_modules
	go vet ./...
	cd web && npx tsc -b

generate:
	$(TYGO) generate

generate-check:
	@set -e; before=$$(mktemp); trap 'rm -f "$$before"' EXIT; \
	cp $(GENERATED_TS) "$$before"; \
	$(TYGO) generate; \
	if ! diff -u "$$before" $(GENERATED_TS); then \
		echo "$(GENERATED_TS) was stale and is now regenerated: commit it."; exit 1; \
	fi

test: web/node_modules
	go test -race ./...
	cd web && npx vitest run

# A fresh database per run; set E2E_PORT to run checkouts in parallel.
test-e2e: build e2e-browser
	cd web && npx playwright test

# Set PLAYWRIGHT_CHROMIUM_EXECUTABLE to use an installed Chromium instead.
e2e-browser: web/node_modules
	@if [ -z "$$PLAYWRIGHT_CHROMIUM_EXECUTABLE" ]; then cd web && npx playwright install chromium; fi

precommit: format lint typecheck generate-check test test-e2e
