/**
 * Мой холодильник — UI-заглушка: список продуктов из mock-данных,
 * сгруппированный по категориям, со сроком годности.
 */

import { useEffect, useState } from 'react'
import { loadFridge, type FridgeItem } from '../mocks'
import { MockNotice } from '../components/MockNotice'

/** Сколько дней осталось до конца срока (отрицательное — просрочено). */
function daysLeft(iso: string): number {
  const now = new Date()
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const exp = new Date(iso)
  return Math.round((exp.getTime() - today.getTime()) / 86_400_000)
}

export function FridgePage() {
  const [items, setItems] = useState<FridgeItem[] | null>(null)

  useEffect(() => {
    let cancelled = false
    loadFridge().then((list) => {
      if (!cancelled) setItems(list)
    })
    return () => {
      cancelled = true
    }
  }, [])

  const groups = new Map<string, FridgeItem[]>()
  for (const item of items ?? []) {
    const arr = groups.get(item.group) ?? []
    arr.push(item)
    groups.set(item.group, arr)
  }

  return (
    <>
      <h1>Мой холодильник</h1>
      <p className="sub">
        Что уже есть дома — ИИ-повар учтёт это при планировании меню и корзины.
      </p>
      <MockNotice />

      {items === null && <p className="hn" style={{ marginTop: 20 }}>Загружаем…</p>}

      {items !== null && (
        <div className="cd" style={{ marginTop: 16, maxWidth: 720 }}>
          {[...groups.entries()].map(([group, list]) => (
            <section key={group} style={{ marginBottom: 8 }}>
              <h3 style={{ marginBottom: 2 }}>{group}</h3>
              {list.map((item) => {
                const d = daysLeft(item.expires)
                const tone = d < 0 ? 'r' : d <= 2 ? 'r' : ''
                const label =
                  d < 0 ? 'просрочено' : d === 0 ? 'сегодня' : `${d} дн.`
                return (
                  <div key={item.id} className="row">
                    <label>{item.name}</label>
                    <span style={{ color: 'var(--c-muted)' }}>{item.qty}</span>
                    <span className={`ch${tone}`} style={{ margin: 0 }}>
                      {label}
                    </span>
                  </div>
                )
              })}
            </section>
          ))}
          <button type="button" className="bt b2" style={{ marginTop: 8 }} disabled title="Появится после интеграции с API">
            + Добавить продукт
          </button>
        </div>
      )}
    </>
  )
}
