# Feature 06 — Interfaz Web React Embebida

- **Estado:** `[x]` Completada
- **Dependencias:** [03 — API HTTP, Autenticación y Backups](../03-api-http-autenticacion-y-backups/README.md)

## Objetivo

Construir una interfaz web limpia, rápida y responsiva (PC y móvil en Wi-Fi local) en **React + Vite + Tailwind CSS**, compilada a archivos estáticos y embebida dentro del binario Go mediante `go:embed`. Incluye login por PIN, dashboard con métricas y gráfica evolutiva, gestión de presupuesto e ingresos, CRUD de gastos y descarga de backup.

## Tareas

- [x] [01 — Setup Vite + React + Tailwind y empaquetado con go:embed](./tasks/01-setup-vite-react-tailwind-y-go-embed.md)
- [x] [02 — Pantalla de login por PIN y layout responsivo](./tasks/02-pantalla-login-pin-y-layout-responsivo.md)
- [x] [03 — Dashboard mensual de métricas y gráfica evolutiva](./tasks/03-dashboard-metricas-y-grafica-evolutiva.md)
- [x] [04 — Vista de presupuesto mensual, ingresos y catálogo](./tasks/04-vista-presupuesto-mensual-e-ingresos.md)
- [x] [05 — Vista de movimientos (CRUD), multimoneda y backup](./tasks/05-vista-movimientos-crud-y-backup.md)

## Criterios de cierre de la feature

- `npm run build` en `web/` genera `web/dist/` y `go build` embebe la SPA completa en el único binario Go.
- La app es completamente usable tanto en escritorio (1280px+) como en celular (375px+) en la red local.
- Todas las operaciones financieras pueden realizarse manualmente desde la web y se ven reflejadas de inmediato con los cambios hechos desde Telegram.
