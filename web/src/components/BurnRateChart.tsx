import { useMemo, useState } from 'react'
import type { MonthlyBurnRate } from '../lib/api'
import { cn } from '../lib/cn'
import { formatAmount, formatCompact } from '../lib/format'

interface BurnRateChartProps {
  data?: MonthlyBurnRate
  currency: string
  loading?: boolean
}

const W = 360
const H = 178
const PAD = { top: 14, right: 54, bottom: 26, left: 6 }
const PLOT_W = W - PAD.left - PAD.right
const PLOT_H = H - PAD.top - PAD.bottom

function buildLinePath(pts: Array<{ x: number; y: number }>): string {
  if (pts.length === 0) return ''
  return pts.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join(' ')
}

export function BurnRateChart({ data, currency, loading }: BurnRateChartProps) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null)

  const points = data?.points ?? []
  const daysInMonth = data?.days_in_month ?? 30
  const budgeted = data?.budgeted_cents ?? 0
  const totalSpent = data?.total_spent_cents ?? 0

  // Determine pace status color: over budget -> coral, >10% ahead of linear pace -> amber, otherwise accent blue.
  const paceColor = useMemo(() => {
    if (!data || budgeted <= 0) return '#2962FF'
    if (totalSpent > budgeted) return '#F23645'
    if (data.days_elapsed > 0) {
      const expectedByNow = (budgeted / daysInMonth) * data.days_elapsed
      if (totalSpent > expectedByNow * 1.1) return '#E68A00'
    }
    return '#2962FF'
  }, [data, budgeted, totalSpent, daysInMonth])

  const geometry = useMemo(() => {
    const maxCum = points.reduce((m, p) => Math.max(m, p.cum_spent_cents), 0)
    const maxDaily = points.reduce((m, p) => Math.max(m, p.daily_spent_cents), 0)
    const maxVal = Math.max(maxCum, budgeted)
    const yMax = maxVal > 0 ? Math.ceil(maxVal * 1.15) : 100_00

    const xAtDay = (day: number) =>
      daysInMonth <= 1 ? PAD.left + PLOT_W / 2 : PAD.left + ((day - 1) / (daysInMonth - 1)) * PLOT_W
    const yAt = (cents: number) => PAD.top + PLOT_H - (Math.max(0, cents) / yMax) * PLOT_H

    const cumPts = points.map((p) => ({
      x: xAtDay(p.day),
      y: yAt(p.cum_spent_cents),
    }))

    const linePath = buildLinePath(cumPts)
    const areaPath =
      cumPts.length > 0
        ? `${linePath} L ${cumPts[cumPts.length - 1].x.toFixed(1)} ${(PAD.top + PLOT_H).toFixed(1)} L ${cumPts[0].x.toFixed(1)} ${(PAD.top + PLOT_H).toFixed(1)} Z`
        : ''

    // Daily spend bars scaled proportionally to occupy up to 35% of plot height so spikes are readable without cluttering the cumulative line.
    const slotW = PLOT_W / Math.max(daysInMonth, 1)
    const barW = Math.max(2, Math.min(7, slotW * 0.55))
    const dailyBars = points.map((p, i) => {
      const h = maxDaily > 0 && p.daily_spent_cents > 0 ? Math.max(2, (p.daily_spent_cents / maxDaily) * (PLOT_H * 0.32)) : 0
      return {
        day: p.day,
        x: cumPts[i].x - barW / 2,
        y: PAD.top + PLOT_H - h,
        w: barW,
        h,
      }
    })

    const ticks = [0, 0.5, 1].map((f) => ({
      y: PAD.top + PLOT_H * (1 - f),
      val: Math.round(yMax * f),
    }))

    const paceLine =
      budgeted > 0
        ? {
            x1: xAtDay(1),
            y1: yAt(0),
            x2: xAtDay(daysInMonth),
            y2: yAt(budgeted),
          }
        : null

    const xTicks = [1, Math.round(daysInMonth / 3), Math.round((daysInMonth * 2) / 3), daysInMonth]

    return { maxVal, cumPts, linePath, areaPath, dailyBars, ticks, paceLine, xTicks, xAtDay, slotW }
  }, [points, budgeted, daysInMonth])

  const activeDay = hoverIdx !== null && points[hoverIdx] ? points[hoverIdx] : points[points.length - 1]
  const hasData = (data?.total_spent_cents ?? 0) > 0 || budgeted > 0

  return (
    <section aria-label="Ritmo de gasto diario" className="flex flex-col">
      {/* Header */}
      <div className="flex items-start justify-between gap-2 mb-2.5">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h3 className="text-[15px] font-bold tracking-tight text-ink">Ritmo de gasto</h3>
            {data && (
              <span className="text-[11px] font-medium text-ink-3 tabular">
                {data.days_remaining > 0 ? `Día ${data.days_elapsed}/${data.days_in_month}` : 'Mes cerrado'}
              </span>
            )}
          </div>

          {data && hasData && (
            <div className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5 mt-1 tabular">
              <span className="text-[16px] font-bold text-ink">
                {formatAmount(data.daily_average_cents, { decimals: false })}
                <span className="text-[10px] font-medium text-ink-2 ml-1 uppercase">{currency}/día</span>
              </span>
              {budgeted > 0 && data.days_remaining > 0 ? (
                <span
                  className={cn(
                    'text-[11px] font-medium',
                    totalSpent > budgeted
                      ? 'text-negative'
                      : data.remaining_daily_cents < data.ideal_daily_cents
                        ? 'text-warning'
                        : 'text-positive',
                  )}
                >
                  {totalSpent > budgeted
                    ? 'Presup. superado'
                    : `Disp. ${formatAmount(data.remaining_daily_cents, { decimals: false })}/día`}
                </span>
              ) : (
                data.projected_month_cents > 0 && (
                  <span className="text-[11px] text-ink-3">
                    Proy. {formatCompact(data.projected_month_cents)}
                  </span>
                )
              )}
            </div>
          )}
        </div>
      </div>

      {/* Hovered/current day strip */}
      {data && hasData && activeDay && (
        <div className="flex flex-wrap items-center justify-between gap-1 text-[12px] text-ink-2 mb-1.5 tabular">
          <span>
            Día {activeDay.day}
            {activeDay.daily_spent_cents > 0 && (
              <span className="text-ink-3 ml-1.5">
                (+{formatAmount(activeDay.daily_spent_cents, { decimals: false })})
              </span>
            )}
          </span>
          <span className="font-semibold text-ink">
            Acum. {formatAmount(activeDay.cum_spent_cents, { decimals: false })} {currency}
          </span>
        </div>
      )}

      {/* Chart body */}
      {loading && !data ? (
        <div className="h-[168px] skeleton rounded-lg" />
      ) : !hasData ? (
        <div className="h-[168px] flex flex-col items-center justify-center text-center px-3 border-t border-b border-line">
          <p className="text-[13px] font-medium text-ink">Sin consumo registrado este mes</p>
          <p className="text-[11px] text-ink-2 mt-0.5 max-w-[240px]">
            Mide tu ritmo diario de gastos (sin contar áreas de ahorro) frente al presupuesto mensual.
          </p>
        </div>
      ) : (
        <div className="relative w-full select-none">
          <svg
            viewBox={`0 0 ${W} ${H}`}
            className="w-full h-auto overflow-visible"
            role="img"
            aria-label={`Ritmo de gasto diario en ${currency}`}
            onMouseLeave={() => setHoverIdx(null)}
          >
            <defs>
              <linearGradient id="bt-grad-burn" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={paceColor} stopOpacity="0.16" />
                <stop offset="100%" stopColor={paceColor} stopOpacity="0" />
              </linearGradient>
            </defs>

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

            {/* Ideal linear budget pace reference line */}
            {geometry.paceLine && (
              <line
                x1={geometry.paceLine.x1}
                y1={geometry.paceLine.y1}
                x2={geometry.paceLine.x2}
                y2={geometry.paceLine.y2}
                stroke="#C6CBD6"
                strokeWidth="1.2"
                strokeDasharray="4 3"
              />
            )}

            {/* Subtle daily spend bars */}
            {geometry.dailyBars.map((b) =>
              b.h > 0 ? (
                <rect
                  key={`day-${b.day}`}
                  x={b.x}
                  y={b.y}
                  width={b.w}
                  height={b.h}
                  rx={1.5}
                  fill={paceColor}
                  fillOpacity="0.18"
                />
              ) : null,
            )}

            {/* Cumulative area & line */}
            {geometry.areaPath && <path d={geometry.areaPath} fill="url(#bt-grad-burn)" className="chart-area" />}
            {geometry.linePath && (
              <path
                d={geometry.linePath}
                fill="none"
                stroke={paceColor}
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}

            {/* Last elapsed day dot */}
            {geometry.cumPts.length > 0 && hoverIdx === null && (
              <circle
                cx={geometry.cumPts[geometry.cumPts.length - 1].x}
                cy={geometry.cumPts[geometry.cumPts.length - 1].y}
                r="3.5"
                fill={paceColor}
                stroke="#FFFFFF"
                strokeWidth="1.5"
              />
            )}

            {/* Hover crosshair & focus dot */}
            {hoverIdx !== null && geometry.cumPts[hoverIdx] && (
              <g>
                <line
                  x1={geometry.cumPts[hoverIdx].x}
                  x2={geometry.cumPts[hoverIdx].x}
                  y1={PAD.top}
                  y2={PAD.top + PLOT_H}
                  stroke="#C6CBD6"
                  strokeWidth="1"
                  strokeDasharray="3 3"
                />
                <circle
                  cx={geometry.cumPts[hoverIdx].x}
                  cy={geometry.cumPts[hoverIdx].y}
                  r="4"
                  fill={paceColor}
                  stroke="#FFFFFF"
                  strokeWidth="2"
                />
              </g>
            )}

            {/* X-axis day labels */}
            {geometry.xTicks.map((d) => (
              <text
                key={`xt-${d}`}
                x={geometry.xAtDay(d)}
                y={H - 7}
                textAnchor={d === 1 ? 'start' : d === daysInMonth ? 'end' : 'middle'}
                fill="#787B86"
                fontSize="10"
                className="tabular"
              >
                {d}
              </text>
            ))}

            {/* Invisible hover columns for elapsed days */}
            {geometry.cumPts.map((pt, i) => (
              <rect
                key={`hit-${i}`}
                x={Math.max(PAD.left, pt.x - geometry.slotW / 2)}
                y={PAD.top}
                width={geometry.slotW}
                height={PLOT_H}
                fill="transparent"
                className="cursor-crosshair"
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
