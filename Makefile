.PHONY: all build test fmt clean

BINARY_NAME=netsnap
BUILD_DIR=bin
GO=go

all: build test

build:
	@mkdir -p $(BUILD_DIR)
	$(GO) build -v -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/netsnap

test:
	$(GO) test -v -race ./...

fmt:
	$(GO) fmt ./...

clean:
	rm -rf $(BUILD_DIR) $(BINARY_NAME)
