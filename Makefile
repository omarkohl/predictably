GOLANGCI_LINT := go tool -modfile=tools/go.mod golangci-lint

.PHONY: install build run format format-check lint typecheck test precommit

install:
	go mod download
	go mod download -modfile=tools/go.mod

build:
	go build -trimpath -o bin/predictably ./cmd/predictably

# Starts the server with the database in ./data; ADMIN_PASSWORD defaults to "dev".
run: build
	ADMIN_PASSWORD=$${ADMIN_PASSWORD:-dev} ./bin/predictably

format:
	$(GOLANGCI_LINT) fmt
	go mod tidy
	cd tools && go mod tidy

format-check:
	$(GOLANGCI_LINT) fmt --diff
	go mod tidy -diff
	cd tools && go mod tidy -diff

lint:
	$(GOLANGCI_LINT) run

typecheck:
	go vet ./...

test:
	go test -race ./...

precommit: format lint typecheck test
