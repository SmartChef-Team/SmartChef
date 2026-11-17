/**
 * Эндпоинты авторизации (см. backend/internal/handler/router.go).
 */

import { apiFetch } from './client'
import type { Me, MessageResponse, TokenResponse } from '../types/api'

export function login(email: string, password: string): Promise<TokenResponse> {
  return apiFetch<TokenResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

export function register(
  email: string,
  password: string,
): Promise<MessageResponse> {
  return apiFetch<MessageResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

export function verifyEmail(
  email: string,
  code: string,
): Promise<MessageResponse> {
  return apiFetch<MessageResponse>('/auth/verify-email', {
    method: 'POST',
    body: JSON.stringify({ email, code }),
  })
}

export function resendVerification(email: string): Promise<MessageResponse> {
  return apiFetch<MessageResponse>('/auth/resend-verification', {
    method: 'POST',
    body: JSON.stringify({ email }),
  })
}

export function logout(): Promise<void> {
  return apiFetch<void>('/auth/logout', { method: 'POST' })
}

export function fetchMe(): Promise<Me> {
  return apiFetch<Me>('/auth/me')
}
