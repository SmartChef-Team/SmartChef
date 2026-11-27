/**
 * Плашка на страницах-заглушках: данные показаны демо (mock),
 * реальная функциональность ждёт бэкенд.
 */

interface MockNoticeProps {
  text?: string
}

export function MockNotice({ text = 'Демо-данные — раздел ждёт интеграции с API' }: MockNoticeProps) {
  return <div className="mock-note">🧪 {text}</div>
}
