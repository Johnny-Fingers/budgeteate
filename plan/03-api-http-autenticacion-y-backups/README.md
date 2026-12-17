# Feature 03 — API HTTP, Autenticación y Backups

- **Estado:** `[x]` Completada
- **Dependencias:** [01 — Fundación y Base de Datos](../01-fundacion-y-base-de-datos/README.md), [02 — Dominio y Motor Financiero](../02-dominio-y-motor-financiero/README.md)

## Objetivo

Exponer la capa de servicios mediante una API REST limpia usando la biblioteca estándar de Go (`net/http`), protegida por contraseña/PIN en la red local, e incluir el servicio reutilizable de backups consistentes de SQLite.

## Tareas

- [x] [01 — Servidor HTTP y autenticación por PIN](./tasks/01-servidor-http-y-auth-pin.md)
- [x] [02 — Endpoints de catálogo, ingresos y presupuesto](./tasks/02-endpoints-presupuesto-e-ingresos.md)
- [x] [03 — Endpoints de gastos y métricas](./tasks/03-endpoints-gastos-y-metricas.md)
- [x] [04 — Servicio de backup SQLite (VACUUM INTO) y endpoint de descarga](./tasks/04-servicio-backup-sqlite-y-endpoint.md)

## Criterios de cierre de la feature

- Todas las rutas `/api/*` (salvo `/api/health` y `/api/auth/login`) exigen sesión autenticada por PIN.
- Tests HTTP (`httptest`) validan happy paths, códigos de error (`400`, `401`, `404`, `409`), autenticación y descarga de backup SQLite válido.
