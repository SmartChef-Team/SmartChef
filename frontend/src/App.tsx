/**
 * Роутинг приложения (frontend — основной и единственный фронтенд).
 *
 * Публичная зона — только авторизация (`/login`), рендерится БЕЗ хедера
 * и остальной оболочки: отдельная страница-«лендинг» с герой-секцией.
 * Вошедшего на /login AnonymousRoute отправляет в /profile.
 *
 * Внутренняя зона — под ProtectedRoute + AppLayout (хедер с навигацией):
 * профиль, предпочтения, кухня, рецепты, холодильник, каталог, корзина.
 * Разделы без бэкенда рисуют mock-данные (src/mocks).
 *
 * Любой другой путь — 404.
 */

import { useEffect } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AnonymousRoute } from './components/AnonymousRoute'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AppLayout } from './components/layout/AppLayout'
import { CartPage } from './pages/CartPage'
import { CatalogPage } from './pages/CatalogPage'
import { FridgePage } from './pages/FridgePage'
import { KitchenPage } from './pages/KitchenPage'
import { LoginPage } from './pages/LoginPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PreferencesPage } from './pages/PreferencesPage'
import { ProfilePage } from './pages/ProfilePage'
import { RecipesPage } from './pages/RecipesPage'
import { useAuth } from './store/auth'
import { KitchenSettingsPage } from './pages/KitchenSettingsPage'

export default function App() {
  const restore = useAuth((s) => s.restore)

  useEffect(() => {
    void restore()
  }, [restore])

  return (
    <BrowserRouter>
      <Routes>
        {/* Публичная зона: только авторизация, без хедера */}
        <Route element={<AnonymousRoute />}>
          <Route path="/login" element={<LoginPage />} />
        </Route>

        {/* Внутренняя зона: защита + общий каркас с хедером */}
        <Route element={<ProtectedRoute />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/profile" replace />} />
            <Route path="/profile" element={<ProfilePage />} />
            <Route path="/preferences" element={<PreferencesPage />} />
            <Route path="/kitchen" element={<KitchenPage />} />
            <Route path="/recipes" element={<RecipesPage />} />
            <Route path="/fridge" element={<FridgePage />} />
            <Route path="/catalog" element={<CatalogPage />} />
            <Route path="/cart" element={<CartPage />} />
          </Route>
        </Route>

        {/* 404 — любой другой путь */}
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </BrowserRouter>
  )
}
