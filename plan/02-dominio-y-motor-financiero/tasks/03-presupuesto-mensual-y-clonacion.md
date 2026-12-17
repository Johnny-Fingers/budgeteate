# Tarea 03 — Presupuesto mensual, flag pagado y clonación

- **Estado:** `[x]` Completada
- **Feature:** [02 — Dominio y Motor Financiero](../README.md)
- **Dependencias:** [Tarea 01](./01-gestion-areas-e-items-catalogo.md), [Tarea 02](./02-ingresos-mensuales-sueldo-y-variables.md)

## Objetivo

Permitir definir el presupuesto por ítem para cada mes (`YYYY-MM`), marcar o desmarcar cada ítem como `pagado`, y clonar el presupuesto de un mes anterior para evitar carga repetitiva.

## Alcance y detalles técnicos

- Servicio `internal/service/budget.go`:
  - `UpsertBudgetEntry(ctx, month, itemID, budgetedCents)`: crea o actualiza el monto presupuestado de un ítem en ese mes (creando `monthly_periods` si no existe).
  - `SetItemPaid(ctx, month, itemID, isPaid bool)`: marca o desmarca el ítem como pagado, registrando `paid_at` cuando pasa a `true` y limpiándolo cuando vuelve a `false`.
  - `DeleteBudgetEntry(ctx, month, itemID)`: elimina la asignación presupuestaria del mes (sin borrar gastos históricos).
  - `CloneFromMonth(ctx, sourceMonth, targetMonth, overwrite bool)`: copia en una transacción las entradas presupuestarias del mes origen al mes destino (solo ítems activos), **siempre reseteando `is_paid = false`** y opcionalmente respetando entradas ya cargadas si `overwrite == false`.
  - `ClonePreviousMonth(ctx, targetMonth, overwrite bool)`: atajo usando `targetMonth.Prev()`.

## Subtareas

- [x] Implementar repositorio SQLite para `budget_entries`.
- [x] Implementar `BudgetService` (`Upsert`, `SetItemPaid`, `Delete`, `CloneFromMonth`).
- [x] Validar montos no negativos y existencia del `item_id`.
- [x] Escribir tests de clonación (mes origen vacío, mes destino parcialmente cargado con `overwrite=false` y `overwrite=true`, verificación de reset de `is_paid`).

## Criterios de aceptación

- Al clonar un mes donde ítems estaban marcados como `pagado`, en el mes destino todos nacen con `is_paid = false`.
- Marcar y desmarcar `is_paid` actualiza correctamente `paid_at` y se refleja inmediatamente en las consultas del mes.
