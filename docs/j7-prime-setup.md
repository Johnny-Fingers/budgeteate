# Guía de Configuración y Operación 24/7 — Samsung J7 Prime (Termux)

Esta guía convierte un **Samsung Galaxy J7 Prime** (Android 7/8, sin root y sin Docker) en un servidor casero silencioso y de costo $0 para **Budgeteate** (UI web en tu Wi-Fi local + Bot de Telegram FIFO + SQLite WAL).

---

## 1. Preparar el Samsung J7 Prime e instalar Termux

1. **Verificá la versión de Android:**
   - En el teléfono, entrá a **Ajustes → Acerca del teléfono → Información de software** y anotá la **Versión de Android** (habitualmente `7.0` o `8.1` en el J7 Prime).
2. **NO instales Termux desde Google Play Store** (la versión de Play Store quedó abandonada y no instala paquetes).
3. **Instalá Termux desde F-Droid o GitHub Releases:**
   - Abrí el navegador en el J7 Prime y descargá el APK desde:
     - **F-Droid:** `https://f-droid.org/packages/com.termux/`
     - **GitHub oficial (recomendado en Android 7/8):** `https://github.com/termux/termux-app/releases` — descargá `termux-app_v0.118.1+github-debug_universal.apk` (o el build `android-7` / `armeabi-v7a` de la release más reciente compatible con Android 7+).
   - Habilitá *Orígenes desconocidos / Instalar apps desconocidas* para el navegador e instalá el APK.
4. **Abrí Termux y verificá la arquitectura del sistema:**
   ```bash
   uname -m
   ```
   - Si responde **`armv7l`** o **`armv8l`** → usarás el binario **`budgeteate-linux-armv7`** (el caso más común en el firmware oficial del J7 Prime).
   - Si responde **`aarch64`** → usarás el binario **`budgeteate-linux-arm64`**.

---

## 2. Configurar SSH y `tmux` en Termux (para manejarlo cómodo desde tu PC)

Estando conectado al mismo Wi-Fi que tu PC, ejecutá dentro de Termux en el J7 Prime:

```bash
pkg update && pkg upgrade -y
pkg install -y openssh tmux ca-certificates nano
```

> **Nota sobre Android 7/8:** si `pkg update` falla con error de espejo/repositorio, ejecutá `termux-change-repo` y elegí un mirror alternativo.

Activá una contraseña para conectarte por SSH desde tu PC y arrancá `sshd`:

```bash
passwd        # elegí una contraseña sencilla para tu red local
sshd          # inicia el servidor SSH en el puerto 8022
whoami        # anota tu usuario (ej. u0_a123)
ifconfig      # buscá la IP en wlan0 (ej. 192.168.1.50)
```

Desde tu PC Linux, probá la conexión:
```bash
ssh -p 8022 192.168.1.50
```
*(Si pide usuario, usá `ssh -p 8022 <usuario>@192.168.1.50`).*

---

## 3. Estabilidad 24/7 en Android y cuidado de hardware

### Evitar que Android duerma el servidor
1. **Ahorro de batería / Doze:** en el J7 Prime, andá a **Ajustes → Mantenimiento del dispositivo → Batería → Uso de batería → Optimizar uso de batería** (menú `⋮`) → mostrale *Todas las aplicaciones* → **desactivá la optimización para Termux**.
2. **Wi-Fi siempre activo en suspensión:** en **Ajustes → Conexiones → Wi-Fi → Avanzado → Mantener Wi-Fi encendido durante suspensión → Siempre**.
3. **Wake-lock en Termux:** el script `start-termux.sh` ejecuta automáticamente `termux-wake-lock` al arrancar (verás una notificación persistente de Termux con el candado activo; no la cierres).
4. **IP fija local (DHCP Reservation):** desde la configuración de tu router hogareño, asigná una IP fija local a la MAC del J7 Prime (ej. `192.168.1.50`) para que la URL `http://192.168.1.50:8080` nunca cambie.

### Cuidado de la batería en uso 24/7
- Un celular enchufado permanentemente al 100% puede degradar o hinchar la batería con los meses.
- **Buenas prácticas:**
  - Usá un cargador lento de `5V / 1A` (genera mucho menos calor que carga rápida).
  - Dejalo en un lugar ventilado, sin funda gruesa y lejos de calor directo.
  - Si tenés un **enchufe inteligente / temporizador**, programalo para cargar 2–3 horas y descansar 4–5 horas (ciclo entre ~30% y ~80%).
  - Revisá visualmente la tapa trasera cada tanto para confirmar que la batería está plana y fresca.

---

## 4. Crear el Bot de Telegram y la API Key de Gemini

### A. Bot de Telegram (`TELEGRAM_BOT_TOKEN` y `TELEGRAM_ALLOWED_USER_ID`)
1. En Telegram, abrí un chat con **`@BotFather`**.
2. Enviá `/newbot`, elegí un nombre (ej. `Budgeteate`) y un username terminado en `bot` (ej. `mi_budgeteate_bot`).
3. Copiá el **token** que te entrega (`123456789:ABCdef...`) → es tu `TELEGRAM_BOT_TOKEN`.
4. Para obtener tu **`TELEGRAM_ALLOWED_USER_ID`** (número único que restringe el bot exclusivamente a vos):
   - Abrí un chat con **`@userinfobot`** (o `@raw_data_bot`) y copiá el número de `Id` (ej. `123456789`).
5. Abrí el chat con tu nuevo bot y tocá **Iniciar / Start** (Telegram exige que el usuario inicie el chat primero).

### B. API Key de Google Gemini (`AI_API_KEY`)
1. Ingresá a **Google AI Studio** (`https://aistudio.google.com/apikey`).
2. Creá una nueva API Key y copiala → es tu `AI_API_KEY`.
3. En `.env` dejá `AI_PROVIDER=gemini` y `AI_MODEL=gemini-2.5-flash`.

---

## 5. Compilar, desplegar y arrancar en el J7 Prime

> **Importante:** en Android, `/sdcard` está montado sin permisos de ejecución (`noexec`). El binario **siempre debe vivir dentro de `~/budgeteate/`** en Termux.

Desde tu PC Linux:

```bash
# 1. Compila React embebido + binarios estáticos ARMv7, ARM64 y AMD64 en dist/
make release

# 2. Sube el binario y scripts al J7 Prime por SSH (cambiá IP y armv7/arm64 según uname -m)
./scripts/deploy-j7.sh 192.168.1.50 armv7
```

Luego, conectado por SSH al J7 Prime (`ssh -p 8022 192.168.1.50`):

```bash
cd ~/budgeteate
cp .env.example .env
nano .env   # completá WEB_PIN, TELEGRAM_ENABLED=true, TELEGRAM_BOT_TOKEN, TELEGRAM_ALLOWED_USER_ID, AI_API_KEY
```

Arrancalo dentro de **`tmux`** para que siga corriendo aunque cierres la sesión SSH:

```bash
tmux new -s budgeteate
cd ~/budgeteate && ./start-termux.sh
```

- Para **desconectarte sin detener el servidor:** presioná `Ctrl + b`, soltá, y presioná `d`.
- Para **volver a ver los logs más tarde:** `tmux attach -t budgeteate`.
- Para **acceder a la UI web** desde tu PC o tu celular actual (en el mismo Wi-Fi): abrí `http://192.168.1.50:8080`.

---

## 6. Cómo cambiar de motor de IA en el futuro

El agente es 100% agnóstico del proveedor LLM (`internal/ai.Provider`):

1. **Cambiar de modelo dentro de Gemini:** editá `AI_MODEL` en `.env` y reiniciá el binario.
2. **Cambiar a otro proveedor (OpenAI, Anthropic, Groq, OpenRouter, Ollama):**
   - Implementá un adaptador que cumpla `ai.Provider` en `internal/ai/providers/<proveedor>/` y registralo con `ai.RegisterProvider("<proveedor>", ...)`.
   - Agregá su blank-import `_ "github.com/Johnny-Fingers/budgeteate/internal/ai/providers/<proveedor>"` en `cmd/budgeteate/main.go`.
   - Cambiá `AI_PROVIDER`, `AI_MODEL`, `AI_API_KEY` (y opcionalmente `AI_BASE_URL`) en `.env`.
   - Recompilá y desplegá con `make release && ./scripts/deploy-j7.sh <IP> <arch>`.

---

## 7. Backups y restauración ante fallas del teléfono

### Hacer backup
- **Por Telegram:** enviá `/backup` a tu bot; te mandará un archivo `.db` consistente e independiente a tu chat privado.
- **Desde la web:** entrá a **Ajustes → Descargar backup**.

### Restaurar un backup
1. Detené Budgeteate (`Ctrl + C` dentro de `tmux`).
2. Reemplazá la base actual (y borrá eventuales `-wal`/`-shm` viejos):
   ```bash
   cd ~/budgeteate
   rm -f data/budgeteate.db-wal data/budgeteate.db-shm
   cp /ruta/al/budgeteate-backup-YYYYMMDD-HHMMSS.db data/budgeteate.db
   ```
3. Volvé a ejecutar `./start-termux.sh`.
