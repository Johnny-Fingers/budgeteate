# Tarea 03 — Catálogo de herramientas financieras del agente

- **Estado:** `[x]` Completada
- **Feature:** [04 — Motor de IA Agnóstico y Agente](../README.md)
- **Dependencias:** [Tarea 01](./01-interfaz-llm-agnostica-y-tipos-comunes.md), [Feature 02 completada](../../02-dominio-y-motor-financiero/README.md)

## Objetivo

Crear el registro de herramientas (`internal/ai/tools`) que conecta al agente con `internal/service` mediante esquemas JSON bien definidos, separando claramente acciones de lectura, escrituras directas (altas claras) y acciones que requieren confirmación.

## Alcance y detalles técnicos

El agente **nunca ejecuta SQL directo**: todas sus capacidades pasan por herramientas tipadas y validadas que llaman a `internal/service`:

- **Herramientas de lectura:**
  - `list_areas_and_items`: lista catálogo activo de áreas e ítems con sus IDs.
  - `get_monthly_summary(month)`: devuelve ingresos (sueldo + variables), gastos reales, saldo actual, gastos pendientes, proyección de cierre y desglose por área/ítem.
  - `list_expenses(month, area_name?, item_name?, query?, limit?)`: busca gastos recientes o filtrados.
  - `get_evolution_metrics(end_month?, months?)`: evolución mensual de ingresos, gastos y saldo.
- **Herramientas de escritura directa (alta clara sin fricción):**
  - `add_expense(item_id, amount, description, expense_date?, original_currency?, original_amount?, exchange_rate?)`: guarda el gasto (`source="telegram"`), devuelve ID + metadata para botón "Deshacer" + `ItemBudgetAlert`.
  - `add_variable_income(amount, description, income_date?, original_currency?, original_amount?, exchange_rate?)`: registra ingreso extra (`source="telegram"`), devuelve ID + metadata de deshacer.
  - `set_monthly_salary(month, amount)`: actualiza sueldo del mes.
  - `mark_item_paid(month, item_id, is_paid)`: marca o desmarca ítem como pagado y devuelve el nuevo monto de gastos pendientes.
- **Herramientas de propuesta (crean `pending_action` para confirmación explícita):**
  - `propose_delete_expense(expense_id, reason)`
  - `propose_update_expense(expense_id, changes, summary)`
  - `propose_upsert_budget_entry(month, item_id, budgeted_amount, summary)`
  - `propose_create_item(area_id, name, summary)` (si el usuario menciona un rubro nuevo que no existe en catálogo).

Cada ejecución de tool retorna un `ToolExecutionOutcome` que además del JSON para el LLM puede adjuntar **efectos de UI** neutrales (ej. `UndoAction{Type, ResourceID}` o `PendingConfirmation{ActionID, Summary}`) para que Telegram muestre botones inline sin acoplar las tools a Telegram.

## Subtareas

- [x] Definir interfaz `Tool` y `Registry` en `internal/ai/tools`.
- [x] Implementar herramientas de lectura conectadas a `CatalogService`, `ExpenseService` y `MetricsService`.
- [x] Implementar herramientas de escritura directa devolviendo metadata de deshacer y alertas de presupuesto.
- [x] Implementar herramientas de propuesta que persisten en `pending_actions` (SQLite) con expiración (ej. 15 minutos).
- [x] Escribir tests de cada herramienta contra servicios reales sobre SQLite temporal.

## Criterios de aceptación

- Todas las herramientas validan sus argumentos JSON y devuelven mensajes de error claros y recuperables al LLM (nunca hacen panic).
- Las herramientas no importan `internal/telegram` ni `internal/ai/providers/*`.
