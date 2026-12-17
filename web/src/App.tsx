import { AppStateProvider } from './lib/app-state'
import { AuthProvider, useAuth } from './lib/auth'
import { RouterProvider, useRouter } from './lib/router'
import { ExpenseModal } from './components/ExpenseModal'
import { Layout } from './components/Layout'
import { ToastProvider } from './components/ui/Toast'
import { BudgetPage } from './pages/BudgetPage'
import { DashboardPage } from './pages/DashboardPage'
import { LoginPage } from './pages/LoginPage'
import { MovementsPage } from './pages/MovementsPage'
import { SettingsPage } from './pages/SettingsPage'

function AuthenticatedShell() {
  const { path } = useRouter()

  let page = <DashboardPage />
  if (path.startsWith('/presupuesto')) page = <BudgetPage />
  else if (path.startsWith('/movimientos')) page = <MovementsPage />
  else if (path.startsWith('/ajustes')) page = <SettingsPage />

  return (
    <AppStateProvider>
      <Layout>{page}</Layout>
      <ExpenseModal />
    </AppStateProvider>
  )
}

function RootGate() {
  const { status } = useAuth()

  if (status === 'loading') {
    return (
      <div className="min-h-screen bg-canvas flex items-center justify-center">
        <div className="h-6 w-6 rounded-full border-2 border-hairline border-t-accent animate-spin" />
      </div>
    )
  }

  if (status === 'anon') {
    return <LoginPage />
  }

  return <AuthenticatedShell />
}

export function App() {
  return (
    <RouterProvider>
      <AuthProvider>
        <ToastProvider>
          <RootGate />
        </ToastProvider>
      </AuthProvider>
    </RouterProvider>
  )
}
