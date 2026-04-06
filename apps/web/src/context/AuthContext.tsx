import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { api, ApiError } from '../lib/api'
import { clearToken, readToken, writeToken } from '../lib/storage'
import type { User } from '../types'

interface AuthContextValue {
  user: User | null
  token: string | null
  isLoading: boolean
  setAuthenticatedUser: (user: User) => void
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = useState<string | null>(() => readToken())
  const [user, setUser] = useState<User | null>(null)
  const [isLoading, setIsLoading] = useState(Boolean(token))

  useEffect(() => {
    let cancelled = false
    if (!token) {
      setUser(null)
      setIsLoading(false)
      return
    }

    setIsLoading(true)
    void api
      .getCurrentUser(token)
      .then(({ user }) => {
        if (!cancelled) {
          setUser(user)
        }
      })
      .catch((error: unknown) => {
        if (!cancelled && error instanceof ApiError) {
          clearToken()
          setToken(null)
          setUser(null)
        }
      })
      .finally(() => {
        if (!cancelled) {
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [token])

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      token,
      isLoading,
      setAuthenticatedUser(nextUser) {
        writeToken(nextUser.token)
        setToken(nextUser.token)
        setUser(nextUser)
      },
      logout() {
        clearToken()
        setToken(null)
        setUser(null)
      },
    }),
    [isLoading, token, user],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}
