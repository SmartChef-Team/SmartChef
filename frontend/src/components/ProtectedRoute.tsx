/**
 * Защита внутренних страниц: неавторизованных — на /login,
 * пока статус неизвестен — ничего не рендерим.
 */

import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../store/auth'

export function ProtectedRoute() {
  const status = useAuth((s) => s.status)

  if (status === 'loading') return null
  if (status === 'anonymous') return <Navigate to="/login" replace />
  return <Outlet />
}
