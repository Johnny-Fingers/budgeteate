# Tarea 05 — Vista de movimientos (CRUD), multimoneda y backup

- **Estado:** `[x]` Completada
- **Feature:** [06 — Interfaz Web React Embebida](../README.md)
- **Dependencias:** [Tarea 02](./02-pantalla-login-pin-y-layout-responsivo.md), [Feature 03 / Tareas 03-04](../../03-api-http-autenticacion-y-backups/README.md)

## Objetivo

Implementar la vista de **Movimientos (Gastos)** con filtros y CRUD manual completo (incluyendo soporte opcional de moneda extranjera), más la sección de **Ajustes / Backup** para descargar copias de la base SQLite desde el navegador.

## Alcance y detalles técnicos

- **Vista Movimientos:**
  - Barra de filtros: por Área, por Ítem y búsqueda por texto en descripción (sobre el mes seleccionado).
  - Listado responsivo (tabla en escritorio, tarjetas compactas en móvil) mostrando fecha, descripción, Área / Ítem, monto en moneda base, badge secundario si fue en moneda extranjera (ej. `USD 15 @ 1.200`), badge de origen (`Telegram` / `Web`) y acciones editar/eliminar.
  - Modal/formulario **"Nuevo / Editar Gasto"**:
    - Selector de Ítem agrupado por Área, descripción, fecha (default hoy), monto.
    - Toggle opcional **"Cargado en otra moneda"** que despliega moneda (ej. USD), monto original, cotización y muestra en vivo el cálculo equivalente en moneda base.
    - Al guardar, muestra notificación toast (incluyendo alerta visual si el ítem superó 80% o 100% del presupuesto).
- **Vista Ajustes / Backup:**
  - Botón **"Descargar backup SQLite (.db)"** apuntando a `GET /api/backup/download`.
  - Información de solo lectura útil del servidor (moneda base configurada, proveedor de IA activo, estado del bot de Telegram).

## Subtareas

- [x] Implementar listado de gastos con filtros por área, ítem y búsqueda.
- [x] Implementar formulario/modal de creación y edición de gastos con soporte multimoneda opcional y confirmación de borrado.
- [x] Implementar sección de Ajustes con descarga de backup SQLite e info básica del estado del servidor.
- [x] Verificar flujo completo de build final (`npm run build` + `go build`) y navegación sin errores en consola.

## Criterios de aceptación

- Un gasto cargado desde Telegram aparece con su badge de origen en la vista de Movimientos y puede editarse o eliminarse desde la web.
- El botón de backup descarga un archivo `.db` válido directamente al equipo del usuario.
