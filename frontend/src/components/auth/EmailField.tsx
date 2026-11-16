/**
 * Поле email с подсказкой формата (текст ошибки — из макета).
 */

import { useId } from 'react'

export const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

interface EmailFieldProps {
  value: string
  onChange: (value: string) => void
  error?: string
  disabled?: boolean
}

export function EmailField({
  value,
  onChange,
  error,
  disabled = false,
}: EmailFieldProps) {
  const id = useId()

  return (
    <>
      <label htmlFor={id}>Электронная почта</label>
      <input
        id={id}
        type="email"
        placeholder="name@example.com"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
        autoComplete="email"
      />
      {error && <div className="hn err">{error}</div>}
    </>
  )
}
