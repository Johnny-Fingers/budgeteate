import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { Calendar, ChevronLeft, ChevronRight } from 'lucide-react'
import { cn } from '../../lib/cn'
import { formatCompactDate, monthLabel, shiftMonth, todayISO } from '../../lib/format'

interface DatePickerProps {
  value: string // YYYY-MM-DD
  onChange: (isoDate: string) => void
  placeholder?: string
  disabled?: boolean
  'aria-label'?: string
  className?: string
}

interface PopoverPos {
  top?: number
  bottom?: number
  left: number
}

const WEEKDAY_HEADERS = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sá', 'Do']

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

function toISO(year: number, monthIndex: number, day: number): string {
  return `${year}-${pad2(monthIndex + 1)}-${pad2(day)}`
}

function monthFromISO(iso: string): string {
  if (/^\d{4}-\d{2}-\d{2}$/.test(iso)) return iso.slice(0, 7)
  return todayISO().slice(0, 7)
}

interface CalendarCell {
  iso: string
  day: number
  inMonth: boolean
}

function buildMonthGrid(viewMonth: string): CalendarCell[] {
  const [year, month] = viewMonth.split('-').map(Number)
  const firstDay = new Date(year, month - 1, 1)
  // Convert Sunday=0..Saturday=6 into Monday=0..Sunday=6
  const startOffset = (firstDay.getDay() + 6) % 7
  const daysInMonth = new Date(year, month, 0).getDate()
  const prevMonthDays = new Date(year, month - 1, 0).getDate()

  const cells: CalendarCell[] = []

  // Leading days from previous month
  const prevDate = new Date(year, month - 2, 1)
  for (let i = startOffset - 1; i >= 0; i--) {
    const d = prevMonthDays - i
    cells.push({
      iso: toISO(prevDate.getFullYear(), prevDate.getMonth(), d),
      day: d,
      inMonth: false,
    })
  }

  // Current month days
  for (let d = 1; d <= daysInMonth; d++) {
    cells.push({
      iso: toISO(year, month - 1, d),
      day: d,
      inMonth: true,
    })
  }

  // Trailing days from next month to fill 6 rows (42 cells) or 5 rows (35 cells)
  const totalCells = cells.length <= 35 ? 35 : 42
  const nextDate = new Date(year, month, 1)
  for (let d = 1; cells.length < totalCells; d++) {
    cells.push({
      iso: toISO(nextDate.getFullYear(), nextDate.getMonth(), d),
      day: d,
      inMonth: false,
    })
  }

  return cells
}

export function DatePicker({
  value,
  onChange,
  placeholder = 'Elegir fecha',
  disabled = false,
  'aria-label': ariaLabel,
  className,
}: DatePickerProps) {
  const [open, setOpen] = useState(false)
  const [viewMonth, setViewMonth] = useState(() => monthFromISO(value))
  const [pos, setPos] = useState<PopoverPos | null>(null)

  const triggerRef = useRef<HTMLButtonElement>(null)
  const popoverRef = useRef<HTMLDivElement>(null)

  const today = todayISO()
  const cells = useMemo(() => buildMonthGrid(viewMonth), [viewMonth])

  useEffect(() => {
    if (open) {
      setViewMonth(monthFromISO(value))
    }
  }, [open, value])

  const computePosition = useCallback(() => {
    const btn = triggerRef.current
    if (!btn) return
    const rect = btn.getBoundingClientRect()
    const popW = 280
    const popH = 310
    const gap = 6
    const margin = 8
    const spaceBelow = window.innerHeight - rect.bottom - margin - gap
    const spaceAbove = rect.top - margin - gap
    const openUp = spaceBelow < popH && spaceAbove > spaceBelow

    const left = Math.min(Math.max(margin, rect.left), window.innerWidth - popW - margin)
    if (openUp) {
      setPos({ bottom: window.innerHeight - rect.top + gap, left })
    } else {
      setPos({ top: rect.bottom + gap, left })
    }
  }, [])

  useLayoutEffect(() => {
    if (!open) return
    computePosition()
  }, [open, computePosition])

  useEffect(() => {
    if (!open) return

    const onPointerDown = (e: MouseEvent) => {
      const target = e.target as Node
      if (triggerRef.current?.contains(target) || popoverRef.current?.contains(target)) return
      setOpen(false)
    }
    const onKeyDown = (e: globalThis.KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        e.stopPropagation()
        setOpen(false)
        triggerRef.current?.focus()
      }
    }
    const onViewportChange = (e: Event) => {
      if (e.type === 'scroll' && popoverRef.current?.contains(e.target as Node)) return
      computePosition()
    }

    document.addEventListener('mousedown', onPointerDown)
    window.addEventListener('keydown', onKeyDown, true)
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      window.removeEventListener('keydown', onKeyDown, true)
      window.removeEventListener('resize', onViewportChange)
      window.removeEventListener('scroll', onViewportChange, true)
    }
  }, [open, computePosition])

  function pickDate(iso: string) {
    onChange(iso)
    setOpen(false)
    triggerRef.current?.focus()
  }

  return (
    <>
      <button
        ref={triggerRef}
        type="button"
        aria-expanded={open}
        aria-haspopup="dialog"
        aria-label={ariaLabel}
        disabled={disabled}
        onClick={() => !disabled && setOpen((v) => !v)}
        className={cn(
          'h-[38px] w-full bg-canvas border rounded-lg px-3 text-sm text-left tabular',
          'inline-flex items-center justify-between gap-2 transition-colors duration-150 cursor-pointer',
          'focus:outline-none focus:ring-2 focus:ring-accent/25 focus:border-accent',
          'disabled:opacity-60 disabled:bg-subtle disabled:cursor-not-allowed',
          open ? 'border-accent ring-2 ring-accent/25' : 'border-hairline hover:border-ink-3/70',
          className,
        )}
      >
        <span className={cn('truncate', value ? 'text-ink' : 'text-ink-3')}>
          {value ? formatCompactDate(value) : placeholder}
        </span>
        <Calendar
          size={15}
          className={cn('shrink-0 transition-colors', open ? 'text-accent' : 'text-ink-3')}
        />
      </button>

      {open &&
        pos &&
        createPortal(
          <div
            ref={popoverRef}
            role="dialog"
            aria-label="Seleccionar fecha"
            onClick={(e) => e.stopPropagation()}
            style={{
              position: 'fixed',
              top: pos.top,
              bottom: pos.bottom,
              left: pos.left,
              width: 280,
            }}
            className="z-[60] bg-canvas border border-hairline rounded-xl shadow-float p-3 select-none animate-fade-in"
          >
            {/* Month navigation header */}
            <div className="flex items-center justify-between mb-2.5">
              <button
                type="button"
                onClick={() => setViewMonth((m) => shiftMonth(m, -1))}
                aria-label="Mes anterior"
                className="h-7 w-7 inline-flex items-center justify-center rounded-lg text-ink-2 hover:text-ink hover:bg-pill transition-colors cursor-pointer"
              >
                <ChevronLeft size={15} />
              </button>
              <span className="text-[13px] font-semibold text-ink tracking-tight">
                {monthLabel(viewMonth, 'long')}
              </span>
              <button
                type="button"
                onClick={() => setViewMonth((m) => shiftMonth(m, 1))}
                aria-label="Mes siguiente"
                className="h-7 w-7 inline-flex items-center justify-center rounded-lg text-ink-2 hover:text-ink hover:bg-pill transition-colors cursor-pointer"
              >
                <ChevronRight size={15} />
              </button>
            </div>

            {/* Weekday labels */}
            <div className="grid grid-cols-7 mb-1">
              {WEEKDAY_HEADERS.map((wd) => (
                <span
                  key={wd}
                  className="text-center text-[11px] font-semibold uppercase tracking-wider text-ink-3 py-1"
                >
                  {wd}
                </span>
              ))}
            </div>

            {/* Days grid */}
            <div className="grid grid-cols-7 gap-0.5 tabular">
              {cells.map((cell) => {
                const isSelected = cell.iso === value
                const isToday = cell.iso === today
                return (
                  <button
                    key={cell.iso}
                    type="button"
                    onClick={() => pickDate(cell.iso)}
                    aria-pressed={isSelected}
                    aria-label={formatCompactDate(cell.iso)}
                    className={cn(
                      'h-8 w-full rounded-lg text-[13px] inline-flex items-center justify-center transition-colors cursor-pointer',
                      isSelected
                        ? 'bg-accent text-white font-semibold'
                        : isToday
                          ? 'text-accent font-semibold ring-1 ring-inset ring-accent/40 hover:bg-pill'
                          : cell.inMonth
                            ? 'text-ink hover:bg-pill'
                            : 'text-ink-3/55 hover:bg-subtle hover:text-ink-2',
                    )}
                  >
                    {cell.day}
                  </button>
                )
              })}
            </div>

            {/* Footer quick actions */}
            <div className="mt-2.5 pt-2 border-t border-line flex items-center justify-between">
              <button
                type="button"
                onClick={() => pickDate(today)}
                className="text-xs font-medium text-accent hover:text-accent-hover transition-colors cursor-pointer"
              >
                Hoy
              </button>
              <span className="text-[11px] text-ink-3 tabular">
                {value ? formatCompactDate(value) : ''}
              </span>
            </div>
          </div>,
          document.body,
        )}
    </>
  )
}
