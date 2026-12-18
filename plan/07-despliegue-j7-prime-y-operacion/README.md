# Feature 07 — Despliegue J7 Prime y Operación

- **Estado:** `[x]` Completada
- **Dependencias:** [05 — Bot de Telegram FIFO](../05-bot-telegram-fifo/README.md), [06 — Interfaz Web React Embebida](../06-interfaz-web-react-embebida/README.md)

## Objetivo

Empaquetar el binario final (Go + React embebido) para la arquitectura del **Samsung J7 Prime (Termux)**, documentar su puesta en marcha 24/7 en red local y ejecutar una validación completa end-to-end en condiciones reales.

## Tareas

- [x] [01 — Build estático ARM y scripts de despliegue para Termux](./tasks/01-build-estatico-arm-y-script-termux.md)
- [x] [02 — Guía de configuración del Samsung J7 Prime y operación 24/7](./tasks/02-guia-configuracion-j7-prime-y-servicio-24-7.md)
- [x] [03 — Pruebas end-to-end y validación de producción](./tasks/03-pruebas-end-to-end-y-validacion-produccion.md)

## Criterios de cierre de la feature

- El binario corre de forma estable en el Samsung J7 Prime (Termux) sirviendo la UI web en el Wi-Fi local y respondiendo en tiempo real por Telegram (texto y voz).
- La guía operativa permite reiniciar, actualizar, cambiar de proveedor de IA y restaurar backups sin fricción.
