/**
 * Экран входа по новому макету: зелёная герой-секция с овощами-стикерами,
 * сверху наезжает белая карточка с pill-табами, ниже — три преимущества.
 * Состояния карточки: таб Вход / Регистрация / ввод кода.
 */

import { useState } from 'react'
import { LoginForm } from '../components/auth/LoginForm'
import { RegisterForm } from '../components/auth/RegisterForm'
import { HeroStickers } from '../components/auth/HeroStickers'
import { VerifyCodeCard } from '../components/auth/VerifyCodeCard'
import { Link } from 'react-router-dom'

type Mode = 'login' | 'register' | 'verify'

const FEATURES = [
  {
    title: 'Планирует меню',
    text: 'Подбирает блюда под ваши вкусы и технику на кухне.',
    icon: (
      <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01" />
      </svg>
    ),
  },
  {
    title: 'Собирает корзину',
    text: 'Добавляет недостающие продукты из выбранных рецептов.',
    icon: (
      <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M4 9h16l-1.5 10a2 2 0 0 1-2 1.7H7.5a2 2 0 0 1-2-1.7L4 9zM8 9l3-5M16 9l-3-5" />
      </svg>
    ),
  },
  {
    title: 'Вовремя заказывает',
    text: 'Оформляет доставку из магазина, который вы выбрали.',
    icon: (
      <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="9" />
        <path d="M12 7v5l3 2" />
      </svg>
    ),
  },
]

export function LoginPage() {
  const [mode, setMode] = useState<Mode>('login')
  const [email, setEmail] = useState('')
  const [emailWarning, setEmailWarning] = useState<string | null>(null)
  const [verifiedNote, setVerifiedNote] = useState(false)

  const switchTab = (next: Mode) => {
    setMode(next)
    setVerifiedNote(false)
    setEmailWarning(null)
  }

  return (
    <div className="pg">
      <section className="hero">
        <HeroStickers />
        <Link to="/" className="lg">
          Smart<b>Chef</b>
        </Link>
        <div style={{ maxWidth: 980, margin: '64px auto 0', textAlign: 'center' }}>
          <h1>Ужин не сорвётся из-за пустого холодильника</h1>
          <p
            className="sub"
            style={{
              marginTop: 20,
              fontSize: 20,
              maxWidth: 640,
              marginLeft: 'auto',
              marginRight: 'auto',
              textWrap: 'pretty',
            }}
          >
            ИИ-повар планирует меню, собирает корзину и вовремя заказывает продукты.
          </p>
        </div>
      </section>

      <section style={{ position: 'relative', zIndex: 2, maxWidth: 480, margin: '-96px auto 0', padding: '0 20px' }}>
        <div className="auth-card">
          {mode !== 'verify' && (
            <div className="tb">
              <button
                type="button"
                className={mode === 'login' ? 'on' : ''}
                onClick={() => switchTab('login')}
              >
                Вход
              </button>
              <button
                type="button"
                className={mode === 'register' ? 'on' : ''}
                onClick={() => switchTab('register')}
              >
                Регистрация
              </button>
            </div>
          )}

          {verifiedNote && (
            <div className="hn" style={{ color: 'var(--c-green-hover)', fontWeight: 600, marginBottom: 16 }}>
              Почта подтверждена — теперь войдите.
            </div>
          )}

          {mode === 'login' && <LoginForm email={email} onEmailChange={setEmail} />}
          {mode === 'register' && (
            <RegisterForm
              email={email}
              onEmailChange={setEmail}
              onRegistered={(warning) => {
                setEmailWarning(warning)
                setMode('verify')
              }}
            />
          )}
          {mode === 'verify' && (
            <VerifyCodeCard
              email={email}
              emailWarning={emailWarning}
              onVerified={() => {
                setMode('login')
                setVerifiedNote(true)
              }}
              onBack={() => switchTab('register')}
            />
          )}
        </div>
      </section>

      <section style={{ maxWidth: 1000, margin: '0 auto', padding: '56px 48px 72px', width: '100%' }}>
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(min(260px, 100%), 1fr))',
            gap: 28,
          }}
        >
          {FEATURES.map((f) => (
            <div key={f.title} style={{ display: 'flex', gap: 16, alignItems: 'flex-start' }}>
              <div className="ic">{f.icon}</div>
              <div>
                <h3>{f.title}</h3>
                <p style={{ marginTop: 4, color: 'var(--c-muted)' }}>{f.text}</p>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}
