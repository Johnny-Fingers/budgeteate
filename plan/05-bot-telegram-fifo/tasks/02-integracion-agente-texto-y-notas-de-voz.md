# Tarea 02 — Integración con el agente para texto y notas de voz

- **Estado:** `[x]` Completada
- **Feature:** [05 — Bot de Telegram FIFO](../README.md)
- **Dependencias:** [Tarea 01](./01-cliente-long-polling-fifo-y-whitelist.md), [Feature 04 / Tareas 04-05](../../04-motor-ia-agnostico-y-agente/README.md)

## Objetivo

Conectar el consumidor de Telegram con el orquestador agnóstico del agente para procesar mensajes de texto libre y notas de voz, manteniendo una experiencia fluida y con feedback inmediato.

## Alcance y detalles técnicos

- Al recibir un mensaje de texto no-comando:
  - Enviar `sendChatAction("typing")` (y renovarlo si la operación demora más de 4s).
  - Llamar a `agent.HandleTurn(ctx, chatID, text)`.
  - Responder con el texto formateado + botones inline correspondientes (ver Tarea 03).
- Al recibir una nota de voz (`message.Voice != nil`):
  - Verificar duración/tamaño máximo antes de descargar.
  - Enviar `sendChatAction("typing")`.
  - Descargar bytes `.ogg` (`audio/ogg`) vía `GetFile` + `DownloadFile`.
  - Llamar a `agent.HandleAudioTurn(ctx, chatID, audioBytes, "audio/ogg")`.
  - Responder al usuario confirmando qué entendió y qué registró/consultó.
- Mensajes no soportados en v1 (stickers, fotos, videos): responder con un mensaje corto amable indicando que por ahora solo soporta texto y notas de voz.
- Mensajes de error amigables ante fallas del proveedor de IA (`ErrRateLimited` → "El proveedor de IA alcanzó el límite temporal, intentá en un momento", `ErrTimeout` → "Tardó demasiado en responder, intentá de nuevo").

## Subtareas

- [x] Conectar recepción de texto con `agent.HandleTurn` y feedback `typing`.
- [x] Conectar recepción de `message.Voice` con descarga de archivo y `agent.HandleAudioTurn`.
- [x] Mapear errores normalizados de `internal/ai` a mensajes claros en español para el usuario.
- [x] Escribir tests de integración (Telegram mock HTTP + `MockProvider` + SQLite temporal) cubriendo mensaje de texto y nota de voz.

## Criterios de aceptación

- Enviar un mensaje de texto o una nota de voz simulada registra el gasto en SQLite y devuelve la confirmación al chat de Telegram.
- Si el proveedor de IA devuelve error o timeout, el bot informa al usuario sin caerse ni trabar la cola FIFO.
