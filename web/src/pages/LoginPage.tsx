import { useState, type FormEvent } from 'react'
import { Lock } from 'lucide-react'
import { ApiError } from '../lib/api'
import { useAuth } from '../lib/auth'
import { cn } from '../lib/cn'
import { Button } from '../components/ui/Button'
import { Input } from '../components/ui/Input'

export function LoginPage() {
  const { login } = useAuth()
  const [pin, setPin] = useState('')
  const [error, setError] = useState('')
  const [shaking, setShaking] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!pin.trim() || submitting) return
    setError('')
    setSubmitting(true)
    try {
      await login(pin.trim())
    } catch (err) {
      if (err instanceof ApiError && err.status === 429) {
        setError('Demasiados intentos fallidos. Esperá un minuto e intentá nuevamente.')
      } else if (err instanceof ApiError && err.status === 401) {
        setError('PIN incorrecto.')
      } else {
        setError('No se pudo conectar con el servidor.')
      }
      setShaking(true)
      window.setTimeout(() => setShaking(false), 400)
      setPin('')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen bg-canvas flex flex-col items-center justify-center px-4">
      <div className={cn('w-full max-w-[340px] animate-fade-up', shaking && 'animate-shake')}>
        <div className="flex items-center gap-2.5 mb-8">
          <svg viewBox="0 0 32 32" className="h-8 w-8 shrink-0" aria-hidden="true">
            <rect width="32" height="32" rx="8" fill="#131722" />
            <rect x="8" y="15" width="4" height="9" rx="1.5" fill="#FFFFFF" />
            <rect x="14" y="11" width="4" height="13" rx="1.5" fill="#FFFFFF" />
            <rect x="20" y="7" width="4" height="17" rx="1.5" fill="#089981" />
          </svg>
          <div>
            <h1 className="text-lg font-bold tracking-tight text-ink leading-none">Budgeteate</h1>
            <p className="text-xs text-ink-2 mt-1">Finanzas personales locales</p>
          </div>
        </div>

        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <label htmlFor="pin-input" className="flex items-center gap-1.5 text-[13px] font-medium text-ink">
              <Lock size={13} className="text-ink-2" />
              PIN de acceso
            </label>
            <Input
              id="pin-input"
              type="password"
              inputMode="numeric"
              autoComplete="current-password"
              autoFocus
              placeholder="Ingresá tu PIN"
              value={pin}
              onChange={(e) => setPin(e.target.value)}
              disabled={submitting}
              className="tabular tracking-widest"
            />
            {error && <p className="text-xs text-negative animate-fade-in">{error}</p>}
          </div>

          <Button type="submit" variant="primary" className="w-full" disabled={submitting || !pin.trim()}>
            {submitting ? 'Verificando…' : 'Ingresar'}
          </Button>
        </form>
      </div>
    </div>
  )
}
