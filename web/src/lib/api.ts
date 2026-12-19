/** Typed client for the Budgeteate REST API (same-origin, cookie session). */

export type Source = 'web' | 'telegram'

export interface Area {
  id: number
  name: string
  sort_order: number
  is_active: boolean
  is_savings: boolean
  created_at: string
  updated_at: string
}

export interface Item {
  id: number
  area_id: number
  area_name?: string
  name: string
  sort_order: number
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface AreaWithItems extends Area {
  items: Item[]
}

export interface ForeignFields {
  original_currency?: string
  original_amount_cents?: number
  exchange_rate?: number
}

export interface VariableIncome extends ForeignFields {
  id: number
  month: string
  description: string
  amount_base_cents: number
  income_date: string
  source: Source
  created_at: string
}

export interface MonthlyIncomeSummary {
  month: string
  base_salary_cents: number
  variable_total_cents: number
  total_income_cents: number
  variable_incomes: VariableIncome[]
}

export interface Expense extends ForeignFields {
  id: number
  month: string
  item_id: number
  item_name?: string
  area_id?: number
  area_name?: string
  description: string
  amount_base_cents: number
  expense_date: string
  source: Source
  created_at: string
}

export type AlertLevel = 'no_budget' | 'ok' | 'warning_80' | 'exceeded'

export interface ItemBudgetAlert {
  item_id: number
  item_name: string
  area_name: string
  month: string
  budgeted_cents: number
  spent_cents: number
  exceeded_cents: number
  percent_used: number
  status: AlertLevel
}

export interface CreateExpenseResult {
  expense: Expense
  alert: ItemBudgetAlert
}

export interface ItemMetric {
  item_id: number
  item_name: string
  is_active: boolean
  has_budget: boolean
  budgeted_cents: number
  spent_cents: number
  pending_cents: number
  variance_cents: number
  percent_used: number
  is_paid: boolean
  paid_at?: string
}

export interface AreaMetric {
  area_id: number
  area_name: string
  is_savings: boolean
  budgeted_cents: number
  spent_cents: number
  pending_cents: number
  variance_cents: number
  percent_used: number
  items: ItemMetric[]
}

export interface MonthlyDashboard {
  month: string
  base_currency: string
  base_salary_cents: number
  variable_income_cents: number
  total_income_cents: number
  total_spent_cents: number
  current_balance_cents: number
  total_budgeted_cents: number
  pending_expenses_cents: number
  projected_closing_balance_cents: number
  areas: AreaMetric[]
}

export interface EvolutionPoint {
  month: string
  base_salary_cents: number
  variable_income_cents: number
  total_income_cents: number
  total_spent_cents: number
  net_balance_cents: number
  income_delta_pct?: number
  spent_delta_pct?: number
}

export interface SavingsPoint {
  month: string
  saved_base_cents: number
  saved_usd_cents?: number
}

export interface SavingsOverview {
  base_currency: string
  has_savings_areas: boolean
  has_usd_conversion: boolean
  total_saved_base_cents: number
  total_saved_usd_cents?: number
  current_month_base_cents: number
  current_month_usd_cents?: number
  series: SavingsPoint[]
}

export interface BurnRateDay {
  day: number
  date: string
  daily_spent_cents: number
  cum_spent_cents: number
}

export interface MonthlyBurnRate {
  month: string
  base_currency: string
  days_in_month: number
  days_elapsed: number
  days_remaining: number
  total_spent_cents: number
  budgeted_cents: number
  daily_average_cents: number
  ideal_daily_cents: number
  remaining_daily_cents: number
  projected_month_cents: number
  points: BurnRateDay[]
}

export interface AuthInfo {
  authenticated: boolean
  base_currency: string
  ai_provider?: string
  ai_model?: string
  telegram_enabled?: boolean
}

export interface ExpensePayload extends ForeignFields {
  item_id: number
  description: string
  amount_base_cents: number
  expense_date: string
}

export interface VariableIncomePayload extends ForeignFields {
  description: string
  amount_base_cents: number
  income_date: string
}

export class ApiError extends Error {
  readonly status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export function errorMessage(err: unknown): string {
  if (err instanceof Error && err.message) return err.message
  return 'Ocurrió un error inesperado.'
}

let unauthorizedHandler: (() => void) | null = null

/** Called whenever a protected endpoint answers 401 (expired or revoked session). */
export function setUnauthorizedHandler(fn: (() => void) | null): void {
  unauthorizedHandler = fn
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'same-origin',
    headers: body !== undefined ? { 'Content-Type': 'application/json' } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (res.status === 401 && !path.startsWith('/api/auth/')) {
    unauthorizedHandler?.()
  }

  if (!res.ok) {
    let message = res.statusText || `Error ${res.status}`
    try {
      const payload = (await res.json()) as { error?: string }
      if (payload?.error) message = payload.error
    } catch {
      /* non-JSON error body */
    }
    throw new ApiError(res.status, message)
  }

  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export interface CreateAreaPayload {
  name: string
  sort_order?: number
  is_savings?: boolean
}

export interface UpdateAreaPayload {
  name?: string
  sort_order?: number
  is_active?: boolean
  is_savings?: boolean
}

export interface UpdateItemPayload {
  area_id?: number
  name?: string
  sort_order?: number
  is_active?: boolean
}

export interface ExpenseFilter {
  month?: string
  area_id?: number
  item_id?: number
  q?: string
  limit?: number
}

export const api = {
  me: () => request<AuthInfo>('GET', '/api/auth/me'),
  login: (pin: string) => request<AuthInfo>('POST', '/api/auth/login', { pin }),
  logout: () => request<{ authenticated: boolean }>('POST', '/api/auth/logout'),

  catalog: (includeInactive = false) =>
    request<{ areas: AreaWithItems[] }>('GET', `/api/catalog${includeInactive ? '?include_inactive=true' : ''}`).then((r) => r.areas),
  createArea: (body: CreateAreaPayload) =>
    request<Area>('POST', '/api/areas', { sort_order: 0, ...body }),
  updateArea: (id: number, body: UpdateAreaPayload) => request<Area>('PATCH', `/api/areas/${id}`, body),
  archiveArea: (id: number) => request<unknown>('DELETE', `/api/areas/${id}`),
  createItem: (areaId: number, name: string, sortOrder = 0) =>
    request<Item>('POST', '/api/items', { area_id: areaId, name, sort_order: sortOrder }),
  updateItem: (id: number, body: UpdateItemPayload) => request<Item>('PATCH', `/api/items/${id}`, body),
  archiveItem: (id: number) => request<unknown>('DELETE', `/api/items/${id}`),

  incomes: (month: string) => request<MonthlyIncomeSummary>('GET', `/api/months/${month}/incomes`),
  setSalary: (month: string, cents: number) => request<unknown>('PUT', `/api/months/${month}/salary`, { base_salary_cents: cents }),
  addVariableIncome: (month: string, body: VariableIncomePayload) =>
    request<VariableIncome>('POST', `/api/months/${month}/variable-incomes`, body),
  deleteVariableIncome: (id: number) => request<unknown>('DELETE', `/api/variable-incomes/${id}`),

  upsertBudget: (month: string, itemId: number, cents: number) =>
    request<unknown>('PUT', `/api/months/${month}/budget/${itemId}`, { budgeted_cents: cents }),
  setPaid: (month: string, itemId: number, isPaid: boolean) =>
    request<unknown>('PATCH', `/api/months/${month}/budget/${itemId}/paid`, { is_paid: isPaid }),
  deleteBudget: (month: string, itemId: number) => request<unknown>('DELETE', `/api/months/${month}/budget/${itemId}`),
  cloneBudget: (month: string, overwrite = false) =>
    request<{ month: string; cloned_entries: number }>('POST', `/api/months/${month}/budget/clone`, { overwrite }),

  listExpenses: (f: ExpenseFilter) => {
    const p = new URLSearchParams()
    if (f.month) p.set('month', f.month)
    if (f.area_id) p.set('area_id', String(f.area_id))
    if (f.item_id) p.set('item_id', String(f.item_id))
    if (f.q) p.set('q', f.q)
    if (f.limit) p.set('limit', String(f.limit))
    return request<{ expenses: Expense[] }>('GET', `/api/expenses?${p.toString()}`).then((r) => r.expenses)
  },
  createExpense: (body: ExpensePayload) => request<CreateExpenseResult>('POST', '/api/expenses', body),
  updateExpense: (id: number, body: ExpensePayload) => request<Expense>('PATCH', `/api/expenses/${id}`, body),
  deleteExpense: (id: number) => request<unknown>('DELETE', `/api/expenses/${id}`),

  monthly: (month: string) => request<MonthlyDashboard>('GET', `/api/metrics/monthly?month=${month}`),
  evolution: (endMonth: string, months: number) =>
    request<{ series: EvolutionPoint[] }>('GET', `/api/metrics/evolution?end_month=${endMonth}&months=${months}`).then((r) => r.series),
  savings: (endMonth: string, months: number) =>
    request<SavingsOverview>('GET', `/api/metrics/savings?end_month=${endMonth}&months=${months}`),
  burnRate: (month: string) =>
    request<MonthlyBurnRate>('GET', `/api/metrics/burn-rate?month=${month}`),

  backupUrl: '/api/backup/download',
}
