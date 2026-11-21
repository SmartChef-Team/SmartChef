/**
 * Каркас внутренней страницы: хедер + контент роута.
 */

import { Outlet } from 'react-router-dom'
import { Header } from './Header'

export function AppLayout() {
  return (
    <div className="pg">
      <Header />
      <main className="mn">
        <Outlet />
      </main>
    </div>
  )
}
