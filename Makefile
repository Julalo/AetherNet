.PHONY: all build-core build-signaling build-orchestrator build-cli test clean dev-signaling dev-orchestrator dev-cli

all: build-core build-signaling build-orchestrator build-cli

build-core:
	@echo "==> Building core-wasm (Rust)"
	cd core-wasm && cargo build --release

build-signaling:
	@echo "==> Building signaling-server (TypeScript)"
	cd signaling-server && npm install --silent && npm run build

build-orchestrator:
	@echo "==> Building orchestrator (Go)"
	cd orchestrator && go build ./...

build-cli:
	@echo "==> Building cli (TypeScript + Ink)"
	cd cli && npm install --silent && npm run build

test:
	@echo "==> Running core-wasm tests"
	cd core-wasm && cargo test
	@echo "==> Running orchestrator tests"
	cd orchestrator && go test ./...

clean:
	cd core-wasm && cargo clean
	cd signaling-server && rm -rf node_modules dist
	cd orchestrator && rm -f bin/*
	cd cli && rm -rf node_modules dist

dev-signaling:
	cd signaling-server && npm run dev

dev-orchestrator:
	cd orchestrator && go run main.go

dev-cli:
	cd cli && npm run dev
