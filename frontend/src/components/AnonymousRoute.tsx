/**
 * Guard для страниц авторизации: они нужны только анонимным.
 * Уже вошедшего сразу отправляем в приложение.
 */

import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../store/auth'

export function AnonymousRoute() {
  const status = useAuth((s) => s.status)

  if (status === 'loading') return null
  if (status === 'authenticated') return <Navigate to="/profile" replace />
  return <Outlet />
}
