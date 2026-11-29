import { useEffect, useMemo, useState } from 'react'
import type {
  SmartChefRecipe,
  SmartChefTimerState,
} from '../../types/api'

interface RecipeViewProps {
  recipe: SmartChefRecipe
  recipes: SmartChefRecipe[]
  recipeId: string
  onChangeRecipe: (id: string) => void
  onBack: () => void
}

export function RecipeView({
  recipe,
  recipes,
  recipeId,
  onChangeRecipe,
  onBack,
}: RecipeViewProps) {
  const [nutritionMode, setNutritionMode] = useState<'100' | 'portion'>('100')
  const [doneSteps, setDoneSteps] = useState<number[]>([])
  const [timers, setTimers] = useState<Record<number, SmartChefTimerState>>({})
  const [ingredientAvailability, setIngredientAvailability] = useState(() =>
    recipe.ingredients.map((item) => item.have),
  )

  useEffect(() => {
    const intervalId = window.setInterval(() => {
      setTimers((previous) => {
        const next = { ...previous }
        Object.keys(next).forEach((key) => {
          const index = Number(key)
          const timer = next[index]
          if (!timer?.running) return

          next[index] =
            timer.remaining > 0
              ? { ...timer, remaining: timer.remaining - 1 }
              : { ...timer, running: false }
        })
        return next
      })
    }, 1000)

    return () => window.clearInterval(intervalId)
  }, [])

  const nutrition = useMemo(() => {
    const factor =
      nutritionMode === 'portion' ? recipe.servingWeight / 100 : 1
    return {
      kcal: Math.round(recipe.kcal * factor),
      protein: (recipe.protein * factor).toFixed(1),
      fat: (recipe.fat * factor).toFixed(1),
      carbs: (recipe.carbs * factor).toFixed(1),
    }
  }, [recipe, nutritionMode])

  const toggleStep = (index: number) => {
    setDoneSteps((previous) =>
      previous.includes(index)
        ? previous.filter((step) => step !== index)
        : [...previous, index],
    )
  }

  const toggleTimer = (index: number, minutes: number) => {
    setTimers((previous) => {
      const current = previous[index] ?? {
        remaining: minutes * 60,
        running: false,
      }
      return {
        ...previous,
        [index]: { ...current, running: !current.running },
      }
    })
  }

  const resetTimer = (index: number, minutes: number) => {
    setTimers((previous) => ({
      ...previous,
      [index]: { remaining: minutes * 60, running: false },
    }))
  }

  const formatTime = (seconds: number) =>
    `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`

  return (
    <div className="smartchef-app">
      <div className="smartchef-recipe">
        <button type="button" className="link-btn" onClick={onBack}>
          ← К списку рецептов
        </button>
        <div className="recipe-head">
        <div>
          <span className="eyebrow">ВАШ РЕЦЕПТ</span>
          <h1>{recipe.name}</h1>
          <div className="meta">
            <span>◷ {recipe.total}</span>
            <span>♧ {recipe.servings} порции</span>
            <span>♨ {recipe.category}</span>
          </div>
        </div>
        <div className="recipe-chooser">
          <label htmlFor="recipe-select">Демо: выбор рецепта</label>
          <select
            id="recipe-select"
            value={recipeId}
            onChange={(event) => onChangeRecipe(event.target.value)}
          >
            {Object.values(recipes).map((option) => (
              <option key={option.id} value={option.id}>
                {option.name}
              </option>
            ))}
          </select>
          <small>
            В финальном проекте этот рецепт будет передаваться с предыдущего
            шага.
          </small>
        </div>
        </div>

        <div className="recipe-layout">
        <section className="left-column">
          <article className="cd smartchef-card ingredients-card">
            <div className="card-title">
              <h2>Ингредиенты</h2>
              <span className="smartchef-muted">На {recipe.servings} порции</span>
            </div>
            <div className="ingredients-list">
              {recipe.ingredients.map((item, index) => (
                <div className="ingredient" key={`${item.name}-${index}`}>
                  <div>
                    <strong>{item.name}</strong>
                    <small>{item.qty}</small>
                  </div>
                  <button
                    type="button"
                    className={`ch${ingredientAvailability[index] ? ' on' : ' r'}`}
                    aria-label={`${item.name}: ${ingredientAvailability[index] ? 'есть' : 'нужно докупить'}`}
                    aria-pressed={ingredientAvailability[index]}
                    onClick={() =>
                      setIngredientAvailability((previous) =>
                        previous.map((isAvailable, itemIndex) =>
                          itemIndex === index ? !isAvailable : isAvailable,
                        ),
                      )
                    }
                  >
                    {ingredientAvailability[index]
                      ? '✓ Есть'
                      : '＋ Нужно докупить'}
                  </button>
                </div>
              ))}
            </div>
            <button
              type="button"
              className="bt b2 smartchef-full"
              onClick={() =>
                window.alert(
                  'Список недостающих продуктов подготовлен. Подключение корзины будет добавлено позже.',
                )
              }
            >
              ＋ Добавить недостающее в корзину
            </button>
          </article>

          <article className="cd smartchef-card nutrition-card">
            <div className="card-title">
              <h2>КБЖУ</h2>
              <div className="switch">
                <button
                  type="button"
                  className={nutritionMode === '100' ? 'selected' : ''}
                  aria-pressed={nutritionMode === '100'}
                  onClick={() => setNutritionMode('100')}
                >
                  На 100 г
                </button>
                <button
                  type="button"
                  className={nutritionMode === 'portion' ? 'selected' : ''}
                  aria-pressed={nutritionMode === 'portion'}
                  onClick={() => setNutritionMode('portion')}
                >
                  На порцию
                </button>
              </div>
            </div>
            <div className="nutrition-main">
              <div className="calorie">
                <strong>{nutrition.kcal}</strong>
                <span>ккал</span>
              </div>
              <div className="macros">
                <div>
                  <b>{nutrition.protein} г</b>
                  <span>Белки</span>
                </div>
                <div>
                  <b>{nutrition.fat} г</b>
                  <span>Жиры</span>
                </div>
                <div>
                  <b>{nutrition.carbs} г</b>
                  <span>Углеводы</span>
                </div>
              </div>
            </div>
            <div className="macro-bars">
              <div>
                <span>Белки</span>
                <div className="bar"><i style={{ width: '35%' }} /></div>
              </div>
              <div>
                <span>Жиры</span>
                <div className="bar"><i style={{ width: '28%' }} /></div>
              </div>
              <div>
                <span>Углеводы</span>
                <div className="bar"><i style={{ width: '37%' }} /></div>
              </div>
            </div>
            <small className="footnote">
              {nutritionMode === '100'
                ? 'Значения на 100 г готового блюда.'
                : `Расчёт на ориентировочную порцию ${recipe.servingWeight} г.`}{' '}
              Пищевая ценность указана ориентировочно и зависит от продуктов и
              способа приготовления.
            </small>
          </article>
        </section>

        <section className="cd smartchef-card steps-card">
          <div className="card-title">
            <h2>Приготовление</h2>
            <span className="smartchef-muted">
              {doneSteps.length} из {recipe.steps.length} выполнено
            </span>
          </div>
          <div className="steps">
            {recipe.steps.map((step, index) => {
              const timer = timers[index] ?? {
                remaining: step.timer * 60,
                running: false,
              }
              const isDone = doneSteps.includes(index)

              return (
                <div
                  className={`step ${isDone ? 'step-done' : ''}`}
                  key={`${recipe.id}-${index}`}
                >
                  <button
                    type="button"
                    className="step-number"
                    aria-label={`${isDone ? 'Отменить выполнение' : 'Отметить выполненным'}: ${step.title}`}
                    aria-pressed={isDone}
                    onClick={() => toggleStep(index)}
                  >
                    {isDone ? '✓' : index + 1}
                  </button>
                  <div className="step-content">
                    <div className="step-title-row">
                      <h3>{step.title}</h3>
                      <button
                        type="button"
                        className="check-step"
                        aria-pressed={isDone}
                        onClick={() => toggleStep(index)}
                      >
                        {isDone ? 'Отменить' : 'Отметить'}
                      </button>
                    </div>
                    <p>{step.desc}</p>
                    {step.timer > 0 && (
                      <div className="timer">
                        <div className="timer-display">
                          ⏱ <strong>{formatTime(timer.remaining)}</strong>
                        </div>
                        <div className="timer-controls">
                          <button
                            type="button"
                            onClick={() => toggleTimer(index, step.timer)}
                          >
                            {timer.running ? 'Пауза' : 'Старт'}
                          </button>
                          <button
                            type="button"
                            onClick={() => resetTimer(index, step.timer)}
                          >
                            Сброс
                          </button>
                        </div>
                        <small>Таймер этого этапа · {step.timer} мин</small>
                      </div>
                    )}
                  </div>
                </div>
              )
            })}
          </div>
          <div className="steps-footer">
            <button
              type="button"
              className="bt b2"
              onClick={() => setDoneSteps([])}
            >
              Сбросить этапы
            </button>
            <button
              type="button"
              className="bt"
              onClick={() =>
                setDoneSteps(recipe.steps.map((_, index) => index))
              }
            >
              Готово ✓
            </button>
          </div>
        </section>
        </div>
      </div>
    </div>
  )
}
