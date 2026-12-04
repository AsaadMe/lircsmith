BINARY := lircsmith
PKG := ./cmd/lircsmith
DIST_DIR := dist
LDFLAGS := -ldflags="-s -w"
CC_ARM64 ?= aarch64-linux-gnu-gcc
DOCKER_IMAGE := lircsmith-arm64-builder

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
	@if ! docker image inspect $(DOCKER_IMAGE) >/dev/null 2>&1; then \
		printf '%s\n' \
			'FROM --platform=linux/amd64 golang:1.22-bookworm' \
			'RUN dpkg --add-architecture arm64 && apt-get update && apt-get install -y --no-install-recommends gcc-aarch64-linux-gnu libc6-dev-arm64-cross libgl1-mesa-dev:arm64 libx11-dev:arm64 libxrandr-dev:arm64 libxinerama-dev:arm64 libxcursor-dev:arm64 libxi-dev:arm64 libxxf86vm-dev:arm64 pkg-config && rm -rf /var/lib/apt/lists/*' \
			'ENV PKG_CONFIG_LIBDIR=/usr/lib/aarch64-linux-gnu/pkgconfig:/usr/share/pkgconfig CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc' \
		| docker build --platform linux/amd64 -t $(DOCKER_IMAGE) -; \
	fi
	docker run --rm --platform linux/amd64 \
		-v "$(CURDIR)":/src -v lircsmith-go-cache:/go/pkg/mod -w /src \
		$(DOCKER_IMAGE) \
		go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY)-linux-arm64 $(PKG)
	@echo "Built $(DIST_DIR)/$(BINARY)-linux-arm64"

build-all: build-amd64 build-arm64

test:
	go test -count=1 ./...

clean:
	rm -rf $(DIST_DIR) $(BINARY)

help:
	@echo "Targets:"
	@echo "  make build-amd64         Build for linux/amd64 (this machine)"
	@echo "  make build-arm64         Cross-compile for linux/arm64 using $(CC_ARM64)"
	@echo "  make build-arm64-docker  Cross-compile for linux/arm64 inside Docker"
	@echo "  make build-all           Build both amd64 and arm64"
	@echo "  make test                Run unit tests"
	@echo "  make clean               Remove build artifacts"
