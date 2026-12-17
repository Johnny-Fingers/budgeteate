# Feature 05 — Bot de Telegram FIFO

- **Estado:** `[x]` Completada
- **Dependencias:** [03 — API HTTP, Autenticación y Backups (Tarea 04)](../03-api-http-autenticacion-y-backups/tasks/04-servicio-backup-sqlite-y-endpoint.md), [04 — Motor de IA Agnóstico y Agente](../04-motor-ia-agnostico-y-agente/README.md)

## Objetivo

Construir un cliente liviano de Telegram Bot API por **long-polling saliente en orden estricto FIFO**, restringido exclusivamente a tu `user_id` autorizado, con soporte para texto libre, notas de voz, botones inline de confirmación/deshacer, comando `/backup` y resiliencia frente a cortes de Wi-Fi o reinicios del J7 Prime.

## Tareas

- [x] [01 — Cliente long-polling FIFO y whitelist de usuario](./tasks/01-cliente-long-polling-fifo-y-whitelist.md)
- [x] [02 — Integración con el agente para texto y notas de voz](./tasks/02-integracion-agente-texto-y-notas-de-voz.md)
- [x] [03 — Flujos de confirmación, botón deshacer y comando /backup](./tasks/03-flujos-confirmacion-deshacer-y-comando-backup.md)
- [x] [04 — Persistencia de offset, reintentos y graceful shutdown](./tasks/04-manejo-errores-reintentos-y-persistencia-offset.md)

## Criterios de cierre de la feature

- El bot procesa mensajes uno por uno en orden FIFO estricto sin abrir puertos de red.
- Mensajes de cualquier `user_id` distinto de `TELEGRAM_ALLOWED_USER_ID` son ignorados completamente.
- Texto, notas de voz, botones inline ("Deshacer", "Confirmar", "Cancelar") y `/backup` funcionan de punta a punta.
