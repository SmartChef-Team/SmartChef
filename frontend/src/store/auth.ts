/**
 * Состояние авторизации. Токен — только в памяти (см. api/client.ts),
 * после перезагрузки страницы сессия восстанавливается через refresh-cookie.
 */

import { create } from 'zustand'
import * as authApi from '../api/auth'
import { refreshSession, setAccessToken } from '../api/client'
import type { Me } from '../types/api'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous'

interface AuthState {
  status: AuthStatus
  me: Me | null

  /** Восстановление сессии после F5 (refresh -> /auth/me). */
  restore: () => Promise<void>
  /** Вход по email/паролю. */
  signIn: (email: string, password: string) => Promise<void>
  /** Выход (сервер + локальное состояние). */
  signOut: () => Promise<void>
}

export const useAuth = create<AuthState>((set) => ({
  status: 'loading',
  me: null,

  restore: async () => {
    const tokens = await refreshSession()
    if (!tokens) {
      set({ status: 'anonymous', me: null })
      return
    }
    setAccessToken(tokens.access_token)
    try {
      const me = await authApi.fetchMe()
      set({ status: 'authenticated', me })
    } catch {
      setAccessToken(null)
      set({ status: 'anonymous', me: null })
    }
  },

  signIn: async (email, password) => {
    const tokens = await authApi.login(email, password)
    setAccessToken(tokens.access_token)
    const me = await authApi.fetchMe()
    set({ status: 'authenticated', me })
  },

  signOut: async () => {
    try {
      await authApi.logout()
    } finally {
      setAccessToken(null)
      set({ status: 'anonymous', me: null })
    }
  },
}))
