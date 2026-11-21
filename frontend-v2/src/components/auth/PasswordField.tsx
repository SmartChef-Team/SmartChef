/**
 * Поле пароля с кнопкой показа — как в макете («Показать пароль»).
 */

import { useId, useState } from 'react'

interface PasswordFieldProps {
  label?: string
  value: string
  onChange: (value: string) => void
  error?: string
  placeholder?: string
  disabled?: boolean
}

export function PasswordField({
  label = 'Пароль',
  value,
  onChange,
  error,
  placeholder,
  disabled = false,
}: PasswordFieldProps) {
  const [visible, setVisible] = useState(false)
  const id = useId()

  return (
    <>
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        type={visible ? 'text' : 'password'}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
        autoComplete="current-password"
      />
      {error && <div className="hn err">{error}</div>}
      <div className="hn">
        <button
          type="button"
          className="bt b2"
          style={{ minHeight: 40, padding: '0 14px', fontSize: 14, borderRadius: 20 }}
          onClick={() => setVisible((v) => !v)}
        >
          {visible ? 'Скрыть пароль' : 'Показать пароль'}
        </button>
      </div>
    </>
  )
}
