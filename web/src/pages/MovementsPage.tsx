import { useMemo, useState } from 'react'
import { Pencil, Plus, Receipt, Search, Send, Trash2, X } from 'lucide-react'
import { api, errorMessage, type Expense } from '../lib/api'
import { useAppState } from '../lib/app-state'
import { useCurrency } from '../lib/auth'
import { formatAmount, formatDayHeader, formatNumber } from '../lib/format'
import { useAsync, useDebounced } from '../lib/hooks'
import { stagger } from '../lib/motion'
import { AreaIcon } from '../components/ui/AreaIcon'
import { Button } from '../components/ui/Button'
import { Dropdown, type DropdownGroup, type DropdownOption } from '../components/ui/Dropdown'
import { EmptyState } from '../components/ui/EmptyState'
import { Input } from '../components/ui/Input'
import { Modal } from '../components/ui/Modal'
import { MoneyDisplay } from '../components/ui/MoneyDisplay'
import { useToast } from '../components/ui/Toast'

export function MovementsPage() {
  const { month, version, bump, openExpenseModal } = useAppState()
  const currency = useCurrency()
  const toast = useToast()

  const [query, setQuery] = useState('')
  const [areaFilter, setAreaFilter] = useState('')
  const [itemFilter, setItemFilter] = useState('')
  const [deleteTarget, setDeleteTarget] = useState<Expense | null>(null)
  const [deleting, setDeleting] = useState(false)

  const debouncedQuery = useDebounced(query, 220)

  const { data: catalog } = useAsync(() => api.catalog(false), [version])
  const { data: expenses, loading } = useAsync(
    () =>
      api.listExpenses({
        month,
        area_id: areaFilter ? Number(areaFilter) : undefined,
        item_id: itemFilter ? Number(itemFilter) : undefined,
        q: debouncedQuery.trim() || undefined,
      }),
    [month, areaFilter, itemFilter, debouncedQuery, version],
  )

  const areaOptions = useMemo<DropdownOption[]>(
    () => [
      { value: '', label: 'Todas las áreas' },
      ...(catalog ?? []).map((a) => ({ value: String(a.id), label: a.name })),
    ],
    [catalog],
  )

  const itemFilterProps = useMemo<{ options: DropdownOption[]; groups?: DropdownGroup[] }>(() => {
    const allOpt: DropdownOption = { value: '', label: 'Todos los ítems' }
    if (!catalog) return { options: [allOpt] }
    if (areaFilter) {
      const a = catalog.find((x) => x.id === Number(areaFilter))
      return {
        options: [allOpt, ...(a ? a.items.map((it) => ({ value: String(it.id), label: it.name })) : [])],
      }
    }
    const groups = catalog
      .filter((a) => a.items.length > 0)
      .map((a) => ({
        label: a.name,
        options: a.items.map((it) => ({ value: String(it.id), label: it.name })),
      }))
    return { options: [allOpt], groups }
  }, [catalog, areaFilter])

  const grouped = useMemo(() => {
    const map = new Map<string, Expense[]>()
    for (const e of expenses ?? []) {
      const list = map.get(e.expense_date) ?? []
      list.push(e)
      map.set(e.expense_date, list)
    }
    return Array.from(map.entries())
  }, [expenses])

  const totalCents = useMemo(
    () => (expenses ?? []).reduce((acc, e) => acc + e.amount_base_cents, 0),
    [expenses],
  )

  const hasFilters = Boolean(query.trim() || areaFilter || itemFilter)

  async function confirmDelete() {
    if (!deleteTarget) return
    setDeleting(true)
    try {
      await api.deleteExpense(deleteTarget.id)
      toast.push('Gasto eliminado', { detail: deleteTarget.description, tone: 'info' })
      bump()
      setDeleteTarget(null)
    } catch (err) {
      toast.push('No se pudo eliminar el gasto', { detail: errorMessage(err), tone: 'negative' })
    } finally {
      setDeleting(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] sm:text-[24px] font-bold tracking-tight text-ink">Movimientos</h1>
          <p className="text-[13px] text-ink-2 mt-0.5 tabular">
            {expenses ? `${expenses.length} ${expenses.length === 1 ? 'gasto' : 'gastos'}` : 'Cargando…'}
            {expenses && expenses.length > 0 && (
              <>
                {' · Total '}
                <strong className="font-semibold text-ink">
                  {formatAmount(totalCents)} {currency}
                </strong>
              </>
            )}
          </p>
        </div>

        <Button variant="primary" size="sm" onClick={() => openExpenseModal(null)}>
          <Plus size={15} />
          Nuevo gasto
        </Button>
      </div>

      {/* Filter bar — TradingView pill search + clean selects */}
      <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5 pb-4 border-b border-hairline">
        <div className="relative flex-1 max-w-md">
          <Search size={15} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-ink-3 pointer-events-none" />
          <Input
            pill
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar por concepto, ítem o área…"
            className="pl-9 pr-8"
          />
          {query && (
            <button
              type="button"
              onClick={() => setQuery('')}
              aria-label="Limpiar búsqueda"
              className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-3 hover:text-ink cursor-pointer"
            >
              <X size={14} />
            </button>
          )}
        </div>

        <div className="flex items-center gap-2">
          <Dropdown
            aria-label="Filtrar por área"
            value={areaFilter}
            onChange={(val) => {
              setAreaFilter(val)
              setItemFilter('')
            }}
            options={areaOptions}
            className="w-full sm:w-48"
          />

          <Dropdown
            aria-label="Filtrar por ítem"
            value={itemFilter}
            onChange={setItemFilter}
            options={itemFilterProps.options}
            groups={itemFilterProps.groups}
            className="w-full sm:w-48"
          />

          {hasFilters && (
            <button
              type="button"
              onClick={() => {
                setQuery('')
                setAreaFilter('')
                setItemFilter('')
              }}
              className="text-xs font-medium text-accent hover:text-accent-hover whitespace-nowrap px-1 cursor-pointer"
            >
              Limpiar
            </button>
          )}
        </div>
      </div>

      {/* Expense list grouped by date */}
      {loading && !expenses ? (
        <div className="space-y-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="h-12 skeleton" />
          ))}
        </div>
      ) : grouped.length === 0 ? (
        <EmptyState
          icon={<Receipt size={18} />}
          title={hasFilters ? 'Sin resultados para estos filtros' : 'No hay gastos registrados en este mes'}
          description={
            hasFilters
              ? 'Probá limpiar los filtros o cambiar el texto de búsqueda.'
              : 'Cargá un gasto desde aquí o enviale un mensaje/audio a tu bot de Telegram.'
          }
          action={
            !hasFilters ? (
              <Button variant="primary" size="sm" onClick={() => openExpenseModal(null)}>
                <Plus size={14} />
                Cargar primer gasto
              </Button>
            ) : undefined
          }
        />
      ) : (
        <div className="space-y-6">
          {grouped.map(([day, items], gIdx) => {
            const daySum = items.reduce((acc, e) => acc + e.amount_base_cents, 0)
            return (
              <section key={day} style={stagger(gIdx, 30)} className="animate-fade-up">
                <div className="flex items-center justify-between pb-2 border-b border-hairline">
                  <h2 className="text-[11px] font-semibold uppercase tracking-wider text-ink-3">
                    {formatDayHeader(day)}
                  </h2>
                  <span className="text-xs font-medium text-ink-2 tabular">
                    {formatAmount(daySum)} {currency}
                  </span>
                </div>

                <ul className="divide-y divide-line">
                  {items.map((exp) => (
                    <li
                      key={exp.id}
                      className="py-3 -mx-2 px-2 rounded-lg hover:bg-subtle/75 transition-colors duration-150 flex items-center justify-between gap-3 group"
                    >
                      <div className="flex items-center gap-3 min-w-0">
                        <AreaIcon areaId={exp.area_id ?? 0} name={exp.area_name ?? '?'} size="sm" />
                        <div className="min-w-0">
                          <p className="text-[14px] font-medium text-ink truncate">{exp.description}</p>
                          <p className="text-xs text-ink-2 flex items-center gap-1.5 mt-0.5 truncate">
                            <span>{exp.area_name}</span>
                            <span className="text-ink-3">·</span>
                            <span>{exp.item_name}</span>
                            {exp.source === 'telegram' && (
                              <>
                                <span className="text-ink-3">·</span>
                                <span className="inline-flex items-center gap-1 text-accent">
                                  <Send size={10} />
                                  Telegram
                                </span>
                              </>
                            )}
                          </p>
                        </div>
                      </div>

                      <div className="flex items-center gap-3 shrink-0">
                        <div className="text-right">
                          <MoneyDisplay cents={-exp.amount_base_cents} currency={currency} tone="neutral" size="md" />
                          {exp.original_currency && exp.original_amount_cents && exp.exchange_rate && (
                            <p className="text-[11px] text-ink-3 tabular">
                              {exp.original_currency} {formatAmount(exp.original_amount_cents)} @{' '}
                              {formatNumber(exp.exchange_rate)}
                            </p>
                          )}
                        </div>

                        <div className="flex items-center gap-1 opacity-75 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity">
                          <button
                            type="button"
                            onClick={() => openExpenseModal(exp)}
                            aria-label={`Editar ${exp.description}`}
                            className="h-7 w-7 inline-flex items-center justify-center rounded-md text-ink-2 hover:text-ink hover:bg-pill transition-colors cursor-pointer"
                          >
                            <Pencil size={14} />
                          </button>
                          <button
                            type="button"
                            onClick={() => setDeleteTarget(exp)}
                            aria-label={`Eliminar ${exp.description}`}
                            className="h-7 w-7 inline-flex items-center justify-center rounded-md text-ink-2 hover:text-negative hover:bg-negative-soft transition-colors cursor-pointer"
                          >
                            <Trash2 size={14} />
                          </button>
                        </div>
                      </div>
                    </li>
                  ))}
                </ul>
              </section>
            )
          })}
        </div>
      )}

      {/* Delete confirmation modal */}
      <Modal
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        title="Eliminar gasto"
        subtitle="Esta acción recalculará las métricas del mes de inmediato."
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setDeleteTarget(null)} disabled={deleting}>
              Cancelar
            </Button>
            <Button variant="danger" onClick={() => void confirmDelete()} disabled={deleting}>
              {deleting ? 'Eliminando…' : 'Eliminar'}
            </Button>
          </>
        }
      >
        {deleteTarget && (
          <p className="text-[13px] text-ink-2 leading-relaxed">
            ¿Confirmás eliminar <strong className="text-ink">{deleteTarget.description}</strong> por{' '}
            <strong className="text-ink tabular">
              {formatAmount(deleteTarget.amount_base_cents)} {currency}
            </strong>
            ?
          </p>
        )}
      </Modal>
    </div>
  )
}
