/**
 * Карточка одной группы ограничений: заголовок, чипы значений
 * и строка добавления нового. Удаления в API нет (BACK-5).
 */

import { useId, useState } from 'react'
import type { UserRestriction } from '../../api/users'

interface RestrictionCardProps {
  title: string
  /** 'red' — для «не ем» и аллергий, 'green' — для нейтральных. */
  tone?: 'green' | 'red'
  items: UserRestriction[]
  adding: boolean
  onAdd: (value: string) => Promise<void>
}

export function RestrictionCard({
  title,
  tone = 'red',
  items,
  adding,
  onAdd,
}: RestrictionCardProps) {
  const inputId = useId()
  const [value, setValue] = useState('')
  const [error, setError] = useState<string>()

  const submit = async () => {
    const v = value.trim()
    if (!v) {
      setError('Введите значение')
      return
    }
    setError(undefined)
    try {
      await onAdd(v)
      setValue('')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Не удалось добавить')
    }
  }

  return (
    <div className="cd">
      <h3 style={{ marginTop: 0 }}>{title}</h3>

      {items.length === 0 && <p className="hn" style={{ margin: 0 }}>Пока пусто</p>}
      {items.map((r) => (
        <span key={r.id} className={`ch${tone === 'red' ? ' r' : ''}`}>
          {r.value}
        </span>
      ))}

      <form
        style={{ display: 'flex', gap: 8, marginTop: 12, flexWrap: 'wrap' }}
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        <input
          id={inputId}
          type="text"
          placeholder="Добавить значение"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          disabled={adding}
          style={{ flex: 1, minWidth: 140, margin: 0 }}
        />
        <button type="submit" className="bt b2" style={{ minHeight: 48 }} disabled={adding}>
          Добавить
        </button>
      </form>
      {error && <div className="hn err" style={{ marginTop: 8 }}>{error}</div>}
    </div>
  )
}
