# Tarea 04 — Orquestador agéntico, política de autonomía y confirmaciones

- **Estado:** `[x]` Completada
- **Feature:** [04 — Motor de IA Agnóstico y Agente](../README.md)
- **Dependencias:** [Tarea 01](./01-interfaz-llm-agnostica-y-tipos-comunes.md), [Tarea 03](./03-herramientas-financieras-del-agente.md)

## Objetivo

Implementar el orquestador (`internal/ai/agent`) que gestiona el bucle de conversación con tool-calling, el contexto del mes y catálogo actual, la memoria conversacional corta, la ejecución de confirmaciones y la acción de deshacer.

## Alcance y detalles técnicos

- **System prompt dinámico en español:**
  - Incluye fecha/hora actual (en `TIMEZONE`), mes actual (`YYYY-MM`), moneda base (`BASE_CURRENCY`) y snapshot compacto del catálogo activo (`Área → Ítems con IDs`) para que el agente clasifique rápido sin rondas extra innecesarias.
  - Reglas claras de autonomía:
    - Si el gasto/ingreso es claro y encaja sin duda en un ítem existente → ejecutar `add_expense` / `add_variable_income` directamente y confirmar al usuario qué se guardó (monto, ítem, fecha).
    - Si hay ambigüedad real sobre el ítem, falta cotización para una moneda extranjera, o el ítem no existe → preguntar brevemente al usuario o usar `propose_create_item`.
    - Para borrar, editar gastos existentes o modificar presupuestos → usar herramientas `propose_*` para pedir confirmación explícita.
- **Bucle agéntico (`HandleTurn`):**
  - Invoca `provider.Generate(...)`.
  - Si retorna `ToolCalls`, ejecuta cada tool, agrega `ToolResult` al historial del turno y re-invoca al `Provider` (con límite de seguridad, ej. máximo 6 iteraciones por turno).
  - Devuelve `AgentResponse` con: `Text`, `UndoActions []UndoAction`, `PendingConfirmations []PendingAction`.
- **Memoria conversacional corta:** ventana deslizante en memoria por `chat_id` (ej. últimos 10 mensajes / expiración por inactividad de 30 min) para soportar seguimientos naturales ("y sumale 500 más", "era en la categoría salidas").
- **Ejecutor de confirmaciones y deshacer (`ExecutePendingAction` / `CancelPendingAction` / `ExecuteUndo`):**
  - Ejecuta de forma determinística (sin necesitar otra llamada al LLM!) la acción confirmada o el borrado de deshacer, actualizando el estado en `pending_actions`.

## Subtareas

- [x] Implementar constructor de system prompt con fecha, moneda y catálogo activo.
- [x] Implementar `Agent.HandleTurn` con bucle de tool-calling acotado y memoria conversacional de ventana deslizante.
- [x] Implementar `ConfirmAction`, `CancelAction` y `UndoLastWrite` de manera determinística sobre `pending_actions` y `internal/service`.
- [x] Escribir tests completos usando `MockProvider`:
  - Caso 1: "compré un alfajor de 1000 pesos" → tool `add_expense` → respuesta + `UndoAction`.
  - Caso 2: "¿cómo voy este mes?" → tool `get_monthly_summary` → respuesta clara con números reales.
  - Caso 3: "borrá el último gasto" → tool `propose_delete_expense` → `PendingConfirmation` → `ConfirmAction` elimina el gasto.
  - Caso 4: límite de iteraciones para evitar loops infinitos de tool-calling.

## Criterios de aceptación

- El orquestador funciona idéntico con `MockProvider` y con `GeminiProvider`, demostrando independencia total del proveedor de IA.
- Confirmar o deshacer una acción no consume cuota de LLM y es idempotente (hacer clic dos veces en "Confirmar" o "Deshacer" no duplica ni falla abruptamente).
