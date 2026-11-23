/**
 * 404 — отдельная страница без хедера: код, пояснение, путь домой.
 */

import { Link } from 'react-router-dom'

export function NotFoundPage() {
  return (
    <div className="pg">
      <div className="nf-wrap">
        <div className="nf-code" aria-hidden="true">404</div>
        <h1>Такой страницы нет</h1>
        <p className="sub">Проверьте адрес или вернитесь на главную.</p>
        <Link to="/" className="bt" style={{ marginTop: 12 }}>
          На главную
        </Link>
      </div>
    </div>
  )
}
