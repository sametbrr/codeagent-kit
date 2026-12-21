.PHONY: build install test clean

BINARY_NAME=codeagent-kit
SHORT_NAME=cakit
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DIR=bin
INSTALL_DIR?=$(HOME)/.local/bin
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/codeagent-kit

# Installs codeagent-kit and its short name, cakit
install:
	mkdir -p $(INSTALL_DIR)
	go build $(LDFLAGS) -o $(INSTALL_DIR)/$(BINARY_NAME) ./cmd/codeagent-kit
	ln -sf $(BINARY_NAME) $(INSTALL_DIR)/$(SHORT_NAME)

test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)
