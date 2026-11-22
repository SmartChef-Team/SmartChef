import { apiFetch } from './client'

export interface IngredientCategory {
  id: number
  name: string
}

export interface Ingredient {
  id: number
  name: string
  category_id: number
  base_unit: string
  calories_per_100g: number
  protein_per_100g: number
  fat_per_100g: number
  carbs_per_100g: number
}

export function fetchCategories(): Promise<IngredientCategory[]> {
  return apiFetch<IngredientCategory[]>('/categories')
}

/** Загружает весь каталог страницами: API ограничивает limit значением 100. */
export async function fetchIngredients(): Promise<Ingredient[]> {
  const pageSize = 100
  const result: Ingredient[] = []
  let offset = 0

  while (true) {
    const page = await apiFetch<Ingredient[]>(`/ingredients?limit=${pageSize}&offset=${offset}`)
    const items = page ?? []
    result.push(...items)
    if (items.length < pageSize) return result
    offset += pageSize
  }
}
