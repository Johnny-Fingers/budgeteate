import type { ReactNode } from 'react'
import {
  ArrowLeftRight,
  ChevronLeft,
  ChevronRight,
  LayoutDashboard,
  LogOut,
  Plus,
  Settings,
  Wallet,
} from 'lucide-react'
import { useAppState } from '../lib/app-state'
import { useAuth } from '../lib/auth'
import { cn } from '../lib/cn'
import { currentMonth, monthLabel } from '../lib/format'
import { Link, useRouter } from '../lib/router'
import { Button } from './ui/Button'

const NAV_ITEMS = [
  { to: '/', label: 'Resumen', icon: LayoutDashboard },
  { to: '/presupuesto', label: 'Presupuesto', icon: Wallet },
  { to: '/movimientos', label: 'Movimientos', icon: ArrowLeftRight },
  { to: '/ajustes', label: 'Ajustes', icon: Settings },
]

export function Layout({ children }: { children: ReactNode }) {
  const { path } = useRouter()
  const { month, setMonth, shiftMonth, openExpenseModal } = useAppState()
  const { logout } = useAuth()
  const isCurrent = month === currentMonth()

  return (
    <div className="min-h-screen bg-canvas flex flex-col">
      {/* Top navigation bar — TradingView Light crisp 1px hairline */}
      <header className="sticky top-0 z-30 h-14 bg-canvas/95 backdrop-blur-sm border-b border-hairline">
        <div className="max-w-[1360px] mx-auto h-full px-4 sm:px-6 flex items-center justify-between gap-3">
          {/* Left: Brand + Desktop nav links */}
          <div className="flex items-center gap-7 min-w-0">
            <Link to="/" className="flex items-center gap-2 shrink-0 group">
              <svg
                viewBox="0 0 32 32"
                className="h-7 w-7 transition-transform duration-200 group-hover:scale-[1.04]"
                aria-hidden="true"
              >
                <rect width="32" height="32" rx="7" fill="#131722" />
                <rect x="8" y="15" width="4" height="9" rx="1.5" fill="#FFFFFF" />
                <rect x="14" y="11" width="4" height="13" rx="1.5" fill="#FFFFFF" />
                <rect x="20" y="7" width="4" height="17" rx="1.5" fill="#089981" />
              </svg>
              <span className="text-[15px] font-bold tracking-tight text-ink hidden sm:inline">Budgeteate</span>
            </Link>

            <nav aria-label="Principal" className="hidden md:flex items-center gap-1">
              {NAV_ITEMS.map(({ to, label }) => {
                const active = to === '/' ? path === '/' : path.startsWith(to)
                return (
                  <Link
                    key={to}
                    to={to}
                    className={cn(
                      'relative px-3 h-14 inline-flex items-center text-[14px] transition-colors duration-150',
                      active ? 'text-accent font-semibold' : 'text-ink hover:text-accent font-medium',
                    )}
                  >
                    {label}
                    {active && (
                      <span className="absolute inset-x-3 bottom-0 h-[2px] bg-accent rounded-full animate-fade-in" />
                    )}
                  </Link>
                )
              })}
            </nav>
          </div>

          {/* Right: Month selector pill + primary dark CTA + logout */}
          <div className="flex items-center gap-2 sm:gap-3">
            <div className="inline-flex items-center bg-pill rounded-full p-0.5 border border-transparent">
              <button
                type="button"
                onClick={() => shiftMonth(-1)}
                aria-label="Mes anterior"
                className="h-7 w-7 inline-flex items-center justify-center rounded-full text-ink-2 hover:text-ink hover:bg-canvas transition-colors cursor-pointer"
              >
                <ChevronLeft size={15} />
              </button>
              <span className="px-2 sm:px-2.5 text-[13px] font-semibold text-ink tabular select-none min-w-[92px] sm:min-w-[116px] text-center">
                <span className="sm:hidden">{monthLabel(month, 'short')}</span>
                <span className="hidden sm:inline">{monthLabel(month, 'long')}</span>
              </span>
              <button
                type="button"
                onClick={() => shiftMonth(1)}
                aria-label="Mes siguiente"
                className="h-7 w-7 inline-flex items-center justify-center rounded-full text-ink-2 hover:text-ink hover:bg-canvas transition-colors cursor-pointer"
              >
                <ChevronRight size={15} />
              </button>
            </div>

            {!isCurrent && (
              <button
                type="button"
                onClick={() => setMonth(currentMonth())}
                className="hidden sm:inline-flex text-xs font-medium text-accent hover:text-accent-hover transition-colors cursor-pointer"
              >
                Hoy
              </button>
            )}

            <Button
              variant="primary"
              size="sm"
              onClick={() => openExpenseModal(null)}
              className="h-8 sm:h-9 px-2.5 sm:px-3.5 rounded-lg"
            >
              <Plus size={15} strokeWidth={2.2} />
              <span className="hidden sm:inline">Nuevo gasto</span>
            </Button>

            <button
              type="button"
              onClick={() => void logout()}
              title="Cerrar sesión"
              aria-label="Cerrar sesión"
              className="h-8 w-8 inline-flex items-center justify-center rounded-lg text-ink-2 hover:text-ink hover:bg-pill transition-colors cursor-pointer"
            >
              <LogOut size={16} />
            </button>
          </div>
        </div>
      </header>

      {/* Main open white canvas */}
      <main className="flex-1 w-full max-w-[1360px] mx-auto px-4 sm:px-6 pt-5 pb-24 md:pb-10">
        {children}
      </main>

      {/* Mobile bottom tab bar */}
      <nav
        aria-label="Navegación móvil"
        className="md:hidden fixed bottom-0 inset-x-0 z-30 h-14 bg-canvas/95 backdrop-blur-sm border-t border-hairline flex items-center justify-around px-1"
      >
        {NAV_ITEMS.map(({ to, label, icon: Icon }) => {
          const active = to === '/' ? path === '/' : path.startsWith(to)
          return (
            <Link
              key={to}
              to={to}
              className={cn(
                'flex flex-col items-center justify-center gap-0.5 flex-1 h-full text-[11px] transition-colors',
                active ? 'text-accent font-semibold' : 'text-ink-2 font-medium',
              )}
            >
              <Icon size={18} strokeWidth={active ? 2 : 1.7} />
              <span>{label}</span>
            </Link>
          )
        })}
      </nav>
    </div>
  )
}
