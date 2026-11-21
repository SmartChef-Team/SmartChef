/**
 * Единый HTTP-клиент к Go API.
 *
 * Все запросы идут на относительный путь /api/v1/... — прокси Vite
 * (vite.config.ts) пересылает их на http://localhost:8080, поэтому
 * CORS нас не касается и cookies сессии работают.
 *
 * access_token хранится в памяти модуля (не в localStorage — XSS).
 * При 401 клиент сам пробует POST /auth/refresh (refresh-cookie
 * ставится бэкендом) и повторяет исходный запрос один раз.
 */

import type { TokenResponse } from '../types/api'

const BASE = '/api/v1'

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

let accessToken: string | null = null

export function setAccessToken(token: string | null): void {
  accessToken = token
}

export function getAccessToken(): string | null {
  return accessToken
}

/** Один refresh за раз: параллельные 401 ждут один и тот же запрос. */
let refreshPromise: Promise<boolean> | null = null

async function tryRefresh(): Promise<boolean> {
  if (!refreshPromise) {
    refreshPromise = (async () => {
      try {
        const res = await fetch(`${BASE}/auth/refresh`, { method: 'POST' })
        if (!res.ok) return false
        const tokens: TokenResponse = await res.json()
        accessToken = tokens.access_token
        return true
      } catch {
        return false
      } finally {
        refreshPromise = null
      }
    })()
  }
  return refreshPromise
}

/** refresh вызывается вручную (восстановление сессии после F5). */
export async function refreshSession(): Promise<TokenResponse | null> {
  try {
    const res = await fetch(`${BASE}/auth/refresh`, { method: 'POST' })
    if (!res.ok) return null
    const tokens: TokenResponse = await res.json()
    accessToken = tokens.access_token
    return tokens
  } catch {
    return null
  }
}

/** Ссылки, на которых 401 не должен запускать авторефреш. */
const NO_REFRESH = ['/auth/login', '/auth/refresh', '/auth/register']

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
  allowRetry = true,
): Promise<T> {
  const headers: Record<string, string> = {}
  if (init.body !== undefined) headers['Content-Type'] = 'application/json'
  if (accessToken) headers.Authorization = `Bearer ${accessToken}`

  let res: Response
  try {
    res = await fetch(`${BASE}${path}`, { ...init, headers })
  } catch {
    throw new ApiError(0, 'Нет соединения с сервером')
  }

  if (
    res.status === 401 &&
    allowRetry &&
    !NO_REFRESH.some((p) => path.startsWith(p))
  ) {
    const ok = await tryRefresh()
    if (ok) return apiFetch<T>(path, init, false)
  }

  if (!res.ok) {
    let message = `Ошибка сервера (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = body.error
    } catch {
      /* тело не JSON — оставляем дефолтное сообщение */
    }
    throw new ApiError(res.status, message)
  }

  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}
