/**
 * Formatting helpers. Rioplatense convention: "." for thousands, "," for decimals.
 * Implemented by hand (not Intl) so output is identical on every browser/locale.
 */

const MONTHS = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']
const MONTHS_SHORT = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic']
const WEEKDAYS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']

/** Typographic minus sign (U+2212), aligns with "+" in tabular figures. */
export const MINUS = '\u2212'

function groupThousands(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

export function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

/** 125000050 -> "1.250.000,50" */
export function formatAmount(cents: number, opts: { decimals?: boolean; sign?: boolean } = {}): string {
  const { decimals = true, sign = false } = opts
  const rounded = Math.round(cents)
  const abs = Math.abs(rounded)
  const body = decimals
    ? `${groupThousands(Math.floor(abs / 100))},${String(abs % 100).padStart(2, '0')}`
    : groupThousands(Math.round(abs / 100))
  if (rounded < 0 && body.replace(/[0.,]/g, '') !== '') return MINUS + body
  if (sign && rounded > 0) return '+' + body
  return body
}

/** Compact axis label: 125000000 -> "1,3 M" */
export function formatCompact(cents: number): string {
  const v = Math.abs(cents) / 100
  const neg = cents < 0 ? MINUS : ''
  const trim = (x: number) => (x >= 100 ? String(Math.round(x)) : String(Math.round(x * 10) / 10)).replace('.', ',')
  if (v >= 1_000_000) return `${neg}${trim(v / 1_000_000)} M`
  if (v >= 1_000) return `${neg}${trim(v / 1_000)} k`
  return `${neg}${Math.round(v)}`
}

/** Plain number with up to `maxDecimals` (e.g. exchange rates): 1200.5 -> "1.200,5" */
export function formatNumber(n: number, maxDecimals = 2): string {
  const fixed = Math.abs(n).toFixed(maxDecimals)
  const [intPart, decPart = ''] = fixed.split('.')
  const dec = decPart.replace(/0+$/, '')
  const body = groupThousands(Number(intPart)) + (dec ? ',' + dec : '')
  return n < 0 ? MINUS + body : body
}

export function formatPercent(v: number, opts: { sign?: boolean; decimals?: number } = {}): string {
  const { sign = false, decimals = 1 } = opts
  const abs = Math.abs(v).toFixed(decimals)
  const isZero = Number(abs) === 0
  const body = abs.replace('.', ',') + '%'
  if (v < 0 && !isZero) return MINUS + body
  if (sign && v > 0 && !isZero) return '+' + body
  return body
}

/**
 * Parses user input in rioplatense or plain format into cents.
 * "1.250,50" -> 125050 · "1250.5" -> 125050 · "1.500" -> 150000 (thousands) · "" -> null
 */
export function parseAmountInput(raw: string): number | null {
  let s = raw.trim().replace(/[\s$]/g, '').replace(/[A-Za-z]/g, '')
  if (s === '') return null
  if (s.includes(',')) {
    s = s.replace(/\./g, '').replace(',', '.')
  } else {
    const dots = (s.match(/\./g) ?? []).length
    const looksDecimal = dots === 1 && /\.\d{1,2}$/.test(s)
    if (!looksDecimal) s = s.replace(/\./g, '')
  }
  if (!/^-?\d+(\.\d+)?$/.test(s)) return null
  const n = Number(s)
  if (!Number.isFinite(n)) return null
  return Math.round(n * 100)
}

/** Parses a plain decimal (exchange rates): "1.200,50" / "1200.5" -> 1200.5 */
export function parseDecimalInput(raw: string): number | null {
  const cents = parseAmountInput(raw)
  return cents === null ? null : cents / 100
}

/** Editable representation for inputs: 4500000 -> "45.000", 4500050 -> "45.000,50" */
export function centsToInput(cents: number): string {
  if (cents === 0) return ''
  return Math.abs(cents) % 100 === 0 ? groupThousands(Math.abs(cents) / 100) : formatAmount(Math.abs(cents))
}

// ---------- Dates & months ----------

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

export function currentMonth(): string {
  const d = new Date()
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}`
}

export function todayISO(): string {
  const d = new Date()
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`
}

export function shiftMonth(month: string, delta: number): string {
  const [y, m] = month.split('-').map(Number)
  const d = new Date(y, m - 1 + delta, 1)
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}`
}

export function monthLabel(month: string, style: 'long' | 'short' = 'long'): string {
  const [y, m] = month.split('-').map(Number)
  const name = style === 'long' ? MONTHS[m - 1] : MONTHS_SHORT[m - 1]
  return `${capitalize(name)} ${y}`
}

export function monthName(month: string): string {
  const [, m] = month.split('-').map(Number)
  return MONTHS[m - 1]
}

/** Chart axis label: "Ago" or "Ene '27" */
export function monthAxisLabel(month: string, withYear: boolean): string {
  const [y, m] = month.split('-').map(Number)
  const name = capitalize(MONTHS_SHORT[m - 1])
  return withYear ? `${name} '${String(y).slice(2)}` : name
}

export function lastDayOfMonth(month: string): string {
  const [y, m] = month.split('-').map(Number)
  return `${month}-${pad2(new Date(y, m, 0).getDate())}`
}

/** Today when browsing the current month, otherwise the 1st of the selected month. */
export function defaultDateForMonth(month: string): string {
  return month === currentMonth() ? todayISO() : `${month}-01`
}

/** "2026-12-16" -> "Miércoles 16 de diciembre" */
export function formatDayHeader(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number)
  const dt = new Date(y, m - 1, d)
  return `${capitalize(WEEKDAYS[dt.getDay()])} ${d} de ${MONTHS[m - 1]}`
}

/** "2026-12-16" -> "16 dic" */
export function formatShortDate(iso: string): string {
  const [, m, d] = iso.split('-').map(Number)
  return `${d} ${MONTHS_SHORT[m - 1]}`
}

/** "2026-12-16" -> "16 dic 2026" */
export function formatCompactDate(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number)
  if (!y || !m || !d) return iso
  return `${d} ${MONTHS_SHORT[m - 1]} ${y}`
}
