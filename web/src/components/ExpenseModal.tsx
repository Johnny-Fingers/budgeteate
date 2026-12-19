import { useEffect, useState, type FormEvent } from 'react'
import { api, errorMessage } from '../lib/api'
import { useAppState } from '../lib/app-state'
import { useCurrency } from '../lib/auth'
import { centsToInput, defaultDateForMonth, formatAmount, formatPercent, parseAmountInput, parseDecimalInput } from '../lib/format'
import { useAsync } from '../lib/hooks'
import { Button } from './ui/Button'
import { DatePicker } from './ui/DatePicker'
import { Dropdown, type DropdownGroup } from './ui/Dropdown'
import { Field, Input } from './ui/Input'
import { Modal } from './ui/Modal'
import { useToast } from './ui/Toast'

export function ExpenseModal() {
  const { month, version, bump, expenseModal, closeExpenseModal } = useAppState()
  const currency = useCurrency()
  const toast = useToast()
  const { open, expense } = expenseModal
  const isEditing = expense !== null

  const { data: catalog } = useAsync(() => api.catalog(false), [version, open])

  const [itemId, setItemId] = useState('')
  const [description, setDescription] = useState('')
  const [amountStr, setAmountStr] = useState('')
  const [dateStr, setDateStr] = useState('')
  const [useForeign, setUseForeign] = useState(false)
  const [origCurrency, setOrigCurrency] = useState('USD')
  const [origAmountStr, setOrigAmountStr] = useState('')
  const [rateStr, setRateStr] = useState('')
  const [savingsUsdRateStr, setSavingsUsdRateStr] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!open) return
    setError('')
    if (expense) {
      setItemId(String(expense.item_id))
      setDescription(expense.description)
      setDateStr(expense.expense_date)
      const areaIsSavings = Boolean(
        catalog?.find((a) => a.items.some((it) => it.id === expense.item_id))?.is_savings,
      )
      if (areaIsSavings && expense.original_currency === 'USD' && expense.exchange_rate) {
        setUseForeign(false)
        setAmountStr(centsToInput(expense.amount_base_cents))
        setSavingsUsdRateStr(String(expense.exchange_rate).replace('.', ','))
        setOrigCurrency('USD')
        setOrigAmountStr('')
        setRateStr('')
      } else if (expense.original_currency && expense.original_amount_cents && expense.exchange_rate) {
        setUseForeign(true)
        setOrigCurrency(expense.original_currency)
        setOrigAmountStr(centsToInput(expense.original_amount_cents))
        setRateStr(String(expense.exchange_rate).replace('.', ','))
        setSavingsUsdRateStr('')
        setAmountStr('')
      } else {
        setUseForeign(false)
        setAmountStr(centsToInput(expense.amount_base_cents))
        setSavingsUsdRateStr('')
        setOrigCurrency('USD')
        setOrigAmountStr('')
        setRateStr('')
      }
    } else {
      setItemId('')
      setDescription('')
      setAmountStr('')
      setDateStr(defaultDateForMonth(month))
      setUseForeign(false)
      setOrigCurrency('USD')
      setOrigAmountStr('')
      setRateStr('')
      setSavingsUsdRateStr('')
    }
  }, [open, expense, month])

  // Select first available item automatically on create if none chosen.
  useEffect(() => {
    if (!open || isEditing || itemId || !catalog) return
    const first = catalog.flatMap((a) => a.items)[0]
    if (first) setItemId(String(first.id))
  }, [open, isEditing, itemId, catalog])

  const selectedArea = catalog?.find((a) => a.items.some((it) => String(it.id) === itemId))
  const isSavingsArea = Boolean(selectedArea?.is_savings)
  const showSavingsUsdRate = isSavingsArea && !useForeign && currency.toUpperCase() !== 'USD'

  const computedBaseCents = (() => {
    if (!useForeign) return parseAmountInput(amountStr)
    const orig = parseAmountInput(origAmountStr)
    const rate = parseDecimalInput(rateStr)
    if (orig === null || orig <= 0 || rate === null || rate <= 0) return null
    return Math.round(orig * rate)
  })()

  const parsedSavingsRate =
    showSavingsUsdRate && savingsUsdRateStr.trim() !== '' ? parseDecimalInput(savingsUsdRateStr) : null

  const savingsUsdPreviewCents =
    showSavingsUsdRate &&
    computedBaseCents !== null &&
    computedBaseCents > 0 &&
    parsedSavingsRate !== null &&
    parsedSavingsRate > 0
      ? Math.round(computedBaseCents / parsedSavingsRate)
      : null

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')

    const parsedItemId = Number(itemId)
    if (!parsedItemId) {
      setError('Seleccioná un ítem del catálogo (podés crear áreas e ítems en Presupuesto).')
      return
    }
    if (!description.trim()) {
      setError('Ingresá una descripción breve.')
      return
    }
    if (computedBaseCents === null || computedBaseCents <= 0) {
      setError(useForeign ? 'Ingresá monto original y cotización válidos.' : 'Ingresá un monto mayor a cero.')
      return
    }
    if (showSavingsUsdRate && savingsUsdRateStr.trim() !== '' && (parsedSavingsRate === null || parsedSavingsRate <= 0)) {
      setError('Ingresá una cotización USD válida mayor a cero.')
      return
    }

    const payload = {
      item_id: parsedItemId,
      description: description.trim(),
      amount_base_cents: useForeign ? 0 : computedBaseCents,
      expense_date: dateStr || defaultDateForMonth(month),
      ...(useForeign
        ? {
            original_currency: origCurrency.trim().toUpperCase(),
            original_amount_cents: parseAmountInput(origAmountStr) ?? 0,
            exchange_rate: parseDecimalInput(rateStr) ?? 0,
          }
        : showSavingsUsdRate && parsedSavingsRate !== null && parsedSavingsRate > 0
          ? {
              original_currency: 'USD',
              exchange_rate: parsedSavingsRate,
            }
          : {}),
    }

    setSaving(true)
    try {
      if (isEditing && expense) {
        await api.updateExpense(expense.id, payload)
        toast.push('Gasto actualizado', { tone: 'positive' })
      } else {
        const res = await api.createExpense(payload)
        if (res.alert.status === 'exceeded') {
          toast.push('Gasto guardado — presupuesto excedido', {
            detail: `${res.alert.item_name}: superado por ${formatAmount(res.alert.exceeded_cents)} ${currency} (${formatPercent(res.alert.percent_used)})`,
            tone: 'negative',
          })
        } else if (res.alert.status === 'warning_80') {
          toast.push('Gasto guardado — cerca del límite', {
            detail: `${res.alert.item_name} llegó al ${formatPercent(res.alert.percent_used)} de lo presupuestado.`,
            tone: 'warning',
          })
        } else {
          toast.push('Gasto registrado', {
            detail: `${res.expense.description} · ${formatAmount(res.expense.amount_base_cents)} ${currency}`,
            tone: 'positive',
          })
        }
      }
      bump()
      closeExpenseModal()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const itemGroups: DropdownGroup[] = (() => {
    const groups: DropdownGroup[] = (catalog ?? [])
      .filter((a) => a.items.length > 0)
      .map((area) => ({
        label: area.name,
        options: area.items.map((it) => ({ value: String(it.id), label: it.name })),
      }))
    if (expense && !groups.some((g) => g.options.some((o) => o.value === String(expense.item_id)))) {
      groups.unshift({
        label: expense.area_name ? `${expense.area_name} (archivado)` : 'Archivado',
        options: [{ value: String(expense.item_id), label: expense.item_name ?? `Ítem #${expense.item_id}` }],
      })
    }
    return groups
  })()

  const hasItems = itemGroups.length > 0

  return (
    <Modal
      open={open}
      onClose={closeExpenseModal}
      title={isEditing ? 'Editar gasto' : 'Nuevo gasto'}
      subtitle={isEditing ? `Movimiento #${expense?.id}` : 'Se impactará automáticamente en las métricas del mes'}
      footer={
        <>
          <Button variant="secondary" onClick={closeExpenseModal} disabled={saving}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="expense-form" disabled={saving || !hasItems}>
            {saving ? 'Guardando…' : isEditing ? 'Guardar cambios' : 'Registrar gasto'}
          </Button>
        </>
      }
    >
      <form id="expense-form" onSubmit={onSubmit} className="space-y-4">
        <Field label="Ítem / Categoría">
          <Dropdown
            value={itemId}
            onChange={setItemId}
            groups={itemGroups}
            placeholder={hasItems ? 'Seleccioná un ítem' : 'Primero creá un área e ítem en Presupuesto'}
            disabled={!hasItems}
            aria-label="Ítem / Categoría"
          />
        </Field>

        <Field label="Descripción">
          <Input
            placeholder="Ej. Compra supermercado, Alfajor, Boleta de luz"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            autoFocus
          />
        </Field>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          {!useForeign && (
            <Field label={`Monto (${currency})`}>
              <Input
                inputMode="decimal"
                placeholder="Ej. 12.500,00"
                value={amountStr}
                onChange={(e) => setAmountStr(e.target.value)}
                className="tabular"
              />
            </Field>
          )}
          <Field label="Fecha" className={useForeign ? 'sm:col-span-2' : ''}>
            <DatePicker value={dateStr} onChange={setDateStr} aria-label="Fecha del gasto" />
          </Field>
        </div>

        {/* Daily USD exchange rate for savings areas */}
        {showSavingsUsdRate && (
          <div className="p-3 rounded-lg bg-positive-soft/55 border border-positive/20 space-y-2 animate-fade-in">
            <Field
              label={`Cotización USD del día (${currency} por 1 USD)`}
              hint="Opcional · Registra el equivalente exacto en USD para tu gráfico de ahorro."
            >
              <Input
                inputMode="decimal"
                placeholder="Ej. 1.200"
                value={savingsUsdRateStr}
                onChange={(e) => setSavingsUsdRateStr(e.target.value)}
                className="tabular"
              />
            </Field>
            {savingsUsdPreviewCents !== null && savingsUsdPreviewCents > 0 && (
              <p className="text-xs text-ink-2 tabular">
                Equivalente ahorrado:{' '}
                <strong className="text-positive font-semibold">
                  {formatAmount(savingsUsdPreviewCents)} USD
                </strong>
              </p>
            )}
          </div>
        )}

        {/* Optional foreign currency toggle */}
        <div className="pt-1 border-t border-line">
          <label className="inline-flex items-center gap-2 text-[13px] text-ink-2 hover:text-ink cursor-pointer select-none py-1">
            <input
              type="checkbox"
              checked={useForeign}
              onChange={(e) => setUseForeign(e.target.checked)}
              className="h-4 w-4 rounded border-hairline accent-accent cursor-pointer"
            />
            Cargado en otra moneda (ej. USD)
          </label>

          {useForeign && (
            <div className="mt-3 grid grid-cols-3 gap-2.5 animate-fade-in">
              <Field label="Moneda">
                <Input
                  maxLength={3}
                  value={origCurrency}
                  onChange={(e) => setOrigCurrency(e.target.value.toUpperCase())}
                  placeholder="USD"
                  className="uppercase"
                />
              </Field>
              <Field label="Monto">
                <Input
                  inputMode="decimal"
                  value={origAmountStr}
                  onChange={(e) => setOrigAmountStr(e.target.value)}
                  placeholder="15,00"
                  className="tabular"
                />
              </Field>
              <Field label="Cotización">
                <Input
                  inputMode="decimal"
                  value={rateStr}
                  onChange={(e) => setRateStr(e.target.value)}
                  placeholder="1.200"
                  className="tabular"
                />
              </Field>
              {computedBaseCents !== null && computedBaseCents > 0 && (
                <p className="col-span-3 text-xs text-ink-2 tabular">
                  Equivalente en moneda base:{' '}
                  <strong className="text-ink font-semibold">
                    {formatAmount(computedBaseCents)} {currency}
                  </strong>
                </p>
              )}
            </div>
          )}
        </div>

        {error && <p className="text-xs text-negative animate-fade-in">{error}</p>}
      </form>
    </Modal>
  )
}
