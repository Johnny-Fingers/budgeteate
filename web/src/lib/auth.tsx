import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, setUnauthorizedHandler, type AuthInfo } from './api'

type Status = 'loading' | 'anon' | 'auth'

interface AuthValue {
  status: Status
  info: AuthInfo | null
  login: (pin: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<Status>('loading')
  const [info, setInfo] = useState<AuthInfo | null>(null)

  useEffect(() => {
    setUnauthorizedHandler(() => {
      setInfo(null)
      setStatus('anon')
    })
    api
      .me()
      .then((me) => {
        setInfo(me)
        setStatus('auth')
      })
      .catch(() => setStatus('anon'))
    return () => setUnauthorizedHandler(null)
  }, [])

  const login = useCallback(async (pin: string) => {
    await api.login(pin)
    const me = await api.me()
    setInfo(me)
    setStatus('auth')
  }, [])

  const logout = useCallback(async () => {
    try {
      await api.logout()
    } finally {
      setInfo(null)
      setStatus('anon')
    }
  }, [])

  const value = useMemo(() => ({ status, info, login, logout }), [status, info, login, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthValue {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider')
  return ctx
}

export function useCurrency(): string {
  return useContext(AuthContext)?.info?.base_currency ?? 'ARS'
}
