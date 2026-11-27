/**
 * Корзина и оформление — UI-заглушка: позиции из mock-данных,
 * степперы количества и итог работают локально, оформление заказа
 * (реальный POST) появится с бэкендом.
 */

import { useEffect, useState } from 'react'
import { loadCart, type CartItem } from '../mocks'
import { MockNotice } from '../components/MockNotice'

export function CartPage() {
  const [items, setItems] = useState<CartItem[] | null>(null)

  useEffect(() => {
    let cancelled = false
    loadCart().then((list) => {
      if (!cancelled) setItems(list)
    })
    return () => {
      cancelled = true
    }
  }, [])

  const setQty = (id: number, delta: number) => {
    setItems((prev) =>
      (prev ?? []).map((it) =>
        it.id === id ? { ...it, qty: Math.max(1, it.qty + delta) } : it,
      ),
    )
  }

  const total = (items ?? []).reduce((sum, it) => sum + it.price * it.qty, 0)

  return (
    <>
      <h1>Корзина и оформление</h1>
      <p className="sub">Доставим всё, что нужно для выбранных рецептов.</p>
      <MockNotice />

      {items === null && <p className="hn" style={{ marginTop: 20 }}>Загружаем…</p>}

      {items !== null && (
        <div className="cd" style={{ marginTop: 16, maxWidth: 720 }}>
          {items.map((it) => (
            <div key={it.id} className="row">
              <span aria-hidden="true" style={{ fontSize: 26 }}>{it.emoji}</span>
              <label>
                {it.name}
                <span style={{ color: 'var(--c-muted)' }}> · {it.price} ₽ / {it.unit}</span>
              </label>
              <span className="qty">
                <button type="button" onClick={() => setQty(it.id, -1)} disabled={it.qty <= 1} aria-label={`Убрать одну ${it.name}`}>−</button>
                <span>{it.qty}</span>
                <button type="button" onClick={() => setQty(it.id, 1)} aria-label={`Добавить одну ${it.name}`}>+</button>
              </span>
              <span className="price" style={{ minWidth: 90, textAlign: 'right' }}>
                {it.price * it.qty} ₽
              </span>
            </div>
          ))}

          <div className="total">
            <span>Итого</span>
            <span>{total} ₽</span>
          </div>

          <button
            type="button"
            className="bt"
            style={{ marginTop: 20 }}
            disabled
            title="Появится после интеграции с API"
          >
            Оформить заказ
          </button>
        </div>
      )}
    </>
  )
}
