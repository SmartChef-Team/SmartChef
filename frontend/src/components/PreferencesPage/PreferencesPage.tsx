import { useEffect, useMemo, useState } from 'react'
import { IconCheck, IconSearch, IconX } from '@tabler/icons-react'
import { fetchCategories, fetchIngredients, type Ingredient, type IngredientCategory } from '../../api/ingredients'
import { ApiError } from '../../api/client'
import { addRestriction, fetchRestrictions, type RestrictionType, type UserRestriction } from '../../api/users'
import { useAuth } from '../../store/auth'
import styles from './PreferencesPage.module.css'

const restrictionOptions: { value: RestrictionType; shortLabel: string }[] = [
  { value: 'allergy', shortLabel: 'Аллергии' },
  { value: 'dislike', shortLabel: 'Не ем' },
  { value: 'diet', shortLabel: 'Диета' },
]

function normalize(value: string) {
  return value.trim().toLocaleLowerCase('ru')
}

function categoryEmoji(name: string) {
  const value = name.toLocaleLowerCase('ru')
  if (value.includes('овощ') || value.includes('зел')) return '🥬'
  if (value.includes('фрукт') || value.includes('ягод')) return '🍎'
  if (value.includes('молоч')) return '🥛'
  if (value.includes('мяс')) return '🥩'
  if (value.includes('рыб') || value.includes('морепродукт')) return '🐟'
  if (value.includes('круп') || value.includes('зерн')) return '🌾'
  return '🥗'
}

export function PreferencesPage() {
  const me = useAuth((state) => state.me)
  const [categories, setCategories] = useState<IngredientCategory[]>([])
  const [ingredients, setIngredients] = useState<Ingredient[]>([])
  const [restrictions, setRestrictions] = useState<UserRestriction[]>([])
  const [selectedByType, setSelectedByType] = useState<Record<RestrictionType, number[]>>({ allergy: [], diet: [], dislike: [] })
  const [restrictionType, setRestrictionType] = useState<RestrictionType>('dislike')
  const [categoryId, setCategoryId] = useState<number | 'all'>('all')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    if (!me) return
    let cancelled = false
    Promise.all([fetchCategories(), fetchIngredients(), fetchRestrictions(me.id)])
      .then(([loadedCategories, loadedIngredients, loadedRestrictions]) => {
        if (cancelled) return
        setCategories(loadedCategories ?? [])
        setIngredients(loadedIngredients ?? [])
        setRestrictions(loadedRestrictions ?? [])
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof ApiError ? e.message : 'Не удалось загрузить каталог и предпочтения')
      })
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [me])

  const visibleIngredients = useMemo(() => ingredients.filter((ingredient) =>
    (categoryId === 'all' || ingredient.category_id === categoryId) &&
    ingredient.name.toLocaleLowerCase('ru').includes(query.toLocaleLowerCase('ru'))), [ingredients, categoryId, query])

  const savedValues = useMemo(() => new Set(restrictions
    .filter((restriction) => restriction.type === restrictionType)
    .map((restriction) => normalize(restriction.value))), [restrictions, restrictionType])

  const selectedIds = selectedByType[restrictionType]

  function toggleIngredient(id: number) {
    setSelectedByType((current) => {
      const selected = current[restrictionType]
      return {
        ...current,
        [restrictionType]: selected.includes(id) ? selected.filter((item) => item !== id) : [...selected, id],
      }
    })
    setMessage('')
  }

  async function saveSelection() {
    if (!me) return
    const toSave = ingredients.filter((ingredient) => selectedIds.includes(ingredient.id) && !savedValues.has(normalize(ingredient.name)))
    if (toSave.length === 0) {
      setMessage('Новые ограничения не выбраны')
      return
    }
    setSaving(true)
    setError('')
    setMessage('')
    let savedCount = 0
    try {
      for (const ingredient of toSave) {
        const created = await addRestriction(me.id, restrictionType, ingredient.name)
        setRestrictions((current) => [...current, created])
        setSelectedByType((current) => ({
          ...current,
          [restrictionType]: current[restrictionType].filter((id) => id !== ingredient.id),
        }))
        savedCount += 1
      }
      setMessage(`Сохранено: ${savedCount}`)
    } catch (e: unknown) {
      setError(e instanceof ApiError ? e.message : `Сохранено ${savedCount} из ${toSave.length}. Остальные можно отправить повторно.`)
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className={styles.page}>
      <div className={styles.eyebrow}>ВАШ ПРОФИЛЬ ПИТАНИЯ</div>
      <h1 className={styles.title}>Ваши предпочтения</h1>
      <p className={styles.lead}>Выберите продукты и укажите ограничение. Бэкенд сохраняет аллергии, диету и продукты, которые вы не едите.</p>

      <div className={styles.summary}>
        <span className={styles.heart}>✓</span>
        <span>Сейчас API сохраняет ограничения по продуктам. Любимые продукты пока не поддерживаются.</span>
      </div>

      <div className={styles.toolbar}>
        <div className={styles.categories} aria-label="Тип ограничения">
          {restrictionOptions.map((option) => (
            <button key={option.value} className={restrictionType === option.value ? styles.categoryActive : styles.category}
              onClick={() => { setRestrictionType(option.value); setMessage(''); setError('') }}>
              {option.shortLabel}
            </button>
          ))}
        </div>
        <div className={styles.categories} aria-label="Категория продуктов">
          <button className={categoryId === 'all' ? styles.categoryActive : styles.category} onClick={() => setCategoryId('all')}>Все продукты</button>
          {categories.map((category) => (
            <button key={category.id} className={categoryId === category.id ? styles.categoryActive : styles.category}
              onClick={() => setCategoryId(category.id)}>{category.name}</button>
          ))}
        </div>
        <label className={styles.search}><IconSearch size={18} /><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Найти продукт" /></label>
      </div>

      {loading ? <div className={styles.empty}>Загружаем каталог продуктов…</div> : error && ingredients.length === 0 ? (
        <div className={styles.empty}>{error}</div>
      ) : (
        <div className={styles.grid}>
          {visibleIngredients.map((ingredient) => {
            const saved = savedValues.has(normalize(ingredient.name))
            const selected = selectedIds.includes(ingredient.id)
            const categoryName = categories.find((category) => category.id === ingredient.category_id)?.name ?? ''
            return (
              <button type="button" key={ingredient.id} disabled={saved || saving}
                aria-pressed={saved || selected} className={`${styles.product} ${saved ? styles.productLiked : ''} ${selected ? styles.productDisliked : ''}`}
                onClick={() => toggleIngredient(ingredient.id)}>
                <span className={styles.productEmoji}>{categoryEmoji(categoryName)}</span>
                <span className={styles.productName}>{ingredient.name}</span>
                {saved ? <span className={styles.actions}><IconCheck size={17} /> Сохранено</span>
                  : selected ? <span className={styles.actions}><IconCheck size={17} /> Выбрано</span>
                    : <span className={styles.actions}><IconX size={17} /></span>}
              </button>
            )
          })}
          {!visibleIngredients.length && <div className={styles.empty}>Продукты не найдены.</div>}
        </div>
      )}

      <div className={styles.bottom}>
        <div className={styles.count}>{selectedIds.length > 0 ? `Выбрано: ${selectedIds.length}` : 'Отметьте продукты для сохранения'}</div>
        <div className={styles.saveArea}>
          {error && ingredients.length > 0 && <span className={styles.error}>{error}</span>}
          {message && <span className={styles.success}><IconCheck size={16} />{message}</span>}
          <button className={styles.save} disabled={saving || loading || selectedIds.length === 0} onClick={() => void saveSelection()}>
            {saving ? 'Сохраняем…' : 'Сохранить выбор'}
          </button>
        </div>
      </div>
    </section>
  )
}
