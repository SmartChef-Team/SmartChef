/**
 * Эндпоинты пользователей.
 */

import { apiFetch } from './client'
import type { UserProfile } from '../types/api'

/** Что можно изменить в профиле (name добавим, когда появится в API). */
export interface UpdateProfileRequest {
  family_size?: number
  address?: string
}

/**
 * GET /api/v1/users/:id — чужой профиль недоступен (owner-only),
 * id берём из /auth/me.
 */
export function fetchProfile(userId: number): Promise<UserProfile> {
  return apiFetch<UserProfile>(`/users/${userId}`)
}

/**
 * PATCH /api/v1/users/:id — на бэкенде пока нет (ждём BACK-2),
 * до появления клиент получит 404 и покажет понятное сообщение.
 */
export function updateProfile(
  userId: number,
  patch: UpdateProfileRequest,
): Promise<UserProfile> {
  return apiFetch<UserProfile>(`/users/${userId}`, {
    method: 'PATCH',
    body: JSON.stringify(patch),
  })
}
