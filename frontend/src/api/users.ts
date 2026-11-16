/**
 * Эндпоинты пользователей.
 */

import { apiFetch } from './client'
import type { UserProfile } from '../types/api'

/**
 * GET /api/v1/users/:id — чужой профиль недоступен (owner-only),
 * id берём из /auth/me.
 */
export function fetchProfile(userId: number): Promise<UserProfile> {
  return apiFetch<UserProfile>(`/users/${userId}`)
}
