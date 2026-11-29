import { useEffect, useState } from 'react'
import { MockNotice } from '../components/MockNotice'
import { loadCart, type CartItem } from '../mocks'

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
    setItems((previous) =>
      (previous ?? []).map((item) =>
        item.id === id
          ? { ...item, qty: Math.max(1, item.qty + delta) }
          : item,
      ),
    )
  }

  const total = (items ?? []).reduce(
    (sum, item) => sum + item.price * item.qty,
    0,
  )

  return (
    <>
      <h1>Корзина и оформление</h1>
      <p className="sub">Доставим всё, что нужно для выбранных рецептов.</p>
      <MockNotice />

      {items === null && (
        <p className="hn" style={{ marginTop: 20 }}>
          Загружаем…
        </p>
      )}

      {items !== null && (
        <div className="cd" style={{ marginTop: 16, maxWidth: 720 }}>
          {items.map((item) => (
            <div key={item.id} className="row">
              <span aria-hidden="true" style={{ fontSize: 26 }}>
                {item.emoji}
              </span>
              <label>
                {item.name}
                <span style={{ color: 'var(--c-muted)' }}>
                  {' '}
                  · {item.price} ₽ / {item.unit}
                </span>
              </label>
              <span className="qty">
                <button
                  type="button"
                  onClick={() => setQty(item.id, -1)}
                  disabled={item.qty <= 1}
                  aria-label={`Убрать одну ${item.name}`}
                >
                  −
                </button>
                <span>{item.qty}</span>
                <button
                  type="button"
                  onClick={() => setQty(item.id, 1)}
                  aria-label={`Добавить одну ${item.name}`}
                >
                  +
                </button>
              </span>
              <span
                className="price"
                style={{ minWidth: 90, textAlign: 'right' }}
              >
                {item.price * item.qty} ₽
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
