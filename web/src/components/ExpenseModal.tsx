import { useEffect, useState, type FormEvent } from 'react'
import { api, errorMessage } from '../lib/api'
import { useAppState } from '../lib/app-state'
import { useCurrency } from '../lib/auth'
import { centsToInput, defaultDateForMonth, formatAmount, formatPercent, parseAmountInput, parseDecimalInput } from '../lib/format'
import { useAsync } from '../lib/hooks'
import { Button } from './ui/Button'
import { Field, Input, Select } from './ui/Input'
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
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!open) return
    setError('')
    if (expense) {
      setItemId(String(expense.item_id))
      setDescription(expense.description)
      setDateStr(expense.expense_date)
      if (expense.original_currency && expense.original_amount_cents && expense.exchange_rate) {
        setUseForeign(true)
        setOrigCurrency(expense.original_currency)
        setOrigAmountStr(centsToInput(expense.original_amount_cents))
        setRateStr(String(expense.exchange_rate).replace('.', ','))
        setAmountStr('')
      } else {
        setUseForeign(false)
        setAmountStr(centsToInput(expense.amount_base_cents))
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
    }
  }, [open, expense, month])

  // Select first available item automatically on create if none chosen.
  useEffect(() => {
    if (!open || isEditing || itemId || !catalog) return
    const first = catalog.flatMap((a) => a.items)[0]
    if (first) setItemId(String(first.id))
  }, [open, isEditing, itemId, catalog])

  const computedBaseCents = (() => {
    if (!useForeign) return parseAmountInput(amountStr)
    const orig = parseAmountInput(origAmountStr)
    const rate = parseDecimalInput(rateStr)
    if (orig === null || orig <= 0 || rate === null || rate <= 0) return null
    return Math.round(orig * rate)
  })()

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

  const hasItems = (catalog?.some((a) => a.items.length > 0)) ?? false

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
          <Select value={itemId} onChange={(e) => setItemId(e.target.value)} disabled={!hasItems}>
            {!hasItems && <option value="">Primero creá un área e ítem en Presupuesto</option>}
            {catalog?.map((area) =>
              area.items.length > 0 ? (
                <optgroup key={area.id} label={area.name}>
                  {area.items.map((it) => (
                    <option key={it.id} value={it.id}>
                      {it.name}
                    </option>
                  ))}
                </optgroup>
              ) : null,
            )}
          </Select>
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
            <Input type="date" value={dateStr} onChange={(e) => setDateStr(e.target.value)} className="tabular" />
          </Field>
        </div>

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
