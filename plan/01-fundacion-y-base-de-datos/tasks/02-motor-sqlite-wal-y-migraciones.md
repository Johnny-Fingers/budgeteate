# Tarea 02 — Motor SQLite WAL y sistema de migraciones

- **Estado:** `[x]` Completada
- **Feature:** [01 — Fundación y Base de Datos](../README.md)
- **Dependencias:** [Tarea 01](./01-inicializar-proyecto-go-y-config.md)

## Objetivo

Configurar la conexión SQLite pure-Go (`modernc.org/sqlite`) optimizada para el Samsung J7 Prime y un ejecutor determinístico de migraciones SQL embebidas en el binario.

## Alcance y detalles técnicos

- Usar `modernc.org/sqlite` para garantizar compilación sin CGO (`CGO_ENABLED=0`).
- Crear directorio padre del archivo DB automáticamente si no existe.
- Aplicar pragmas al abrir la conexión:
  - `PRAGMA journal_mode = WAL;`
  - `PRAGMA foreign_keys = ON;`
  - `PRAGMA busy_timeout = 5000;`
  - `PRAGMA synchronous = NORMAL;`
- Configurar `db.SetMaxOpenConns(1)` para serializar escrituras en SQLite de forma segura y evitar bloqueos `SQLITE_BUSY` entre HTTP y el bot de Telegram.
- Implementar runner de migraciones en `internal/db`:
  - Carpeta `internal/db/migrations/` embebida con `//go:embed migrations/*.sql`.
  - Tabla `schema_migrations (version TEXT PRIMARY KEY, applied_at DATETIME NOT NULL)`.
  - Aplicar archivos en orden lexicográfico dentro de transacciones individuales, de manera idempotente.

## Subtareas

- [x] Agregar dependencia `modernc.org/sqlite`.
- [x] Implementar `internal/db.Open(path)` con creación de carpeta, pragmas WAL/FK y pool configurado.
- [x] Implementar `internal/db.Migrate(ctx, db)` con `go:embed` y registro en `schema_migrations`.
- [x] Escribir tests con base temporal (`t.TempDir()`) verificando idempotencia (correr `Migrate` dos veces no falla ni duplica versiones) y que `foreign_keys` y `journal_mode=wal` están activos.

## Criterios de aceptación

- `go test ./internal/db/...` pasa en verde sin requerir CGO ni herramientas externas.
- Correr las migraciones múltiples veces sobre la misma DB es completamente idempotente.
