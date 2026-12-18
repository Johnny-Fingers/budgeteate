# Plan Maestro — Budgeteate (v1)

Aplicación local de finanzas personales con agente de IA conversacional en Telegram, diseñada para correr 24/7 en un **Samsung J7 Prime (Termux)** como un único binario estático en **Go + SQLite (pure-Go) + React/Vite/Tailwind embebido**.

---

## Principios y Decisiones Arquitectónicas

1. **100% local y privado:** SQLite en modo WAL dentro del J7 Prime. Sin puertos abiertos a internet (Telegram funciona por long-polling saliente en orden FIFO).
2. **Motor de IA estrictamente agnóstico:** toda la lógica del agente conversa contra una interfaz propia (`internal/ai.Provider`) y tipos neutrales (`Message`, `ToolDefinition`, `ToolCall`, `ContentPart`). Google Gemini es solo el primer adaptador concreto; cambiar a OpenAI, Anthropic, Groq, OpenRouter u Ollama implica configurar `AI_PROVIDER` (o agregar un adaptador) sin tocar el dominio, las herramientas ni el bot.
3. **Modelo financiero simple y determinístico:**
   - Moneda base única (ej. ARS) con soporte opcional de registro en moneda extranjera (`original_currency`, `original_amount`, `exchange_rate`, `amount_base`). Montos almacenados en centavos (`int64`) para evitar errores de redondeo.
   - Flujo puro de ingresos y gastos (sin saldos bancarios ni cuotas).
   - **Ingresos mensuales (`YYYY-MM`):** `Sueldo del mes` + `Σ Ingresos variables (extra)` = `Total Ingresos`.
   - **Presupuesto mensual (`YYYY-MM`):** jerarquía `Área → Ítem`, clonable desde el mes anterior, con flag manual `is_paid`.
   - **Gastos pendientes:** para cada ítem del mes, `0` si `is_paid == true`, o `max(0, presupuestado - gastado)` si `is_paid == false`.
   - **Proyección de cierre:** `Saldo actual − Gastos pendientes` (donde `Saldo actual = Total Ingresos − Gastos reales cargados`).
4. **Autonomía segura del agente:** guardado directo en altas claras (con botón rápido de deshacer) + confirmación explícita en ambigüedades o acciones destructivas/ediciones. Soporte de texto, notas de voz y alertas contextuales de presupuesto.
5. **Resiliencia operativa:** respaldo consistente de SQLite (`VACUUM INTO`) accesible vía `/backup` en Telegram y descarga desde la UI web (protegida por PIN en red local).

---

## Arquitectura General

```mermaid
flowchart LR
    TG["Telegram (Texto / Voz / Botones)"] <-->|"Long-Polling FIFO (saliente)"| BOT["Bot Telegram\n(internal/telegram)"]
    WEB["Navegador PC / Móvil\n(Wi-Fi local + PIN)"] <-->|"HTTP + Cookie"| API["HTTP Server + SPA\n(internal/http + go:embed)"]

    BOT --> AGENT["Orquestador Agente\n(internal/ai/agent)"]
    AGENT --> IFACE["Interfaz Agnóstica\n(internal/ai.Provider)"]
    IFACE -.-> GEM["Adaptador Gemini"]
    IFACE -.-> FUT["Futuros: OpenAI / Anthropic / Ollama"]

    AGENT --> TOOLS["Herramientas Financieras\n(internal/ai/tools)"]
    TOOLS --> SVC["Capa de Servicios y Métricas\n(internal/service)"]
    API --> SVC
    BOT -->|"/backup"| BKP["Servicio Backup\n(VACUUM INTO)"]
    API --> BKP

    SVC --> DB[("SQLite WAL\n(modernc.org/sqlite)")]
    BKP --> DB
```

---

## Progreso Global por Feature

Convención de estados:
- `[ ]` Pendiente
- `[~]` En progreso
- `[x]` Completada

| # | Feature | Estado | Tareas | Dependencias |
|---|---|---:|---:|---|
| 01 | [Fundación y Base de Datos](./01-fundacion-y-base-de-datos/README.md) | `[x]` | 4 / 4 | — |
| 02 | [Dominio y Motor Financiero](./02-dominio-y-motor-financiero/README.md) | `[x]` | 5 / 5 | 01 |
| 03 | [API HTTP, Autenticación y Backups](./03-api-http-autenticacion-y-backups/README.md) | `[x]` | 4 / 4 | 01, 02 |
| 04 | [Motor de IA Agnóstico y Agente](./04-motor-ia-agnostico-y-agente/README.md) | `[x]` | 5 / 5 | 01, 02 |
| 05 | [Bot de Telegram FIFO](./05-bot-telegram-fifo/README.md) | `[x]` | 4 / 4 | 03 (backup), 04 |
| 06 | [Interfaz Web React Embebida](./06-interfaz-web-react-embebida/README.md) | `[x]` | 5 / 5 | 03 |
| 07 | [Despliegue J7 Prime y Operación](./07-despliegue-j7-prime-y-operacion/README.md) | `[x]` | 3 / 3 | 05, 06 |

**Total:** 30 / 30 tareas completadas. 🎉 (v1.0 completada)

---

## Cómo usar y trazar este plan

1. Trabajar siguiendo el orden de dependencias de las features (las features `03` y `04` pueden avanzar en paralelo una vez cerrada `02`; lo mismo con `05` y `06`).
2. Antes de iniciar una tarea, cambiar su estado a `[~] En progreso` dentro del archivo `tasks/<nn-tarea>.md` y en el `README.md` de la feature.
3. Ir marcando cada subtarea (`- [x]`) a medida que se implementa y verifica con tests.
4. Al cumplir los criterios de aceptación, marcar la tarea como `[x] Completada` y actualizar el contador en este índice maestro.

---

## Estructura Proyectada del Código

```text
budgeteate/
├── cmd/budgeteate/          # Punto de entrada principal (wiring + graceful shutdown)
├── internal/
│   ├── config/              # Configuración por .env / variables de entorno
│   ├── db/                  # Conexión SQLite WAL + migraciones SQL embebidas
│   ├── domain/              # Entidades, tipos monetarios y reglas puras
│   ├── repository/          # Consultas SQLite por agregado
│   ├── service/             # Casos de uso financieros, métricas y backups
│   ├── http/                # Router REST, auth PIN y servicio de SPA embebida
│   ├── ai/                  # Interfaz agnóstica Provider, tipos comunes, registry
│   │   ├── providers/       # Adaptadores concretos (gemini/, futuros openai/, ollama/)
│   │   ├── tools/           # Catálogo de herramientas conectadas a service
│   │   └── agent/           # Orquestador, política de autonomía y confirmaciones
│   └── telegram/            # Cliente long-polling FIFO, whitelist, voz y botones inline
├── web/                     # Frontend React + Vite + Tailwind (compilado en web/dist)
├── scripts/                 # Scripts de build ARM y arranque para Termux
├── plan/                    # Este plan estructurado (feature > tasks)
└── Makefile
```
