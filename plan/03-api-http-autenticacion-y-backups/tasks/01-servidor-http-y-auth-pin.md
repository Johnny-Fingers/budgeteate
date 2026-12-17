# Tarea 01 — Servidor HTTP y autenticación por PIN

- **Estado:** `[x]` Completada
- **Feature:** [03 — API HTTP, Autenticación y Backups](../README.md)
- **Dependencias:** [Feature 01 / Tarea 01](../../01-fundacion-y-base-de-datos/tasks/01-inicializar-proyecto-go-y-config.md)

## Objetivo

Montar el servidor HTTP estándar de Go (`net/http` con routing nativo de Go 1.22+), helpers de respuesta JSON/errores y el sistema de autenticación simple por PIN/contraseña para red local.

## Alcance y detalles técnicos

- Middleware base: logging de requests (`slog`), recovery de panics, límites de tamaño de body (`http.MaxBytesReader`).
- Autenticación por PIN (`internal/http/auth.go`):
  - `POST /api/auth/login`: recibe `{"pin": "..."}`, compara con `subtle.ConstantTimeCompare` contra `WEB_PIN`.
  - Rate-limit simple en memoria por IP (ej. máximo 5 intentos fallidos por minuto) para evitar fuerza bruta en red local.
  - Emite cookie `HttpOnly`, `SameSite=Lax`, firmada con HMAC-SHA256 (`SESSION_SECRET`) y expiración (ej. 30 días).
  - `POST /api/auth/logout`: limpia la cookie.
  - `GET /api/auth/me`: devuelve `{ "authenticated": true, "base_currency": "ARS" }` o `401`.
  - Middleware `RequireAuth`: protege todos los endpoints `/api/*` privados.
- Endpoint público `GET /api/health` devolviendo estado `ok` y conectividad básica de SQLite.
- Mapeo centralizado de errores de dominio (`ErrValidation` → 400, `ErrNotFound` → 404, `ErrDuplicate` → 409) a JSON consistente `{ "error": "..." }`.

## Subtareas

- [x] Implementar servidor `internal/http/server.go`, helpers JSON y mapeo de errores.
- [x] Implementar autenticación por PIN, firma HMAC de cookie y rate-limit básico.
- [x] Cablear el arranque y graceful shutdown del servidor HTTP en `cmd/budgeteate/main.go`.
- [x] Escribir tests `httptest` para login exitoso, PIN incorrecto, rate-limit, cookie inválida/expirada y acceso a ruta protegida.

## Criterios de aceptación

- Una petición a una ruta protegida sin cookie devuelve `401 Unauthorized`.
- Con login válido, la cookie permite operar las rutas protegidas y `logout` revoca el acceso.
