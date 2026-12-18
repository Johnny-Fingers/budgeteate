GO ?= $(shell command -v go 2>/dev/null || echo $(HOME)/.local/bin/go)
BIN_DIR := bin
APP_NAME := budgeteate
CMD_PKG := ./cmd/budgeteate
LDFLAGS := -s -w

.PHONY: help run test build-web dev-web build-local build-arm32 build-arm64 build-all release clean

help: ## Muestra los comandos disponibles
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

run: ## Ejecuta el servidor en modo desarrollo local
	$(GO) run $(CMD_PKG)

test: ## Ejecuta toda la suite de tests
	$(GO) test -v ./...

build-web: ## Compila el frontend React/Vite para embeberlo en el binario Go
	cd web && npm run build

dev-web: ## Levanta Vite en modo desarrollo (proxy /api -> localhost:8080)
	cd web && npm run dev

build-local: build-web ## Compila frontend + binario estático para la máquina actual
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME) $(CMD_PKG)

build-arm32: build-web ## Cross-compile estático ARMv7 (Samsung J7 Prime Android 32-bit / Termux)
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 $(GO) build -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME)-linux-armv7 $(CMD_PKG)

build-arm64: build-web ## Cross-compile estático ARM64 (Termux / Linux ARM64)
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME)-linux-arm64 $(CMD_PKG)

build-all: build-local build-arm32 build-arm64 ## Compila todos los targets (local, ARMv7, ARM64)

release: ## Genera el paquete completo en dist/ (frontend embebido + binarios ARMv7, ARM64 y AMD64)
	./scripts/build-release.sh

clean: ## Limpia artefactos compilados
	rm -rf $(BIN_DIR) dist
