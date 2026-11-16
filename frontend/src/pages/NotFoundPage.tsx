import { Link } from 'react-router-dom'

export function NotFoundPage() {
  return (
    <>
      <h1>Страница не найдена</h1>
      <p className="sub">
        <Link to="/">На главную</Link>
      </p>
    </>
  )
}
