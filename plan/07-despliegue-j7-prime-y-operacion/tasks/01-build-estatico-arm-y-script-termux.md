# Tarea 01 — Build estático ARM y scripts de despliegue para Termux

- **Estado:** `[x]` Completada
- **Feature:** [07 — Despliegue J7 Prime y Operación](../README.md)
- **Dependencias:** [Feature 05 completada](../../05-bot-telegram-fifo/README.md), [Feature 06 completada](../../06-interfaz-web-react-embebida/README.md)

## Objetivo

Automatizar el empaquetado completo (frontend React embebido + binario Go estático para ARMv7 y ARM64) y crear scripts simples para copiar y ejecutar la app en Termux sobre el Samsung J7 Prime.

## Alcance y detalles técnicos

- Script `scripts/build-release.sh` (e integración en `Makefile`):
  - Compila `web/` (`npm ci && npm run build`).
  - Genera binarios estáticos con `CGO_ENABLED=0`:
    - `dist/budgeteate-linux-armv7` (para Android 32-bit userspace, habitual en J7 Prime SM-G610M/F).
    - `dist/budgeteate-linux-arm64` (por si corre ROM/userspace 64-bit).
    - `dist/budgeteate-linux-amd64` (para tu PC Linux).
- Script `scripts/start-termux.sh`:
  - Adquiere `termux-wake-lock` (si está disponible) para evitar que Android suspenda el CPU.
  - Carga `.env`, crea directorio `./data` y `./logs`, y ejecuta `./budgeteate` con rotación básica de logs o salida limpia para `tmux` / `termux-services`.
- Script/instrucción de despliegue por `scp` (vía `sshd` de Termux) o cable USB (`adb push`) para actualizar el binario en segundos.

## Subtareas

- [x] Crear `scripts/build-release.sh` y target `make release` en `Makefile`.
- [x] Crear `scripts/start-termux.sh` listo para Termux.
- [x] Verificar que los binarios ARMv7 y ARM64 incluyen correctamente los assets de `web/dist` embebidos.

## Criterios de aceptación

- `make release` genera los binarios autocontenidos sin errores ni dependencias de librerías compartidas.
- El archivo de arranque es portable en Termux sin requerir root ni Docker.
