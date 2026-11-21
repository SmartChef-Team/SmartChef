/**
 * Профиль по макету: имя, размер семьи (степпер), адрес доставки.
 *
 * Имя и сохранение зависят от бэкенда: поля name в API нет (BACK-1),
 * PATCH /users/:id ещё не добавлен (BACK-2) — интерфейс готов,
 * сохранение включится само, когда эндпоинт появится.
 */

import { useEffect, useState } from 'react'
import { fetchProfile, updateProfile } from '../api/users'
import { ApiError } from '../api/client'
import { useAuth } from '../store/auth'
import { FamilySizeField } from '../components/profile/FamilySizeField'

export function ProfilePage() {
  const me = useAuth((s) => s.me)
  const [name, setName] = useState('')
  const [familySize, setFamilySize] = useState<number>(1)
  const [address, setAddress] = useState('')
  const [initial, setInitial] = useState<{ familySize: number; address: string } | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [saveState, setSaveState] = useState<'idle' | 'saving' | 'saved' | 'error'>('idle')
  const [saveError, setSaveError] = useState<string | null>(null)

  useEffect(() => {
    if (!me) return
    let cancelled = false
    fetchProfile(me.id)
      .then((p) => {
        if (cancelled) return
        const fs = p.family_size ?? 1
        setFamilySize(fs)
        setAddress(p.address)
        setInitial({ familySize: fs, address: p.address })
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setLoadError(e instanceof ApiError ? e.message : 'Не удалось загрузить профиль')
        }
      })
    return () => {
      cancelled = true
    }
  }, [me])

  const dirty = initial !== null && (initial.familySize !== familySize || initial.address !== address)

  const save = async () => {
    if (!me || !dirty) return
    setSaveState('saving')
    setSaveError(null)
    try {
      const updated = await updateProfile(me.id, {
        family_size: familySize,
        address,
      })
      setFamilySize(updated.family_size ?? familySize)
      setAddress(updated.address)
      setInitial({ familySize: updated.family_size ?? familySize, address: updated.address })
      setSaveState('saved')
    } catch (e) {
      setSaveState('error')
      if (e instanceof ApiError && (e.status === 404 || e.status === 405)) {
        setSaveError('Сохранение появится, когда бэкенд добавит PATCH /users/:id')
      } else if (e instanceof ApiError) {
        setSaveError(e.message)
      } else {
        setSaveError('Что-то пошло не так, попробуйте ещё раз')
      }
    }
  }

  if (loadError) {
    return (
      <>
        <h1>Профиль</h1>
        <p className="sub">Эти данные нужны, чтобы рассчитать порции и доставку.</p>
        <div className="cd" style={{ maxWidth: 560 }}>
          <p className="hn err" style={{ margin: 0 }}>{loadError}</p>
        </div>
      </>
    )
  }

  return (
    <>
      <h1>Профиль</h1>
      <p className="sub">Эти данные нужны, чтобы рассчитать порции и доставку.</p>

      <div className="cd" style={{ maxWidth: 560, marginTop: 28 }}>
        <label htmlFor="name">Имя пользователя</label>
        <input
          id="name"
          type="text"
          placeholder="Как к вам обращаться"
          value={name}
          onChange={(e) => {
            setName(e.target.value)
            setSaveState('idle')
          }}
        />
        <div className="hn" style={{ marginTop: -10 }}>
          Имя пока сохраняется только локально — поле name ждём от API
        </div>

        {!initial ? (
          <p className="hn">Загружаем…</p>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault()
              void save()
            }}
          >
            <FamilySizeField
              value={familySize}
              onIncrement={() => {
                setFamilySize((prev) => Math.min(12, prev + 1))
                setSaveState('idle')
              }}
              onDecrement={() => {
                setFamilySize((prev) => Math.max(1, prev - 1))
                setSaveState('idle')
              }}
            />

            <label htmlFor="address">Адрес доставки</label>
            <input
              id="address"
              type="text"
              placeholder="Город, улица, дом"
              value={address}
              onChange={(e) => {
                setAddress(e.target.value)
                setSaveState('idle')
              }}
            />

            <button type="submit" className="bt" disabled={!dirty || saveState === 'saving'}>
              {saveState === 'saving' ? 'Сохраняем…' : 'Сохранить'}
            </button>

            {saveState === 'saved' && (
              <span className="hn" style={{ color: 'var(--c-green)', marginLeft: 12 }}>
                Сохранено
              </span>
            )}
            {saveState === 'error' && saveError && (
              <div className="hn err" style={{ marginTop: 12 }}>{saveError}</div>
            )}
          </form>
        )}
      </div>
    </>
  )
}
