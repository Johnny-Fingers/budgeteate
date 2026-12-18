#!/usr/bin/env bash
# Sube el binario compilado y scripts al Samsung J7 Prime vía SSH de Termux (puerto 8022).
# Uso: ./scripts/deploy-j7.sh <ip-del-j7> [armv7|arm64]
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Uso: $0 <ip-del-j7> [armv7|arm64]" >&2
  echo "Ejemplo: $0 192.168.1.50 armv7" >&2
  exit 1
fi

J7_IP="$1"
ARCH="${2:-armv7}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_PATH="${ROOT_DIR}/dist/budgeteate-linux-${ARCH}"

if [[ ! -f "$BIN_PATH" ]]; then
  echo "No existe ${BIN_PATH}. Ejecutando make release primero..."
  (cd "$ROOT_DIR" && make release)
fi

echo "==> Creando ~/budgeteate en ${J7_IP}:8022..."
ssh -p 8022 "${J7_IP}" "mkdir -p ~/budgeteate/data ~/budgeteate/logs"

echo "==> Subiendo binario (${ARCH}), start-termux.sh y .env.example..."
scp -P 8022 "$BIN_PATH" "${J7_IP}:~/budgeteate/budgeteate.new"
scp -P 8022 "${ROOT_DIR}/scripts/start-termux.sh" "${J7_IP}:~/budgeteate/start-termux.sh"
scp -P 8022 "${ROOT_DIR}/.env.example" "${J7_IP}:~/budgeteate/.env.example"

ssh -p 8022 "${J7_IP}" "mv ~/budgeteate/budgeteate.new ~/budgeteate/budgeteate && chmod +x ~/budgeteate/budgeteate ~/budgeteate/start-termux.sh"

echo ""
echo "Despliegue completo en ${J7_IP}:~/budgeteate"
echo "Conectate al J7 con: ssh -p 8022 ${J7_IP}"
echo "Y arrancá en tmux con: cd ~/budgeteate && ./start-termux.sh"
