/**
 * Предпочтения: три группы ограничений из API
 * (allergy / diet / dislike). Группы «Любимые» из макета в API нет —
 * покажем «Диету», как только бэкенд добавит тип favorite — переименуем.
 */

import { useEffect, useState } from 'react'
import {
  addRestriction,
  fetchRestrictions,
  type RestrictionType,
  type UserRestriction,
} from '../api/users'
import { ApiError } from '../api/client'
import { useAuth } from '../store/auth'
import { RestrictionCard } from '../components/preferences/RestrictionCard'

export function PreferencesPage() {
  const me = useAuth((s) => s.me)
  const [items, setItems] = useState<UserRestriction[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [addingType, setAddingType] = useState<RestrictionType | null>(null)

  useEffect(() => {
    if (!me) return
    let cancelled = false
    fetchRestrictions(me.id)
      .then((list) => {
        // Go отдаёт null для пустого списка (nil slice) — приводим к []
        if (!cancelled) setItems(list ?? [])
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setLoadError(e instanceof ApiError ? e.message : 'Не удалось загрузить ограничения')
        }
      })
    return () => {
      cancelled = true
    }
  }, [me])

  const add = async (type: RestrictionType, value: string) => {
    if (!me) return
    setAddingType(type)
    try {
      const created = await addRestriction(me.id, type, value)
      setItems((prev) => [...(prev ?? []), created])
    } finally {
      setAddingType(null)
    }
  }

  const byType = (t: string) => (items ?? []).filter((r) => r.type === t)

  return (
    <>
      <h1>Предпочтения</h1>
      <p className="sub">
        Отметьте продукты, которые вы не едите или которые вызывают аллергию, —
        ИИ-повар не будет добавлять их в рецепты.
      </p>

      {loadError && (
        <div className="cd" style={{ maxWidth: 560 }}>
          <p className="hn err" style={{ margin: 0 }}>{loadError}</p>
        </div>
      )}
      {!loadError && items === null && <p className="hn">Загружаем…</p>}

      {items !== null && (
        <div className="g g3">
          <RestrictionCard
            title="Аллергии"
            tone="red"
            items={byType('allergy')}
            adding={addingType === 'allergy'}
            onAdd={(v) => add('allergy', v)}
          />
          <RestrictionCard
            title="Не ем"
            tone="red"
            items={byType('dislike')}
            adding={addingType === 'dislike'}
            onAdd={(v) => add('dislike', v)}
          />
          <RestrictionCard
            title="Диета"
            tone="green"
            items={byType('diet')}
            adding={addingType === 'diet'}
            onAdd={(v) => add('diet', v)}
          />
        </div>
      )}
    </>
  )
}
