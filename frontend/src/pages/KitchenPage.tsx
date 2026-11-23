/**
 * Настройки кухни — UI-заглушка: чипы-переключатели техники
 * из mock-данных, выбор хранится локально до появления API.
 */

import { useEffect, useState } from 'react'
import { loadAppliances, type Appliance } from '../mocks'
import { MockNotice } from '../components/MockNotice'

export function KitchenPage() {
  const [items, setItems] = useState<Appliance[] | null>(null)
  const [selected, setSelected] = useState<Set<number>>(new Set([1, 2, 5]))

  useEffect(() => {
    let cancelled = false
    loadAppliances().then((list) => {
      if (!cancelled) setItems(list)
    })
    return () => {
      cancelled = true
    }
  }, [])

  const toggle = (id: number) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <>
      <h1>Настройки кухни</h1>
      <p className="sub">
        Отметьте технику, которая у вас есть, — ИИ-повар подберёт рецепты
        под ваши возможности.
      </p>
      <MockNotice />

      {items === null && <p className="hn" style={{ marginTop: 20 }}>Загружаем…</p>}

      {items !== null && (
        <div className="cd" style={{ marginTop: 28, maxWidth: 720 }}>
          {items.map((a) => (
            <button
              key={a.id}
              type="button"
              className={`ch${selected.has(a.id) ? ' on' : ''}`}
              aria-pressed={selected.has(a.id)}
              onClick={() => toggle(a.id)}
            >
              {a.emoji} {a.name}
            </button>
          ))}
        </div>
      )}
    </>
  )
}
