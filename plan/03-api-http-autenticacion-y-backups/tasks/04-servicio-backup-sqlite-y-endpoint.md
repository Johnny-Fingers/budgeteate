# Tarea 04 — Servicio de backup SQLite (VACUUM INTO) y endpoint de descarga

- **Estado:** `[x]` Completada
- **Feature:** [03 — API HTTP, Autenticación y Backups](../README.md)
- **Dependencias:** [Tarea 01](./01-servidor-http-y-auth-pin.md), [Feature 01 / Tarea 02](../../01-fundacion-y-base-de-datos/tasks/02-motor-sqlite-wal-y-migraciones.md)

## Objetivo

Construir un servicio seguro de respaldo en caliente de SQLite (reutilizable por la web y por el comando `/backup` de Telegram) y exponer su descarga protegida vía HTTP.

## Alcance y detalles técnicos

- Servicio `internal/service/backup.go`:
  - `CreateSnapshot(ctx) (filePath string, cleanup func(), err error)`:
    - Crea archivo temporal seguro con nombre `budgeteate-backup-YYYYMMDD-HHMMSS.db`.
    - Ejecuta `VACUUM INTO ?` sobre SQLite, lo que genera una copia 100% consistente e independiente aunque la base principal esté en modo WAL recibiendo tráfico.
    - Retorna la ruta al snapshot y función `cleanup` para borrar el temporal tras enviarlo.
- Endpoint protegido `GET /api/backup/download`:
  - Invoca `CreateSnapshot`, responde con `Content-Type: application/x-sqlite3` y `Content-Disposition: attachment; filename="budgeteate-backup-YYYYMMDD-HHMMSS.db"`, y limpia el archivo temporal con `defer cleanup()`.

## Subtareas

- [x] Implementar `BackupService.CreateSnapshot` usando `VACUUM INTO`.
- [x] Implementar handler `GET /api/backup/download`.
- [x] Escribir test que descarga el backup por HTTP, lo abre como una base SQLite nueva e independiente, ejecuta `PRAGMA integrity_check` y verifica que los datos cargados están presentes.

## Criterios de aceptación

- El archivo descargado pasa `PRAGMA integrity_check` (`ok`) y contiene los datos recientes incluso bajo modo WAL.
- No quedan archivos temporales huérfanos en disco tras la descarga.
