/**
 * Заглушка профиля: читает данные с API (демострирует, что клиент
 * и защита роутов работают). Форма редактирования — следующий эпик.
 */

import { useEffect, useState } from 'react'
import { fetchProfile } from '../api/users'
import { ApiError } from '../api/client'
import { useAuth } from '../store/auth'
import type { UserProfile } from '../types/api'

export function ProfilePage() {
  const me = useAuth((s) => s.me)
  const [profile, setProfile] = useState<UserProfile | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!me) return
    let cancelled = false
    fetchProfile(me.id)
      .then((p) => {
        if (!cancelled) setProfile(p)
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setError(e instanceof ApiError ? e.message : 'Не удалось загрузить профиль')
        }
      })
    return () => {
      cancelled = true
    }
  }, [me])

  return (
    <>
      <h1>Профиль</h1>
      <p className="sub">Эти данные нужны, чтобы рассчитать порции и доставку.</p>

      <div className="cd" style={{ maxWidth: 520 }}>
        {error && <p className="hn err">{error}</p>}
        {!error && !profile && <p className="hn">Загружаем…</p>}
        {profile && (
          <>
            <div className="row">
              <label>Электронная почта</label>
              <span>{profile.email}</span>
            </div>
            <div className="row">
              <label>Почта подтверждена</label>
              <span>{profile.email_verified_at ? 'да' : 'нет'}</span>
            </div>
            <div className="row">
              <label>Размер семьи</label>
              <span>{profile.family_size ?? '—'}</span>
            </div>
            <div className="row" style={{ borderBottom: 0 }}>
              <label>Адрес доставки</label>
              <span>{profile.address || '—'}</span>
            </div>
          </>
        )}
      </div>
    </>
  )
}
