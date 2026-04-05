APP_NAME := autosuche
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-s -w \
	-X github.com/nazzzus/autosuche/cmd.Version=$(VERSION) \
	-X github.com/nazzzus/autosuche/cmd.CommitSHA=$(COMMIT) \
	-X github.com/nazzzus/autosuche/cmd.BuildDate=$(BUILD_DATE)"

GO := go

.PHONY: all build test lint clean install run help

## help: Show this help message
help:
	@echo "$(APP_NAME) – Fahrzeugsuche im Terminal"
	@echo ""
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':'

## build: Build the binary
build:
	$(GO) build $(LDFLAGS) -o bin/$(APP_NAME) .

## install: Install to GOPATH/bin
install:
	$(GO) install $(LDFLAGS) .

## test: Run all tests
test:
	$(GO) test -v -race -cover ./...

## test-short: Run tests without verbose output
test-short:
	$(GO) test -race ./...

## lint: Run static analysis
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Install golangci-lint: https://golangci-lint.run/usage/install/"; exit 1; }
	golangci-lint run ./...

## fmt: Format all Go files
fmt:
	$(GO) fmt ./...
	@echo "✓ Formatted"

## vet: Run go vet
vet:
	$(GO) vet ./...

## clean: Remove build artifacts
clean:
	rm -rf bin/ dist/
	$(GO) clean

## run: Build and run with example query
run: build
	./bin/$(APP_NAME) search "BMW unter 30000€ Diesel"

## demo: Run a full demo sequence
demo: build
	@echo "=== Demo: Suche ==="
	./bin/$(APP_NAME) search "VW Transporter unter 35000€ max 100000km Diesel Hamburg"
	@echo ""
	@echo "=== Demo: Vergleich ==="
	./bin/$(APP_NAME) compare m003 m018
	@echo ""
	@echo "=== Demo: Quellen ==="
	./bin/$(APP_NAME) sources

## release-dry: Simulate a release build
release-dry:
	@command -v goreleaser >/dev/null 2>&1 || { echo "Install goreleaser: https://goreleaser.com/install/"; exit 1; }
	goreleaser release --snapshot --clean

## cross: Build for multiple platforms
cross:
	GOOS=linux   GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(APP_NAME)-linux-amd64 .
	GOOS=darwin  GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 $(GO) build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(APP_NAME)-windows-amd64.exe .
	@echo "✓ Cross-compilation done"
