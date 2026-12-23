.PHONY: run build test lint fmt tidy install clean help kit-diff

BINARY_NAME=cmdban
MODULE=github.com/jaforsgren/cmdban
VERSION?=dev
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.GitCommit=$(GIT_COMMIT) \
	-X $(MODULE)/internal/version.BuildDate=$(BUILD_DATE)"

run: build ## Build and start the board
	./$(BINARY_NAME)

build: ## Build the binary with version injection
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/$(BINARY_NAME)

test: ## Run tests with race detection and coverage
	go test -race -coverprofile=coverage.out ./...

lint: ## Run golangci-lint
	golangci-lint run

fmt: ## Format code
	go fmt ./...

tidy: ## Tidy go.mod and go.sum
	go mod tidy

install: ## Install the binary to $GOPATH/bin
	go install $(LDFLAGS) ./cmd/$(BINARY_NAME)

clean: ## Remove build artifacts
	rm -f $(BINARY_NAME) coverage.out
	go clean

help: ## Show all targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

kit-diff: ## Show drift from LGTMFaster's canonical UI kit
	diff -r ../LGTMFaster/internal/ui/kit internal/ui/kit

.DEFAULT_GOAL := help
