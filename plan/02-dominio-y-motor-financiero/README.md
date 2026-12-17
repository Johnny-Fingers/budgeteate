# Feature 02 — Dominio y Motor Financiero

- **Estado:** `[ ]` Pendiente
- **Dependencias:** [01 — Fundación y Base de Datos](../01-fundacion-y-base-de-datos/README.md)

## Objetivo

Implementar toda la lógica de negocio financiera en `internal/domain`, `internal/repository` e `internal/service` de forma independiente de HTTP y Telegram, garantizando cálculos exactos y testeados para áreas/ítems, ingresos, presupuesto mensual, gastos multimoneda y métricas/proyecciones.

## Tareas

- [ ] [01 — Gestión de áreas e ítems (catálogo)](./tasks/01-gestion-areas-e-items-catalogo.md)
- [ ] [02 — Ingresos mensuales: sueldo del mes e ingresos variables](./tasks/02-ingresos-mensuales-sueldo-y-variables.md)
- [ ] [03 — Presupuesto mensual, flag pagado y clonación](./tasks/03-presupuesto-mensual-y-clonacion.md)
- [ ] [04 — Transacciones de gastos, multimoneda y alertas de límite](./tasks/04-transacciones-gastos-y-multimoneda.md)
- [ ] [05 — Motor de métricas, proyección de cierre y serie evolutiva](./tasks/05-motor-metricas-proyeccion-y-evolucion.md)

## Criterios de cierre de la feature

- Toda la lógica financiera está encapsulada en `internal/service` y probada con tests unitarios/integración sobre SQLite real en `t.TempDir()`.
- Las fórmulas de ingresos totales, saldo actual, gastos pendientes, proyección de cierre y serie evolutiva están cubiertas con tests de casos borde (ítems pagados parciales, sobregiros, meses vacíos, multimoneda).
