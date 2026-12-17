# Tarea 04 — Makefile y verificación de cross-compile ARM

- **Estado:** `[x]` Completada
- **Feature:** [01 — Fundación y Base de Datos](../README.md)
- **Dependencias:** [Tarea 03](./03-esquema-base-de-datos.md)

## Objetivo

Establecer un `Makefile` simple que unifique desarrollo, testing y compilación cruzada sin CGO para PC Linux y Samsung J7 Prime (ARMv7 / ARM64) desde el inicio del proyecto.

## Alcance y detalles técnicos

- Targets iniciales en `Makefile`:
  - `make run`: ejecuta el servidor localmente.
  - `make test`: corre `go test -race ./...` (o `go test ./...`).
  - `make build-local`: compila binario para la máquina actual en `bin/budgeteate`.
  - `make build-arm32`: `CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o bin/budgeteate-linux-armv7 ./cmd/budgeteate`.
  - `make build-arm64`: `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o bin/budgeteate-linux-arm64 ./cmd/budgeteate`.
  - `make build-android-arm64` / nota sobre `GOOS=linux` vs `GOOS=android` en Termux (los binarios estáticos `CGO_ENABLED=0 GOOS=linux` suelen correr directo en Termux ARM sin necesitar NDK; dejar validado el flag y tamaño del binario).

## Subtareas

- [x] Crear `Makefile` con los targets de desarrollo, test y cross-compile.
- [x] Ejecutar `make build-arm32` y `make build-arm64` para comprobar que `modernc.org/sqlite` y las dependencias actuales compilan sin CGO.
- [x] Documentar brevemente los targets en un `README.md` raíz mínimo del proyecto (o enlazar a `plan/README.md`).

## Criterios de aceptación

- `make test`, `make build-local`, `make build-arm32` y `make build-arm64` finalizan con código de salida 0.
- Los binarios generados son estáticos y razonables en tamaño.
