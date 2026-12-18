# Tarea 02 — Guía de configuración del Samsung J7 Prime y operación 24/7

- **Estado:** `[x]` Completada
- **Feature:** [07 — Despliegue J7 Prime y Operación](../README.md)
- **Dependencias:** [Tarea 01](./01-build-estatico-arm-y-script-termux.md)

## Objetivo

Documentar una guía práctica paso a paso en `docs/j7-prime-setup.md` para dejar el Samsung J7 Prime operando como mini-servidor casero confiable 24/7 y explicar cómo cambiar de proveedor de IA o restaurar un backup cuando sea necesario.

## Alcance y detalles técnicos

Contenido de `docs/j7-prime-setup.md`:
1. **Instalación de Termux en Android 7/8:** instalación desde F-Droid / build legacy de Termux en GitHub (no Play Store) y verificación de arquitectura con `uname -m` para elegir `armv7` vs `arm64`.
2. **Estabilidad 24/7 en Android:**
   - Desactivar optimización de batería / Doze para Termux.
   - Mantener Wi-Fi activo en suspensión y usar `termux-wake-lock`.
   - Ejecutar con `tmux` (o `termux-services` / `Termux:Boot`) + `openssh` para transferir actualizaciones por `scp`.
   - Configurar reserva DHCP (IP fija local) para el J7 Prime en el router hogareño (ej. `http://192.168.1.50:8080`).
3. **Cuidado de hardware/batería:** recomendaciones prácticas para evitar degradación/hinchazón de batería enchufada 24/7 (temporizador de carga/enchufe inteligente o chequeo periódico).
4. **Configuración de Telegram y Gemini:** creación del bot con `@BotFather`, obtención de `TELEGRAM_ALLOWED_USER_ID`, generación de API key en Google AI Studio y armado del `.env`.
5. **Cómo cambiar de motor de IA:** pasos para cambiar `AI_PROVIDER` / `AI_MODEL` / `AI_API_KEY` (y cómo sumar un nuevo adaptador bajo `internal/ai/providers/`).
6. **Procedimiento de backup y restauración:** uso de `/backup` en Telegram, descarga desde la web y cómo restaurar un `.db` en caso de falla del teléfono.

## Subtareas

- [x] Redactar `docs/j7-prime-setup.md` cubriendo los 6 bloques anteriores de forma clara y directa.
- [x] Revisar que todos los comandos y nombres de variables coincidan exactamente con `internal/config` y `scripts/`.

## Criterios de aceptación

- La guía es autocontenida y permite configurar el J7 Prime desde cero y restaurar un backup en menos de 10 minutos.
