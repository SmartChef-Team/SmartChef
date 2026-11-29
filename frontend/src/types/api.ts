/**
 * Типы API-контрактов и общих моделей приложения.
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

export interface SmartChefIngredient {
  name: string
  qty: string
  have: boolean
}

export interface SmartChefStep {
  title: string
  desc: string
  timer: number
}

export interface SmartChefRecipe {
  id: string
  name: string
  category: string
  total: string
  servings: number
  imageEmoji: string
  kcal: number
  protein: number
  fat: number
  carbs: number
  servingWeight: number
  ingredients: SmartChefIngredient[]
  steps: SmartChefStep[]
}

export interface SmartChefFridgeItem {
  id: number
  name: string
  qty: string
  category: string
}

export interface SmartChefTimerState {
  remaining: number
  running: boolean
}
