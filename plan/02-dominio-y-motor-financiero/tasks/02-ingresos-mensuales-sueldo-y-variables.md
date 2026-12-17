# Tarea 02 — Ingresos mensuales: sueldo del mes e ingresos variables

- **Estado:** `[x]` Completada
- **Feature:** [02 — Dominio y Motor Financiero](../README.md)
- **Dependencias:** [Feature 01 / Tarea 03](../../01-fundacion-y-base-de-datos/tasks/03-esquema-base-de-datos.md)

## Objetivo

Implementar la gestión de ingresos por período mensual (`YYYY-MM`) siguiendo el modelo acordado: **Sueldo del mes** + **Ingresos variables (extra)** = **Total Ingresos del mes**.

## Alcance y detalles técnicos

- Utilidad de validación/navegación de períodos `domain.Month` (`YYYY-MM`, `Prev()`, `Next()`, validación de formato).
- Utilidad monetaria `domain.Money` (conversión segura decimal ↔ centavos `int64`, conversión de moneda extranjera `round(original_amount * exchange_rate)`).
- Servicio `internal/service/income.go`:
  - `EnsurePeriod(ctx, month)`: asegura la existencia del registro en `monthly_periods`.
  - `SetBaseSalary(ctx, month, amountCents)`: define o actualiza el sueldo del mes.
  - `AddVariableIncome(ctx, input)`: registra un ingreso extra (con soporte opcional de moneda extranjera + cotización → `amount_base_cents`, descripción, fecha y origen `web|telegram`).
  - `UpdateVariableIncome` y `DeleteVariableIncome`.
  - `GetMonthlyIncomeSummary(ctx, month)`: devuelve `base_salary_cents`, lista de `variable_incomes`, `variable_total_cents` y `total_income_cents`.

## Subtareas

- [x] Crear helpers `domain.Month` y `domain.Money` con tests unitarios.
- [x] Implementar repositorio SQLite para `monthly_periods` y `variable_incomes`.
- [x] Implementar `IncomeService` con validaciones (sueldo >= 0, ingreso variable > 0, coherencia de campos multimoneda).
- [x] Escribir tests cubriendo mes sin sueldo, actualización de sueldo, múltiples ingresos variables en moneda base y extranjera, y suma total.

## Criterios de aceptación

- `total_income_cents` equivale siempre a `base_salary_cents + Σ(variable_incomes.amount_base_cents)`.
- Un ingreso variable en moneda extranjera requiere `original_currency`, `original_amount_cents > 0` y `exchange_rate > 0`, y persiste el monto convertido en moneda base.
