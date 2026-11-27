import { useState, type FormEvent } from 'react'
import {
  smartChefFridgeCategories,
  smartChefQuickItems,
} from '../../mocks'
import type { SmartChefFridgeItem } from '../../types/api'

interface FridgeViewProps {
  fridge: SmartChefFridgeItem[]
  onAddProduct: (name: string, qty?: string) => void
  onRemoveProduct: (id: number) => void
}

function getCategoryIcon(category: string): string {
  switch (category) {
    case 'Овощи':
      return '🥬'
    case 'Молочка и яйца':
      return '🥛'
    case 'Мясо и рыба':
      return '🍗'
    case 'Фрукты':
      return '🍎'
    default:
      return '📦'
  }
}

export function FridgeView({
  fridge,
  onAddProduct,
  onRemoveProduct,
}: FridgeViewProps) {
  const [filter, setFilter] = useState('Все')
  const [newName, setNewName] = useState('')
  const [newQty, setNewQty] = useState('')

  const filtered =
    filter === 'Все'
      ? fridge
      : fridge.filter((item) => item.category === filter)

  const submitProduct = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    onAddProduct(newName, newQty)
    setNewName('')
    setNewQty('')
  }

  return (
    <div className="smartchef-app">
      <div className="smartchef-fridge">
        <div className="fridge-head">
        <div>
          <span className="eyebrow">SMARTCHEF</span>
          <h1>Мой холодильник</h1>
          <p>Что есть дома: рецепты подбираются из этих продуктов.</p>
        </div>
        <div className="fridge-count">
          <strong>{fridge.length}</strong>
          <span>продуктов</span>
        </div>
        </div>

        <section className="cd smartchef-card add-card">
        <h2>Добавить продукт</h2>
        <form onSubmit={submitProduct}>
          <input
            type="text"
            aria-label="Название продукта"
            placeholder="Название продукта"
            value={newName}
            onChange={(event) => setNewName(event.target.value)}
          />
          <input
            type="text"
            aria-label="Количество"
            placeholder="Количество (например, 2 шт.)"
            value={newQty}
            onChange={(event) => setNewQty(event.target.value)}
          />
          <button type="submit" className="bt">
            ＋ Добавить
          </button>
        </form>
        </section>

        <div className="filter-row" aria-label="Фильтр по категории">
        {smartChefFridgeCategories.map((category) => (
          <button
            type="button"
            key={category}
            className={`ch${filter === category ? ' on' : ''}`}
            aria-pressed={filter === category}
            onClick={() => setFilter(category)}
          >
            {category}
          </button>
        ))}
        </div>

        <section className="fridge-grid">
        <article className="cd smartchef-card fridge-items">
          <div className="card-title">
            <h2>Продукты в холодильнике</h2>
            <span className="smartchef-muted">{filtered.length}</span>
          </div>
          {filtered.length === 0 ? (
            <div className="empty">В этой категории пока нет продуктов.</div>
          ) : (
            filtered.map((item) => (
              <div className="fridge-item" key={item.id}>
                <div className="food-icon" aria-hidden="true">
                  {getCategoryIcon(item.category)}
                </div>
                <div className="food-name">
                  <strong>{item.name}</strong>
                  <small>{item.category}</small>
                </div>
                <span className="smartchef-qty">{item.qty}</span>
                <button
                  type="button"
                  className="remove"
                  title={`Удалить ${item.name}`}
                  aria-label={`Удалить ${item.name}`}
                  onClick={() => onRemoveProduct(item.id)}
                >
                  ×
                </button>
              </div>
            ))
          )}
        </article>

        <article className="cd smartchef-card quick-add">
          <h2>Быстро добавить</h2>
          <p className="smartchef-muted">
            Нажмите на продукт, чтобы добавить его в холодильник.
          </p>
          {Object.entries(smartChefQuickItems).map(([category, products]) => (
            <div className="quick-category" key={category}>
              <h3>{category}</h3>
              <div className="quick-chips">
                {products.map((name) => {
                  const existing = fridge.find(
                    (item) =>
                      item.name.toLowerCase() === name.toLowerCase(),
                  )

                  return (
                    <button
                      type="button"
                      className={`ch${existing ? ' on' : ''}`}
                      key={name}
                      aria-pressed={Boolean(existing)}
                      onClick={() =>
                        existing
                          ? onRemoveProduct(existing.id)
                          : onAddProduct(name)
                      }
                    >
                      {existing ? '✓ ' : '+ '}
                      {name}
                    </button>
                  )
                })}
              </div>
            </div>
          ))}
        </article>
        </section>
      </div>
    </div>
  )
}
