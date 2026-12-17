# Tarea 04 — Persistencia de offset, reintentos y graceful shutdown

- **Estado:** `[x]` Completada
- **Feature:** [05 — Bot de Telegram FIFO](../README.md)
- **Dependencias:** [Tarea 03](./03-flujos-confirmacion-deshacer-y-comando-backup.md)

## Objetivo

Garantizar que el bot sobreviva reinicios del Samsung J7 Prime y cortes intermitentes de Wi-Fi sin perder mensajes, sin procesar dos veces el mismo gasto y cerrándose ordenadamente al detener el binario.

## Alcance y detalles técnicos

- **Persistencia de offset (`telegram_last_update_id`):**
  - Al iniciar el bot, leer `telegram_last_update_id` desde `bot_state` en SQLite y solicitar `getUpdates(offset = last + 1)`.
  - Por cada update procesado con éxito (o descartado por whitelist), persistir inmediatamente `update_id` en `bot_state`.
  - Si un update falla por error transitorio de red/IA antes de completarse: decidir estrategia segura (ej. notificar error al usuario y avanzar offset para evitar bucles infinitos que dupliquen gastos, registrando el error en logs).
- **Resiliencia de red:**
  - Ante cortes de Wi-Fi o errores de Telegram API en `getUpdates`, aplicar backoff exponencial acotado (ej. 1s → 2s → 4s → ... → máx 30s) cancelable por `ctx.Done()`.
- **Integración en `cmd/budgeteate/main.go`:**
  - Correr servidor HTTP y bot Telegram (si `TELEGRAM_ENABLED=true`) bajo un `errgroup`/contexto compartido.
  - Al recibir `SIGINT`/`SIGTERM`, terminar el update en curso (con timeout prudente) y cerrar HTTP + SQLite limpiamente.

## Subtareas

- [x] Implementar lectura/escritura de `telegram_last_update_id` en `bot_state`.
- [x] Implementar backoff exponencial ante errores de red en el bucle `getUpdates`.
- [x] Cablear el arranque paralelo y apagado limpio del bot junto al servidor HTTP en `cmd/budgeteate/main.go`.
- [x] Escribir tests simulando reinicio del bot (verificando que retoma en `last_update_id + 1`) y corte temporal de red seguido de recuperación.

## Criterios de aceptación

- Reiniciar el proceso nunca vuelve a registrar un gasto ya procesado anteriormente.
- Si se cae la conexión a internet temporalmente, el bot se reconecta automáticamente sin requerir reinicio manual.
