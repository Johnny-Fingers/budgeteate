# Tarea 04 — Transacciones de gastos, multimoneda y alertas de límite

- **Estado:** `[x]` Completada
- **Feature:** [02 — Dominio y Motor Financiero](../README.md)
- **Dependencias:** [Tarea 01](./01-gestion-areas-e-items-catalogo.md), [Tarea 03](./03-presupuesto-mensual-y-clonacion.md)

## Objetivo

Implementar el CRUD de gastos con soporte de moneda base y moneda extranjera opcional, filtros de búsqueda, y cálculo inmediato del estado presupuestario del ítem afectado (para disparar alertas contextuales en Telegram y la web).

## Alcance y detalles técnicos

- Servicio `internal/service/expense.go`:
  - `CreateExpense(ctx, input) (CreateExpenseResult, error)`:
    - Deriva `month` (`YYYY-MM`) a partir de `expense_date` (si no se envía fecha, usa hoy en `TIMEZONE` configurada) y asegura `monthly_periods`.
    - Soporta moneda base directa o moneda extranjera (`original_currency`, `original_amount_cents`, `exchange_rate` → calcula `amount_base_cents`).
    - Devuelve el gasto creado + `ItemBudgetAlert` con: `budgeted_cents`, `spent_cents_after`, `percent_used`, `status` (`no_budget | ok | warning_80 | exceeded`).
  - `UpdateExpense(ctx, id, input)`: permite corregir monto, descripción, fecha o ítem (recalculando `month` si cambia la fecha).
  - `DeleteExpense(ctx, id)`: borrado usado tanto desde la web como desde el botón "Deshacer" de Telegram.
  - `ListExpenses(ctx, filter)`: filtros por `month`, `area_id`, `item_id`, `query` (búsqueda en descripción), orden descendente por fecha y creación.
  - `GetExpenseByID(ctx, id)`.

## Subtareas

- [x] Implementar repositorio SQLite para `expenses` con filtros dinámicos seguros (queries parametrizadas).
- [x] Implementar `ExpenseService` con lógica de conversión multimoneda y cálculo de `ItemBudgetAlert`.
- [x] Escribir tests unitarios/integración para: gasto en moneda base, gasto en USD convertido a ARS, alertas `ok` / `warning_80` / `exceeded` / `no_budget`, edición de fecha entre meses y borrado.

## Criterios de aceptación

- Al cargar un gasto que lleva el consumo del ítem al 85% del presupuesto, `CreateExpense` retorna `status = warning_80`; si supera el 100%, retorna `status = exceeded` con el monto excedido exacto.
- Un gasto en moneda extranjera guarda simultáneamente el monto original, la moneda, la cotización y el monto convertido en moneda base.
