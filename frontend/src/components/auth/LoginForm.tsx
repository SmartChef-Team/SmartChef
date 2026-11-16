/**
 * Форма входа: POST /auth/login, при 401 — понятная ошибка,
 * при успехе — токен в стор и редирект в профиль.
 */

import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ApiError } from '../../api/client'
import { useAuth } from '../../store/auth'
import { EMAIL_RE, EmailField } from './EmailField'
import { PasswordField } from './PasswordField'

interface LoginFormProps {
  email: string
  onEmailChange: (email: string) => void
}

export function LoginForm({ email, onEmailChange }: LoginFormProps) {
  const navigate = useNavigate()
  const signIn = useAuth((s) => s.signIn)

  const [password, setPassword] = useState('')
  const [emailError, setEmailError] = useState<string>()
  const [passwordError, setPasswordError] = useState<string>()
  const [formError, setFormError] = useState<string>()
  const [submitting, setSubmitting] = useState(false)

  const submit = async () => {
    setEmailError(undefined)
    setPasswordError(undefined)
    setFormError(undefined)

    if (!EMAIL_RE.test(email)) {
      setEmailError('Введите корректный адрес почты')
      return
    }
    if (!password) {
      setPasswordError('Введите пароль')
      return
    }

    setSubmitting(true)
    try {
      await signIn(email, password)
      navigate('/profile', { replace: true })
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setFormError('Неверная почта или пароль')
      } else if (e instanceof ApiError && e.status === 403) {
        setFormError('Почта не подтверждена — проверьте письмо с кодом')
      } else if (e instanceof ApiError) {
        setFormError(e.message)
      } else {
        setFormError('Что-то пошло не так, попробуйте ещё раз')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      <EmailField value={email} onChange={onEmailChange} error={emailError} disabled={submitting} />
      <PasswordField value={password} onChange={setPassword} disabled={submitting} error={passwordError} />
      {formError && (
        <div className="hn err" style={{ marginBottom: 16 }}>
          {formError}
        </div>
      )}
      <button type="submit" className="bt" style={{ width: '100%' }} disabled={submitting}>
        {submitting ? 'Входим…' : 'Войти'}
      </button>
    </form>
  )
}
