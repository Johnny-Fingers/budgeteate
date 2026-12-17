# Design System — Budgeteate Web UI

Sistema de diseño inspirado en **TradingView Light Mode**, orientado a claridad financiera inmediata, alta legibilidad numérica y cero ruido visual. Funciona **100% offline en red local** (sin depender de fuentes ni CDNs externos).

---

## 1. Principios de Diseño

1. **Lienzo blanco, no "sopa de cards":** el fondo principal es blanco puro (`#FFFFFF`). La estructura se organiza mediante **espacio en blanco, tipografía y divisores finos de `1px` (`#E0E3EB`)**, reservando bordes/contenedores únicamente para la franja de KPIs superiores, modales y controles interactivos.
2. **Números protagonistas y alineados:** toda cifra monetaria, porcentaje o fecha usa `font-variant-numeric: tabular-nums` y formato rioplatense (`1.250.000,00` + sufijo de moneda pequeño en gris, ej. `ARS` / `USD`).
3. **Color exclusivamente semántico:** el color comunica estado financiero, nunca decoración arbitraria:
   - Verde teal (`#089981`) = positivo, ingresos, saldo a favor, ítem pagado.
   - Rojo coral (`#F23645`) = negativo, gastos, déficit, presupuesto excedido.
   - Ámbar (`#E68A00`) = alerta de acercamiento al límite (`≥ 80%`).
   - Azul (`#2962FF`) = navegación activa, foco, barras de progreso normales y enlaces.
4. **Íconos representativos limpios:** badges circulares suaves (`28px–32px`) para distinguir Áreas/Categorías y trazos finos uniformes (`1.5px`, `lucide-react`).
5. **Equilibrio escritorio + móvil:** la misma densidad clara funciona en pantalla ancha (con paneles separados por divisores verticales estilo watchlist) y en celular (navegación inferior y filas compactas).

---

## 2. Tokens de Color (CSS Custom Properties)

Se definen como fuente única de verdad en `web/src/styles/tokens.css`:

| Token CSS | Hex | Uso |
|---|---|---|
| `--bg-canvas` | `#FFFFFF` | Fondo principal de toda la aplicación |
| `--bg-subtle` | `#F8F9FD` | Fondo suave de headers de tabla, tooltips, secciones secundarias |
| `--bg-pill` | `#F0F3FA` | Pills activos, inputs de búsqueda, hover de filas |
| `--border-hairline` | `#E0E3EB` | Divisores estructurales (`1px`) entre paneles, navbar y secciones |
| `--border-subtle` | `#EBECEF` | Bordes sutiles de KPIs y separadores entre filas |
| `--text-primary` | `#131722` | Títulos, montos principales, texto de alta jerarquía |
| `--text-secondary` | `#6A6D78` | Etiquetas, subtítulos, fechas, códigos de moneda (`ARS`, `USD`) |
| `--text-muted` | `#9598A1` | Placeholders, encabezados de grupo en mayúsculas, texto inactivo |
| `--accent-primary` | `#2962FF` | Enlace/tab activo, foco de inputs, barra de progreso estándar |
| `--accent-primary-hover` | `#1E53E5` | Hover de acciones azules |
| `--cta-dark` | `#131722` | Botón de acción principal (`+ Nuevo gasto`, `Ingresar`) |
| `--cta-dark-hover` | `#2A2E39` | Hover del botón CTA principal |
| `--positive` | `#089981` | Ingresos, saldo positivo, ítem pagado, ahorro neto |
| `--positive-bg` | `#E6F5F2` | Fondo de badge/pill positivo y relleno suave de curva |
| `--negative` | `#F23645` | Gastos, saldo negativo, sobregiro (`> 100%`), acciones destructivas |
| `--negative-bg` | `#FEEBED` | Fondo de badge/pill negativo y alerta de exceso |
| `--warning` | `#E68A00` | Presupuesto en alerta (`80% – 100%`) |
| `--warning-bg` | `#FEF6E6` | Fondo de badge de advertencia |

### Paleta de Badges Circulares para Áreas
Asignación determinística por `area_id % 8` (tinte pastel de fondo + ícono en tono fuerte) para identificar visualmente cada área (ej. *Vivienda*, *Alimentación*, *Transporte*, *Salud*) sin saturar la pantalla:
- Azul (`#EBF2FF` / `#2962FF`), Teal (`#E6F5F2` / `#089981`), Violeta (`#F3EEFF` / `#7C3AED`), Ámbar (`#FEF6E6` / `#D97706`), Coral (`#FEEBED` / `#E11D48`), Índigo (`#EEF2FF` / `#4F46E5`), Cian (`#ECFEFF` / `#0891B2`), Pizarra (`#F1F5F9` / `#475569`).

---

## 3. Tipografía y Formato Numérico

- **Familia:** `-apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", Roboto, sans-serif` (instantánea y 100% offline).
- **Escala tipográfica:**
  - `Display / Título de sección`: `24px`, `font-weight: 700`, `letter-spacing: -0.02em`, `#131722`.
  - `KPI Value`: `22px–24px`, `font-weight: 700`, `tabular-nums`, `#131722` (o semántico en saldos).
  - `Section Heading`: `16px`, `font-weight: 600`, `#131722`.
  - `Body / Row Primary`: `14px`, `font-weight: 500`, `#131722`.
  - `Secondary / Table Cell`: `13px`, `font-weight: 400–500`, `#6A6D78`.
  - `Group Header (Watchlist)`: `11px`, `font-weight: 600`, `uppercase`, `letter-spacing: 0.06em`, `#787B86`.
- **Formato de moneda (rioplatense / `es-AR`):**
  - Punto para miles, coma para decimales: `1.250.000,00` (o sin `,00` si se prefiere compacto en eje de gráficos).
  - Montos positivos/negativos en KPIs de saldo y deltas llevan signo explícito cuando corresponde (`+12,4%`, `-$ 15.000,00`).
  - Código de moneda como sufijo pequeño en mayúsculas (`11px`, `#6A6D78`, `font-weight: 500`): **`47.916,42` `ARS`**.

---

## 4. Espaciado, Radios y Elevación

- **Base de espaciado:** múltiplos de `4px` (`4, 8, 12, 16, 20, 24, 32`).
- **Radios:**
  - Inputs y botones: `8px` (`rounded-lg`)
  - KPI tiles y modales: `12px` (`rounded-xl`)
  - Pills, badges, tags de filtro y avatares de área: `9999px` (`rounded-full`)
- **Sombras:** prácticamente inexistentes en reposo (`none`); solo `0 8px 24px rgba(19, 23, 34, 0.08)` en modales, dropdowns y tooltips flotantes.

---

## 5. Layout y Estructura de Pantallas

### Navegación Global
- **Escritorio (`>= 768px`):** barra superior limpia de `56px` en `#FFFFFF` con borde inferior `1px solid #E0E3EB`:
  - Izquierda: logotipo minimalista **Budgeteate** + enlaces horizontales (`Resumen`, `Presupuesto`, `Movimientos`, `Ajustes` — activo en `#2962FF`).
  - Centro/Derecha: **Selector de mes** pill (`< Dic 2026 >`) + botón CTA oscuro **`+ Nuevo gasto`** (`#131722`) + botón salir.
- **Móvil (`< 768px`):** cabecera compacta con marca, selector de mes y `+`, más barra inferior fija (`56px`) con los 4 accesos.

### Patrones por Vista
1. **Resumen (Dashboard):**
   - Franja superior de **5 KPIs** en fila horizontal (`Total Ingresos`, `Gastos Reales`, `Saldo Actual`, `Gastos Pendientes`, `Proyección de Cierre`) con borde sutil `1px #EBECEF`, ícono circular y valor tabular + sufijo `ARS`.
   - Debajo, **split asimétrico en lienzo abierto** separado por un único divisor vertical `1px #E0E3EB`:
     - **Izquierda (~66%):** **Evolución Ingresos vs. Gastos** directamente sobre fondo blanco (curvas limpias `#089981` y `#F23645` con área degradada muy suave, grilla horizontal tenue, eje Y a la derecha con badge de valor actual, selector de rango `6M / 12M`).
     - **Derecha (~34%):** panel estilo **Watchlist** de **Áreas del mes** (lista compacta con badge circular, gastado/presupuestado, barra fina de `4px` y monto pendiente).
2. **Presupuesto e Ingresos:**
   - Franja limpia de **Ingresos del mes** (sin cards anidadas): input directo de **Sueldo del mes** + lista compacta de **Ingresos variables** + **Total Ingresos** destacado en `#089981`, separado por un divisor horizontal `1px`.
   - Debajo, tabla jerárquica estilo Watchlist agrupada por **Área** (encabezado `11px` uppercase con subtotal del área) → filas por **Ítem** con columnas alineadas (`Presupuestado` editable inline, `Gastado`, `Pendiente`, barra fina de avance y toggle `Pagado` que convierte el pendiente a `0,00` en verde).
3. **Movimientos:**
   - Barra de filtros con input pill `#F0F3FA` + selectores de Área e Ítem.
   - Listado limpio con separadores `1px #EBECEF`, badge circular de área, badge discreto de origen (`Telegram` / `Web`), subtítulo de moneda extranjera cuando exista (`USD 15,00 @ 1.200`) y acciones rápidas editar/eliminar.
4. **Ajustes y Backup:**
   - Secciones simples separadas por `1px` con descarga directa de backup SQLite (`.db`) y estado del servidor (moneda base, proveedor IA activo, bot Telegram).

---

## 6. Catálogo de Componentes Base (`web/src/components/ui/`)

Para mantener homogeneidad en v1 y en futuros incrementos, toda nueva pantalla debe construirse componiendo estos primitivos:

- `MoneyDisplay`: renderiza centavos en formato rioplatense `tabular-nums`, con sufijo de moneda pequeño y color semántico opcional (`neutral | positive | negative | auto`).
- `Button`: variantes `primary` (`#131722`), `accent` (`#2962FF`), `secondary` (borde `#E0E3EB`), `ghost` y `danger` (`#F23645`).
- `Input` / `Select`: altura uniforme (`38px`), fondo `#FFFFFF` o `#F0F3FA` (variante `pill` para buscadores), foco `2px solid #2962FF/25`.
- `Badge`: variantes `neutral`, `positive`, `negative`, `warning`, `accent` (incluyendo pill de origen `Telegram`/`Web` y estado `Pagado`).
- `AreaIcon`: badge circular (`28px`/`32px`) con color determinístico e inicial/ícono del área.
- `ProgressBar`: barra ultra-limpia de `4px`–`6px` con color automático según porcentaje (`<80%` azul, `80-100%` ámbar, `>100%` rojo, `pagado` verde).
- `Modal`: diálogo centrado limpio con sombra suave, cierre por `Esc`/overlay y footer alineado.
- `EmptyState` y `Toast`: estados vacíos accionables y notificaciones breves en esquina inferior derecha.

---

## 7. Reglas para Futuros Incrementos

- Nunca hardcodear colores hex en componentes de página: usar siempre los tokens CSS / utilidades semánticas.
- No envolver tablas o gráficos en cards con sombras pesadas; usar divisores `1px var(--border-hairline)` sobre `--bg-canvas`.
- Toda cifra monetaria debe pasar por `MoneyDisplay` (nunca formatear centavos a mano en una vista).
- Todo nuevo formulario o diálogo debe reutilizar `Modal`, `Input`, `Select` y `Button`.
