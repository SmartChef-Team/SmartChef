/**
 * Экран авторизации по макету: слева герой-блок, справа карточка.
 * Три состояния карточки: таб Вход / Регистрация / ввод кода.
 */

import { useState } from 'react'
import { Header } from '../components/layout/Header'
import { LoginForm } from '../components/auth/LoginForm'
import { RegisterForm } from '../components/auth/RegisterForm'
import { VerifyCodeCard } from '../components/auth/VerifyCodeCard'

type Mode = 'login' | 'register' | 'verify'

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
            <div className="hn" style={{ color: 'var(--c-green)', marginBottom: 16 }}>
              Почта подтверждена — теперь войдите.
            </div>
          )}

          {mode === 'login' && (
            <LoginForm email={email} onEmailChange={setEmail} />
          )}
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
      </main>
    </div>
  )
}
