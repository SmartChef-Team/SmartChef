/**
 * Заглушка будущего раздела (Рецепты, Холодильник и т.д.).
 */

interface ComingSoonPageProps {
  title: string
}

export function ComingSoonPage({ title }: ComingSoonPageProps) {
  return (
    <>
      <h1>{title}</h1>
      <p className="sub">Раздел в разработке — экран есть в дизайн-макете.</p>
    </>
  )
}
