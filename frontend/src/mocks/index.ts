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

/* ── Рецепты ─────────────────────────────────────────────── */

export interface Recipe {
  id: number
  title: string
  emoji: string
  /** минуты */
  minutes: number
  servings: number
  kcal: number
  tags: string[]
}

const recipes: Recipe[] = [
  { id: 1, title: 'Паста с курицей и шпинатом', emoji: '🍝', minutes: 25, servings: 4, kcal: 520, tags: ['ужин', '30 минут'] },
  { id: 2, title: 'Гречневая каша с грибами', emoji: '🥘', minutes: 30, servings: 3, kcal: 410, tags: ['обед', 'вегетарианское'] },
  { id: 3, title: 'Омлет с томатами и зеленью', emoji: '🍳', minutes: 10, servings: 2, kcal: 290, tags: ['завтрак', 'быстро'] },
  { id: 4, title: 'Запечённый лосось с брокколи', emoji: '🐟', minutes: 35, servings: 4, kcal: 460, tags: ['ужин', 'духовка'] },
  { id: 5, title: 'Творожная запеканка', emoji: '🧁', minutes: 45, servings: 6, kcal: 330, tags: ['десерт', 'духовка'] },
  { id: 6, title: 'Салат с фасолью и авокадо', emoji: '🥗', minutes: 15, servings: 2, kcal: 350, tags: ['обед', 'вегетарианское'] },
]

export function loadRecipes(): Promise<Recipe[]> {
  if (USE_MOCKS) return delay(recipes)
  // Здесь будет GET /api/v1/recipes, когда бэкенд будет готов
  return Promise.resolve([])
}

/* ── Холодильник (инвентарь) ─────────────────────────────── */

export interface FridgeItem {
  id: number
  name: string
  qty: string
  /** до какой даты годен (ISO) */
  expires: string
  group: string
}

const fridgeItems: FridgeItem[] = [
  { id: 1, name: 'Куриное филе', qty: '800 г', expires: '2026-11-23', group: 'Мясо и рыба' },
  { id: 2, name: 'Лосось (стейк)', qty: '2 шт', expires: '2026-11-22', group: 'Мясо и рыба' },
  { id: 3, name: 'Молоко 2,5%', qty: '1 л', expires: '2026-11-28', group: 'Молочное' },
  { id: 4, name: 'Творог 5%', qty: '400 г', expires: '2026-11-24', group: 'Молочное' },
  { id: 5, name: 'Яйца', qty: '10 шт', expires: '2026-12-05', group: 'Молочное' },
  { id: 6, name: 'Брокколи', qty: '500 г', expires: '2026-11-25', group: 'Овощи' },
  { id: 7, name: 'Томаты', qty: '600 г', expires: '2026-11-24', group: 'Овощи' },
  { id: 8, name: 'Шпинат', qty: '200 г', expires: '2026-11-22', group: 'Овощи' },
]

export function loadFridge(): Promise<FridgeItem[]> {
  if (USE_MOCKS) return delay(fridgeItems)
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
