package service

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"smartchef/internal/domain"
)

var ErrInvalidShoppingCalculation = errors.New(
	"invalid shopping calculation data",
)

// ShoppingListLine — результат расчёта
// по одному ингредиенту.
type ShoppingListLine struct {
	IngredientID int64 `json:"ingredient_id"`

	Name string `json:"name"`
	Unit string `json:"unit"`

	RequiredQuantity  float64 `json:"required_quantity"`
	AvailableQuantity float64 `json:"available_quantity"`
	ToBuyQuantity     float64 `json:"to_buy_quantity"`
}

type ShoppingListService struct{}

func NewShoppingListService() *ShoppingListService {
	return &ShoppingListService{}
}

// Calculate рассчитывает недостающие продукты
// для уже выбранных блюд.
//
// menuItems — блюда сохранённого меню.
// recipes — полные рецепты с ингредиентами.
// inventory — продукты пользователя.
// now — момент проверки сроков годности.
//
// Метод не изменяет холодильник и не записывает
// данные в PostgreSQL.
func (s *ShoppingListService) Calculate(
	menuItems []domain.MenuItem,
	recipes map[int64]domain.Recipe,
	inventory []IngredientStock,
	now time.Time,
) ([]ShoppingListLine, error) {

	if len(menuItems) == 0 || now.IsZero() {
		return nil, ErrInvalidShoppingCalculation
	}

	// Общее необходимое количество
	// каждого ингредиента.
	totals := make(map[int64]*ShoppingListLine)

	// ==========================================
	// 1. Собираем продукты из всех рецептов
	// ==========================================

	for _, item := range menuItems {
		recipe, exists := recipes[item.RecipeID]

		if item.RecipeID <= 0 ||
			item.Servings <= 0 ||
			!exists ||
			recipe.ID != item.RecipeID ||
			recipe.BasePortions <= 0 ||
			len(recipe.Ingredients) == 0 {

			return nil, fmt.Errorf(
				"%w: incomplete menu item or recipe %d",
				ErrInvalidShoppingCalculation,
				item.RecipeID,
			)
		}

		for _, ingredient := range recipe.Ingredients {
			name := strings.TrimSpace(ingredient.Name)
			unit := strings.TrimSpace(ingredient.Unit)

			if ingredient.IngredientID <= 0 ||
				name == "" ||
				unit == "" ||
				!shoppingValidQuantity(ingredient.Quantity) {

				return nil, fmt.Errorf(
					"%w: recipe %d has invalid ingredient",
					ErrInvalidShoppingCalculation,
					recipe.ID,
				)
			}

			// ==================================
			// 2. Масштабируем количество
			// под нужное число порций
			// ==================================

			required := ingredient.Quantity *
				float64(item.Servings) /
				float64(recipe.BasePortions)

			if !shoppingValidQuantity(required) {
				return nil, fmt.Errorf(
					"%w: invalid scaled quantity for ingredient %d",
					ErrInvalidShoppingCalculation,
					ingredient.IngredientID,
				)
			}

			// ==================================
			// 3. Объединяем одинаковые продукты
			// ==================================

			line := totals[ingredient.IngredientID]

			if line == nil {
				line = &ShoppingListLine{
					IngredientID: ingredient.IngredientID,
					Name:         name,
					Unit:         unit,
				}

				totals[ingredient.IngredientID] = line

			} else if line.Unit != unit {
				return nil, fmt.Errorf(
					"%w: ingredient %d uses different recipe units",
					ErrInvalidShoppingCalculation,
					ingredient.IngredientID,
				)
			}

			line.RequiredQuantity += required

			if !shoppingValidQuantity(line.RequiredQuantity) {
				return nil, fmt.Errorf(
					"%w: ingredient %d total is invalid",
					ErrInvalidShoppingCalculation,
					ingredient.IngredientID,
				)
			}
		}
	}

	// ==========================================
	// 4. Учитываем холодильник пользователя
	// ==========================================

	for _, item := range inventory {
		line := totals[item.IngredientID]

		// Продукт не требуется для меню
		// либо срок его годности уже истёк.
		if line == nil ||
			(item.ExpirationDate != nil &&
				item.ExpirationDate.Before(now)) {
			continue
		}

		// Нельзя складывать несовместимые
		// единицы измерения.
		if !shoppingValidQuantity(item.Quantity) ||
			strings.TrimSpace(item.Unit) != line.Unit {

			return nil, fmt.Errorf(
				"%w: invalid stock or unit for ingredient %d",
				ErrInvalidShoppingCalculation,
				item.IngredientID,
			)
		}

		// Несколько партий одного продукта
		// суммируются.
		line.AvailableQuantity += item.Quantity

		if !shoppingValidQuantity(line.AvailableQuantity) {
			return nil, fmt.Errorf(
				"%w: ingredient %d stock total is invalid",
				ErrInvalidShoppingCalculation,
				item.IngredientID,
			)
		}
	}

	// ==========================================
	// 5. Рассчитываем недостающее количество
	// ==========================================

	result := make(
		[]ShoppingListLine,
		0,
		len(totals),
	)

	for _, line := range totals {
		missing := math.Max(
			0,
			line.RequiredQuantity-line.AvailableQuantity,
		)

		// В схеме рецептов используются количества
		// с точностью до трёх знаков.
		line.RequiredQuantity = shoppingRound3(
			line.RequiredQuantity,
		)

		line.AvailableQuantity = shoppingRound3(
			line.AvailableQuantity,
		)

		line.ToBuyQuantity = shoppingRound3(missing)

		result = append(result, *line)
	}

	// Стабильный порядок результатов.
	sort.Slice(result, func(i, j int) bool {
		return result[i].IngredientID <
			result[j].IngredientID
	})

	return result, nil
}

func shoppingValidQuantity(v float64) bool {
	return v > 0 &&
		!math.IsNaN(v) &&
		!math.IsInf(v, 0)
}

func shoppingRound3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
