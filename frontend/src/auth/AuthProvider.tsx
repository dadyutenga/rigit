import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, ensureCsrf, type User } from '@/lib/api'

type AuthContextValue = {
  user: User | null
  loading: boolean
  needsSetup: boolean
  login: (email: string, password: string) => Promise<void>
  setup: (email: string, password: string, setupToken: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [needsSetup, setNeedsSetup] = useState(false)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false

    async function boot() {
      try {
        await ensureCsrf()
        const status = await api.setupStatus()
        if (cancelled) return
        setNeedsSetup(status.needs_setup)
        if (!status.needs_setup) {
          try {
            const me = await api.me()
            if (!cancelled) setUser(me)
          } catch {
            if (!cancelled) setUser(null)
          }
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    void boot()
    return () => {
      cancelled = true
    }
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      loading,
      needsSetup,
      login: async (email, password) => {
        const next = await api.login(email, password)
        setUser(next)
        setNeedsSetup(false)
      },
      setup: async (email, password, setupToken) => {
        const next = await api.setup(email, password, setupToken)
        setUser(next)
        setNeedsSetup(false)
      },
      logout: async () => {
        await api.logout()
        setUser(null)
      },
    }),
    [user, loading, needsSetup],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return ctx
}
