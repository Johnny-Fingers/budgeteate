# Tarea 03 — Pruebas end-to-end y validación de producción

- **Estado:** `[x]` Completada
- **Feature:** [07 — Despliegue J7 Prime y Operación](../README.md)
- **Dependencias:** [Tarea 02](./02-guia-configuracion-j7-prime-y-servicio-24-7.md)

## Objetivo

Validar el sistema completo en ejecución real (tanto en PC local como desplegado en el Samsung J7 Prime) verificando cada flujo crítico antes de declarar cerrada la v1.

## Alcance y detalles técnicos

Checklist de validación integral:
- **Seguridad:**
  - Acceso a la UI web sin PIN redirige al login; con PIN correcto abre el dashboard.
  - Un mensaje al bot desde una cuenta de Telegram distinta es ignorado sin respuesta.
- **Flujo financiero base:**
  - Crear áreas e ítems (ej. *Vivienda → Alquiler, Expensas, Luz, Agua*; *Alimentación → Supermercado*; *Indumentaria → Ropa*).
  - Cargar `Sueldo del mes` + `Ingreso variable` y verificar `Total Ingresos`.
  - Cargar presupuesto mensual y verificar `Gastos pendientes` y `Proyección de cierre`.
  - Comprobar caso `ropa` ($20.000 presupuestado, $10.000 gastado, no pagado → $10.000 pendiente) y caso `luz` ($40.000 presupuestado, $35.000 gastado, marcado pagado → $0 pendiente).
  - Cargar un gasto en USD con cotización y verificar conversión y visualización en la web.
- **Agente de IA en Telegram:**
  - Texto libre: *"Oye, he comprado un alfajor y me costó 1000 pesos"* → guardado directo + botón `Deshacer` funcional.
  - Nota de voz: grabar audio corto con un gasto → entendido, registrado y visible al instante en la web.
  - Consulta analítica: *"¿Cómo van los gastos del mes? ¿Estoy bien o me estoy sobregirando?"* → respuesta coherente con saldo, gastos pendientes y proyección.
  - Alerta contextual: cargar gasto que supere el 80% / 100% de un ítem → el bot advierte en su respuesta.
  - Confirmación explícita: pedir borrar un gasto → muestra botones `Confirmar / Cancelar` antes de ejecutar.
- **Resiliencia y Backups:**
  - Ejecutar `/backup` en Telegram y descargar backup desde la web; abrir ambos con `sqlite3` y validar `PRAGMA integrity_check`.
  - Apagar el servidor, enviar 3 mensajes seguidos por Telegram, encender el servidor y confirmar que se procesan en orden estricto **FIFO** sin duplicados tras reiniciar de nuevo.

## Subtareas

- [x] Ejecutar suite completa automatizada (`go test ./...` y build frontend).
- [x] Ejecutar checklist end-to-end completo en entorno real (PC y J7 Prime).
- [x] Corregir cualquier ajuste de UX, prompts o red detectado durante la validación.
- [x] Marcar todas las features y tareas como completadas en `plan/README.md`.

## Criterios de aceptación

- Todos los puntos del checklist pasan en el Samsung J7 Prime con consumo de memoria estable y sin errores en logs.
