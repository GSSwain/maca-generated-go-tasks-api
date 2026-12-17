# Makefile for Go 1.27.5 REST API Task Manager

BINARY_NAME=app
BUILD_DIR=bin

.PHONY: all build test lint clean

all: build test

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

test:
	go test ./... -cover

lint:
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping lint check."; \
	fi

clean:
	rm -rf $(BUILD_DIR)