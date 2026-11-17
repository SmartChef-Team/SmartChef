/**
 * Роутинг приложения.
 *
 * /login — публичный, всё остальное за ProtectedRoute.
 * Будущие разделы (Предпочтения, Кухня, ...) — заглушки.
 */

import { useEffect } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './components/layout/AppLayout'
import { ProtectedRoute } from './components/ProtectedRoute'
import { ComingSoonPage } from './pages/ComingSoonPage'
import { LoginPage } from './pages/LoginPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PreferencesPage } from './pages/PreferencesPage'
import { ProfilePage } from './pages/ProfilePage'
import { useAuth } from './store/auth'

export default function App() {
  const restore = useAuth((s) => s.restore)

  useEffect(() => {
    void restore()
  }, [restore])

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />

        <Route element={<ProtectedRoute />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/profile" replace />} />
            <Route path="/profile" element={<ProfilePage />} />
            <Route
              path="/preferences"
              element={<PreferencesPage />}
            />
            <Route
              path="/kitchen"
              element={<ComingSoonPage title="Настройки кухни" />}
            />
            <Route
              path="/recipes"
              element={<ComingSoonPage title="Рецепты" />}
            />
            <Route
              path="/fridge"
              element={<ComingSoonPage title="Мой холодильник" />}
            />
            <Route
              path="/catalog"
              element={<ComingSoonPage title="Каталог магазина" />}
            />
            <Route
              path="/cart"
              element={<ComingSoonPage title="Корзина и оформление" />}
            />
          </Route>
        </Route>

        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </BrowserRouter>
  )
}
