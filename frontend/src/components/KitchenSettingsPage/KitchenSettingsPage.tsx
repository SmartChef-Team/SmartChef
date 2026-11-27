import { useState } from 'react'
import { IconCheck } from '@tabler/icons-react'
import styles from './KitchenSettingsPage.module.css'

const appliances = [
  { id: 'oven', name: 'Духовой шкаф', description: 'Запекание и выпечка', emoji: '♨️' },
  { id: 'microwave', name: 'Микроволновка', description: 'Быстрый разогрев', emoji: '📡' },
  { id: 'blender', name: 'Блендер', description: 'Смузи, супы и соусы', emoji: '🥤' },
  { id: 'multicooker', name: 'Мультиварка', description: 'Готовка без лишних хлопот', emoji: '🍲' },
  { id: 'air_fryer', name: 'Аэрогриль', description: 'Хрустящие блюда с минимумом масла', emoji: '🍟' },
  { id: 'grill', name: 'Гриль', description: 'Блюда с аппетитной корочкой', emoji: '🥓' },
  { id: 'food_processor', name: 'Кухонный комбайн', description: 'Нарезка и подготовка продуктов', emoji: '⚙️' },
  { id: 'coffee_machine', name: 'Кофемашина', description: 'Кофе дома', emoji: '☕' },
]

export function KitchenSettingsPage() {
  const [available, setAvailable] = useState<string[]>([])
  function toggle(id: string) {
    setAvailable((current) => current.includes(id) ? current.filter((item) => item !== id) : [...current, id])
  }

  return (
    <section className={styles.page}>
      <div className={styles.eyebrow}>ВАШ ПРОФИЛЬ ПИТАНИЯ</div>
      <h1 className={styles.title}>Настройки кухни</h1>
      <p className={styles.lead}>Выберите технику, которая есть у вас дома. Мы подберём рецепты под ваши возможности.</p>
      <div className={styles.note}>
        <span className={styles.bulb}>✦</span>
        <span>Список техники пока хранится только на этой странице: в текущем API нет поля или метода для его загрузки и сохранения.</span>
      </div>
      <h2 className={styles.sectionTitle}>Какая техника у вас есть?</h2>
      <div className={styles.grid}>
        {appliances.map((appliance) => (
          <button type="button" key={appliance.id} aria-pressed={available.includes(appliance.id)}
            onClick={() => toggle(appliance.id)} className={`${styles.appliance} ${available.includes(appliance.id) ? styles.selected : ''}`}>
            <span className={styles.emoji}>{appliance.emoji}</span>
            <span className={styles.applianceText}><strong>{appliance.name}</strong><small>{appliance.description}</small></span>
            <span className={styles.check}>{available.includes(appliance.id) && <IconCheck size={15} />}</span>
          </button>
        ))}
      </div>
      <div className={styles.bottom}>
        <span className={styles.count}>{available.length ? `Выбрано: ${available.length}` : 'Можно выбрать несколько вариантов'}</span>
        <button className={styles.save} type="button" disabled title="Для сохранения нужен endpoint бэкенда">
          Сохранение пока недоступно
        </button>
      </div>
    </section>
  )
}
