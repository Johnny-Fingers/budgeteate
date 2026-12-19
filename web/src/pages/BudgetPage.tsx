import { useEffect, useState, type FormEvent } from 'react'
import { Archive, Check, Copy, FolderPlus, Pencil, Plus, Trash2 } from 'lucide-react'
import { ApiError, api, errorMessage, type AreaMetric, type ItemMetric, type UpdateAreaPayload, type UpdateItemPayload } from '../lib/api'
import { useAppState } from '../lib/app-state'
import { useCurrency } from '../lib/auth'
import { cn } from '../lib/cn'
import {
  centsToInput,
  defaultDateForMonth,
  formatAmount,
  formatNumber,
  formatShortDate,
  monthLabel,
  parseAmountInput,
  parseDecimalInput,
  shiftMonth,
} from '../lib/format'
import { useAsync } from '../lib/hooks'
import { stagger } from '../lib/motion'
import { AreaIcon } from '../components/ui/AreaIcon'
import { Button } from '../components/ui/Button'
import { DatePicker } from '../components/ui/DatePicker'
import { Dropdown } from '../components/ui/Dropdown'
import { EmptyState } from '../components/ui/EmptyState'
import { Field, Input } from '../components/ui/Input'
import { Modal } from '../components/ui/Modal'
import { MoneyDisplay } from '../components/ui/MoneyDisplay'
import { ProgressBar } from '../components/ui/ProgressBar'
import { useToast } from '../components/ui/Toast'

export function BudgetPage() {
  const { month, version, bump } = useAppState()
  const currency = useCurrency()
  const toast = useToast()

  const { data: dash, loading } = useAsync(() => api.monthly(month), [month, version])
  const { data: incomes } = useAsync(() => api.incomes(month), [month, version])

  // Base salary inline editor
  const [salaryStr, setSalaryStr] = useState('')
  const [salaryFlashing, setSalaryFlashing] = useState(false)

  useEffect(() => {
    if (incomes) setSalaryStr(centsToInput(incomes.base_salary_cents))
  }, [incomes?.month, incomes?.base_salary_cents])

  async function saveSalary() {
    const cents = salaryStr.trim() === '' ? 0 : parseAmountInput(salaryStr)
    if (cents === null || cents < 0) {
      toast.push('Monto de sueldo inválido', { tone: 'negative' })
      if (incomes) setSalaryStr(centsToInput(incomes.base_salary_cents))
      return
    }
    if (incomes && cents === incomes.base_salary_cents) return
    try {
      await api.setSalary(month, cents)
      setSalaryFlashing(true)
      window.setTimeout(() => setSalaryFlashing(false), 900)
      bump()
    } catch (err) {
      toast.push('No se pudo guardar el sueldo', { detail: errorMessage(err), tone: 'negative' })
    }
  }

  // Modals state
  const [varModalOpen, setVarModalOpen] = useState(false)
  const [areaModalOpen, setAreaModalOpen] = useState(false)
  const [editingArea, setEditingArea] = useState<{
    id: number
    name: string
    isSavings: boolean
  } | null>(null)
  const [itemTargetArea, setItemTargetArea] = useState<{ id: number; name: string } | null>(null)
  const [editingItem, setEditingItem] = useState<{ id: number; areaId: number; areaName: string; name: string } | null>(null)
  const [cloneModalOpen, setCloneModalOpen] = useState(false)
  const [cloning, setCloning] = useState(false)

  async function handleClone(overwrite: boolean) {
    setCloning(true)
    try {
      const res = await api.cloneBudget(month, overwrite)
      if (res.cloned_entries === 0) {
        toast.push('Sin ítems para clonar', {
          detail: `No se encontraron entradas nuevas en ${monthLabel(shiftMonth(month, -1), 'short')}.`,
          tone: 'info',
        })
      } else {
        toast.push(`Presupuesto clonado (${res.cloned_entries} ítems)`, {
          detail: 'Todos los ítems clonados comienzan sin pagar.',
          tone: 'positive',
        })
      }
      bump()
      setCloneModalOpen(false)
    } catch (err) {
      toast.push('Error al clonar presupuesto', { detail: errorMessage(err), tone: 'negative' })
    } finally {
      setCloning(false)
    }
  }

  async function handleDeleteVariableIncome(id: number) {
    try {
      await api.deleteVariableIncome(id)
      toast.push('Ingreso variable eliminado', { tone: 'info' })
      bump()
    } catch (err) {
      toast.push('No se pudo eliminar', { detail: errorMessage(err), tone: 'negative' })
    }
  }

  async function handleArchiveArea(area: AreaMetric) {
    if (!window.confirm(`¿Archivar el área "${area.area_name}"? Se conservará su historial.`)) return
    try {
      await api.archiveArea(area.area_id)
      toast.push(`Área "${area.area_name}" archivada`, { tone: 'info' })
      bump()
    } catch (err) {
      toast.push('No se pudo archivar el área', { detail: errorMessage(err), tone: 'negative' })
    }
  }

  async function handleArchiveItem(item: ItemMetric) {
    if (!window.confirm(`¿Archivar el ítem "${item.item_name}"? Se conservará su historial.`)) return
    try {
      await api.archiveItem(item.item_id)
      toast.push(`Ítem "${item.item_name}" archivado`, { tone: 'info' })
      bump()
    } catch (err) {
      toast.push('No se pudo archivar el ítem', { detail: errorMessage(err), tone: 'negative' })
    }
  }

  const hasBudgetEntries = dash?.areas.some((a) => a.items.some((i) => i.has_budget)) ?? false

  return (
    <div className="space-y-8">
      {/* Page Title */}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] sm:text-[24px] font-bold tracking-tight text-ink">
            Presupuesto e ingresos
          </h1>
          <p className="text-[13px] text-ink-2 mt-0.5">
            Definí tus ingresos, asigná montos por ítem y marcá como pagados los rubros saldados.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => (hasBudgetEntries ? setCloneModalOpen(true) : void handleClone(false))}
            disabled={cloning}
          >
            <Copy size={14} />
            Clonar mes anterior
          </Button>
          <Button variant="primary" size="sm" onClick={() => setAreaModalOpen(true)}>
            <FolderPlus size={14} />
            Nueva área
          </Button>
        </div>
      </div>

      {/* Ingresos del mes — Open white canvas strip separated by hairlines */}
      <section aria-label="Ingresos del mes" className="border-t border-b border-hairline py-5">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-0">
          {/* Base Salary */}
          <div className="lg:col-span-4 lg:pr-6">
            <span className="block text-[11px] font-semibold uppercase tracking-wider text-ink-3 mb-2">
              Sueldo del mes
            </span>
            <div className={cn('flex items-center gap-2 rounded-lg transition-colors', salaryFlashing && 'animate-flash')}>
              <Input
                inputMode="decimal"
                placeholder="0,00"
                value={salaryStr}
                onChange={(e) => setSalaryStr(e.target.value)}
                onBlur={() => void saveSalary()}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') (e.currentTarget as HTMLInputElement).blur()
                }}
                aria-label="Sueldo del mes"
                className="tabular font-semibold max-w-[200px]"
              />
              <span className="text-xs font-medium text-ink-2 uppercase">{currency}</span>
            </div>
            <p className="text-[11px] text-ink-3 mt-1.5">Se guarda automáticamente al salir o presionar Enter.</p>
          </div>

          {/* Variable Incomes */}
          <div className="lg:col-span-5 lg:px-6 lg:border-l lg:border-hairline">
            <div className="flex items-center justify-between mb-2">
              <span className="text-[11px] font-semibold uppercase tracking-wider text-ink-3">
                Ingresos variables (extra)
              </span>
              <button
                type="button"
                onClick={() => setVarModalOpen(true)}
                className="inline-flex items-center gap-1 text-xs font-medium text-accent hover:text-accent-hover transition-colors cursor-pointer"
              >
                <Plus size={13} />
                Agregar extra
              </button>
            </div>

            {!incomes || incomes.variable_incomes.length === 0 ? (
              <p className="text-[13px] text-ink-3 py-1.5">Sin ingresos extra cargados en este mes.</p>
            ) : (
              <ul className="divide-y divide-line">
                {incomes.variable_incomes.map((v) => (
                  <li key={v.id} className="py-1.5 flex items-center justify-between gap-2 text-[13px] group">
                    <div className="min-w-0">
                      <span className="font-medium text-ink truncate block">{v.description}</span>
                      <span className="text-[11px] text-ink-3 tabular">
                        {formatShortDate(v.income_date)}
                        {v.original_currency && v.original_amount_cents && v.exchange_rate
                          ? ` · ${v.original_currency} ${formatAmount(v.original_amount_cents)} @ ${formatNumber(v.exchange_rate)}`
                          : ''}
                      </span>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      <MoneyDisplay cents={v.amount_base_cents} currency={currency} tone="positive" size="sm" />
                      <button
                        type="button"
                        onClick={() => void handleDeleteVariableIncome(v.id)}
                        aria-label={`Eliminar ${v.description}`}
                        className="text-ink-3 hover:text-negative transition-colors opacity-70 sm:opacity-0 sm:group-hover:opacity-100 cursor-pointer"
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>

          {/* Total Income & Quick Balance Summary */}
          <div className="lg:col-span-3 lg:pl-6 lg:border-l lg:border-hairline flex flex-col justify-between">
            <div>
              <span className="block text-[11px] font-semibold uppercase tracking-wider text-ink-3 mb-1.5">
                Total ingresos del mes
              </span>
              <MoneyDisplay
                cents={incomes?.total_income_cents ?? dash?.total_income_cents ?? 0}
                currency={currency}
                tone="positive"
                size="xl"
              />
            </div>
            {dash && (
              <div className="mt-3 pt-3 border-t border-line flex items-center justify-between text-xs tabular">
                <span className="text-ink-2">Gastos pendientes</span>
                <span className={cn('font-semibold', dash.pending_expenses_cents === 0 ? 'text-positive' : 'text-ink')}>
                  {formatAmount(dash.pending_expenses_cents)} {currency}
                </span>
              </div>
            )}
          </div>
        </div>
      </section>

      {/* Budget Watchlist Table by Area -> Items */}
      <section aria-label="Presupuesto por áreas e ítems">
        {loading && !dash ? (
          <div className="space-y-3">
            {Array.from({ length: 4 }).map((_, i) => (
              <div key={i} className="h-12 skeleton" />
            ))}
          </div>
        ) : !dash || dash.areas.length === 0 ? (
          <EmptyState
            icon={<FolderPlus size={18} />}
            title="Tu catálogo está vacío"
            description="Creá tu primera área (por ejemplo Vivienda, Alimentación o Servicios) y sumale los ítems que querés presupuestar mes a mes."
            action={
              <Button variant="primary" size="sm" onClick={() => setAreaModalOpen(true)}>
                <FolderPlus size={14} />
                Crear primera área
              </Button>
            }
          />
        ) : (
          <div className="space-y-7">
            {dash.areas.map((area, aIdx) => (
              <div key={area.area_id} style={stagger(aIdx, 35)} className="animate-fade-up">
                {/* Area group header — TradingView watchlist group bar */}
                <div className="flex flex-wrap items-center justify-between gap-2 pb-2.5 border-b border-hairline">
                  <div className="flex items-center gap-2.5 flex-wrap">
                    <AreaIcon areaId={area.area_id} name={area.area_name} size="sm" />
                    <h2 className="text-[14px] font-bold text-ink">{area.area_name}</h2>
                    {area.is_savings && (
                      <span
                        title="Área de ahorro / inversión"
                        className="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-positive-soft text-positive"
                      >
                        Ahorro
                      </span>
                    )}
                    <span className="text-xs text-ink-2 tabular">
                      {formatAmount(area.spent_cents, { decimals: false })} / {formatAmount(area.budgeted_cents, { decimals: false })} {currency}
                    </span>
                  </div>

                  <div className="flex items-center gap-3 text-xs">
                    <button
                      type="button"
                      onClick={() => setItemTargetArea({ id: area.area_id, name: area.area_name })}
                      className="inline-flex items-center gap-1 font-medium text-accent hover:text-accent-hover transition-colors cursor-pointer"
                    >
                      <Plus size={13} />
                      Agregar ítem
                    </button>
                    <button
                      type="button"
                      onClick={() =>
                        setEditingArea({
                          id: area.area_id,
                          name: area.area_name,
                          isSavings: area.is_savings,
                        })
                      }
                      title="Editar área"
                      aria-label={`Editar área ${area.area_name}`}
                      className="text-ink-3 hover:text-ink transition-colors cursor-pointer"
                    >
                      <Pencil size={14} />
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleArchiveArea(area)}
                      title="Archivar área"
                      aria-label={`Archivar área ${area.area_name}`}
                      className="text-ink-3 hover:text-negative transition-colors cursor-pointer"
                    >
                      <Archive size={14} />
                    </button>
                  </div>
                </div>

                {/* Column labels (desktop) */}
                {area.items.length > 0 && (
                  <div className="hidden md:grid md:grid-cols-12 gap-3 py-2 text-[11px] font-semibold uppercase tracking-wider text-ink-3 border-b border-line">
                    <span className="col-span-4">Ítem</span>
                    <span className="col-span-2 text-right">Presupuestado</span>
                    <span className="col-span-3">Gastado</span>
                    <span className="col-span-2 text-right">Pendiente</span>
                    <span className="col-span-1 text-right">Pagado</span>
                  </div>
                )}

                {area.items.length === 0 ? (
                  <p className="text-xs text-ink-3 py-3">Sin ítems todavía en esta área.</p>
                ) : (
                  <ul className="divide-y divide-line">
                    {area.items.map((item) => (
                      <BudgetItemRow
                        key={item.item_id}
                        month={month}
                        currency={currency}
                        item={item}
                        onChanged={bump}
                        onEdit={() =>
                          setEditingItem({
                            id: item.item_id,
                            areaId: area.area_id,
                            areaName: area.area_name,
                            name: item.item_name,
                          })
                        }
                        onArchive={() => void handleArchiveItem(item)}
                      />
                    ))}
                  </ul>
                )}
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Modals */}
      <VariableIncomeModal
        open={varModalOpen}
        month={month}
        currency={currency}
        onClose={() => setVarModalOpen(false)}
        onSaved={() => {
          bump()
          setVarModalOpen(false)
        }}
      />

      <CreateAreaModal
        open={areaModalOpen}
        onClose={() => setAreaModalOpen(false)}
        onSaved={() => {
          bump()
          setAreaModalOpen(false)
        }}
      />

      <EditAreaModal
        area={editingArea}
        onClose={() => setEditingArea(null)}
        onSaved={() => {
          bump()
          setEditingArea(null)
        }}
      />

      <CreateItemModal
        area={itemTargetArea}
        month={month}
        currency={currency}
        onClose={() => setItemTargetArea(null)}
        onSaved={() => {
          bump()
          setItemTargetArea(null)
        }}
      />

      <EditItemModal
        item={editingItem}
        version={version}
        onClose={() => setEditingItem(null)}
        onSaved={() => {
          bump()
          setEditingItem(null)
        }}
      />

      <Modal
        open={cloneModalOpen}
        onClose={() => setCloneModalOpen(false)}
        title="Clonar presupuesto del mes anterior"
        subtitle={`Este mes (${monthLabel(month, 'long')}) ya tiene ítems presupuestados.`}
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setCloneModalOpen(false)} disabled={cloning}>
              Cancelar
            </Button>
            <Button variant="secondary" onClick={() => void handleClone(false)} disabled={cloning}>
              Solo faltantes
            </Button>
            <Button variant="primary" onClick={() => void handleClone(true)} disabled={cloning}>
              Sobrescribir todo
            </Button>
          </>
        }
      >
        <p className="text-[13px] text-ink-2 leading-relaxed">
          Podés copiar únicamente los ítems que todavía no tienen monto asignado en este mes, o reemplazar todo el
          presupuesto desde {monthLabel(shiftMonth(month, -1), 'long')}. En ambos casos los ítems clonados comienzan sin pagar.
        </p>
      </Modal>
    </div>
  )
}

function BudgetItemRow({
  month,
  currency,
  item,
  onChanged,
  onEdit,
  onArchive,
}: {
  month: string
  currency: string
  item: ItemMetric
  onChanged: () => void
  onEdit: () => void
  onArchive: () => void
}) {
  const toast = useToast()
  const [val, setVal] = useState(centsToInput(item.budgeted_cents))
  const [flashing, setFlashing] = useState(false)
  const [toggling, setToggling] = useState(false)

  useEffect(() => {
    setVal(centsToInput(item.budgeted_cents))
  }, [month, item.budgeted_cents])

  async function saveBudget() {
    const trimmed = val.trim()
    if (trimmed === '' && !item.has_budget) return
    const cents = trimmed === '' ? 0 : parseAmountInput(trimmed)
    if (cents === null || cents < 0) {
      toast.push('Monto presupuestado inválido', { tone: 'negative' })
      setVal(centsToInput(item.budgeted_cents))
      return
    }
    if (item.has_budget && cents === item.budgeted_cents) return

    try {
      await api.upsertBudget(month, item.item_id, cents)
      setFlashing(true)
      window.setTimeout(() => setFlashing(false), 900)
      onChanged()
    } catch (err) {
      toast.push('Error al guardar presupuesto', { detail: errorMessage(err), tone: 'negative' })
    }
  }

  async function togglePaid() {
    if (!item.has_budget || toggling) return
    setToggling(true)
    try {
      await api.setPaid(month, item.item_id, !item.is_paid)
      onChanged()
    } catch (err) {
      toast.push('No se pudo actualizar el estado', { detail: errorMessage(err), tone: 'negative' })
    } finally {
      setToggling(false)
    }
  }

  const overBudget = item.has_budget && item.spent_cents > item.budgeted_cents

  return (
    <li
      className={cn(
        'py-3 md:py-2.5 grid grid-cols-1 md:grid-cols-12 items-center gap-2.5 md:gap-3 group',
        'hover:bg-subtle/70 -mx-2 px-2 rounded-lg transition-[background-color,opacity] duration-150',
        item.is_paid && 'bg-subtle/40 opacity-50 hover:opacity-85 focus-within:opacity-90',
        flashing && 'animate-flash',
      )}
    >
      {/* Name */}
      <div className="md:col-span-4 flex items-center justify-between md:justify-start gap-2 min-w-0">
        <span
          className={cn(
            'text-[14px] font-medium truncate',
            item.is_active ? (item.is_paid ? 'text-ink-2' : 'text-ink') : 'text-ink-3 italic',
          )}
        >
          {item.item_name}
          {!item.is_active && ' (archivado)'}
        </span>
        {item.is_active && (
          <div className="flex items-center gap-1.5 shrink-0 opacity-75 md:opacity-0 md:group-hover:opacity-100 md:group-focus-within:opacity-100 transition-opacity">
            <button
              type="button"
              onClick={onEdit}
              title="Editar ítem"
              aria-label={`Editar ítem ${item.item_name}`}
              className="text-ink-3 hover:text-ink transition-colors cursor-pointer"
            >
              <Pencil size={13} />
            </button>
            <button
              type="button"
              onClick={onArchive}
              title="Archivar ítem"
              aria-label={`Archivar ítem ${item.item_name}`}
              className="text-ink-3 hover:text-negative transition-colors cursor-pointer"
            >
              <Archive size={13} />
            </button>
          </div>
        )}
      </div>

      {/* Budgeted inline input */}
      <div className="md:col-span-2 flex items-center justify-between md:justify-end gap-2">
        <span className="text-xs text-ink-2 md:hidden">Presupuestado</span>
        <input
          type="text"
          inputMode="decimal"
          value={val}
          placeholder="—"
          onChange={(e) => setVal(e.target.value)}
          onBlur={() => void saveBudget()}
          onKeyDown={(e) => {
            if (e.key === 'Enter') (e.currentTarget as HTMLInputElement).blur()
          }}
          aria-label={`Presupuesto de ${item.item_name}`}
          className={cn(
            'h-8 w-28 text-right text-[13px] font-medium tabular rounded-md px-2',
            'bg-transparent border border-transparent hover:border-hairline focus:bg-canvas focus:border-accent focus:outline-none',
            'transition-colors placeholder:text-ink-3',
          )}
        />
      </div>

      {/* Spent + thin progress bar */}
      <div className="md:col-span-3 space-y-1">
        <div className="flex items-center justify-between text-[13px] tabular">
          <span className="text-xs text-ink-2 md:hidden">Gastado</span>
          <span className={cn('font-medium', item.is_paid ? 'text-ink-2' : overBudget ? 'text-negative' : 'text-ink')}>
            {formatAmount(item.spent_cents)} <span className="text-[10px] text-ink-2">{currency}</span>
          </span>
          {item.has_budget && (
            <span
              className={cn(
                'text-[11px] font-medium',
                item.is_paid ? 'text-ink-3' : overBudget ? 'text-negative' : item.percent_used >= 80 ? 'text-warning' : 'text-ink-3',
              )}
            >
              {Math.round(item.percent_used)}%
            </span>
          )}
        </div>
        <ProgressBar percent={item.percent_used} isPaid={item.is_paid} hasBudget={item.has_budget} />
      </div>

      {/* Pending */}
      <div className="md:col-span-2 flex items-center justify-between md:justify-end tabular">
        <span className="text-xs text-ink-2 md:hidden">Pendiente</span>
        <span
          className={cn(
            'text-[13px] font-semibold',
            item.is_paid ? 'text-positive line-through decoration-positive/50' : item.pending_cents === 0 ? 'text-ink-3' : 'text-ink',
          )}
        >
          {formatAmount(item.pending_cents)}
        </span>
      </div>

      {/* Paid toggle */}
      <div className="md:col-span-1 flex items-center justify-between md:justify-end">
        <span className="text-xs text-ink-2 md:hidden">Pagado</span>
        <button
          type="button"
          disabled={!item.has_budget || toggling}
          onClick={() => void togglePaid()}
          title={
            !item.has_budget
              ? 'Asigná un monto presupuestado primero'
              : item.is_paid
                ? 'Marcar como pendiente'
                : 'Marcar como pagado'
          }
          aria-pressed={item.is_paid}
          className={cn(
            'h-6 w-6 rounded-full inline-flex items-center justify-center border transition-all duration-150 cursor-pointer',
            'disabled:opacity-30 disabled:cursor-not-allowed',
            item.is_paid
              ? 'bg-positive border-positive text-white animate-pop'
              : 'bg-canvas border-hairline text-transparent hover:border-positive/70',
          )}
        >
          <Check size={13} strokeWidth={2.5} />
        </button>
      </div>
    </li>
  )
}

function VariableIncomeModal({
  open,
  month,
  currency,
  onClose,
  onSaved,
}: {
  open: boolean
  month: string
  currency: string
  onClose: () => void
  onSaved: () => void
}) {
  const toast = useToast()
  const [desc, setDesc] = useState('')
  const [amountStr, setAmountStr] = useState('')
  const [dateStr, setDateStr] = useState('')
  const [useForeign, setUseForeign] = useState(false)
  const [origCurrency, setOrigCurrency] = useState('USD')
  const [origAmountStr, setOrigAmountStr] = useState('')
  const [rateStr, setRateStr] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!open) return
    setDesc('')
    setAmountStr('')
    setDateStr(defaultDateForMonth(month))
    setUseForeign(false)
    setOrigCurrency('USD')
    setOrigAmountStr('')
    setRateStr('')
    setError('')
  }, [open, month])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    if (!desc.trim()) {
      setError('Ingresá una descripción.')
      return
    }
    const baseCents = useForeign ? 0 : parseAmountInput(amountStr)
    const origCents = useForeign ? parseAmountInput(origAmountStr) : null
    const rate = useForeign ? parseDecimalInput(rateStr) : null
    if (!useForeign && (baseCents === null || baseCents <= 0)) {
      setError('Ingresá un monto válido.')
      return
    }
    if (useForeign && (origCents === null || origCents <= 0 || rate === null || rate <= 0)) {
      setError('Ingresá monto original y cotización válidos.')
      return
    }

    setSaving(true)
    try {
      await api.addVariableIncome(month, {
        description: desc.trim(),
        amount_base_cents: baseCents ?? 0,
        income_date: dateStr || defaultDateForMonth(month),
        ...(useForeign
          ? {
              original_currency: origCurrency.trim().toUpperCase(),
              original_amount_cents: origCents ?? 0,
              exchange_rate: rate ?? 0,
            }
          : {}),
      })
      toast.push('Ingreso variable agregado', { tone: 'positive' })
      onSaved()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Agregar ingreso variable"
      subtitle={`Se sumará al total de ingresos de ${monthLabel(month, 'long')}`}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="var-income-form" disabled={saving}>
            {saving ? 'Guardando…' : 'Guardar'}
          </Button>
        </>
      }
    >
      <form id="var-income-form" onSubmit={onSubmit} className="space-y-3.5">
        <Field label="Descripción">
          <Input placeholder="Ej. Trabajo freelance, Bono, Venta" value={desc} onChange={(e) => setDesc(e.target.value)} autoFocus />
        </Field>
        {!useForeign && (
          <Field label={`Monto (${currency})`}>
            <Input inputMode="decimal" placeholder="Ej. 150.000" value={amountStr} onChange={(e) => setAmountStr(e.target.value)} className="tabular" />
          </Field>
        )}
        <Field label="Fecha">
          <DatePicker value={dateStr} onChange={setDateStr} aria-label="Fecha del ingreso variable" />
        </Field>

        <label className="inline-flex items-center gap-2 text-[13px] text-ink-2 cursor-pointer pt-1">
          <input
            type="checkbox"
            checked={useForeign}
            onChange={(e) => setUseForeign(e.target.checked)}
            className="h-4 w-4 accent-accent cursor-pointer"
          />
          Cobrado en otra moneda (ej. USD)
        </label>

        {useForeign && (
          <div className="grid grid-cols-3 gap-2 animate-fade-in">
            <Field label="Moneda">
              <Input maxLength={3} value={origCurrency} onChange={(e) => setOrigCurrency(e.target.value.toUpperCase())} className="uppercase" />
            </Field>
            <Field label="Monto">
              <Input inputMode="decimal" value={origAmountStr} onChange={(e) => setOrigAmountStr(e.target.value)} placeholder="100" className="tabular" />
            </Field>
            <Field label="Cotización">
              <Input inputMode="decimal" value={rateStr} onChange={(e) => setRateStr(e.target.value)} placeholder="1.200" className="tabular" />
            </Field>
          </div>
        )}
        {error && <p className="text-xs text-negative">{error}</p>}
      </form>
    </Modal>
  )
}

function CreateAreaModal({
  open,
  onClose,
  onSaved,
}: {
  open: boolean
  onClose: () => void
  onSaved: () => void
}) {
  const toast = useToast()
  const [name, setName] = useState('')
  const [isSavings, setIsSavings] = useState(false)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open) {
      setName('')
      setIsSavings(false)
      setError('')
    }
  }, [open])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const trimmed = name.trim()
    if (!trimmed) {
      setError('Ingresá un nombre para el área.')
      return
    }

    setSaving(true)
    setError('')
    try {
      await api.createArea({
        name: trimmed,
        sort_order: 0,
        is_savings: isSavings,
      })
      toast.push(`Área "${trimmed}" creada`, { tone: 'positive' })
      onSaved()
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError('Ya existe un área con ese nombre.')
      } else {
        setError(errorMessage(err))
      }
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Nueva área"
      subtitle="Agrupá tus ítems por grandes categorías (ej. Vivienda, Alimentación, Ahorro)"
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="create-area-form" disabled={saving}>
            {saving ? 'Creando…' : 'Crear área'}
          </Button>
        </>
      }
    >
      <form id="create-area-form" onSubmit={onSubmit} className="space-y-3.5">
        <Field label="Nombre del área">
          <Input placeholder="Ej. Vivienda" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>

        <div className="pt-1 border-t border-line space-y-1">
          <label className="inline-flex items-center gap-2 text-[13px] text-ink-2 hover:text-ink cursor-pointer select-none">
            <input
              type="checkbox"
              checked={isSavings}
              onChange={(e) => setIsSavings(e.target.checked)}
              className="h-4 w-4 rounded border-hairline accent-accent cursor-pointer"
            />
            Es área de ahorro / inversión
          </label>
          <p className="text-[11px] text-ink-3 pl-6">
            Al cargar aportes en esta área podrás indicar la cotización USD del día y se excluirá del ritmo de gasto.
          </p>
        </div>

        {error && <p className="text-xs text-negative">{error}</p>}
      </form>
    </Modal>
  )
}

function CreateItemModal({
  area,
  month,
  currency,
  onClose,
  onSaved,
}: {
  area: { id: number; name: string } | null
  month: string
  currency: string
  onClose: () => void
  onSaved: () => void
}) {
  const toast = useToast()
  const [name, setName] = useState('')
  const [budgetStr, setBudgetStr] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (area) {
      setName('')
      setBudgetStr('')
      setError('')
    }
  }, [area])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!area) return
    const trimmedName = name.trim()
    if (!trimmedName) {
      setError('Ingresá un nombre para el ítem.')
      return
    }

    const trimmedBudget = budgetStr.trim()
    let budgetCents: number | null = null
    if (trimmedBudget !== '') {
      const parsed = parseAmountInput(trimmedBudget)
      if (parsed === null || parsed < 0) {
        setError('Ingresá un monto presupuestado válido.')
        return
      }
      budgetCents = parsed
    }

    setSaving(true)
    setError('')
    try {
      const created = await api.createItem(area.id, trimmedName, 0)
      if (budgetCents !== null) {
        try {
          await api.upsertBudget(month, created.id, budgetCents)
        } catch (budgetErr) {
          toast.push(`Ítem "${trimmedName}" creado, pero no se pudo guardar el presupuesto`, {
            detail: errorMessage(budgetErr),
            tone: 'warning',
          })
          onSaved()
          return
        }
      }
      toast.push(`Ítem "${trimmedName}" agregado a ${area.name}`, {
        detail:
          budgetCents !== null
            ? `Presupuestado: ${formatAmount(budgetCents)} ${currency} (${monthLabel(month, 'short')})`
            : undefined,
        tone: 'positive',
      })
      onSaved()
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError('Ya existe un ítem con ese nombre en esta área.')
      } else {
        setError(errorMessage(err))
      }
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={area !== null}
      onClose={onClose}
      title="Nuevo ítem"
      subtitle={area ? `Dentro del área ${area.name}` : undefined}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="create-item-form" disabled={saving}>
            {saving ? 'Agregando…' : 'Agregar ítem'}
          </Button>
        </>
      }
    >
      <form id="create-item-form" onSubmit={onSubmit} className="space-y-3.5">
        <Field label="Nombre del ítem">
          <Input placeholder="Ej. Alquiler, Expensas, Luz" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>
        <Field label={`Presupuesto (${currency})`} hint={`Opcional · Se asignará a ${monthLabel(month, 'long')}`}>
          <Input
            inputMode="decimal"
            placeholder="Ej. 50.000,00"
            value={budgetStr}
            onChange={(e) => setBudgetStr(e.target.value)}
            className="tabular"
          />
        </Field>
        {error && <p className="text-xs text-negative">{error}</p>}
      </form>
    </Modal>
  )
}

function EditAreaModal({
  area,
  onClose,
  onSaved,
}: {
  area: { id: number; name: string; isSavings: boolean } | null
  onClose: () => void
  onSaved: () => void
}) {
  const toast = useToast()
  const [name, setName] = useState('')
  const [isSavings, setIsSavings] = useState(false)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (area) {
      setName(area.name)
      setIsSavings(area.isSavings)
      setError('')
    }
  }, [area])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!area) return
    const trimmed = name.trim()
    if (!trimmed) {
      setError('Ingresá un nombre para el área.')
      return
    }

    const nameChanged = trimmed !== area.name
    const savingsChanged = isSavings !== area.isSavings

    if (!nameChanged && !savingsChanged) {
      onClose()
      return
    }

    const payload: UpdateAreaPayload = {}
    if (nameChanged) payload.name = trimmed
    if (savingsChanged) payload.is_savings = isSavings

    setSaving(true)
    setError('')
    try {
      await api.updateArea(area.id, payload)
      toast.push(`Área "${trimmed}" actualizada`, { tone: 'positive' })
      onSaved()
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError('Ya existe un área con ese nombre.')
      } else {
        setError(errorMessage(err))
      }
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={area !== null}
      onClose={onClose}
      title="Editar área"
      subtitle="El cambio se aplicará en todo el historial y reportes."
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="edit-area-form" disabled={saving}>
            {saving ? 'Guardando…' : 'Guardar cambios'}
          </Button>
        </>
      }
    >
      <form id="edit-area-form" onSubmit={onSubmit} className="space-y-3.5">
        <Field label="Nombre del área">
          <Input placeholder="Ej. Vivienda" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>

        <div className="pt-1 border-t border-line space-y-1">
          <label className="inline-flex items-center gap-2 text-[13px] text-ink-2 hover:text-ink cursor-pointer select-none">
            <input
              type="checkbox"
              checked={isSavings}
              onChange={(e) => setIsSavings(e.target.checked)}
              className="h-4 w-4 rounded border-hairline accent-accent cursor-pointer"
            />
            Es área de ahorro / inversión
          </label>
          <p className="text-[11px] text-ink-3 pl-6">
            Al cargar aportes en esta área podrás indicar la cotización USD del día y se excluirá del ritmo de gasto.
          </p>
        </div>

        {error && <p className="text-xs text-negative">{error}</p>}
      </form>
    </Modal>
  )
}

function EditItemModal({
  item,
  version,
  onClose,
  onSaved,
}: {
  item: { id: number; areaId: number; areaName: string; name: string } | null
  version: number
  onClose: () => void
  onSaved: () => void
}) {
  const toast = useToast()
  const open = item !== null
  const { data: catalog } = useAsync(() => (open ? api.catalog(false) : Promise.resolve(null)), [version, open])
  const [name, setName] = useState('')
  const [areaId, setAreaId] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (item) {
      setName(item.name)
      setAreaId(String(item.areaId))
      setError('')
    }
  }, [item])

  const areaOptions = (() => {
    const list = (catalog ?? []).map((a) => ({ id: a.id, name: a.name }))
    if (item && !list.some((a) => a.id === item.areaId)) {
      list.unshift({ id: item.areaId, name: item.areaName })
    }
    return list
  })()

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!item) return
    const trimmed = name.trim()
    const nextAreaId = Number(areaId)
    if (!trimmed) {
      setError('Ingresá un nombre para el ítem.')
      return
    }
    if (!nextAreaId) {
      setError('Seleccioná un área válida.')
      return
    }
    if (trimmed === item.name && nextAreaId === item.areaId) {
      onClose()
      return
    }

    const payload: UpdateItemPayload = {}
    if (trimmed !== item.name) payload.name = trimmed
    if (nextAreaId !== item.areaId) payload.area_id = nextAreaId

    setSaving(true)
    setError('')
    try {
      await api.updateItem(item.id, payload)
      toast.push(`Ítem "${trimmed}" actualizado`, { tone: 'positive' })
      onSaved()
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError('Ya existe un ítem con ese nombre en esa área.')
      } else {
        setError(errorMessage(err))
      }
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={item !== null}
      onClose={onClose}
      title="Editar ítem"
      subtitle={item ? `Dentro del área ${item.areaName}` : undefined}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="edit-item-form" disabled={saving}>
            {saving ? 'Guardando…' : 'Guardar cambios'}
          </Button>
        </>
      }
    >
      <form id="edit-item-form" onSubmit={onSubmit} className="space-y-3.5">
        <Field label="Nombre del ítem" error={error}>
          <Input placeholder="Ej. Alquiler, Expensas, Luz" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>
        {areaOptions.length > 1 && (
          <Field label="Área">
            <Dropdown
              value={areaId}
              onChange={setAreaId}
              options={areaOptions.map((a) => ({ value: String(a.id), label: a.name }))}
              aria-label="Área del ítem"
            />
          </Field>
        )}
      </form>
    </Modal>
  )
}
