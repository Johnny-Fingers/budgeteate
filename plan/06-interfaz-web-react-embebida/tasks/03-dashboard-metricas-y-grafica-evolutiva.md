# Tarea 03 — Dashboard mensual de métricas y gráfica evolutiva

- **Estado:** `[x]` Completada
- **Feature:** [06 — Interfaz Web React Embebida](../README.md)
- **Dependencias:** [Tarea 02](./02-pantalla-login-pin-y-layout-responsivo.md), [Feature 03 / Tarea 03](../../03-api-http-autenticacion-y-backups/tasks/03-endpoints-gastos-y-metricas.md)

## Objetivo

Construir la pantalla principal (**Resumen**) mostrando de un vistazo todas las métricas financieras clave del mes y la gráfica evolutiva mes a mes de ingresos vs. gastos.

## Alcance y detalles técnicos

- **Tarjetas KPI del mes seleccionado** (consumiendo `GET /api/metrics/monthly`):
  - **Total Ingresos** (con subtítulo desglosando `Sueldo + Variables`).
  - **Gastos Reales** (total cargado en el mes).
  - **Saldo Actual** (`Ingresos − Gastos Reales`, con color semántico positivo/negativo).
  - **Gastos Pendientes** (remanente de ítems no marcados como pagados).
  - **Proyección de Cierre** (`Saldo Actual − Gastos Pendientes`, destacada como indicador clave de fin de mes).
- **Gráfica Evolutiva Mes a Mes** (consumiendo `GET /api/metrics/evolution`):
  - Selector de rango (últimos 6 / 12 meses).
  - Curvas claras comparando **Ingresos** vs. **Gastos** (y línea o tooltip de **Saldo Neto** y variación % mes a mes).
  - Librería ligera y responsiva (ej. Recharts o componente SVG liviano para mantener bundle pequeño en el J7 Prime).
- **Resumen visual por Área:**
  - Barras de progreso por área (`Gastado / Presupuestado`), resaltando en ámbar (≥80%) o rojo (>100%) las áreas en riesgo o sobregiradas.

## Subtareas

- [x] Implementar tarjetas KPI conectadas a `GET /api/metrics/monthly`.
- [x] Implementar gráfica evolutiva de ingresos y gastos conectada a `GET /api/metrics/evolution`.
- [x] Implementar bloque de progreso por área con indicadores de desvío y enlace rápido al detalle del presupuesto.
- [x] Manejar estados vacíos elegantes (mes nuevo sin datos aún, ofreciendo ir a cargar presupuesto o clonar mes anterior).

## Criterios de aceptación

- Los valores mostrados coinciden exactamente con los devueltos por `GET /api/metrics/monthly` y `GET /api/metrics/evolution`.
- La gráfica se adapta sin desbordes tanto en móvil como en escritorio.
