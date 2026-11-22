/**
 * Главная навигация внутренних страниц. Разделы профиля и предпочтений доступны после входа.
 */

import { NavLink, Link } from 'react-router-dom'
import { useAuth } from '../../store/auth'

const SECTIONS = [
  { to: '/profile', label: 'Профиль' },
  { to: '/preferences', label: 'Предпочтения' },
  { to: '/kitchen', label: 'Настройки кухни' },
  { to: '/recipes', label: 'Рецепты' },
  { to: '/fridge', label: 'Холодильник' },
  { to: '/catalog', label: 'Каталог' },
  { to: '/cart', label: 'Корзина' },
]

export function Header() {
  const me = useAuth((s) => s.me)
  const status = useAuth((s) => s.status)
  const signOut = useAuth((s) => s.signOut)

  return (
    <header className="hd">
      <Link to="/" className="lg">
        Smart<b>Chef</b>
      </Link>
      <nav className="nv" aria-label="Основная навигация">
        {SECTIONS.map((s) => (
          <NavLink key={s.to} to={s.to} className={({ isActive }) => (isActive ? 'on' : '')}>
            {s.label}
          </NavLink>
        ))}
        {status === 'authenticated' && me && (
          <>
            <span className="nv-user">{me.email}</span>
            <button type="button" className="bt b2 nav-exit" onClick={() => void signOut()}>
              Выйти
            </button>
          </>
        )}
      </nav>
    </header>
  )
}
