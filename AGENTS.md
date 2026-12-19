# AGENTS.md — Budgeteate

Aplicación self-hosted de **finanzas personales potenciada con IA** (Go + SQLite pure-Go + React/Vite/Tailwind embebido + bot Telegram FIFO).

## Principios obligatorios

1. **Seguridad primero:** cada cambio, feature o corrección debe priorizar la seguridad.
   - Nunca loguear ni exponer secretos (`WEB_PIN`, `SESSION_SECRET`, `TELEGRAM_BOT_TOKEN`, `AI_API_KEY`).
   - Mantener whitelist estricta en Telegram (`TELEGRAM_ALLOWED_USER_ID`), autenticación por PIN con cookie `HttpOnly` firmada en la web y validación estricta de entradas.
   - El agente de IA nunca ejecuta SQL directo y exige confirmación explícita para acciones destructivas o sensibles.

2. **Local primero:** todos los datos viven en local y nunca se exponen a internet.
   - Base de datos SQLite local (WAL), acceso web restringido a la red local y Telegram solo por long-polling saliente (cero puertos abiertos).
   - La UI debe funcionar 100% offline en red local (sin CDNs ni fuentes externas).

3. **Separation of concerns (mínimo privilegio):** si un módulo no es responsable de una función, no debe tener acceso a ella.
   - Capas estrictas: `domain` → `repository` → `service` → `httpapi` / `ai/tools` / `telegram`.
   - Motor de IA **agnóstico** tras `internal/ai.Provider`: ningún paquete fuera de `internal/ai/providers/<proveedor>` puede conocer tipos o endpoints de un LLM concreto.
   - Toda métrica o regla financiera vive únicamente en `internal/service` (nunca duplicada en handlers, frontend ni tools).

4. **Ligereza:** el servidor corre 24/7 en un smartphone con recursos limitados (Samsung J7 Prime, 2 GB RAM, Android 8.1 / Termux ARMv7, sin Docker ni CGO).
   - Mantener binario único estático (`CGO_ENABLED=0`), sin dependencias pesadas ni librerías nativas C/Rust.
   - Mantener bajo consumo de RAM y bundle web compacto (evitar dependencias innecesarias en Go y npm).
   - Respetar compatibilidad Android/Termux (`ncruces/go-sqlite3`, `time/tzdata`, fallback DNS en `internal/netfix`).

5. **Tests obligatorios:** el unit testing no es opcional.
   - Todo cambio de lógica, endpoint, herramienta o bugfix debe incluir tests automatizados (`*_test.go`).
   - Antes de cerrar cualquier tarea, verificar siempre:
     - `go vet ./...`
     - `go test -count=1 ./...`
     - `cd web && npm run build` (si hubo cambios en frontend)

## Referencias clave
- Arquitectura de DB: `docs/database-architecture.md`
- Design System UI: `docs/design-system.md`
- Despliegue J7 Prime: `docs/j7-prime-setup.md`
- Plan y seguimiento: `plan/README.md`
