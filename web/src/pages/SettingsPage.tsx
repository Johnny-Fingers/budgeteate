import { Download, LogOut, Server, ShieldCheck } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { Button } from '../components/ui/Button'

export function SettingsPage() {
  const { info, logout } = useAuth()

  return (
    <div className="max-w-2xl space-y-8 animate-fade-up">
      <div>
        <h1 className="text-[22px] sm:text-[24px] font-bold tracking-tight text-ink">Ajustes y respaldo</h1>
        <p className="text-[13px] text-ink-2 mt-0.5">
          Estado del servidor local y descarga de copia consistente de tu base de datos SQLite.
        </p>
      </div>

      {/* Backup section */}
      <section className="pt-5 border-t border-hairline flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2">
            <ShieldCheck size={16} className="text-positive" />
            <h2 className="text-[15px] font-semibold text-ink">Backup de SQLite (.db)</h2>
          </div>
          <p className="text-[13px] text-ink-2 leading-relaxed max-w-md">
            Genera una copia íntegra en caliente (<code className="text-xs bg-pill px-1.5 py-0.5 rounded">VACUUM INTO</code>).
            También podés pedir una copia en cualquier momento enviando{' '}
            <code className="text-xs bg-pill px-1.5 py-0.5 rounded">/backup</code> en Telegram.
          </p>
        </div>

        <a href={api.backupUrl} download className="shrink-0">
          <Button variant="primary">
            <Download size={15} />
            Descargar backup
          </Button>
        </a>
      </section>

      {/* Server info */}
      <section className="pt-5 border-t border-hairline space-y-3">
        <div className="flex items-center gap-2">
          <Server size={16} className="text-ink-2" />
          <h2 className="text-[15px] font-semibold text-ink">Configuración activa del servidor</h2>
        </div>

        <dl className="divide-y divide-line text-[13px]">
          <div className="py-2.5 flex items-center justify-between">
            <dt className="text-ink-2">Moneda base</dt>
            <dd className="font-semibold text-ink uppercase">{info?.base_currency ?? 'ARS'}</dd>
          </div>
          <div className="py-2.5 flex items-center justify-between">
            <dt className="text-ink-2">Proveedor de IA</dt>
            <dd className="font-semibold text-ink capitalize">{info?.ai_provider || '—'}</dd>
          </div>
          <div className="py-2.5 flex items-center justify-between">
            <dt className="text-ink-2">Modelo de IA</dt>
            <dd className="font-medium text-ink tabular">{info?.ai_model || '—'}</dd>
          </div>
          <div className="py-2.5 flex items-center justify-between">
            <dt className="text-ink-2">Bot de Telegram (FIFO)</dt>
            <dd className={info?.telegram_enabled ? 'font-semibold text-positive' : 'text-ink-2'}>
              {info?.telegram_enabled ? 'Activo' : 'Desactivado'}
            </dd>
          </div>
        </dl>
      </section>

      {/* Session */}
      <section className="pt-5 border-t border-hairline flex items-center justify-between gap-4">
        <div>
          <h2 className="text-[15px] font-semibold text-ink">Sesión local</h2>
          <p className="text-[13px] text-ink-2 mt-0.5">Cerrá la sesión en este navegador para volver a pedir el PIN.</p>
        </div>
        <Button variant="secondary" onClick={() => void logout()}>
          <LogOut size={15} />
          Cerrar sesión
        </Button>
      </section>
    </div>
  )
}
