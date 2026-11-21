/**
 * Ввод кода подтверждения из письма: 6 ячеек, автопереход,
 * отправка при заполнении, повторная отправка с кулдауном 60 сек.
 *
 * Экрана нет в дизайн-макете — стилизован под карточку макета.
 */

import { useEffect, useRef, useState } from 'react'
import { resendVerification, verifyEmail } from '../../api/auth'
import { ApiError } from '../../api/client'

const CODE_LEN = 6
const RESEND_COOLDOWN_SEC = 60

interface VerifyCodeCardProps {
  email: string
  /** Предупреждение, если письмо могло не уйти (сервис не настроен). */
  emailWarning: string | null
  /** Успешная проверка — вернуться на таб «Вход». */
  onVerified: () => void
  /** «Я ошибся почтой» — вернуться к регистрации. */
  onBack: () => void
}

export function VerifyCodeCard({ email, emailWarning, onVerified, onBack }: VerifyCodeCardProps) {
  const [digits, setDigits] = useState<string[]>(Array(CODE_LEN).fill(''))
  const [error, setError] = useState<string>()
  const [notice, setNotice] = useState<string>()
  const [submitting, setSubmitting] = useState(false)
  const [cooldown, setCooldown] = useState(0)
  const inputsRef = useRef<(HTMLInputElement | null)[]>([])

  useEffect(() => {
    inputsRef.current[0]?.focus()
  }, [])

  useEffect(() => {
    if (cooldown <= 0) return
    const t = setInterval(() => setCooldown((c) => c - 1), 1000)
    return () => clearInterval(t)
  }, [cooldown])

  const submitCode = async (code: string) => {
    setSubmitting(true)
    setError(undefined)
    try {
      await verifyEmail(email, code)
      onVerified()
    } catch (e) {
      if (e instanceof ApiError) {
        setError(e.message)
      } else {
        setError('Что-то пошло не так, попробуйте ещё раз')
      }
      setDigits(Array(CODE_LEN).fill(''))
      inputsRef.current[0]?.focus()
    } finally {
      setSubmitting(false)
    }
  }

  const setDigit = (index: number, raw: string) => {
    const clean = raw.replace(/\D/g, '')
    setError(undefined)

    // Вставка всего кода сразу (paste)
    if (clean.length > 1) {
      const next = Array(CODE_LEN).fill('')
      for (let i = 0; i < CODE_LEN; i++) next[i] = clean[i] ?? ''
      setDigits(next)
      if (next.every((d) => d !== '') && !submitting) void submitCode(next.join(''))
      inputsRef.current[Math.min(clean.length, CODE_LEN - 1)]?.focus()
      return
    }

    const next = [...digits]
    next[index] = clean
    setDigits(next)

    if (clean && index < CODE_LEN - 1) {
      inputsRef.current[index + 1]?.focus()
    }
    if (next.every((d) => d !== '') && !submitting) void submitCode(next.join(''))
  }

  const onKeyDown = (index: number, key: string) => {
    if (key === 'Backspace' && !digits[index] && index > 0) {
      inputsRef.current[index - 1]?.focus()
    }
  }

  const resend = async () => {
    setError(undefined)
    setNotice(undefined)
    try {
      const res = await resendVerification(email)
      setNotice(
        /unavailable/i.test(res.message)
          ? 'Почтовый сервис пока не настроен — письмо не уйдёт'
          : 'Новый код отправлен на почту',
      )
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Не удалось отправить код')
    } finally {
      setCooldown(RESEND_COOLDOWN_SEC)
    }
  }

  return (
    <>
      <p className="sub" style={{ marginBottom: 20 }}>
        Мы отправили код из 6 цифр на <b>{email}</b>. Введите его, чтобы
        подтвердить почту.
      </p>

      {emailWarning && (
        <div className="hn err" style={{ margin: '0 0 16px' }}>
          {emailWarning}
        </div>
      )}

      <div style={{ display: 'flex', gap: 8, marginBottom: 20 }}>
        {digits.map((d, i) => (
          <input
            key={i}
            ref={(el) => {
              inputsRef.current[i] = el
            }}
            type="text"
            inputMode="numeric"
            autoComplete="one-time-code"
            maxLength={CODE_LEN}
            value={d}
            onChange={(e) => setDigit(i, e.target.value)}
            onKeyDown={(e) => onKeyDown(i, e.key)}
            disabled={submitting}
            style={{
              width: 48,
              textAlign: 'center',
              fontSize: 22,
              fontWeight: 600,
            }}
          />
        ))}
      </div>

      {error && (
        <div className="hn err" style={{ marginBottom: 16 }}>
          {error}
        </div>
      )}
      {notice && (
        <div className="hn" style={{ marginBottom: 16 }}>
          {notice}
        </div>
      )}

      <button
        type="button"
        className="bt"
        style={{ width: '100%' }}
        disabled={submitting || digits.some((d) => !d)}
        onClick={() => void submitCode(digits.join(''))}
      >
        {submitting ? 'Проверяем…' : 'Подтвердить'}
      </button>

      <button
        type="button"
        className="bt b2"
        style={{ width: '100%', marginTop: 12 }}
        disabled={cooldown > 0}
        onClick={() => void resend()}
      >
        {cooldown > 0 ? `Отправить ещё раз через ${cooldown} с` : 'Отправить код ещё раз'}
      </button>

      <button
        type="button"
        className="link-btn"
        style={{ width: '100%', marginTop: 16 }}
        onClick={onBack}
      >
        Ошиблись почтой? Вернуться к регистрации
      </button>
    </>
  )
}
