# Tarea 02 — Pantalla de login por PIN y layout responsivo

- **Estado:** `[x]` Completada
- **Feature:** [06 — Interfaz Web React Embebida](../README.md)
- **Dependencias:** [Tarea 01](./01-setup-vite-react-tailwind-y-go-embed.md)

## Objetivo

Implementar el flujo de autenticación por PIN y el shell principal responsivo de la aplicación con navegación clara y selector global de mes (`YYYY-MM`).

## Alcance y detalles técnicos

- **Pantalla de Login por PIN:**
  - Al cargar la app, consulta `GET /api/auth/me`. Si retorna `401`, muestra una pantalla limpia de acceso por PIN (`type="password"` / `inputMode="numeric"`).
  - Muestra feedback ante PIN incorrecto o bloqueo temporal (rate-limit).
- **Layout Responsivo:**
  - Escritorio: barra lateral fija con secciones (**Resumen**, **Presupuesto**, **Movimientos**, **Ajustes / Backup**) + botón cerrar sesión.
  - Móvil: barra de navegación inferior compacta y cabecera con selector de mes.
- **Selector Global de Mes (`YYYY-MM`):**
  - Flechas `<` / `>` para navegar al mes anterior/siguiente y atajo "Hoy" para volver al mes actual.
  - Estado compartido vía contexto/URL (`?month=YYYY-MM`) para que todas las vistas trabajen sobre el mes elegido.

## Subtareas

- [x] Implementar contexto de autenticación y pantalla de login por PIN.
- [x] Implementar layout responsivo (sidebar escritorio + bottom nav móvil) y rutas de las 4 vistas.
- [x] Implementar selector global de mes con navegación rápida.
- [x] Verificar visualmente en viewport escritorio y móvil (375px).

## Criterios de aceptación

- Sin sesión activa no se expone ningún dato financiero; tras ingresar el PIN correcto se accede al layout y al cerrar sesión se vuelve al login.
- Cambiar el mes en el selector actualiza el estado global en todas las pantallas.
