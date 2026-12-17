# Feature 04 — Motor de IA Agnóstico y Agente

- **Estado:** `[x]` Completada
- **Dependencias:** [01 — Fundación y Base de Datos](../01-fundacion-y-base-de-datos/README.md), [02 — Dominio y Motor Financiero](../02-dominio-y-motor-financiero/README.md)

## Objetivo

Diseñar e implementar una arquitectura de IA **100% agnóstica del proveedor**, donde el orquestador, las herramientas financieras y el manejo de confirmaciones operan contra interfaces y tipos propios. **Google Gemini** se implementa como el primer adaptador intercambiable, dejando el camino directo para sumar o cambiar a OpenAI, Anthropic, Groq, OpenRouter u Ollama por configuración (`AI_PROVIDER`) sin reescribir el agente.

## Principio de aislamiento del proveedor

```text
internal/ai/
├── provider.go        # Interfaz Provider, Capabilities, AudioTranscriber y tipos agnósticos
├── registry.go        # Factory/Registry que instancia el proveedor según AI_PROVIDER
├── mock.go            # MockProvider determinístico para tests sin red ni API key
├── providers/
│   └── gemini/        # Adaptador concreto Google Gemini (único lugar que conoce la API de Gemini)
├── tools/             # Catálogo de herramientas financieras conectadas a internal/service
└── agent/             # Orquestador agnóstico, prompts, política de autonomía y confirmaciones
```

## Tareas

- [x] [01 — Interfaz LLM agnóstica, tipos comunes y registry](./tasks/01-interfaz-llm-agnostica-y-tipos-comunes.md)
- [x] [02 — Adaptador concreto para Google Gemini](./tasks/02-adaptador-google-gemini.md)
- [x] [03 — Catálogo de herramientas financieras del agente](./tasks/03-herramientas-financieras-del-agente.md)
- [x] [04 — Orquestador agéntico, política de autonomía y confirmaciones](./tasks/04-orquestador-agente-autonomia-y-confirmaciones.md)
- [x] [05 — Soporte agnóstico de audio y alertas contextuales](./tasks/05-soporte-audio-y-alertas-contextuales.md)

## Criterios de cierre de la feature

- Ningún paquete fuera de `internal/ai/providers/gemini` importa ni conoce tipos o endpoints de Gemini.
- El flujo completo del agente (texto, audio, llamadas a herramientas, deshacer y confirmaciones) está testeado de extremo a extremo con `MockProvider` sin depender de internet.
- Cambiar de proveedor en el futuro requiere solo implementar `ai.Provider` y registrarlo en `registry.go`.
