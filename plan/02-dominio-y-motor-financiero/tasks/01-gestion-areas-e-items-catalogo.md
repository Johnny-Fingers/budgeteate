# Tarea 01 — Gestión de áreas e ítems (catálogo)

- **Estado:** `[x]` Completada
- **Feature:** [02 — Dominio y Motor Financiero](../README.md)
- **Dependencias:** [Feature 01 / Tarea 03](../../01-fundacion-y-base-de-datos/tasks/03-esquema-base-de-datos.md)

## Objetivo

Construir el CRUD y consultas del catálogo jerárquico **Área → Ítems** (ej. *Vivienda → Alquiler, Expensas, Luz, Agua*), permitiendo archivar sin destruir historial previo.

## Alcance y detalles técnicos

- Entidades en `internal/domain`: `Area`, `Item`, `AreaWithItems` y errores tipados (`ErrNotFound`, `ErrDuplicate`, `ErrValidation`, `ErrInUse`).
- Repositorio `internal/repository/catalog.go` y servicio `internal/service/catalog.go`:
  - `ListAreasWithItems(ctx, includeInactive bool)`: devuelve áreas ordenadas con sus ítems ordenados.
  - `CreateArea`, `UpdateArea`, `ArchiveArea` (desactiva sin borrar si tiene ítems/gastos).
  - `CreateItem(areaID, name, sortOrder)`, `UpdateItem`, `ArchiveItem`.
  - `FindItemByName(ctx, query)` (búsqueda case-insensitive/normalizada para ayudar al agente de IA a resolver nombres como "alquiler" o "luz").
- Validaciones: nombres no vacíos (trim), unicidad case-insensitive dentro del mismo alcance.

## Subtareas

- [x] Definir entidades de catálogo y errores de dominio en `internal/domain`.
- [x] Implementar repositorio SQLite para `areas` e `items`.
- [x] Implementar servicio con validaciones y búsqueda flexible por nombre.
- [x] Escribir tests de integración sobre SQLite temporal (alta, duplicados, archivado, listado jerárquico).

## Criterios de aceptación

- Crear áreas e ítems duplicados (ignorando mayúsculas/espacios) devuelve `ErrDuplicate`.
- Archivar un ítem lo oculta del catálogo activo sin afectar gastos o presupuestos históricos asociados.
