# Feature 01 — Fundación y Base de Datos

- **Estado:** `[x]` Completada
- **Dependencias:** Ninguna

## Objetivo

Dejar lista la base del proyecto Go sin dependencias CGO, la configuración tipada por entorno, el motor SQLite en modo WAL con migraciones embebidas, el esquema completo de base de datos y el pipeline de compilación cruzada para Linux/ARM (Samsung J7 Prime).

## Tareas

- [x] [01 — Inicializar proyecto Go y configuración](./tasks/01-inicializar-proyecto-go-y-config.md)
- [x] [02 — Motor SQLite WAL y sistema de migraciones](./tasks/02-motor-sqlite-wal-y-migraciones.md)
- [x] [03 — Esquema inicial de base de datos](./tasks/03-esquema-base-de-datos.md)
- [x] [04 — Makefile y verificación de cross-compile ARM](./tasks/04-makefile-y-cross-compile-arm.md)

## Criterios de cierre de la feature

- `go test ./...` ejecuta en verde creando una base SQLite temporal y aplicando migraciones limpiamente.
- El binario compila con `CGO_ENABLED=0` para Linux x86_64, ARMv7 (`GOARCH=arm GOARM=7`) y ARM64 (`GOARCH=arm64`).
- Arrancar el binario con un `.env` válido crea el archivo SQLite en modo WAL y termina limpiamente ante `SIGINT`/`SIGTERM`.
