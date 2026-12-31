import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import * as authApi from '../api/auth'
import type { AdminProfile } from '../types/api'
import {
  clearAuth,
  getStoredAdmin,
  getToken,
  setAuth,
  updateStoredAdmin,
} from './storage'

interface AuthContextValue {
  admin: AdminProfile | null
  isAuthenticated: boolean
  login: (username: string, password: string) => Promise<void>
  logout: () => Promise<void>
  replaceAdmin: (admin: AdminProfile) => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [admin, setAdmin] = useState<AdminProfile | null>(() => {
    if (!getToken()) return null
    return getStoredAdmin()
  })

  const login = useCallback(async (username: string, password: string) => {
    const data = await authApi.login(username, password)
    setAuth(data.token, data.admin)
    setAdmin(data.admin)
  }, [])

  const logout = useCallback(async () => {
    try {
      if (getToken()) {
        await authApi.logout()
      }
    } finally {
      clearAuth()
      setAdmin(null)
    }
  }, [])

  const replaceAdmin = useCallback((profile: AdminProfile) => {
    updateStoredAdmin(profile)
    setAdmin(profile)
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      admin,
      isAuthenticated: Boolean(admin && getToken()),
      login,
      logout,
      replaceAdmin,
    }),
    [admin, login, logout, replaceAdmin],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return ctx
}