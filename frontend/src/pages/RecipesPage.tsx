import { useEffect, useState } from 'react'
import { MockNotice } from '../components/MockNotice'
import { loadSmartChefRecipes } from '../mocks'
import { useSmartChefStore } from '../store/smartchef'
import type { SmartChefRecipe } from '../types/api'
import { RecipeView } from './smartchef/RecipeView'

export function RecipesPage() {
  const [recipes, setRecipes] = useState<SmartChefRecipe[] | null>(null)
  const [showDetails, setShowDetails] = useState(false)
  const selectedRecipeId = useSmartChefStore((state) => state.selectedRecipeId)
  const setSelectedRecipeId = useSmartChefStore(
    (state) => state.setSelectedRecipeId,
  )

  useEffect(() => {
    let cancelled = false
    loadSmartChefRecipes().then((items) => {
      if (!cancelled) setRecipes(items)
    })
    return () => {
      cancelled = true
    }
  }, [])

  const selectedRecipe = recipes?.find(
    (recipe) => recipe.id === selectedRecipeId,
  )

  if (showDetails && recipes && selectedRecipe) {
    return (
      <>
        <MockNotice />
        <RecipeView
          key={selectedRecipe.id}
          recipe={selectedRecipe}
          recipes={recipes}
          recipeId={selectedRecipe.id}
          onChangeRecipe={setSelectedRecipeId}
          onBack={() => setShowDetails(false)}
        />
      </>
    )
  }

  return (
    <div className="smartchef-app">
      <h1>Рецепты</h1>
      <p className="sub">
        Подборки под ваши предпочтения и содержимое холодильника.
      </p>
      <MockNotice />

      {recipes === null && (
        <p className="hn" style={{ marginTop: 20 }}>
          Загружаем…
        </p>
      )}
      {recipes !== null && recipes.length === 0 && (
        <p className="hn" style={{ marginTop: 20 }}>
          Пока нет доступных рецептов.
        </p>
      )}
      {recipes && recipes.length > 0 && (
        <div className="g g3">
          {recipes.map((recipe) => (
            <article key={recipe.id} className="cd smartchef-recipe-card">
              <div className="rc-emoji" aria-hidden="true">
                {recipe.imageEmoji}
              </div>
              <h3>{recipe.name}</h3>
              <div className="rc-meta">
                <span>⏱ {recipe.total}</span>
                <span>🍽 {recipe.servings} порц.</span>
                <span>{recipe.kcal} ккал / 100 г</span>
              </div>
              <div className="rc-tags">
                <span className="ch">{recipe.category}</span>
              </div>
              <button
                type="button"
                className="bt b2"
                aria-pressed={selectedRecipeId === recipe.id}
                onClick={() => {
                  setSelectedRecipeId(recipe.id)
                  setShowDetails(true)
                }}
              >
                Открыть рецепт
              </button>
            </article>
          ))}
        </div>
      )}
    </div>
  )
}
