import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'
import type { Expense } from './api'
import { currentMonth, shiftMonth as shift } from './format'

interface ExpenseModalState {
  open: boolean
  expense: Expense | null
}

interface AppStateValue {
  /** Selected month (YYYY-MM) shared by every screen. */
  month: string
  setMonth: (month: string) => void
  shiftMonth: (delta: number) => void
  /** Bumped after every mutation so all screens refetch consistently. */
  version: number
  bump: () => void
  expenseModal: ExpenseModalState
  openExpenseModal: (expense?: Expense | null) => void
  closeExpenseModal: () => void
}

const AppStateContext = createContext<AppStateValue | null>(null)
const STORAGE_KEY = 'budgeteate.month'

function readInitialMonth(): string {
  try {
    const saved = sessionStorage.getItem(STORAGE_KEY)
    if (saved && /^\d{4}-\d{2}$/.test(saved)) return saved
  } catch {
    /* storage unavailable */
  }
  return currentMonth()
}

function persist(month: string) {
  try {
    sessionStorage.setItem(STORAGE_KEY, month)
  } catch {
    /* storage unavailable */
  }
}

export function AppStateProvider({ children }: { children: ReactNode }) {
  const [month, setMonthState] = useState(readInitialMonth)
  const [version, setVersion] = useState(0)
  const [expenseModal, setExpenseModal] = useState<ExpenseModalState>({ open: false, expense: null })

  const setMonth = useCallback((m: string) => {
    persist(m)
    setMonthState(m)
  }, [])

  const shiftMonth = useCallback((delta: number) => {
    setMonthState((prev) => {
      const next = shift(prev, delta)
      persist(next)
      return next
    })
  }, [])

  const bump = useCallback(() => setVersion((v) => v + 1), [])
  const openExpenseModal = useCallback((expense?: Expense | null) => setExpenseModal({ open: true, expense: expense ?? null }), [])
  const closeExpenseModal = useCallback(() => setExpenseModal((s) => ({ ...s, open: false })), [])

  const value = useMemo(
    () => ({ month, setMonth, shiftMonth, version, bump, expenseModal, openExpenseModal, closeExpenseModal }),
    [month, setMonth, shiftMonth, version, bump, expenseModal, openExpenseModal, closeExpenseModal],
  )
  return <AppStateContext.Provider value={value}>{children}</AppStateContext.Provider>
}

export function useAppState(): AppStateValue {
  const ctx = useContext(AppStateContext)
  if (!ctx) throw new Error('useAppState must be used inside AppStateProvider')
  return ctx
}
