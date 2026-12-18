#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
GO_BIN="${GO:-$(command -v go 2>/dev/null || echo "$HOME/.local/bin/go")}"

if [[ ! -x "$GO_BIN" ]]; then
  echo "Error: no se encontró el binario de Go." >&2
  exit 1
fi

echo "==> [1/4] Compilando frontend React + Tailwind..."
(cd "${ROOT_DIR}/web" && npm run build)

mkdir -p "${DIST_DIR}"

echo "==> [2/4] Compilando binario estático Linux ARMv7 (Samsung J7 Prime 32-bit / Termux)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 \
  "$GO_BIN" build -ldflags="-s -w" -o "${DIST_DIR}/budgeteate-linux-armv7" "${ROOT_DIR}/cmd/budgeteate"

echo "==> [3/4] Compilando binario estático Linux ARM64 (Termux 64-bit)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  "$GO_BIN" build -ldflags="-s -w" -o "${DIST_DIR}/budgeteate-linux-arm64" "${ROOT_DIR}/cmd/budgeteate"

echo "==> [4/4] Compilando binario estático Linux AMD64 (PC)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  "$GO_BIN" build -ldflags="-s -w" -o "${DIST_DIR}/budgeteate-linux-amd64" "${ROOT_DIR}/cmd/budgeteate"

cp "${ROOT_DIR}/scripts/start-termux.sh" "${DIST_DIR}/start-termux.sh"
cp "${ROOT_DIR}/.env.example" "${DIST_DIR}/.env.example"
chmod +x "${DIST_DIR}/start-termux.sh"

echo ""
echo "Release generado en ${DIST_DIR}:"
ls -lh "${DIST_DIR}"
