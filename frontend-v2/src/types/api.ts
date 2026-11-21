/**
 * Типы под контракт Go API (см. backend/internal/handler/dto).
 */

/** Ответ GET /api/v1/auth/me */
export interface Me {
  id: number
  email: string
  email_verified: boolean
}

/** Ответ GET /api/v1/users/:id */
export interface UserProfile {
  id: number
  email: string
  family_size: number | null
  email_verified_at: string | null
  address: string
}

/** Ответ POST /api/v1/auth/login и /auth/refresh */
export interface TokenResponse {
  access_token: string
  token_type: string
  expires_in: number
}

/** Ответы register / verify-email / resend-verification */
export interface MessageResponse {
  message: string
}
