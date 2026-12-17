# Tarea 01 — Setup Vite + React + Tailwind y empaquetado con go:embed

- **Estado:** `[x]` Completada
- **Feature:** [06 — Interfaz Web React Embebida](../README.md)
- **Dependencias:** [Feature 03 / Tarea 01](../../03-api-http-autenticacion-y-backups/tasks/01-servidor-http-y-auth-pin.md)

## Objetivo

Inicializar el frontend en `web/` con Vite + React + TypeScript + Tailwind CSS, configurar proxy de desarrollo hacia el backend Go y servir el bundle compilado desde el binario Go con `go:embed`.

## Alcance y detalles técnicos

- Crear proyecto `web/` con Vite (React + TypeScript) y Tailwind CSS.
- Configurar `vite.config.ts` con proxy `/api` → `http://localhost:8080` para desarrollo con hot-reload.
- Crear cliente API tipado en `web/src/api/client.ts` (manejo consistente de `credentials: 'include'`, parseo de errores y detección global de `401` para redirigir al login).
- Helpers de formateo de moneda (`Intl.NumberFormat`, centavos ↔ texto) y fechas/meses (`YYYY-MM`).
- Paquete `web/embed.go` (o `internal/web/embed.go`) con `//go:embed all:dist` y handler HTTP en `internal/http` que sirve assets estáticos con caché y hace fallback a `index.html` para rutas del cliente (sin interferir con `/api/*`).
- Actualizar `Makefile` con target `build-web` y `build-all` (web + Go).

## Subtareas

- [x] Inicializar `web/` con Vite, React, TypeScript y Tailwind CSS.
- [x] Configurar proxy `/api` en `vite.config.ts` y cliente HTTP tipado en `web/src/api/`.
- [x] Implementar servicio de SPA embebida con `go:embed` en el servidor Go.
- [x] Actualizar `Makefile` para compilar frontend y backend juntos.

## Criterios de aceptación

- Al levantar el binario Go compilado (sin Node corriendo), abrir `http://localhost:8080` carga la app React y las llamadas a `/api/*` funcionan correctamente.
