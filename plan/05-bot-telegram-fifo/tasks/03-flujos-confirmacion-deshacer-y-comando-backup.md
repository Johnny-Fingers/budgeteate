# Tarea 03 — Flujos de confirmación, botón deshacer y comando /backup

- **Estado:** `[x]` Completada
- **Feature:** [05 — Bot de Telegram FIFO](../README.md)
- **Dependencias:** [Tarea 02](./02-integracion-agente-texto-y-notas-de-voz.md), [Feature 03 / Tarea 04](../../03-api-http-autenticacion-y-backups/tasks/04-servicio-backup-sqlite-y-endpoint.md)

## Objetivo

Implementar la interactividad por botones inline en Telegram para deshacer altas directas y confirmar/cancelar acciones sensibles, además del comando `/backup` para resguardar SQLite desde el chat.

## Alcance y detalles técnicos

- **Botón "Deshacer" (altas directas):**
  - Cuando `AgentResponse.UndoActions` no está vacío (ej. se guardó el gasto #42), adjuntar botón inline: `↩️ Deshacer` con `callback_data = "undo:expense:42"` (o `undo:var_income:15`).
  - Al tocar el botón: ejecutar `agent.ExecuteUndo`, responder `AnswerCallbackQuery`, quitar el botón del mensaje original y actualizar/enviar confirmación ("Gasto #42 eliminado").
- **Botones "Confirmar / Cancelar" (acciones pendientes):**
  - Cuando `AgentResponse.PendingConfirmations` tiene una acción pendiente, adjuntar: `✅ Confirmar` (`confirm:<action_id>`) y `❌ Cancelar` (`cancel:<action_id>`).
  - Al tocar `Confirmar`: ejecutar `agent.ConfirmAction`, deshabilitar botones y notificar resultado.
  - Al tocar `Cancelar`: ejecutar `agent.CancelAction`, deshabilitar botones y notificar cancelación.
  - Si la acción expiró o ya fue procesada: informar suavemente sin error.
- **Comando `/backup`:**
  - Invoca `BackupService.CreateSnapshot(ctx)` (el mismo servicio que la web).
  - Envía el archivo `.db` vía `SendDocument` al chat privado del dueño con caption incluyendo fecha/hora y tamaño.
  - Ejecuta `defer cleanup()` para no acumular temporales en el J7 Prime.

## Subtareas

- [x] Construir `InlineKeyboardMarkup` a partir de `UndoActions` y `PendingConfirmations`.
- [x] Implementar router de `callback_query` (`undo:*`, `confirm:*`, `cancel:*`) con limpieza de botones tras uso.
- [x] Implementar comando `/backup` conectado a `BackupService`.
- [x] Escribir tests de integración verificando clic en "Deshacer" (el gasto desaparece de SQLite), clic en "Confirmar"/"Cancelar" y comando `/backup` enviando archivo SQLite válido.

## Criterios de aceptación

- Tocar "Deshacer" revierte el gasto recién creado sin invocar al LLM.
- `/backup` envía una copia consistente de SQLite al chat privado y elimina el archivo temporal del disco.
