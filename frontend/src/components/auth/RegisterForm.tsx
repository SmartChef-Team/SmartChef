/**
 * Форма регистрации: POST /auth/register. После успеха карточка
 * переключается на ввод кода подтверждения.
 *
 * Пароль — минимум 6 символов (ограничение API, binding:"min=6").
 */

import { useState } from 'react'
import { register } from '../../api/auth'
import { ApiError } from '../../api/client'
import { EMAIL_RE, EmailField } from './EmailField'
import { PasswordField } from './PasswordField'

interface RegisterFormProps {
  email: string
  onEmailChange: (email: string) => void
  /** Вызывается после успешной регистрации — перейти к вводу кода. */
  onRegistered: (emailWarning: string | null) => void
}

export function RegisterForm({ email, onEmailChange, onRegistered }: RegisterFormProps) {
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
    if (password.length < 6) {
      setPasswordError('Пароль — минимум 6 символов')
      return
    }

    setSubmitting(true)
    try {
      await register(email, password)
      onRegistered(null)
    } catch (e) {
      if (e instanceof ApiError && e.status === 503) {
        // Пользователь создан, но письмо не ушло (сервис не настроен) —
        // всё равно даём пройти к вводу кода с предупреждением.
        onRegistered('Письмо с кодом не удалось отправить — почтовый сервис пока не настроен')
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
        {submitting ? 'Создаём аккаунт…' : 'Зарегистрироваться'}
      </button>
    </form>
  )
}
