# Tarea 05 — Motor de métricas, proyección de cierre y serie evolutiva

- **Estado:** `[x]` Completada
- **Feature:** [02 — Dominio y Motor Financiero](../README.md)
- **Dependencias:** [Tarea 02](./02-ingresos-mensuales-sueldo-y-variables.md), [Tarea 03](./03-presupuesto-mensual-y-clonacion.md), [Tarea 04](./04-transacciones-gastos-y-multimoneda.md)

## Objetivo

Implementar el motor único de métricas financieras reutilizado por la API web y por las herramientas del agente de IA, garantizando 100% de consistencia en los números mostrados en ambos canales.

## Alcance y detalles técnicos

- Servicio `internal/service/metrics.go`:
  - `GetMonthlyDashboard(ctx, month)`:
    - `base_salary_cents`, `variable_income_cents`, `total_income_cents`
    - `total_spent_cents`: suma de todos los gastos del mes (incluyendo ítems sin presupuesto si los hubiera).
    - `current_balance_cents`: `total_income_cents - total_spent_cents`.
    - `total_budgeted_cents`: suma de `budgeted_cents` del mes.
    - `pending_expenses_cents`: suma sobre todos los ítems presupuestados del mes donde `is_paid == false` de `max(0, budgeted_cents - spent_in_item_cents)`.
    - `projected_closing_balance_cents`: `current_balance_cents - pending_expenses_cents`.
    - `areas`: desglose jerárquico por Área → Ítems con `budgeted_cents`, `spent_cents`, `pending_cents`, `variance_cents` (`spent - budgeted`), `is_paid`, `percent_used`, y subtotales por área.
  - `GetEvolutionSeries(ctx, endMonth, countMonths)`:
    - Devuelve serie ordenada cronológicamente de los últimos `countMonths` (ej. 6 o 12 meses), incluyendo meses sin movimientos en `0` para que la curva no tenga huecos.
    - Por cada mes: `month`, `total_income_cents`, `total_spent_cents`, `net_balance_cents`, `income_delta_pct`, `spent_delta_pct` (variación respecto al mes anterior).

## Subtareas

- [x] Implementar consultas agregadas SQLite eficientes para dashboard mensual y serie evolutiva.
- [x] Implementar `MetricsService.GetMonthlyDashboard` y `MetricsService.GetEvolutionSeries`.
- [x] Escribir batería completa de tests verificando las reglas exactas:
  - Ítem `ropa` presupuestado $20.000, gastado $10.000, `is_paid=false` → pendiente = $10.000.
  - Ítem `luz` presupuestado $40.000, gastado $35.000, `is_paid=true` → pendiente = $0.
  - Ítem `super` presupuestado $100.000, gastado $120.000, `is_paid=false` → pendiente = $0 (no negativo!), desvío = +$20.000.
  - Gasto en ítem sin entrada de presupuesto ese mes → suma en `total_spent_cents` y aparece visible en el desglose.
  - Serie evolutiva de 6 meses con meses intermedios vacíos.

## Criterios de aceptación

- Todos los casos borde de las fórmulas pasan con precisión exacta en centavos.
- Tanto la futura API HTTP como las herramientas del agente consumirán únicamente este servicio (sin recalcular métricas por fuera).
