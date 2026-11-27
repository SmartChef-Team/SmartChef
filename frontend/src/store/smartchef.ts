import { create } from 'zustand'
import { getSmartChefCategory } from '../mocks'
import type { SmartChefFridgeItem } from '../types/api'

interface SmartChefState {
  selectedRecipeId: string
  fridge: SmartChefFridgeItem[]
  fridgeLoaded: boolean
  setSelectedRecipeId: (id: string) => void
  initializeFridge: (items: SmartChefFridgeItem[]) => void
  addFridgeProduct: (name: string, qty?: string) => void
  removeFridgeProduct: (id: number) => void
}

function isFridgeItem(value: unknown): value is SmartChefFridgeItem {
  if (typeof value !== 'object' || value === null) return false

  const item = value as Record<string, unknown>
  return (
    typeof item.id === 'number' &&
    typeof item.name === 'string' &&
    typeof item.qty === 'string' &&
    typeof item.category === 'string'
  )
}

function readSavedFridge(): SmartChefFridgeItem[] | null {
  if (typeof window === 'undefined') return null
  const saved = window.localStorage.getItem('smartchef_fridge')
  if (!saved) return null

  try {
    const parsed: unknown = JSON.parse(saved)
    return Array.isArray(parsed) && parsed.every(isFridgeItem)
      ? parsed
      : null
  } catch (error) {
    if (error instanceof SyntaxError) return null
    throw error
  }
}

function readSavedRecipeId(): string {
  if (typeof window === 'undefined') return 'chicken'
  return window.localStorage.getItem('smartchef_recipe') ?? 'chicken'
}

function saveFridge(items: SmartChefFridgeItem[]): void {
  if (typeof window !== 'undefined') {
    window.localStorage.setItem('smartchef_fridge', JSON.stringify(items))
  }
}

export const useSmartChefStore = create<SmartChefState>((set) => {
  const savedFridge = readSavedFridge()

  return {
    selectedRecipeId: readSavedRecipeId(),
    fridge: savedFridge ?? [],
    fridgeLoaded: savedFridge !== null,

    setSelectedRecipeId: (id) => {
      if (typeof window !== 'undefined') {
        window.localStorage.setItem('smartchef_recipe', id)
      }
      set({ selectedRecipeId: id })
    },

    initializeFridge: (items) => {
      saveFridge(items)
      set({ fridge: items, fridgeLoaded: true })
    },

    addFridgeProduct: (name, qty = '1 шт.') => {
      const cleanName = name.trim()
      if (!cleanName) return

      set((state) => {
        const existing = state.fridge.find(
          (item) => item.name.toLowerCase() === cleanName.toLowerCase(),
        )
        const fridge = existing
          ? state.fridge.map((item) =>
              item.id === existing.id
                ? { ...item, qty: qty || item.qty }
                : item,
            )
          : [
              ...state.fridge,
              {
                id: Date.now(),
                name: cleanName,
                qty: qty || '1 шт.',
                category: getSmartChefCategory(cleanName),
              },
            ]

        saveFridge(fridge)
        return { fridge, fridgeLoaded: true }
      })
    },

    removeFridgeProduct: (id) => {
      set((state) => {
        const fridge = state.fridge.filter((item) => item.id !== id)
        saveFridge(fridge)
        return { fridge, fridgeLoaded: true }
      })
    },
  }
})
