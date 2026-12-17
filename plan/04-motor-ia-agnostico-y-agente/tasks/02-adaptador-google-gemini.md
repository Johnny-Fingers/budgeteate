# Tarea 02 — Adaptador concreto para Google Gemini

- **Estado:** `[x]` Completada
- **Feature:** [04 — Motor de IA Agnóstico y Agente](../README.md)
- **Dependencias:** [Tarea 01](./01-interfaz-llm-agnostica-y-tipos-comunes.md)

## Objetivo

Implementar el adaptador `internal/ai/providers/gemini` que satisface `ai.Provider` utilizando la API REST oficial de Google Gemini (cliente HTTP liviano en Go sin dependencias pesadas), soportando texto, audio inline y function calling.

## Alcance y detalles técnicos

- Usar HTTP directo contra `generativelanguage.googleapis.com/v1beta/models/{model}:generateContent` (mantiene el binario liviano, cero problemas de cross-compile, control total de timeouts y fácil de testear con `httptest.Server`).
- Mapeo bidireccional dentro de `internal/ai/providers/gemini`:
  - `GenerateRequest.SystemPrompt` → `systemInstruction`.
  - `Messages` (`user`/`assistant`/`tool`) → `contents` (`user`/`model` + `functionCall` / `functionResponse`).
  - `Part.Media` (ej. `audio/ogg` de notas de voz de Telegram) → `inlineData` (base64).
  - `ToolDefinition` → `tools[].functionDeclarations`.
  - Respuesta de Gemini → `GenerateResponse` (`Text`, `ToolCalls`, `Usage`).
- Mapear códigos HTTP de Gemini (`401/403` → `ErrAuthFailed`, `429` → `ErrRateLimited`, `5xx` → `ErrProviderUnavailable`).
- Declarar `Capabilities() = {SupportsTools: true, SupportsAudio: true, SupportsImages: true}`.
- Permitir inyectar `baseURL` y `http.Client` para testear el adaptador sin consumir cuota real.

## Subtareas

- [x] Implementar tipos internos de request/response de la API REST de Gemini.
- [x] Implementar traducción de mensajes, tool declarations, function calls/responses y audio inline.
- [x] Registrar el adaptador `gemini` en `internal/ai/registry.go`.
- [x] Escribir tests con `httptest.Server` simulando respuestas de texto, llamadas a herramientas, audio inline y errores `429`/`401`/`500`.

## Criterios de aceptación

- Todos los tests con servidor simulado pasan y verifican el formato exacto enviado a Gemini.
- Ningún símbolo ni struct interno de Gemini se exporta fuera de `internal/ai/providers/gemini`.
