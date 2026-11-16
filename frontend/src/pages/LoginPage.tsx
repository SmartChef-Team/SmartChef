/**
 * Экран авторизации по макету: слева герой-блок, справа карточка
 * с табами Вход / Регистрация. Логика форм — следующий шаг.
 */

import { useState } from 'react'
import { Header } from '../components/layout/Header'

export function LoginPage() {
  const [tab, setTab] = useState<'login' | 'register'>('login')

  return (
    <div className="pg">
      <Header />
      <main
        className="mn"
        style={{
          display: 'flex',
          gap: 56,
          alignItems: 'center',
          flexWrap: 'wrap',
          minHeight: 560,
        }}
      >
        <div style={{ flex: 1, minWidth: 300 }}>
          <h1 style={{ fontSize: 48 }}>
            Ужин не сорвётся из-за пустого холодильника
          </h1>
          <p className="sub" style={{ fontSize: 18 }}>
            ИИ-повар планирует меню, собирает корзину и вовремя заказывает
            продукты.
          </p>
        </div>
        <div className="cd" style={{ flex: 1, minWidth: 320, maxWidth: 440 }}>
          <div className="tb">
            <button
              type="button"
              className={tab === 'login' ? 'on' : ''}
              onClick={() => setTab('login')}
            >
              Вход
            </button>
            <button
              type="button"
              className={tab === 'register' ? 'on' : ''}
              onClick={() => setTab('register')}
            >
              Регистрация
            </button>
          </div>

          <label htmlFor="email">Электронная почта</label>
          <input
            id="email"
            type="email"
            placeholder="name@example.com"
            disabled
          />
          <label htmlFor="password">Пароль</label>
          <input id="password" type="password" disabled />
          <button type="button" className="bt" style={{ width: '100%' }} disabled>
            {tab === 'login' ? 'Войти' : 'Зарегистрироваться'}
          </button>
          <p className="hn" style={{ marginTop: 12, marginBottom: 0 }}>
            Формы подключим к API на следующем шаге.
          </p>
        </div>
      </main>
    </div>
  )
}
