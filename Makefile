SHELL := /bin/sh

GO ?= go
APP_NAME ?= ruleshub
CMD_DIR ?= ./cmd/server
DIST_DIR ?= dist
FRONTEND_DIR ?= ruleshub-frontend
EMBED_WEB_DIR ?= internal/web/dist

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

.PHONY: help frontend-build build-backend build build-min build-all build-all-min clean

help:
	@echo "Available targets:"
	@echo "  make frontend-build - Build Vue frontend and prepare embedded assets"
	@echo "  make build-backend  - Build only the Go backend with current embedded assets"
	@echo "  make build          - Build frontend, then build one backend binary with embedded UI"
	@echo "  make build-min      - Build frontend, then build minimized embedded binary"
	@echo "  make build-all      - Build frontend, then cross-compile embedded binaries"
	@echo "  make build-all-min  - Build frontend, then cross-compile minimized embedded binaries"
	@echo "  make clean         - Remove dist artifacts"

frontend-build:
	@echo "==> building frontend"
	@cd $(FRONTEND_DIR) && npm run build
	@echo "==> preparing embedded frontend assets"
	@mkdir -p $(EMBED_WEB_DIR)
	@find $(EMBED_WEB_DIR) -mindepth 1 ! -name README.txt -exec rm -rf {} +
	@cp -R $(FRONTEND_DIR)/dist/. $(EMBED_WEB_DIR)/

build-backend:
	@mkdir -p $(DIST_DIR)
	@echo "==> building $(DIST_DIR)/$(APP_NAME)"
	@$(GO) build $(GO_BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME) $(CMD_DIR)

build: frontend-build build-backend

build-min: frontend-build
	@mkdir -p $(DIST_DIR)
	@echo "==> building minimized $(DIST_DIR)/$(APP_NAME)"
	@CGO_ENABLED=0 $(GO) build $(GO_BUILD_FLAGS) -ldflags "$(MIN_LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME) $(CMD_DIR)

build-all: frontend-build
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

build-all-min: frontend-build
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
