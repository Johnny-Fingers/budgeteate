# Tarea 04 — Vista de presupuesto mensual, ingresos y catálogo

- **Estado:** `[x]` Completada
- **Feature:** [06 — Interfaz Web React Embebida](../README.md)
- **Dependencias:** [Tarea 02](./02-pantalla-login-pin-y-layout-responsivo.md), [Feature 03 / Tarea 02](../../03-api-http-autenticacion-y-backups/tasks/02-endpoints-presupuesto-e-ingresos.md)

## Objetivo

Construir la vista de **Presupuesto e Ingresos** del mes donde el usuario define su sueldo mensual, registra ingresos variables, organiza su presupuesto por Áreas → Ítems, marca ítems como pagados y clona presupuestos de meses previos.

## Alcance y detalles técnicos

- **Sección Ingresos del Mes:**
  - Input directo con guardado simple para **Ingreso mensual (Sueldo del mes)**.
  - Bloque de **Ingresos variables (extra)** con formulario rápido (descripción, monto, opción moneda extranjera + cotización, fecha) y lista editable/eliminable.
  - Total destacado: `Total Ingresos del mes = Sueldo + Variables`.
- **Sección Presupuesto por Áreas e Ítems:**
  - Botón **"Clonar del mes anterior"** (con confirmación si el mes ya tiene ítems cargados).
  - Acordeón o tarjetas por Área (ej. *Vivienda*, *Alimentación*) mostrando subtotal del área.
  - Por cada Ítem dentro del área:
    - Nombre del ítem
    - Input/edición rápida de **Presupuestado**
    - **Gastado** real del mes + barra de progreso
    - **Pendiente** calculado (en `$0` tachado/verde si está marcado como pagado)
    - Checkbox / toggle directo de **Pagado** (`PATCH .../paid`) que recalcula al instante los gastos pendientes y la proyección de cierre.
- **Gestión de Catálogo:**
  - Modales o controles integrados para crear/renombrar/archivar **Áreas** e **Ítems** sin salir de la vista.

## Subtareas

- [x] Implementar bloque de Ingresos del mes (sueldo + ingresos variables + total).
- [x] Implementar tabla/tarjetas jerárquicas de Presupuesto por Área → Ítems con edición inline de monto presupuestado y toggle `Pagado`.
- [x] Implementar acción "Clonar mes anterior".
- [x] Implementar alta/edición/archivo de Áreas e Ítems.

## Criterios de aceptación

- Tildar un ítem como `Pagado` (ej. luz presupuestada $40k, gastada $35k) actualiza inmediatamente el pendiente a `$0` y recalcula la proyección del mes.
- Editar el sueldo o sumar un ingreso variable refleja de inmediato el nuevo Total Ingresos y Saldo Actual.
