import { useMemo, useState } from 'react'
import type { EvolutionPoint } from '../lib/api'
import { cn } from '../lib/cn'
import { formatAmount, formatCompact, formatPercent, monthAxisLabel, monthLabel } from '../lib/format'

interface EvolutionChartProps {
  series: EvolutionPoint[]
  currency: string
  rangeMonths: 6 | 12
  onRangeChange: (months: 6 | 12) => void
  loading?: boolean
}

const W = 720
const H = 280
const PAD = { top: 20, right: 76, bottom: 30, left: 10 }
const PLOT_W = W - PAD.left - PAD.right
const PLOT_H = H - PAD.top - PAD.bottom

function buildSmoothPath(pts: Array<{ x: number; y: number }>): string {
  if (pts.length === 0) return ''
  if (pts.length === 1) return `M ${pts[0].x} ${pts[0].y}`
  let d = `M ${pts[0].x.toFixed(1)} ${pts[0].y.toFixed(1)}`
  for (let i = 1; i < pts.length; i++) {
    const prev = pts[i - 1]
    const curr = pts[i]
    const cx = ((prev.x + curr.x) / 2).toFixed(1)
    d += ` C ${cx} ${prev.y.toFixed(1)}, ${cx} ${curr.y.toFixed(1)}, ${curr.x.toFixed(1)} ${curr.y.toFixed(1)}`
  }
  return d
}

function buildAreaPath(pts: Array<{ x: number; y: number }>, baseY: number): string {
  if (pts.length === 0) return ''
  const line = buildSmoothPath(pts)
  const last = pts[pts.length - 1]
  const first = pts[0]
  return `${line} L ${last.x.toFixed(1)} ${baseY.toFixed(1)} L ${first.x.toFixed(1)} ${baseY.toFixed(1)} Z`
}

export function EvolutionChart({ series, currency, rangeMonths, onRangeChange, loading }: EvolutionChartProps) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null)

  const geometry = useMemo(() => {
    const maxVal = series.reduce((m, p) => Math.max(m, p.total_income_cents, p.total_spent_cents), 0)
    const yMax = maxVal > 0 ? Math.ceil(maxVal * 1.14) : 100_00
    const count = Math.max(series.length, 1)

    const xAt = (i: number) =>
      count === 1 ? PAD.left + PLOT_W / 2 : PAD.left + (i / (count - 1)) * PLOT_W
    const yAt = (cents: number) => PAD.top + PLOT_H - (Math.max(0, cents) / yMax) * PLOT_H

    const incomePts = series.map((p, i) => ({ x: xAt(i), y: yAt(p.total_income_cents) }))
    const spentPts = series.map((p, i) => ({ x: xAt(i), y: yAt(p.total_spent_cents) }))
    const ticks = [0, 0.25, 0.5, 0.75, 1].map((f) => ({
      y: PAD.top + PLOT_H * (1 - f),
      val: Math.round(yMax * f),
    }))

    return {
      maxVal,
      yMax,
      incomePts,
      spentPts,
      incomeLine: buildSmoothPath(incomePts),
      spentLine: buildSmoothPath(spentPts),
      incomeArea: buildAreaPath(incomePts, PAD.top + PLOT_H),
      spentArea: buildAreaPath(spentPts, PAD.top + PLOT_H),
      ticks,
    }
  }, [series])

  const activePoint = hoverIdx !== null && series[hoverIdx] ? series[hoverIdx] : series[series.length - 1]
  const animKey = `${rangeMonths}-${series[series.length - 1]?.month ?? 'empty'}-${geometry.maxVal}`
  const lastIncPt = geometry.incomePts[geometry.incomePts.length - 1]
  const lastSpPt = geometry.spentPts[geometry.spentPts.length - 1]

  // Avoid overlapping the two right-axis value tags.
  let incTagY = lastIncPt?.y ?? PAD.top
  let spTagY = lastSpPt?.y ?? PAD.top + PLOT_H
  if (Math.abs(incTagY - spTagY) < 20) {
    if (incTagY <= spTagY) {
      incTagY = Math.max(PAD.top + 8, incTagY - 10)
      spTagY = Math.min(PAD.top + PLOT_H - 8, spTagY + 10)
    } else {
      spTagY = Math.max(PAD.top + 8, spTagY - 10)
      incTagY = Math.min(PAD.top + PLOT_H - 8, incTagY + 10)
    }
  }

  return (
    <section className="flex flex-col">
      {/* Section Header — TradingView open canvas header */}
      <div className="flex flex-wrap items-center justify-between gap-3 mb-3">
        <div>
          <h2 className="text-[19px] sm:text-[21px] font-bold tracking-tight text-ink">
            Evolución mensual
          </h2>
          {activePoint && (
            <div className="flex flex-wrap items-center gap-x-4 gap-y-1 mt-1 text-[13px] tabular">
              <span className="text-ink-2 font-medium">{monthLabel(activePoint.month, 'long')}</span>
              <span className="inline-flex items-center gap-1.5">
                <span className="h-2 w-2 rounded-full bg-positive" />
                <span className="text-ink-2">Ingresos</span>
                <strong className="font-semibold text-ink">
                  {formatAmount(activePoint.total_income_cents, { decimals: false })}
                </strong>
                {activePoint.income_delta_pct !== undefined && (
                  <span
                    className={cn(
                      'text-xs font-medium',
                      activePoint.income_delta_pct >= 0 ? 'text-positive' : 'text-negative',
                    )}
                  >
                    {formatPercent(activePoint.income_delta_pct, { sign: true })}
                  </span>
                )}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="h-2 w-2 rounded-full bg-negative" />
                <span className="text-ink-2">Gastos</span>
                <strong className="font-semibold text-ink">
                  {formatAmount(activePoint.total_spent_cents, { decimals: false })}
                </strong>
                {activePoint.spent_delta_pct !== undefined && (
                  <span
                    className={cn(
                      'text-xs font-medium',
                      activePoint.spent_delta_pct <= 0 ? 'text-positive' : 'text-negative',
                    )}
                  >
                    {formatPercent(activePoint.spent_delta_pct, { sign: true })}
                  </span>
                )}
              </span>
            </div>
          )}
        </div>

        {/* Range switch pill */}
        <div className="inline-flex items-center bg-pill rounded-full p-0.5 text-xs font-semibold">
          {([6, 12] as const).map((n) => (
            <button
              key={n}
              type="button"
              onClick={() => onRangeChange(n)}
              className={cn(
                'px-3 py-1 rounded-full transition-all duration-150 cursor-pointer',
                rangeMonths === n ? 'bg-canvas text-ink shadow-xs' : 'text-ink-2 hover:text-ink',
              )}
            >
              {n}M
            </button>
          ))}
        </div>
      </div>

      {/* SVG Canvas */}
      <div className="relative w-full select-none">
        {loading && series.length === 0 ? (
          <div className="h-[260px] skeleton rounded-lg" />
        ) : geometry.maxVal === 0 ? (
          <div className="h-[240px] flex flex-col items-center justify-center text-center border-t border-b border-line">
            <p className="text-sm font-medium text-ink">Sin datos históricos en este período</p>
            <p className="text-xs text-ink-2 mt-1">
              A medida que cargues ingresos y gastos mes a mes, verás aquí la curva de evolución.
            </p>
          </div>
        ) : (
          <svg
            key={animKey}
            viewBox={`0 0 ${W} ${H}`}
            className="w-full h-auto overflow-visible"
            role="img"
            aria-label={`Gráfica evolutiva de ingresos y gastos en ${currency}`}
            onMouseLeave={() => setHoverIdx(null)}
          >
            <defs>
              <linearGradient id="bt-grad-inc" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#089981" stopOpacity="0.16" />
                <stop offset="100%" stopColor="#089981" stopOpacity="0" />
              </linearGradient>
              <linearGradient id="bt-grad-sp" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#F23645" stopOpacity="0.15" />
                <stop offset="100%" stopColor="#F23645" stopOpacity="0" />
              </linearGradient>
            </defs>

            {/* Horizontal subtle gridlines + right-aligned Y-axis labels */}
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
                <text
                  x={W - PAD.right + 8}
                  y={tk.y + 4}
                  fill="#787B86"
                  fontSize="11"
                  className="tabular"
                >
                  {formatCompact(tk.val)}
                </text>
              </g>
            ))}

            {/* Soft gradient fills */}
            <path d={geometry.incomeArea} fill="url(#bt-grad-inc)" className="chart-area" />
            <path d={geometry.spentArea} fill="url(#bt-grad-sp)" className="chart-area" />

            {/* Crisp animated curves */}
            <path
              d={geometry.incomeLine}
              fill="none"
              stroke="#089981"
              strokeWidth="2"
              strokeLinecap="round"
              pathLength={1}
              className="chart-line"
            />
            <path
              d={geometry.spentLine}
              fill="none"
              stroke="#F23645"
              strokeWidth="2"
              strokeLinecap="round"
              pathLength={1}
              className="chart-line"
            />

            {/* Right-axis TradingView current-value tags */}
            {lastIncPt && series.length > 0 && (
              <g className="animate-fade-in">
                <rect x={W - PAD.right + 4} y={incTagY - 9} width={68} height={18} rx={4} fill="#089981" />
                <text
                  x={W - PAD.right + 38}
                  y={incTagY + 3.5}
                  textAnchor="middle"
                  fill="#FFFFFF"
                  fontSize="10.5"
                  fontWeight="600"
                  className="tabular"
                >
                  {formatCompact(series[series.length - 1].total_income_cents)}
                </text>
              </g>
            )}
            {lastSpPt && series.length > 0 && (
              <g className="animate-fade-in">
                <rect x={W - PAD.right + 4} y={spTagY - 9} width={68} height={18} rx={4} fill="#F23645" />
                <text
                  x={W - PAD.right + 38}
                  y={spTagY + 3.5}
                  textAnchor="middle"
                  fill="#FFFFFF"
                  fontSize="10.5"
                  fontWeight="600"
                  className="tabular"
                >
                  {formatCompact(series[series.length - 1].total_spent_cents)}
                </text>
              </g>
            )}

            {/* Hover crosshair & focus dots */}
            {hoverIdx !== null && geometry.incomePts[hoverIdx] && geometry.spentPts[hoverIdx] && (
              <g>
                <line
                  x1={geometry.incomePts[hoverIdx].x}
                  x2={geometry.incomePts[hoverIdx].x}
                  y1={PAD.top}
                  y2={PAD.top + PLOT_H}
                  stroke="#C6CBD6"
                  strokeWidth="1"
                  strokeDasharray="3 3"
                />
                <circle
                  cx={geometry.incomePts[hoverIdx].x}
                  cy={geometry.incomePts[hoverIdx].y}
                  r="4.5"
                  fill="#089981"
                  stroke="#FFFFFF"
                  strokeWidth="2"
                />
                <circle
                  cx={geometry.spentPts[hoverIdx].x}
                  cy={geometry.spentPts[hoverIdx].y}
                  r="4.5"
                  fill="#F23645"
                  stroke="#FFFFFF"
                  strokeWidth="2"
                />
              </g>
            )}

            {/* X-axis month labels */}
            {series.map((p, i) => {
              const showYear = i === 0 || p.month.endsWith('-01')
              const step = series.length > 8 ? 2 : 1
              if (i % step !== 0 && i !== series.length - 1) return null
              return (
                <text
                  key={p.month}
                  x={geometry.incomePts[i].x}
                  y={H - 8}
                  textAnchor="middle"
                  fill={hoverIdx === i ? '#131722' : '#787B86'}
                  fontSize="11"
                  fontWeight={hoverIdx === i ? '600' : '400'}
                >
                  {monthAxisLabel(p.month, showYear)}
                </text>
              )
            })}

            {/* Invisible interactive hover columns */}
            {series.map((p, i) => {
              const colW = PLOT_W / Math.max(series.length, 1)
              const x = geometry.incomePts[i].x - colW / 2
              return (
                <rect
                  key={`hit-${p.month}`}
                  x={Math.max(PAD.left, x)}
                  y={PAD.top}
                  width={colW}
                  height={PLOT_H}
                  fill="transparent"
                  className="cursor-crosshair"
                  onMouseEnter={() => setHoverIdx(i)}
                  onClick={() => setHoverIdx(i)}
                />
              )
            })}
          </svg>
        )}
      </div>
    </section>
  )
}
