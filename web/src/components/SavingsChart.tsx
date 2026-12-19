import { useMemo, useState } from 'react'
import { PiggyBank } from 'lucide-react'
import type { SavingsOverview } from '../lib/api'
import { cn } from '../lib/cn'
import { formatAmount, formatCompact, monthAxisLabel, monthLabel } from '../lib/format'
import { Link } from '../lib/router'

interface SavingsChartProps {
  data?: SavingsOverview
  currency: string
  rangeMonths: 6 | 12
  loading?: boolean
}

const W = 360
const H = 178
const PAD = { top: 14, right: 54, bottom: 26, left: 6 }
const PLOT_W = W - PAD.left - PAD.right
const PLOT_H = H - PAD.top - PAD.bottom

export function SavingsChart({ data, currency, rangeMonths, loading }: SavingsChartProps) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null)
  const [mode, setMode] = useState<'usd' | 'base'>('usd')

  const showUSD = Boolean(data?.has_usd_conversion) && mode === 'usd'
  const displayCurrency = showUSD ? 'USD' : currency
  const series = data?.series ?? []

  const geometry = useMemo(() => {
    const values = series.map((p) => (showUSD ? (p.saved_usd_cents ?? 0) : p.saved_base_cents))
    const maxVal = values.reduce((m, v) => Math.max(m, v), 0)
    const yMax = maxVal > 0 ? Math.ceil(maxVal * 1.18) : 100_00
    const count = Math.max(series.length, 1)
    const slotW = PLOT_W / count
    const barW = Math.max(8, Math.min(26, slotW * 0.56))

    const bars = series.map((p, i) => {
      const val = values[i]
      const h = val > 0 ? Math.max(3, (val / yMax) * PLOT_H) : 0
      const cx = PAD.left + slotW * (i + 0.5)
      return {
        month: p.month,
        val,
        x: cx - barW / 2,
        cx,
        y: PAD.top + PLOT_H - h,
        w: barW,
        h,
      }
    })

    const ticks = [0, 0.5, 1].map((f) => ({
      y: PAD.top + PLOT_H * (1 - f),
      val: Math.round(yMax * f),
    }))

    return { maxVal, bars, ticks, slotW }
  }, [series, showUSD])

  const activePoint = hoverIdx !== null && series[hoverIdx] ? series[hoverIdx] : series[series.length - 1]
  const activeValue = activePoint ? (showUSD ? (activePoint.saved_usd_cents ?? 0) : activePoint.saved_base_cents) : 0
  const totalValue = data ? (showUSD ? (data.total_saved_usd_cents ?? 0) : data.total_saved_base_cents) : 0

  return (
    <section aria-label="Ahorro mensual" className="flex flex-col">
      {/* Header */}
      <div className="flex items-start justify-between gap-2 mb-2.5">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h3 className="text-[15px] font-bold tracking-tight text-ink">Ahorro mensual</h3>
            <span className="text-[11px] font-medium text-ink-3 tabular">{rangeMonths}M</span>
          </div>

          {data?.has_savings_areas && (
            <div className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5 mt-1 tabular">
              <span className="text-[16px] font-bold text-positive">
                {formatAmount(totalValue, { decimals: showUSD })}
                <span className="text-[10px] font-medium text-ink-2 ml-1 uppercase">{displayCurrency}</span>
              </span>
              <span className="text-[11px] text-ink-3">acumulado</span>
            </div>
          )}
        </div>

        {/* USD / Base currency switcher when USD conversion is available */}
        {data?.has_usd_conversion && currency.toUpperCase() !== 'USD' && (
          <div className="inline-flex items-center bg-pill rounded-full p-0.5 text-[11px] font-semibold shrink-0">
            <button
              type="button"
              onClick={() => setMode('usd')}
              className={cn(
                'px-2 py-0.5 rounded-full transition-all cursor-pointer',
                showUSD ? 'bg-canvas text-ink shadow-xs' : 'text-ink-2 hover:text-ink',
              )}
            >
              USD
            </button>
            <button
              type="button"
              onClick={() => setMode('base')}
              className={cn(
                'px-2 py-0.5 rounded-full transition-all cursor-pointer uppercase',
                !showUSD ? 'bg-canvas text-ink shadow-xs' : 'text-ink-2 hover:text-ink',
              )}
            >
              {currency}
            </button>
          </div>
        )}
      </div>

      {/* Active/hovered month detail line */}
      {data?.has_savings_areas && activePoint && (
        <div className="flex flex-wrap items-center justify-between gap-1 text-[12px] text-ink-2 mb-1.5 tabular">
          <span>{monthLabel(activePoint.month, 'short')}</span>
          <span className="font-semibold text-ink">
            {formatAmount(activeValue, { decimals: showUSD })} {displayCurrency}
            {showUSD && currency.toUpperCase() !== 'USD' && activePoint.saved_base_cents > 0 && (
              <span className="font-normal text-ink-3 ml-1.5">
                ({formatAmount(activePoint.saved_base_cents, { decimals: false })} {currency})
              </span>
            )}
          </span>
        </div>
      )}

      {/* Chart body */}
      {loading && !data ? (
        <div className="h-[168px] skeleton rounded-lg" />
      ) : !data?.has_savings_areas ? (
        <div className="h-[168px] flex flex-col items-center justify-center text-center px-3 border border-dashed border-hairline rounded-xl bg-subtle/40">
          <span className="h-8 w-8 rounded-full bg-positive-soft text-positive inline-flex items-center justify-center mb-2">
            <PiggyBank size={15} />
          </span>
          <p className="text-[13px] font-medium text-ink">Sin área de ahorro configurada</p>
          <p className="text-[11px] text-ink-2 mt-0.5 max-w-[240px]">
            Editá un área en{' '}
            <Link to="/presupuesto" className="text-accent hover:text-accent-hover font-medium">
              Presupuesto
            </Link>{' '}
            y marcá &ldquo;Es área de ahorro / inversión&rdquo;.
          </p>
        </div>
      ) : geometry.maxVal === 0 ? (
        <div className="h-[168px] flex flex-col items-center justify-center text-center px-3 border-t border-b border-line">
          <p className="text-[13px] font-medium text-ink">Sin aportes registrados en {rangeMonths}M</p>
          <p className="text-[11px] text-ink-2 mt-0.5">
            Cargá gastos en tus ítems de ahorro para ver la evolución mensual.
          </p>
        </div>
      ) : (
        <div className="relative w-full select-none">
          <svg
            viewBox={`0 0 ${W} ${H}`}
            className="w-full h-auto overflow-visible"
            role="img"
            aria-label={`Ahorro mensual en ${displayCurrency}`}
            onMouseLeave={() => setHoverIdx(null)}
          >
            {/* Horizontal gridlines + right Y ticks */}
            {geometry.ticks.map((tk, i) => (
              <g key={i}>
                <line
                  x1={PAD.left}
                  x2={W - PAD.right}
                  y1={tk.y}
                  y2={tk.y}
                  stroke="#F0F3FA"
                  strokeWidth="1"
                />
                <text x={W - PAD.right + 6} y={tk.y + 3.5} fill="#787B86" fontSize="10" className="tabular">
                  {formatCompact(tk.val)}
                </text>
              </g>
            ))}

            {/* Bars */}
            {geometry.bars.map((b, i) => {
              const isFocused = hoverIdx === i || (hoverIdx === null && i === geometry.bars.length - 1)
              return (
                <g key={b.month}>
                  {b.h > 0 ? (
                    <rect
                      x={b.x}
                      y={b.y}
                      width={b.w}
                      height={b.h}
                      rx={3.5}
                      fill="#089981"
                      fillOpacity={hoverIdx === null ? (isFocused ? 0.95 : 0.65) : isFocused ? 1 : 0.32}
                      className="transition-opacity duration-150"
                    />
                  ) : (
                    <rect
                      x={b.x}
                      y={PAD.top + PLOT_H - 2}
                      width={b.w}
                      height={2}
                      rx={1}
                      fill="#E0E3EB"
                    />
                  )}
                </g>
              )
            })}

            {/* X-axis month labels */}
            {geometry.bars.map((b, i) => {
              const step = series.length > 6 ? 2 : 1
              if (i % step !== 0 && i !== series.length - 1) return null
              const isFocused = hoverIdx === i
              return (
                <text
                  key={`lbl-${b.month}`}
                  x={b.cx}
                  y={H - 7}
                  textAnchor="middle"
                  fill={isFocused ? '#131722' : '#787B86'}
                  fontSize="10"
                  fontWeight={isFocused ? '600' : '400'}
                >
                  {monthAxisLabel(b.month, i === 0 && series.length > 6)}
                </text>
              )
            })}

            {/* Invisible hover hit targets */}
            {geometry.bars.map((b, i) => (
              <rect
                key={`hit-${b.month}`}
                x={PAD.left + i * geometry.slotW}
                y={PAD.top}
                width={geometry.slotW}
                height={PLOT_H}
                fill="transparent"
                className="cursor-pointer"
                onMouseEnter={() => setHoverIdx(i)}
                onClick={() => setHoverIdx(i)}
              />
            ))}
          </svg>
        </div>
      )}
    </section>
  )
}
