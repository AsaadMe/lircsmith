BINARY := lircsmith
PKG := ./cmd/lircsmith
DIST_DIR := dist
LDFLAGS := -ldflags="-s -w"
CC_ARM64 ?= aarch64-linux-gnu-gcc

.PHONY: all build build-amd64 build-arm64 build-arm64-docker build-all test clean help

all: build-amd64

build: build-amd64

build-amd64:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY)-linux-amd64 $(PKG)
	@echo "Built $(DIST_DIR)/$(BINARY)-linux-amd64"

build-arm64:
	@mkdir -p $(DIST_DIR)
	@if command -v $(CC_ARM64) >/dev/null 2>&1; then \
		CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=$(CC_ARM64) go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY)-linux-arm64 $(PKG); \
		echo "Built $(DIST_DIR)/$(BINARY)-linux-arm64"; \
	else \
		echo "Error: $(CC_ARM64) not found (Fyne requires CGO + arm64 X11/OpenGL dev libs)."; \
		echo "Either install gcc-aarch64-linux-gnu + arm64 libgl1-mesa-dev/xorg-dev,"; \
		echo "or run: make build-arm64-docker"; \
		exit 1; \
	fi

build-arm64-docker:
	@mkdir -p $(DIST_DIR)
	docker run --rm --platform linux/arm64 \
		-v "$(CURDIR)":/src -w /src \
		golang:1.22-bookworm \
		sh -c "apt-get update && apt-get install -y --no-install-recommends libgl1-mesa-dev xorg-dev pkg-config && CGO_ENABLED=1 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY)-linux-arm64 $(PKG)"
	@echo "Built $(DIST_DIR)/$(BINARY)-linux-arm64"

build-all: build-amd64 build-arm64

test:
	go test -count=1 ./...

clean:
	rm -rf $(DIST_DIR) $(BINARY)

help:
	@echo "Targets:"
	@echo "  make build-amd64         Build for linux/amd64 (this machine)"
	@echo "  make build-arm64         Cross-compile for linux/arm64 (Raspberry Pi) using $(CC_ARM64)"
	@echo "  make build-arm64-docker  Build for linux/arm64 (Raspberry Pi) inside Docker"
	@echo "  make build-all           Build both amd64 and arm64"
	@echo "  make test                Run unit tests"
	@echo "  make clean               Remove build artifacts"
