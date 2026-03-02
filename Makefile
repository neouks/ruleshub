SHELL := /bin/sh

GO ?= go
APP_NAME ?= ruleshub
CMD_DIR ?= ./cmd/server
DIST_DIR ?= dist

# Supported OS/ARCH combinations for cross-compilation.
PLATFORMS ?= \
	darwin/amd64 \
	darwin/arm64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64 \
	windows/arm64

GO_BUILD_FLAGS ?= -trimpath
MIN_LDFLAGS ?= -s -w -buildid=

.PHONY: help build build-min build-all build-all-min clean

help:
	@echo "Available targets:"
	@echo "  make build         - Build for current platform"
	@echo "  make build-min     - Build for current platform with smaller binary flags"
	@echo "  make build-all     - Cross-compile for macOS/Linux/Windows (amd64, arm64)"
	@echo "  make build-all-min - Cross-compile all targets with smaller binary flags"
	@echo "  make clean         - Remove dist artifacts"

build:
	@mkdir -p $(DIST_DIR)
	@echo "==> building $(DIST_DIR)/$(APP_NAME)"
	@$(GO) build $(GO_BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME) $(CMD_DIR)

build-min:
	@mkdir -p $(DIST_DIR)
	@echo "==> building minimized $(DIST_DIR)/$(APP_NAME)"
	@CGO_ENABLED=0 $(GO) build $(GO_BUILD_FLAGS) -ldflags "$(MIN_LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME) $(CMD_DIR)

build-all:
	@mkdir -p $(DIST_DIR)
	@set -e; \
	for platform in $(PLATFORMS); do \
		goos=$${platform%/*}; \
		goarch=$${platform#*/}; \
		ext=""; \
		if [ "$$goos" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST_DIR)/$(APP_NAME)_$${goos}_$${goarch}$$ext"; \
		echo "==> building $$out"; \
		CGO_ENABLED=0 GOOS=$$goos GOARCH=$$goarch $(GO) build $(GO_BUILD_FLAGS) -o "$$out" $(CMD_DIR); \
	done

build-all-min:
	@mkdir -p $(DIST_DIR)
	@set -e; \
	for platform in $(PLATFORMS); do \
		goos=$${platform%/*}; \
		goarch=$${platform#*/}; \
		ext=""; \
		if [ "$$goos" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST_DIR)/$(APP_NAME)_$${goos}_$${goarch}$$ext"; \
		echo "==> building minimized $$out"; \
		CGO_ENABLED=0 GOOS=$$goos GOARCH=$$goarch $(GO) build $(GO_BUILD_FLAGS) -ldflags "$(MIN_LDFLAGS)" -o "$$out" $(CMD_DIR); \
	done

clean:
	@echo "==> cleaning $(DIST_DIR)"
	@rm -rf $(DIST_DIR)
