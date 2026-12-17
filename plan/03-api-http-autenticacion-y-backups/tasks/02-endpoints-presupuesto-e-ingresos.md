# Tarea 02 — Endpoints de catálogo, ingresos y presupuesto

- **Estado:** `[x]` Completada
- **Feature:** [03 — API HTTP, Autenticación y Backups](../README.md)
- **Dependencias:** [Tarea 01](./01-servidor-http-y-auth-pin.md), [Feature 02 / Tareas 01-03](../../02-dominio-y-motor-financiero/README.md)

## Objetivo

Exponer mediante REST la gestión de áreas, ítems, ingresos del mes (sueldo + variables) y presupuesto mensual (incluyendo toggle de `pagado` y clonación del mes anterior).

## Alcance y detalles técnicos

Endpoints protegidos:
- **Catálogo:**
  - `GET /api/catalog` (`?include_inactive=true|false`)
  - `POST /api/areas`, `PATCH /api/areas/{id}`, `DELETE /api/areas/{id}` (archiva)
  - `POST /api/items`, `PATCH /api/items/{id}`, `DELETE /api/items/{id}` (archiva)
- **Ingresos mensuales (`YYYY-MM`):**
  - `GET /api/months/{month}/incomes`
  - `PUT /api/months/{month}/salary` (`{"base_salary_cents": ...}`)
  - `POST /api/months/{month}/variable-incomes`
  - `PATCH /api/variable-incomes/{id}`
  - `DELETE /api/variable-incomes/{id}`
- **Presupuesto mensual (`YYYY-MM`):**
  - `PUT /api/months/{month}/budget/{itemId}` (`{"budgeted_cents": ...}`)
  - `PATCH /api/months/{month}/budget/{itemId}/paid` (`{"is_paid": true|false}`)
  - `DELETE /api/months/{month}/budget/{itemId}`
  - `POST /api/months/{month}/budget/clone` (`{"source_month": "...", "overwrite": false}`)

## Subtareas

- [x] Implementar handlers de catálogo (`internal/http/handlers_catalog.go`).
- [x] Implementar handlers de ingresos mensuales (`internal/http/handlers_incomes.go`).
- [x] Implementar handlers de presupuesto y clonación (`internal/http/handlers_budget.go`).
- [x] Escribir tests `httptest` de punta a punta cubriendo creación de área/ítem, carga de sueldo + ingreso extra, carga de presupuesto, marcado como pagado y clonación al mes siguiente.

## Criterios de aceptación

- Todos los endpoints validan payload JSON y devuelven códigos HTTP apropiados.
- Los tests `httptest` sobre DB temporal pasan en verde.
