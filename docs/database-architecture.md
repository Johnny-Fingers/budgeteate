# Arquitectura de la Base de Datos — Budgeteate

Motor: **SQLite 3** vía driver pure-Go (`github.com/ncruces/go-sqlite3`, sin CGO y compatible con seccomp de Android 8.1).
Migración inicial: [`internal/db/migrations/0001_initial_schema.sql`](../internal/db/migrations/0001_initial_schema.sql).

---

## Diagrama Entidad-Relación (ERD)

```mermaid
erDiagram
    areas {
        INTEGER id PK
        TEXT name UK "NOCASE, no vacío"
        INTEGER sort_order
        INTEGER is_active "0 o 1 (soft-archive)"
        TEXT created_at
        TEXT updated_at
    }

    items {
        INTEGER id PK
        INTEGER area_id FK "ON DELETE RESTRICT"
        TEXT name "UNIQUE(area_id, name) NOCASE"
        INTEGER sort_order
        INTEGER is_active "0 o 1 (soft-archive)"
        TEXT created_at
        TEXT updated_at
    }

    monthly_periods {
        TEXT month PK "YYYY-MM"
        INTEGER base_salary_cents ">= 0"
        TEXT notes
        TEXT created_at
        TEXT updated_at
    }

    variable_incomes {
        INTEGER id PK
        TEXT month FK "ON DELETE RESTRICT"
        TEXT description
        INTEGER amount_base_cents "> 0"
        TEXT original_currency "nullable, ISO-3"
        INTEGER original_amount_cents "nullable, > 0"
        REAL exchange_rate "nullable, > 0"
        TEXT income_date "YYYY-MM-DD"
        TEXT source "web | telegram"
        TEXT created_at
    }

    budget_entries {
        INTEGER id PK
        TEXT month FK "UNIQUE(month, item_id)"
        INTEGER item_id FK "ON DELETE RESTRICT"
        INTEGER budgeted_cents ">= 0"
        INTEGER is_paid "0 o 1"
        TEXT paid_at "nullable"
        TEXT updated_at
    }

    expenses {
        INTEGER id PK
        TEXT month FK "ON DELETE RESTRICT"
        INTEGER item_id FK "ON DELETE RESTRICT"
        TEXT description
        INTEGER amount_base_cents "> 0"
        TEXT original_currency "nullable, ISO-3"
        INTEGER original_amount_cents "nullable, > 0"
        REAL exchange_rate "nullable, > 0"
        TEXT expense_date "YYYY-MM-DD"
        TEXT source "web | telegram"
        TEXT created_at
    }

    bot_state {
        TEXT key PK "ej. telegram_last_update_id"
        TEXT value
        TEXT updated_at
    }

    pending_actions {
        TEXT id PK
        INTEGER chat_id
        TEXT action_type
        TEXT payload_json
        TEXT summary
        TEXT status "pending | confirmed | cancelled | expired"
        TEXT expires_at
        TEXT created_at
    }

    schema_migrations {
        TEXT version PK "ej. 0001_initial_schema.sql"
        TEXT applied_at
    }

    areas ||--o{ items : "contiene"
    monthly_periods ||--o{ variable_incomes : "registra"
    monthly_periods ||--o{ budget_entries : "planifica"
    monthly_periods ||--o{ expenses : "acumula"
    items ||--o{ budget_entries : "presupuesta"
    items ||--o{ expenses : "clasifica"
```

---

## Convenciones y Configuración de SQLite

| Aspecto | Decisión | Motivo |
|---|---|---|
| **Montos monetarios** | `INTEGER` en centavos (`*_cents`) | Evita errores de redondeo de punto flotante (`REAL`). Ej: `$1.000,50` → `100050`. |
| **Fechas / Períodos** | `TEXT` en ISO-8601 (`YYYY-MM`, `YYYY-MM-DD`, UTC `...Z`) | Ordenables lexicográficamente, legibles y validados con `GLOB` en `CHECK`. |
| **Multimoneda opcional** | `CHECK` todo-o-nada en `expenses` y `variable_incomes` | O los 3 campos (`original_currency`, `original_amount_cents`, `exchange_rate`) son `NULL`, o los 3 están completos. El monto convertido siempre vive en `amount_base_cents`. |
| **Integridad referencial** | `PRAGMA foreign_keys = ON` + `ON DELETE RESTRICT` | Impide borrar áreas, ítems o meses con movimientos históricos; el catálogo usa `is_active = 0` (soft-archive). |
| **Concurrencia en J7 Prime** | `PRAGMA journal_mode = WAL`, `synchronous = NORMAL`, `busy_timeout = 5000`, `MaxOpenConns(1)` | Evita bloqueos `SQLITE_BUSY` entre la UI web y el bot de Telegram y habilita backups en caliente con `VACUUM INTO`. |

---

## Grupos de Tablas y Reglas de Negocio

### 1. Catálogo jerárquico (`areas`, `items`)
- Representa la taxonomía **Área → Ítem** (ej. *Vivienda → Alquiler, Expensas, Electricidad, Agua*).
- Los nombres usan `COLLATE NOCASE` para impedir duplicados como `"Vivienda"` y `"vivienda"`.
- Cuando un rubro deja de usarse, se archiva (`is_active = 0`) para ocultarlo de altas nuevas sin alterar métricas pasadas.

### 2. Períodos e Ingresos (`monthly_periods`, `variable_incomes`)
- `monthly_periods` ancla cada mes (`YYYY-MM`) y guarda el **Sueldo del mes** (`base_salary_cents`).
- `variable_incomes` registra cada ingreso extra del mes (con soporte opcional de moneda extranjera).
- **Fórmula:** `Total Ingresos(mes) = base_salary_cents + SUM(variable_incomes.amount_base_cents)`.

### 3. Presupuesto mensual y Gastos (`budget_entries`, `expenses`)
- `budget_entries` asigna un monto presupuestado único por `(month, item_id)` y el flag `is_paid` (`0` o `1`, con timestamp `paid_at`).
- `expenses` guarda cada gasto real asociado a un `month` y un `item_id`, registrando su origen (`web` o `telegram`).
- **Fórmulas clave del mes:**
  - `Saldo actual = Total Ingresos − SUM(expenses.amount_base_cents)`
  - `Pendiente(item) = 0` si `is_paid = 1`; en caso contrario `MAX(0, budgeted_cents − SUM(expenses del ítem en el mes))`
  - `Gastos pendientes = SUM(Pendiente(item))` sobre los `budget_entries` del mes
  - `Proyección de cierre = Saldo actual − Gastos pendientes`

### 4. Operación del Bot y Agente (`bot_state`, `pending_actions`)
- `bot_state`: almacén clave-valor liviano (principalmente `telegram_last_update_id` para garantizar procesamiento **FIFO** sin duplicados tras reinicios).
- `pending_actions`: persiste acciones sensibles propuestas por el agente de IA (borrados, ediciones, creación de ítems o ajustes de presupuesto) hasta que el usuario toque **Confirmar / Cancelar** en Telegram o expiren.

### 5. Control de Esquema (`schema_migrations`)
- Registra cada archivo SQL aplicado desde `internal/db/migrations/` (embebido con `go:embed`).

---

## Índices y Patrones de Consulta

| Índice | Tabla / Columnas | Consulta principal que acelera |
|---|---|---|
| `idx_items_area` | `items (area_id, sort_order)` | Construcción del árbol Área → Ítems en web y prompt del agente. |
| `idx_variable_incomes_month` | `variable_incomes (month, income_date)` | Listado y suma de ingresos variables del mes y serie evolutiva. |
| `idx_budget_entries_month` | `budget_entries (month)` | Carga del presupuesto mensual y cálculo de gastos pendientes. |
| `idx_expenses_month_item` | `expenses (month, item_id)` | Agregación de gastado por ítem y alertas de sobregiro al cargar un gasto. |
| `idx_expenses_month_date` | `expenses (month, expense_date DESC)` | Listado cronológico de movimientos en la web y búsquedas recientes del agente. |
| `idx_pending_actions_chat_status` | `pending_actions (chat_id, status)` | Recuperación o cancelación de confirmaciones pendientes en Telegram. |

---

## Cómo evolucionar el esquema en el futuro

1. Nunca editar `0001_initial_schema.sql` una vez aplicada en una base real.
2. Agregar un nuevo archivo secuencial en `internal/db/migrations/` (ej. `0002_add_example.sql`).
3. Al reiniciar el binario, `db.Migrate` ejecutará la nueva migración dentro de una transacción y la registrará en `schema_migrations`.
4. Antes de aplicar migraciones en el J7 Prime, generar un respaldo con `/backup` en Telegram o desde la UI web.
