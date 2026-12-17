# Tarea 01 — Interfaz LLM agnóstica, tipos comunes y registry

- **Estado:** `[x]` Completada
- **Feature:** [04 — Motor de IA Agnóstico y Agente](../README.md)
- **Dependencias:** [Feature 01 / Tarea 01](../../01-fundacion-y-base-de-datos/tasks/01-inicializar-proyecto-go-y-config.md)

## Objetivo

Definir el contrato central del motor de IA completamente desacoplado de cualquier proveedor externo, junto con el mecanismo de registro/selección por configuración y un `MockProvider` para pruebas determinísticas.

## Alcance y detalles técnicos

- Definir en `internal/ai/provider.go`:
  - Interfaz `Provider`:
    - `Name() string`
    - `Capabilities() Capabilities` (`SupportsTools bool`, `SupportsAudio bool`, `SupportsImages bool`)
    - `Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)`
  - Interfaz opcional `AudioTranscriber` (`Transcribe(ctx, audio []byte, mimeType string) (string, error)`) como fallback limpio para futuros proveedores LLM que solo acepten texto.
  - Tipos neutrales:
    - `Role`: `system`, `user`, `assistant`, `tool`
    - `Part`: texto (`Text`) o binario multimodal (`Media{MimeType, Data}`)
    - `Message`: `Role`, `Parts []Part`, `ToolCalls []ToolCall`, `ToolResult *ToolResult`
    - `ToolDefinition`: `Name`, `Description`, `Parameters` (JSON Schema estándar)
    - `ToolCall`: `ID`, `Name`, `Arguments json.RawMessage`
    - `ToolResult`: `CallID`, `Name`, `Content string`, `IsError bool`
    - `GenerateRequest` (`SystemPrompt`, `Messages`, `Tools`, `Temperature`, `MaxTokens`)
    - `GenerateResponse` (`Text`, `ToolCalls`, `FinishReason`, `Usage`)
  - Errores normalizados de proveedor (`ErrRateLimited`, `ErrAuthFailed`, `ErrTimeout`, `ErrUnsupportedMedia`, `ErrProviderUnavailable`).
- Implementar `internal/ai/registry.go`:
  - `NewProvider(cfg config.AIConfig) (Provider, error)` seleccionando por `AI_PROVIDER` (`gemini`, dejando estructura lista para `openai`, `anthropic`, `openai_compatible`).
- Implementar `internal/ai/mock.go` (`MockProvider`) capaz de devolver secuencias scripted de `ToolCalls` y texto para tests unitarios del agente.

## Subtareas

- [x] Definir interfaces y tipos agnósticos en `internal/ai/provider.go`.
- [x] Definir errores normalizados para aislar códigos HTTP específicos de cada API.
- [x] Implementar `Registry` / `Factory` en `internal/ai/registry.go`.
- [x] Implementar `MockProvider` en `internal/ai/mock.go` y tests unitarios del registry.

## Criterios de aceptación

- `internal/ai` no tiene ninguna dependencia a SDKs de terceros (solo stdlib).
- Seleccionar un `AI_PROVIDER` desconocido falla con un error claro listando los proveedores registrados.
