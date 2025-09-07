# Project name (binary output)
BINARY_NAME=api-docs-csv

# Go commands
GO=go
CMD_DIR=./cmd/$(BINARY_NAME)

# Default target
.PHONY: all
all: build

# Run with args: make run ARGS="https://example.com/v2/api-docs"
.PHONY: run
run:
	$(GO) run $(CMD_DIR) -url $(URL)

# Build the binary into ./bin
.PHONY: build
build:
	$(GO) build -o ./bin/$(BINARY_NAME) $(CMD_DIR)

# Clean binaries and cache
.PHONY: clean
clean:
	rm -rf ./bin
	$(GO) clean

# Format and tidy
.PHONY: fmt
fmt:
	$(GO) fmt ./...
	$(GO) mod tidy
