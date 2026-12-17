import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'
import { X } from 'lucide-react'
import { cn } from '../../lib/cn'

export type ToastTone = 'info' | 'positive' | 'warning' | 'negative'

interface ToastItem {
  id: number
  title: string
  detail?: string
  tone: ToastTone
}

interface ToastContextValue {
  push: (title: string, opts?: { detail?: string; tone?: ToastTone; duration?: number }) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

let nextId = 1

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([])

  const dismiss = useCallback((id: number) => {
    setItems((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const push = useCallback(
    (title: string, opts?: { detail?: string; tone?: ToastTone; duration?: number }) => {
      const id = nextId++
      const tone = opts?.tone ?? 'info'
      const duration = opts?.duration ?? (tone === 'warning' || tone === 'negative' ? 5500 : 3500)
      setItems((prev) => [...prev.slice(-3), { id, title, detail: opts?.detail, tone }])
      window.setTimeout(() => dismiss(id), duration)
    },
    [dismiss],
  )

  const value = useMemo(() => ({ push }), [push])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        aria-live="polite"
        className="fixed bottom-16 sm:bottom-5 right-4 z-50 flex flex-col gap-2 w-[calc(100vw-2rem)] sm:w-[360px] pointer-events-none"
      >
        {items.map((t) => (
          <div
            key={t.id}
            className={cn(
              'pointer-events-auto animate-toast-in bg-canvas border border-hairline rounded-xl shadow-float',
              'flex items-start gap-3 px-4 py-3 border-l-[3px]',
              t.tone === 'positive' && 'border-l-positive',
              t.tone === 'warning' && 'border-l-warning',
              t.tone === 'negative' && 'border-l-negative',
              t.tone === 'info' && 'border-l-accent',
            )}
          >
            <div className="min-w-0 flex-1">
              <p className="text-[13px] font-medium text-ink leading-snug">{t.title}</p>
              {t.detail && <p className="text-xs text-ink-2 mt-0.5 leading-snug">{t.detail}</p>}
            </div>
            <button
              type="button"
              onClick={() => dismiss(t.id)}
              aria-label="Descartar"
              className="text-ink-3 hover:text-ink transition-colors cursor-pointer"
            >
              <X size={14} />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext)
  if (!ctx) throw new Error('useToast must be used inside ToastProvider')
  return ctx
}
