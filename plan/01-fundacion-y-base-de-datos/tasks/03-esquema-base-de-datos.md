# Tarea 03 — Esquema inicial de base de datos

- **Estado:** `[x]` Completada
- **Feature:** [01 — Fundación y Base de Datos](../README.md)
- **Dependencias:** [Tarea 02](./02-motor-sqlite-wal-y-migraciones.md)

## Objetivo

Escribir la migración `0001_initial_schema.sql` con todas las tablas, restricciones de integridad referencial e índices necesarios para v1.

## Alcance y detalles técnicos

Todos los montos monetarios se almacenan como enteros en centavos (`INTEGER` / `int64`) para evitar errores de punto flotante; las tasas de cambio se almacenan como `REAL` positivo (o decimal escalado documentado) junto al monto ya convertido en moneda base.

Tablas a definir:
- `areas`: `id`, `name` (UNIQUE nocase), `sort_order`, `is_active`, `created_at`, `updated_at`.
- `items`: `id`, `area_id` (FK → `areas.id`), `name`, `sort_order`, `is_active`, `created_at`, `updated_at`, `UNIQUE(area_id, name)`.
- `monthly_periods`: `month` (`TEXT PRIMARY KEY`, formato `YYYY-MM` con CHECK), `base_salary_cents` (`INTEGER NOT NULL DEFAULT 0`), `notes`, `created_at`, `updated_at`.
- `variable_incomes`: `id`, `month` (FK → `monthly_periods.month`), `description`, `amount_base_cents`, `original_currency` (nullable), `original_amount_cents` (nullable), `exchange_rate` (nullable), `income_date` (`YYYY-MM-DD`), `source` (`web|telegram`), `created_at`.
- `budget_entries`: `id`, `month` (FK → `monthly_periods.month`), `item_id` (FK → `items.id`), `budgeted_cents` (`INTEGER NOT NULL CHECK >= 0`), `is_paid` (`INTEGER NOT NULL DEFAULT 0`), `paid_at` (nullable), `updated_at`, `UNIQUE(month, item_id)`.
- `expenses`: `id`, `month` (FK → `monthly_periods.month`), `item_id` (FK → `items.id` ON DELETE RESTRICT), `description`, `amount_base_cents` (`INTEGER NOT NULL CHECK > 0`), `original_currency` (nullable), `original_amount_cents` (nullable), `exchange_rate` (nullable), `expense_date` (`YYYY-MM-DD`), `source` (`web|telegram`), `created_at`.
- `bot_state`: `key TEXT PRIMARY KEY`, `value TEXT NOT NULL`, `updated_at`. (Para `telegram_last_update_id` y estado liviano).
- `pending_actions`: `id TEXT PRIMARY KEY`, `chat_id INTEGER NOT NULL`, `action_type TEXT NOT NULL`, `payload_json TEXT NOT NULL`, `summary TEXT NOT NULL`, `status TEXT NOT NULL` (`pending|confirmed|cancelled|expired`), `expires_at DATETIME NOT NULL`, `created_at DATETIME NOT NULL`.

Índices recomendados:
- `idx_expenses_month_item (month, item_id)`
- `idx_expenses_month_date (month, expense_date)`
- `idx_budget_entries_month (month)`
- `idx_variable_incomes_month (month)`
- `idx_pending_actions_chat_status (chat_id, status)`

## Subtareas

- [x] Crear `internal/db/migrations/0001_initial_schema.sql`.
- [x] Agregar checks de integridad (montos válidos, formato `YYYY-MM`, valores válidos de `source` y `status`).
- [x] Escribir test de esquema verificando creación de todas las tablas, FKs activas (ej. insertar gasto con `item_id` inexistente falla) y unicidad de `(month, item_id)` en `budget_entries`.

## Criterios de aceptación

- La migración `0001_initial_schema.sql` se aplica sin errores en SQLite limpio.
- Los tests comprueban las restricciones clave de integridad referencial y checks.
