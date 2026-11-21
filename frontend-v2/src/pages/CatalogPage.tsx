/**
 * Каталог магазина — UI-заглушка: сетка товаров из mock-данных.
 * Кнопка «В корзину» меняет состояние только локально (UI-only).
 */

import { useEffect, useState } from 'react'
import { loadCatalog, type CatalogProduct } from '../mocks'
import { MockNotice } from '../components/MockNotice'

export function CatalogPage() {
  const [items, setItems] = useState<CatalogProduct[] | null>(null)
  const [added, setAdded] = useState<Set<number>>(new Set())

  useEffect(() => {
    let cancelled = false
    loadCatalog().then((list) => {
      if (!cancelled) setItems(list)
    })
    return () => {
      cancelled = true
    }
  }, [])

  const toggle = (id: number) => {
    setAdded((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <>
      <h1>Каталог магазина</h1>
      <p className="sub">Продукты для ваших рецептов с доставкой из магазина.</p>
      <MockNotice />

      {items === null && <p className="hn" style={{ marginTop: 20 }}>Загружаем…</p>}
      {items !== null && (
        <div className="g g4">
          {items.map((p) => (
            <div key={p.id} className="cd">
              <div className="rc-emoji" aria-hidden="true">{p.emoji}</div>
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 12,
                }}
              >
                <h3>{p.name}</h3>
                <span className="price">
                  {p.price} ₽<span style={{ color: 'var(--c-muted)', fontWeight: 400 }}> / {p.unit}</span>
                </span>
              </div>
              <button
                type="button"
                className={added.has(p.id) ? 'bt b2' : 'bt'}
                style={{ marginTop: 10, width: '100%' }}
                onClick={() => toggle(p.id)}
              >
                {added.has(p.id) ? '✓ В корзине' : 'В корзину'}
              </button>
            </div>
          ))}
        </div>
      )}
    </>
  )
}
