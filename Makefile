# Binary name
BINARY := pic

# Version suffix
VERSION := v1.0.3

# Go command
GO ?= go

# Enable CGO (set to 0 to disable, e.g. `make build CGO_ENABLED=0`)
CGO_ENABLED ?= 1

# Build directories
BUILD_DIR := build
PACKAGE_DIR := $(BUILD_DIR)/picture_image_converter

# Always execute these targets (ignore existing files with same names)
.PHONY: all build run clean deps rebuild linux help

# Default target – build for current OS
all: build

# Build for current OS (uses system's GOOS/GOARCH)
build:
	mkdir -p $(PACKAGE_DIR)
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -v -o $(PACKAGE_DIR)/$(BINARY)_$(VERSION).bin ./cmd/picture_image_converter
	chmod +x $(PACKAGE_DIR)/$(BINARY)_$(VERSION).bin

# Run the built application
run:
	$(PACKAGE_DIR)/$(BINARY)_$(VERSION).bin

# Clean built files
clean:
	rm -rf $(BUILD_DIR)

# Install dependencies
deps:
	$(GO) mod tidy

# Full rebuild: clean + deps + build
rebuild: clean deps build

# Build for Linux (64-bit)
linux:
	mkdir -p $(PACKAGE_DIR)
	CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=amd64 $(GO) build -v -o $(PACKAGE_DIR)/$(BINARY)_linux_$(VERSION).bin ./cmd/picture_image_converter
	chmod +x $(PACKAGE_DIR)/$(BINARY)_linux_$(VERSION).bin

# Help
help:
	@echo "Available commands:"
	@echo "  make build        - build for current OS (binary: $(BINARY)_$(VERSION))"
	@echo "  make run          - run the built application"
	@echo "  make clean        - remove build directory"
	@echo "  make deps         - update dependencies"
	@echo "  make rebuild      - clean + deps + build"
	@echo "  make linux        - build for Linux (64-bit) (binary: $(BINARY)_linux_$(VERSION))"
	@echo ""
	@echo "For Windows builds, please see the README.md for detailed instructions."