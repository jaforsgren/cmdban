BINARY_NAME := cmdban
MODULE := github.com/jaforsgren/cmdban
MAIN_PACKAGE := ./cmd/$(BINARY_NAME)

VERSION ?= dev
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.GitCommit=$(GIT_COMMIT) \
	-X $(MODULE)/internal/version.BuildDate=$(BUILD_DATE)"

KIT_CANONICAL := ../LGTMFaster/internal/ui/kit
KIT_DIR := internal/ui/kit

.DEFAULT_GOAL := help

# App-specific targets.

.PHONY: run

run: build ## Build and start the board
	./$(BINARY_NAME)


# Shared targets: the same recipes in LGTMFaster, cmdban and postOffice.

.PHONY: build test lint fmt tidy install clean help kit-diff

build: ## Build the binary with version information
	go build $(LDFLAGS) -o $(BINARY_NAME) $(MAIN_PACKAGE)

test: ## Run the tests with the race detector and coverage
	go test -race -coverprofile=coverage.out ./...

lint: ## Run golangci-lint with .golangci.yml (needs golangci-lint)
	golangci-lint run

fmt: ## Format the code
	gofmt -w .

tidy: ## Tidy go.mod and go.sum
	go mod tidy

install: ## Install the binary into $GOPATH/bin
	go install $(LDFLAGS) $(MAIN_PACKAGE)

clean: ## Remove build artifacts
	rm -f $(BINARY_NAME) coverage.out
	go clean

help: ## Show the targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

kit-diff: ## Diff the UI kit against the canonical copy in LGTMFaster
	diff -r $(KIT_CANONICAL) $(KIT_DIR)
