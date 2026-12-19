import { useState } from 'react'
import {
  ArrowDownRight,
  ArrowUpRight,
  ChevronRight,
  Clock,
  Scale,
  Target,
  Wallet,
} from 'lucide-react'
import { api } from '../lib/api'
import { useAppState } from '../lib/app-state'
import { useCurrency } from '../lib/auth'
import { cn } from '../lib/cn'
import { formatAmount, formatPercent } from '../lib/format'
import { useAsync } from '../lib/hooks'
import { stagger } from '../lib/motion'
import { Link } from '../lib/router'
import { BurnRateChart } from '../components/BurnRateChart'
import { EvolutionChart } from '../components/EvolutionChart'
import { SavingsChart } from '../components/SavingsChart'
import { AreaIcon } from '../components/ui/AreaIcon'
import { Button } from '../components/ui/Button'
import { EmptyState } from '../components/ui/EmptyState'
import { MoneyDisplay } from '../components/ui/MoneyDisplay'
import { ProgressBar } from '../components/ui/ProgressBar'

export function DashboardPage() {
  const { month, version, openExpenseModal } = useAppState()
  const currency = useCurrency()
  const [rangeMonths, setRangeMonths] = useState<6 | 12>(6)

  const { data: dash, loading: dashLoading } = useAsync(() => api.monthly(month), [month, version])
  const { data: series, loading: evoLoading } = useAsync(
    () => api.evolution(month, rangeMonths),
    [month, rangeMonths, version],
  )
  const { data: savings, loading: savingsLoading } = useAsync(
    () => api.savings(month, rangeMonths),
    [month, rangeMonths, version],
  )
  const { data: burnRate, loading: burnLoading } = useAsync(
    () => api.burnRate(month),
    [month, version],
  )

  const unpaidCount = dash
    ? dash.areas.reduce(
        (acc, a) => acc + a.items.filter((it) => it.has_budget && !it.is_paid && it.pending_cents > 0).length,
        0,
      )
    : 0

  const budgetPct =
    dash && dash.total_budgeted_cents > 0
      ? (dash.total_spent_cents / dash.total_budgeted_cents) * 100
      : null

  const kpis = dash
    ? [
        {
          label: 'Total Ingresos',
          cents: dash.total_income_cents,
          tone: 'neutral' as const,
          sub: `Sueldo ${formatAmount(dash.base_salary_cents, { decimals: false })} · Extras ${formatAmount(dash.variable_income_cents, { decimals: false })}`,
          subTone: 'text-ink-2',
          icon: ArrowUpRight,
          iconBg: 'bg-positive-soft text-positive',
        },
        {
          label: 'Gastos Reales',
          cents: dash.total_spent_cents,
          tone: 'neutral' as const,
          sub:
            budgetPct !== null
              ? `${formatPercent(budgetPct)} de ${formatAmount(dash.total_budgeted_cents, { decimals: false })}`
              : 'Sin presupuesto cargado',
          subTone:
            budgetPct !== null && budgetPct > 100
              ? 'text-negative'
              : budgetPct !== null && budgetPct >= 80
                ? 'text-warning'
                : 'text-ink-2',
          icon: ArrowDownRight,
          iconBg: 'bg-negative-soft text-negative',
        },
        {
          label: 'Saldo Actual',
          cents: dash.current_balance_cents,
          tone: 'auto' as const,
          sub: 'Ingresos − Gastos reales',
          subTone: 'text-ink-2',
          icon: Scale,
          iconBg: 'bg-pill text-ink',
        },
        {
          label: 'Gastos Pendientes',
          cents: dash.pending_expenses_cents,
          tone: dash.pending_expenses_cents > 0 ? ('neutral' as const) : ('positive' as const),
          sub:
            unpaidCount > 0
              ? `${unpaidCount} ${unpaidCount === 1 ? 'ítem por cubrir' : 'ítems por cubrir'}`
              : 'Todo cubierto o pagado',
          subTone: unpaidCount > 0 ? 'text-ink-2' : 'text-positive',
          icon: Clock,
          iconBg: 'bg-warning-soft text-warning',
        },
        {
          label: 'Proyección de Cierre',
          cents: dash.projected_closing_balance_cents,
          tone: 'auto' as const,
          sub: 'Saldo actual − Pendientes',
          subTone: dash.projected_closing_balance_cents >= 0 ? 'text-positive' : 'text-negative',
          icon: Target,
          iconBg:
            dash.projected_closing_balance_cents >= 0
              ? 'bg-positive-soft text-positive'
              : 'bg-negative-soft text-negative',
        },
      ]
    : []

  return (
    <div className="space-y-7">
      {/* Top KPI strip — TradingView ticker cards (clean 1px border, zero heavy shadows) */}
      <section aria-label="Indicadores del mes" className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
        {dashLoading && !dash
          ? Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="border border-line rounded-xl p-4 space-y-3">
                <div className="h-4 w-24 skeleton" />
                <div className="h-7 w-36 skeleton" />
                <div className="h-3 w-28 skeleton" />
              </div>
            ))
          : kpis.map((kpi, idx) => {
              const Icon = kpi.icon
              return (
                <div
                  key={kpi.label}
                  style={stagger(idx, 40)}
                  className="animate-fade-up border border-line hover:border-hairline rounded-xl px-4 py-3.5 bg-canvas transition-colors duration-150"
                >
                  <div className="flex items-center gap-2 mb-2.5">
                    <span className={cn('h-6 w-6 rounded-full inline-flex items-center justify-center', kpi.iconBg)}>
                      <Icon size={13} strokeWidth={2.2} />
                    </span>
                    <span className="text-[13px] font-medium text-ink-2">{kpi.label}</span>
                  </div>
                  <MoneyDisplay cents={kpi.cents} currency={currency} tone={kpi.tone} size="lg" />
                  <p className={cn('text-[12px] mt-1.5 truncate tabular', kpi.subTone)}>{kpi.sub}</p>
                </div>
              )
            })}
      </section>

      {/* Main open-canvas asymmetric split separated by a single 1px vertical hairline */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-0">
        {/* Left: Evolution chart + Savings & Burn Rate panels on white canvas */}
        <div className="lg:col-span-8 lg:pr-8 flex flex-col">
          <EvolutionChart
            series={series ?? []}
            currency={currency}
            rangeMonths={rangeMonths}
            onRangeChange={setRangeMonths}
            loading={evoLoading}
          />

          <div className="mt-7 pt-6 border-t border-hairline grid grid-cols-1 md:grid-cols-2 gap-7 md:gap-0">
            <div className="md:pr-6">
              <SavingsChart
                data={savings}
                currency={currency}
                rangeMonths={rangeMonths}
                loading={savingsLoading}
              />
            </div>
            <div className="pt-6 md:pt-0 border-t md:border-t-0 border-hairline md:pl-6 md:border-l">
              <BurnRateChart
                data={burnRate}
                currency={currency}
                loading={burnLoading}
              />
            </div>
          </div>
        </div>

        {/* Right: TradingView Watchlist-style Areas panel */}
        <aside className="lg:col-span-4 lg:pl-7 lg:border-l lg:border-hairline">
          <div className="flex items-center justify-between mb-3">
            <h2 className="text-[16px] font-bold tracking-tight text-ink">Áreas del mes</h2>
            <Link
              to="/presupuesto"
              className="inline-flex items-center gap-0.5 text-xs font-medium text-accent hover:text-accent-hover transition-colors"
            >
              Presupuesto
              <ChevronRight size={14} />
            </Link>
          </div>

          {!dash || dash.areas.length === 0 ? (
            <EmptyState
              icon={<Wallet size={18} />}
              title="Sin áreas configuradas"
              description="Creá tus áreas e ítems (ej. Vivienda, Alimentación) o cloná un presupuesto anterior para empezar."
              action={
                <>
                  <Link to="/presupuesto">
                    <Button variant="primary" size="sm">
                      Configurar presupuesto
                    </Button>
                  </Link>
                  <Button variant="secondary" size="sm" onClick={() => openExpenseModal(null)}>
                    Cargar gasto
                  </Button>
                </>
              }
            />
          ) : (
            <div>
              <div className="grid grid-cols-12 pb-2 border-b border-hairline text-[11px] font-semibold uppercase tracking-wider text-ink-3">
                <span className="col-span-5">Área</span>
                <span className="col-span-4 text-right">Gastado</span>
                <span className="col-span-3 text-right">Pendiente</span>
              </div>

              <ul className="divide-y divide-line">
                {dash.areas.map((area, idx) => {
                  const allPaid =
                    area.items.some((i) => i.has_budget) &&
                    area.items.filter((i) => i.has_budget).every((i) => i.is_paid)
                  const pctTone =
                    area.budgeted_cents === 0
                      ? 'text-ink-3'
                      : area.percent_used > 100
                        ? 'text-negative font-semibold'
                        : area.percent_used >= 80
                          ? 'text-warning font-semibold'
                          : 'text-ink-2'

                  return (
                    <li key={area.area_id} style={stagger(idx, 25)} className="animate-fade-up">
                      <Link
                        to="/presupuesto"
                        className="block py-3 -mx-2 px-2 rounded-lg hover:bg-subtle transition-colors duration-150"
                      >
                        <div className="grid grid-cols-12 items-center gap-2">
                          <div className="col-span-5 flex items-center gap-2.5 min-w-0">
                            <AreaIcon areaId={area.area_id} name={area.area_name} size="sm" />
                            <div className="min-w-0">
                              <p className="text-[13px] font-semibold text-ink truncate">{area.area_name}</p>
                              <p className={cn('text-[11px] tabular', pctTone)}>
                                {area.budgeted_cents > 0 ? formatPercent(area.percent_used) : 'Sin presup.'}
                              </p>
                            </div>
                          </div>

                          <div className="col-span-4 text-right tabular">
                            <p className="text-[13px] font-semibold text-ink">
                              {formatAmount(area.spent_cents, { decimals: false })}
                            </p>
                            {area.budgeted_cents > 0 && (
                              <p className="text-[11px] text-ink-3">
                                / {formatAmount(area.budgeted_cents, { decimals: false })}
                              </p>
                            )}
                          </div>

                          <div className="col-span-3 text-right tabular">
                            <p
                              className={cn(
                                'text-[13px] font-medium',
                                area.pending_cents === 0 ? 'text-positive' : 'text-ink',
                              )}
                            >
                              {formatAmount(area.pending_cents, { decimals: false })}
                            </p>
                          </div>
                        </div>

                        <ProgressBar
                          percent={area.percent_used}
                          isPaid={allPaid}
                          hasBudget={area.budgeted_cents > 0}
                          className="mt-2"
                        />
                      </Link>
                    </li>
                  )
                })}
              </ul>
            </div>
          )}
        </aside>
      </div>
    </div>
  )
}
