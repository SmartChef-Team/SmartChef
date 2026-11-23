/**
 * Рецепты — UI-заглушка: сетка карточек из mock-данных.
 * Подбор рецептов под предпочтения (AI) — в будущем.
 */

import { useEffect, useState } from 'react'
import { loadRecipes, type Recipe } from '../mocks'
import { MockNotice } from '../components/MockNotice'

export function RecipesPage() {
  const [items, setItems] = useState<Recipe[] | null>(null)

  useEffect(() => {
    let cancelled = false
    loadRecipes().then((list) => {
      if (!cancelled) setItems(list)
    })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <>
      <h1>Рецепты</h1>
      <p className="sub">Подборки под ваши предпочтения и содержимое холодильника.</p>
      <MockNotice />

      {items === null && <p className="hn" style={{ marginTop: 20 }}>Загружаем…</p>}
      {items !== null && (
        <div className="g g3">
          {items.map((r) => (
            <div key={r.id} className="cd">
              <div className="rc-emoji" aria-hidden="true">{r.emoji}</div>
              <h3>{r.title}</h3>
              <div className="rc-meta">
                <span>⏱ {r.minutes} мин</span>
                <span>🍽 {r.servings} порц.</span>
                <span>{r.kcal} ккал</span>
              </div>
              <div className="rc-tags">
                {r.tags.map((t) => (
                  <span key={t} className="ch">{t}</span>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </>
  )
}
