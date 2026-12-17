# Tarea 05 — Soporte agnóstico de audio y alertas contextuales

- **Estado:** `[x]` Completada
- **Feature:** [04 — Motor de IA Agnóstico y Agente](../README.md)
- **Dependencias:** [Tarea 02](./02-adaptador-google-gemini.md), [Tarea 04](./04-orquestador-agente-autonomia-y-confirmaciones.md)

## Objetivo

Habilitar el procesamiento de notas de voz de forma compatible con la arquitectura agnóstica del motor de IA y asegurar que las alertas de acercamiento/exceso de presupuesto se comuniquen claramente al registrar gastos.

## Alcance y detalles técnicos

- **Flujo agnóstico de audio (`HandleAudioTurn`):**
  - Valida tamaño máximo del audio (ej. <= 5 MB / ~2 min de voz) y formato (`audio/ogg`, `audio/mpeg`, etc.).
  - Si `provider.Capabilities().SupportsAudio == true` (como Gemini): envía el audio como `Part{Media: ...}` junto con instrucción contextual para que el agente comprenda y ejecute las herramientas en una sola vuelta (sin transcripción intermedia).
  - Si `provider.Capabilities().SupportsAudio == false` (ej. un futuro proveedor solo texto): verifica si hay un `AudioTranscriber` opcional configurado; si existe, transcribe a texto y delega a `HandleTurn`; si no existe, responde amablemente que el proveedor de IA actual no soporta notas de voz.
- **Alertas contextuales de presupuesto:**
  - En el resultado de `add_expense`, incluir explícitamente el estado del ítem (`spent_after`, `budgeted`, `percent_used`, `alert_level`).
  - Instruir al system prompt + incluir verificación/formato de respaldo para que cuando `alert_level` sea `warning_80` (≥80%) o `exceeded` (>100%), la respuesta al usuario destaque el aviso (ej. "⚠️ Con este gasto llegaste al 92% de Supermercado ($184.000 / $200.000)" o "🚨 Superaste el presupuesto de Supermercado por $15.000").

## Subtareas

- [x] Implementar `Agent.HandleAudioTurn` con ramificación limpia según `provider.Capabilities().SupportsAudio` y fallback `AudioTranscriber`.
- [x] Enriquecer payload de respuesta de `add_expense` y reglas de prompt para alertas contextuales `warning_80` y `exceeded`.
- [x] Escribir tests con `MockProvider` (con `SupportsAudio=true`, con `SupportsAudio=false` + transcriber, y con `SupportsAudio=false` sin transcriber) y test de alerta de presupuesto al superar 80% y 100%.

## Criterios de aceptación

- Cambiar a un proveedor de IA sin soporte de audio nunca rompe el servidor ni requiere cambios en el bot de Telegram.
- Los gastos que superan el 80% o el 100% del presupuesto del ítem producen una alerta clara con montos exactos.
