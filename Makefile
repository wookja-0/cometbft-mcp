BIN     := bin/cometbft-mcp
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMPOSE := docker compose -f localnet/docker-compose.yml
SIMD_IMAGE := cometbft-mcp/simd:v0.54.4

.PHONY: build test lint vuln mcpb e2e localnet-image simd-image-name localnet-up localnet-down localnet-stop localnet-start

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/cometbft-mcp

test:
	go test ./...

lint:
	go vet ./...
	go vet -tags localnet ./test/...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "gofmt needed" && exit 1)

# Known vulnerabilities in the code paths we actually call (stdlib included,
# so a stale Go toolchain fails here). Pinned like every other tool.
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

# Claude Desktop extension for this Mac (dist/cometbft-mcp.mcpb); release.yml
# builds one per macOS architecture.
mcpb:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=darwin GOARCH=$$(go env GOARCH) go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o dist/mcpb-bin/cometbft-mcp ./cmd/cometbft-mcp
	scripts/build-mcpb.sh $(patsubst v%,%,$(VERSION)) dist/mcpb-bin/cometbft-mcp dist/cometbft-mcp.mcpb

# End-to-end over MCP stdio against the localnet (stops/starts val3).
e2e:
	go test -tags localnet -count=1 -v ./test/e2e/

# Builds simd once; delete the image (docker rmi $(SIMD_IMAGE)) to rebuild.
localnet-image:
	@docker image inspect $(SIMD_IMAGE) >/dev/null 2>&1 || docker build -t $(SIMD_IMAGE) localnet

simd-image-name:
	@echo $(SIMD_IMAGE)

localnet-up: localnet-image
	$(COMPOSE) up -d
	localnet/gen-config.sh

localnet-down:
	$(COMPOSE) down -v

# make localnet-stop VAL=val3
localnet-stop:
	$(COMPOSE) stop $(VAL)

localnet-start:
	$(COMPOSE) start $(VAL)
