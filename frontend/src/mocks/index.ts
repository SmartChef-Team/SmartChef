import type {
  SmartChefFridgeItem,
  SmartChefRecipe,
} from '../types/api'

/**
 * Mock-данные для разделов, у которых ещё нет интеграции с бэкендом
 * (Рецепты, Холодильник, Каталог, Корзина, Кухня).
 *
 * Условие переключения: USE_MOCKS = true — страницы рисуют демо-данные.
 * Когда у раздела появляется эндпоинт, в его загрузчике ниже добавляем
 * реальный вызов apiFetch и меняем условие на false (или удаляем ветку).
 *
 * Загрузчики асинхронные и с искусственной задержкой — чтобы страницы
 * сразу были написаны под реальный UX (загрузка → данные), и подмена
 * мока на API не требовала переписывания страницы.
 */

export const USE_MOCKS = true

const MOCK_DELAY_MS = 350

function delay<T>(data: T, ms = MOCK_DELAY_MS): Promise<T> {
  return new Promise((resolve) => setTimeout(() => resolve(data), ms))
}

/* ── SmartChef: рецепты и холодильник ────────────────────── */

const smartChefRecipes: SmartChefRecipe[] = [
  {
    id: 'chicken',
    name: 'Курица с овощами гриль',
    category: 'Гриль',
    total: '40 мин',
    servings: 4,
    imageEmoji: '🍗',
    kcal: 168,
    protein: 20.4,
    fat: 6.8,
    carbs: 5.2,
    servingWeight: 350,
    ingredients: [
      { name: 'Куриное филе', qty: '1 кг', have: true },
      { name: 'Помидоры', qty: '400 г', have: true },
      { name: 'Кабачок', qty: '500 г', have: false },
      { name: 'Оливковое масло', qty: '40 мл', have: true },
      { name: 'Специи для гриля', qty: 'по вкусу', have: false },
    ],
    steps: [
      {
        title: 'Подготовьте продукты',
        desc: 'Нарежьте овощи крупными кусочками. Куриное филе подготовьте для гриля.',
        timer: 0,
      },
      {
        title: 'Замаринуйте курицу',
        desc: 'Смешайте курицу с оливковым маслом и специями. Оставьте мариноваться.',
        timer: 10,
      },
      {
        title: 'Приготовьте на гриле',
        desc: 'Выложите курицу и овощи на гриль. Готовьте курицу по 6–7 минут с каждой стороны, овощи до мягкости.',
        timer: 7,
      },
      {
        title: 'Подавайте',
        desc: 'Разложите курицу и овощи по тарелкам. При необходимости добавьте свежую зелень.',
        timer: 0,
      },
    ],
  },
  {
    id: 'pasta',
    name: 'Паста с томатами и сыром',
    category: 'Итальянская кухня',
    total: '25 мин',
    servings: 2,
    imageEmoji: '🍝',
    kcal: 205,
    protein: 8.5,
    fat: 7.2,
    carbs: 28.6,
    servingWeight: 280,
    ingredients: [
      { name: 'Паста', qty: '200 г', have: true },
      { name: 'Помидоры', qty: '250 г', have: true },
      { name: 'Сыр', qty: '100 г', have: true },
      { name: 'Оливковое масло', qty: '15 мл', have: true },
      { name: 'Зелень', qty: '1 пучок', have: true },
    ],
    steps: [
      {
        title: 'Подготовьте ингредиенты',
        desc: 'Нарежьте томаты, натрите сыр и подготовьте зелень.',
        timer: 0,
      },
      {
        title: 'Отварите пасту',
        desc: 'Отварите пасту в подсоленной воде до состояния al dente.',
        timer: 10,
      },
      {
        title: 'Приготовьте соус',
        desc: 'Обжарьте томаты на оливковом масле, добавьте пасту и перемешайте.',
        timer: 5,
      },
      {
        title: 'Добавьте сыр и подавайте',
        desc: 'Добавьте сыр и зелень, перемешайте и подавайте горячей.',
        timer: 0,
      },
    ],
  },
]

export const defaultSmartChefFridge: SmartChefFridgeItem[] = [
  { id: 1, name: 'Помидоры', qty: '6 шт.', category: 'Овощи' },
  { id: 2, name: 'Куриное филе', qty: '1 кг', category: 'Мясо и рыба' },
  { id: 3, name: 'Сыр', qty: '200 г', category: 'Молочка и яйца' },
  { id: 4, name: 'Паста', qty: '500 г', category: 'Другое' },
  { id: 5, name: 'Зелень', qty: '1 пучок', category: 'Овощи' },
]

export const smartChefFridgeCategories = [
  'Все',
  'Молочка и яйца',
  'Мясо и рыба',
  'Овощи',
  'Фрукты',
  'Другое',
]

export const smartChefQuickItems: Record<string, string[]> = {
  'Молочка и яйца': ['Молоко', 'Сыр', 'Яйца', 'Йогурт', 'Сливочное масло'],
  'Мясо и рыба': ['Куриное филе', 'Говядина', 'Рыба', 'Фарш'],
  Овощи: ['Помидоры', 'Огурцы', 'Кабачок', 'Картофель', 'Морковь', 'Зелень'],
  Фрукты: ['Яблоки', 'Бананы', 'Лимон', 'Апельсины'],
  Другое: ['Паста', 'Рис', 'Оливковое масло', 'Специи'],
}

export function getSmartChefCategory(name: string): string {
  const normalized = name.toLowerCase()
  if (
    ['молоко', 'сыр', 'яйца', 'йогурт', 'сливочное масло'].some((item) =>
      normalized.includes(item),
    )
  ) {
    return 'Молочка и яйца'
  }
  if (['курица', 'говядина', 'рыба', 'фарш'].some((item) => normalized.includes(item))) {
    return 'Мясо и рыба'
  }
  if (
    ['помидор', 'огурец', 'кабачок', 'картофель', 'морковь', 'зелень'].some(
      (item) => normalized.includes(item),
    )
  ) {
    return 'Овощи'
  }
  if (['яблок', 'банан', 'лимон', 'апельсин'].some((item) => normalized.includes(item))) {
    return 'Фрукты'
  }
  return 'Другое'
}

export function loadSmartChefRecipes(): Promise<SmartChefRecipe[]> {
  if (USE_MOCKS) return delay(smartChefRecipes)
  // Здесь будет GET /api/v1/recipes, когда бэкенд будет готов
  return Promise.resolve([])
}

export function loadSmartChefFridge(): Promise<SmartChefFridgeItem[]> {
  if (USE_MOCKS) return delay(defaultSmartChefFridge)
  // Здесь будет GET /api/v1/inventory, когда бэкенд будет готов
  return Promise.resolve([])
}

/* ── Каталог магазина ────────────────────────────────────── */

export interface CatalogProduct {
  id: number
  name: string
  emoji: string
  /** цена в рублях */
  price: number
  unit: string
}

const catalogProducts: CatalogProduct[] = [
  { id: 1, name: 'Куриное филе', emoji: '🍗', price: 320, unit: 'кг' },
  { id: 2, name: 'Лосось (стейк)', emoji: '🐟', price: 890, unit: 'кг' },
  { id: 3, name: 'Молоко 2,5%', emoji: '🥛', price: 89, unit: 'л' },
  { id: 4, name: 'Яйца С1', emoji: '🥚', price: 119, unit: '10 шт' },
  { id: 5, name: 'Брокколи', emoji: '🥦', price: 210, unit: 'кг' },
  { id: 6, name: 'Томаты черри', emoji: '🍅', price: 260, unit: 'кг' },
  { id: 7, name: 'Авокадо', emoji: '🥑', price: 149, unit: 'шт' },
  { id: 8, name: 'Гречка', emoji: '🌾', price: 98, unit: 'кг' },
]

export function loadCatalog(): Promise<CatalogProduct[]> {
  if (USE_MOCKS) return delay(catalogProducts)
  // Здесь будет GET /api/v1/catalog, когда бэкенд будет готов
  return Promise.resolve([])
}

/* ── Корзина ─────────────────────────────────────────────── */

export interface CartItem {
  id: number
  name: string
  emoji: string
  qty: number
  /** цена за единицу, руб */
  price: number
  unit: string
}

const cartItems: CartItem[] = [
  { id: 1, name: 'Куриное филе', emoji: '🍗', qty: 2, price: 320, unit: 'кг' },
  { id: 2, name: 'Брокколи', emoji: '🥦', qty: 1, price: 210, unit: 'кг' },
  { id: 3, name: 'Молоко 2,5%', emoji: '🥛', qty: 3, price: 89, unit: 'л' },
]

export function loadCart(): Promise<CartItem[]> {
  if (USE_MOCKS) return delay(cartItems)
  // Здесь будет GET /api/v1/cart, когда бэкенд будет готов
  return Promise.resolve([])
}

/* ── Настройки кухни (техника) ───────────────────────────── */

export interface Appliance {
  id: number
  name: string
  emoji: string
}

const appliances: Appliance[] = [
  { id: 1, name: 'Плита', emoji: '🔥' },
  { id: 2, name: 'Духовка', emoji: '🌡️' },
  { id: 3, name: 'Микроволновка', emoji: '📻' },
  { id: 4, name: 'Мультиварка', emoji: '🍚' },
  { id: 5, name: 'Блендер', emoji: '🥤' },
  { id: 6, name: 'Миксер', emoji: '🎂' },
  { id: 7, name: 'Аэрогриль', emoji: '🍟' },
  { id: 8, name: 'Кофемашина', emoji: '☕' },
]

export function loadAppliances(): Promise<Appliance[]> {
  if (USE_MOCKS) return delay(appliances)
  // Здесь будет GET /api/v1/users/:id/kitchen, когда бэкенд будет готов
  return Promise.resolve([])
}
