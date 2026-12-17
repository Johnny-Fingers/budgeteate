# Tarea 03 — Endpoints de gastos y métricas

- **Estado:** `[x]` Completada
- **Feature:** [03 — API HTTP, Autenticación y Backups](../README.md)
- **Dependencias:** [Tarea 01](./01-servidor-http-y-auth-pin.md), [Feature 02 / Tareas 04-05](../../02-dominio-y-motor-financiero/README.md)

## Objetivo

Exponer los endpoints REST para listar, crear, editar y eliminar gastos, así como consultar el dashboard mensual y la serie histórica evolutiva.

## Alcance y detalles técnicos

Endpoints protegidos:
- **Gastos:**
  - `GET /api/expenses?month=YYYY-MM&area_id=&item_id=&q=`
  - `POST /api/expenses` (retorna gasto creado + alerta de presupuesto `alert`)
  - `PATCH /api/expenses/{id}`
  - `DELETE /api/expenses/{id}`
- **Métricas:**
  - `GET /api/metrics/monthly?month=YYYY-MM` (retorna dashboard completo: ingresos, gastos, saldo actual, gastos pendientes, proyección de cierre y desglose por área/ítem)
  - `GET /api/metrics/evolution?end_month=YYYY-MM&months=12` (retorna serie mensual para gráfica evolutiva)

## Subtareas

- [x] Implementar handlers de gastos (`internal/http/handlers_expenses.go`).
- [x] Implementar handlers de métricas (`internal/http/handlers_metrics.go`).
- [x] Escribir tests `httptest` validando filtros de gastos, carga multimoneda, respuesta de alertas, dashboard mensual y serie evolutiva.

## Criterios de aceptación

- Los payloads de métricas coinciden exactamente con el modelo de negocio y son directamente consumibles por el frontend React sin cálculos duplicados.
