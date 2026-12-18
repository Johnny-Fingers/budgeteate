#!/usr/bin/env bash
# Script de arranque para Budgeteate dentro de Termux (Samsung J7 Prime).
set -euo pipefail

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$APP_DIR"

if [[ ! -x "./budgeteate" ]]; then
  echo "Error: no se encontró ./budgeteate ejecutable en ${APP_DIR}." >&2
  echo "Verificá haber copiado el binario (armv7 o arm64) como ./budgeteate y corrido: chmod +x budgeteate" >&2
  exit 1
fi

if [[ ! -f "./.env" ]]; then
  echo "Error: falta el archivo .env en ${APP_DIR}." >&2
  echo "Copiá la plantilla y completá tus claves:" >&2
  echo "  cp .env.example .env && nano .env" >&2
  exit 1
fi

mkdir -p "${APP_DIR}/data" "${APP_DIR}/logs"

# Evita que Android suspenda el CPU mientras el servidor corre en segundo plano.
if command -v termux-wake-lock >/dev/null 2>&1; then
  termux-wake-lock || true
  trap 'termux-wake-unlock >/dev/null 2>&1 || true' EXIT
fi

# Usa los certificados TLS actualizados de Termux (crítico en Android 7/8 donde los CA del sistema caducaron).
if [[ -z "${SSL_CERT_FILE:-}" && -n "${PREFIX:-}" && -f "${PREFIX}/etc/tls/cert.pem" ]]; then
  export SSL_CERT_FILE="${PREFIX}/etc/tls/cert.pem"
fi

echo "==> Iniciando Budgeteate desde ${APP_DIR}..."
exec ./budgeteate -env "${APP_DIR}/.env"
