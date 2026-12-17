# Budgeteate

Aplicación self-hosted de finanzas personales con agente de IA agnóstico vía Telegram e interfaz web local embebida. Diseñada para correr 24/7 en un **Samsung J7 Prime (Termux)** como un único binario estático (**Go + SQLite pure-Go + React/Vite/Tailwind**).

## Documentación y Plan

- [Plan maestro y progreso por features](./plan/README.md)
- [Arquitectura de la base de datos](./docs/database-architecture.md)

## Inicio rápido (desarrollo local)

1. Copiá el archivo de entorno de ejemplo y ajustá `WEB_PIN`:
   ```bash
   cp .env.example .env
   ```
2. Ejecutá los tests:
   ```bash
   make test
   ```
3. Arrancá la aplicación en local:
   ```bash
   make run
   ```

## Compilación (sin CGO)

```bash
make build-local   # Binario para tu máquina actual
make build-arm32   # Binario estático Linux ARMv7 (Samsung J7 Prime 32-bit / Termux)
make build-arm64   # Binario estático Linux ARM64 (Termux / ARM64)
make build-all     # Compila los tres targets
```
