# Tarea 01 — Inicializar proyecto Go y configuración

- **Estado:** `[x]` Completada
- **Feature:** [01 — Fundación y Base de Datos](../README.md)
- **Dependencias:** Ninguna

## Objetivo

Crear el módulo Go, la estructura base de paquetes bajo `cmd/` e `internal/`, y un cargador de configuración seguro y validado desde variables de entorno / archivo `.env`.

## Alcance y detalles técnicos

- Inicializar `go.mod` (Go 1.22+) y `.gitignore` (ignorando `.env`, `*.db`, `*.db-wal`, `*.db-shm`, `bin/`, `web/node_modules`, `web/dist`).
- Definir `internal/config` con struct tipado y validaciones al arranque:
  - Servidor: `PORT` (default `8080`), `HOST` (default `0.0.0.0`), `DB_PATH` (default `./data/budgeteate.db`).
  - Finanzas: `BASE_CURRENCY` (default `ARS`), `TIMEZONE` (default `America/Argentina/Buenos_Aires`).
  - Seguridad Web: `WEB_PIN` (requerido), `SESSION_SECRET` (autogenerado si no se define o configurable).
  - Telegram: `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_ID` (int64, estricto), `TELEGRAM_ENABLED` (bool para facilitar desarrollo local sin bot).
  - Motor de IA agnóstico: `AI_PROVIDER` (default `gemini`), `AI_MODEL`, `AI_API_KEY`, `AI_BASE_URL` (opcional para futuros endpoints compatibles con OpenAI/Ollama), `AI_TIMEOUT_SECONDS`.
- Crear `.env.example` documentando cada variable.
- Crear `cmd/budgeteate/main.go` con logger estructurado (`log/slog`) y manejo de contexto con `signal.NotifyContext` para apagado limpio.

## Subtareas

- [x] Inicializar `go.mod` y `.gitignore`.
- [x] Implementar `internal/config` con carga de `.env` opcional y validación de campos obligatorios.
- [x] Crear `.env.example` documentado.
- [x] Crear `cmd/budgeteate/main.go` con `slog` y graceful shutdown base.
- [x] Escribir tests unitarios para `internal/config` (valores por defecto, errores por variables faltantes o inválidas).

## Criterios de aceptación

- `go test ./internal/config/...` pasa todos los casos.
- Al iniciar sin variables críticas (ej. `WEB_PIN`), la app falla rápido con un mensaje claro.
- Nunca se loguean secretos (`WEB_PIN`, `TELEGRAM_BOT_TOKEN`, `AI_API_KEY`).
