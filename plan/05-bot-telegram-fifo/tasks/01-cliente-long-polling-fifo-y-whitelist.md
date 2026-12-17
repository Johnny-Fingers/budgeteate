# Tarea 01 — Cliente long-polling FIFO y whitelist de usuario

- **Estado:** `[x]` Completada
- **Feature:** [05 — Bot de Telegram FIFO](../README.md)
- **Dependencias:** [Feature 01 / Tarea 01](../../01-fundacion-y-base-de-datos/tasks/01-inicializar-proyecto-go-y-config.md)

## Objetivo

Implementar un cliente HTTP liviano para Telegram Bot API (usando `net/http` estándar), el bucle secuencial FIFO de `getUpdates` y el filtro estricto de autorización por `user_id`.

## Alcance y detalles técnicos

- Cliente en `internal/telegram/client.go`:
  - `GetUpdates(ctx, offset, timeoutSec)` (long-polling de ~30s).
  - `SendMessage(ctx, chatID, text, inlineKeyboard?)` (con fallback a texto plano si falla parseo Markdown).
  - `EditMessageReplyMarkup` / `EditMessageText` (para desactivar botones usados).
  - `AnswerCallbackQuery`.
  - `SendChatAction(ctx, chatID, "typing")`.
  - `GetFile(ctx, fileID)` y `DownloadFile(ctx, filePath)` (para notas de voz).
  - `SendDocument(ctx, chatID, filename, reader, caption)` (multipart para `/backup`).
- Seguridad estricta:
  - Antes de cualquier procesamiento (tanto en `message` como en `callback_query`), validar `from.id == TELEGRAM_ALLOWED_USER_ID`.
  - Si no coincide, descartar silenciosamente (sin responder nada) y registrar evento `slog.Warn` con `user_id`.
- Comandos determinísticos (sin consumir LLM):
  - `/start` y `/help`: bienvenida y ejemplos breves de uso.
  - `/mes`: atajo rápido al resumen del mes actual (directo desde `MetricsService`).
  - `/cancelar`: limpia la memoria conversacional corta y cancela confirmaciones pendientes del chat.
- Ordenamiento estricto: procesar el slice de updates en orden secuencial (un solo goroutine consumidor) asegurando **FIFO estricto** del mensaje más antiguo al más nuevo.

## Subtareas

- [x] Implementar cliente HTTP liviano de Telegram con `baseURL` inyectable para tests.
- [x] Implementar bucle consumidor secuencial FIFO y filtro estricto de whitelist.
- [x] Implementar comandos rápidos `/start`, `/help`, `/mes`, `/cancelar`.
- [x] Escribir tests con `httptest.Server` verificando orden FIFO de procesamiento y rechazo silencioso de usuarios no autorizados.

## Criterios de aceptación

- Un usuario distinto al autorizado nunca dispara llamadas al agente ni recibe respuestas.
- Si llegan 3 updates en un mismo batch de `getUpdates`, se procesan estrictamente en orden `update_id` ascendente (FIFO).
