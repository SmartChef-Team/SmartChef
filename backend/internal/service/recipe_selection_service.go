package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"smartchef/internal/domain"
)

var (
	ErrInvalidMenuSelection = errors.New(
		"invalid menu selection request",
	)

	ErrInsufficientMenuRecipes = errors.New(
		"not enough suitable recipes",
	)

	ErrUnverifiedMenuRestrictions = errors.New(
		"user restrictions have not been validated",
	)
)

// MenuSelectionRequest содержит параметры подбора.
// HasUnverifiedRestrictions заполняется только бэкендом
// после чтения ограничений пользователя из PostgreSQL.
type MenuSelectionRequest struct {
	DishCount                 int
	Servings                  int
	MaxCookingMinutes         int
	PreferInventory           bool
	MealTypes                 []string
	HasUnverifiedRestrictions bool
	Favorites                 []int64
}

// RecipeCandidate объединяет рецепт и его типы приёма пищи.
type RecipeCandidate struct {
	Recipe    domain.Recipe
	MealTypes []string
}

// IngredientStock — количество продукта в холодильнике.
type IngredientStock struct {
	IngredientID   int64
	Quantity       float64
	Unit           string
	ExpirationDate *time.Time
}

// SelectedRecipe — результат выбора одного блюда.
type SelectedRecipe struct {
	Revision           int64   `json:"-"`
	RecipeID           int64   `json:"recipe_id"`
	Title              string  `json:"title"`
	Servings           int     `json:"servings"`
	CookingTimeMinutes int     `json:"cooking_time_minutes"`
	InventoryCoverage  float64 `json:"inventory_coverage"`
}

type RecipeSelectionService struct{}

func NewRecipeSelectionService() *RecipeSelectionService {
	return &RecipeSelectionService{}
}

type ingredientKey struct {
	ID   int64
	Unit string
}

func (s *RecipeSelectionService) Select(
	request MenuSelectionRequest,
	candidates []RecipeCandidate,
	inventory []IngredientStock,
	now time.Time,
) ([]SelectedRecipe, error) {

	if request.DishCount < 1 ||
		request.DishCount > 10 ||
		request.Servings < 1 ||
		request.MaxCookingMinutes < 1 {
		return nil, ErrInvalidMenuSelection
	}

	if request.HasUnverifiedRestrictions {
		return nil, ErrUnverifiedMenuRestrictions
	}

	allowedTypes := make(map[string]bool)

	for _, mealType := range request.MealTypes {
		switch mealType {
		case "breakfast", "lunch", "dinner", "snack":
			allowedTypes[mealType] = true
		default:
			return nil, fmt.Errorf(
				"%w: unknown meal type %q",
				ErrInvalidMenuSelection,
				mealType,
			)
		}
	}

	// Первый этап — отбираем только подходящие рецепты.
	filtered := make([]RecipeCandidate, 0, len(candidates))
	seenIDs := make(map[int64]bool)

	for _, candidate := range candidates {
		recipe := candidate.Recipe

		if seenIDs[recipe.ID] {
			continue
		}
		seenIDs[recipe.ID] = true

		if !validRecipe(recipe) {
			continue
		}

		if recipe.CookingTime > request.MaxCookingMinutes {
			continue
		}

		if !matchesMealType(candidate.MealTypes, allowedTypes) {
			continue
		}

		filtered = append(filtered, candidate)
	}

	if len(filtered) < request.DishCount {
		return nil, fmt.Errorf(
			"%w: requested %d, available %d",
			ErrInsufficientMenuRecipes,
			request.DishCount,
			len(filtered),
		)
	}

	// Второй этап — собираем доступные запасы.
	stock := make(map[ingredientKey]float64)

	for _, item := range inventory {
		if item.IngredientID <= 0 ||
			!validQuantity(item.Quantity) ||
			strings.TrimSpace(item.Unit) == "" {
			continue
		}

		if item.ExpirationDate != nil &&
			item.ExpirationDate.Before(now) {
			continue
		}

		key := ingredientKey{
			ID:   item.IngredientID,
			Unit: item.Unit,
		}

		stock[key] += item.Quantity
	}

	// Третий этап — выбираем блюда.
	selected := make([]SelectedRecipe, 0, request.DishCount)

	favorites := make(map[int64]bool, len(request.Favorites))
	for _, id := range request.Favorites {
		favorites[id] = true
	}
	usedMeals := map[string]bool{}
	usedRecipes := make(map[int64]bool)
	usedIngredients := make(map[int64]bool)

	for len(selected) < request.DishCount {
		bestIndex := -1
		bestScore := math.Inf(-1)
		bestCoverage := 0.0

		for i, candidate := range filtered {
			recipe := candidate.Recipe

			if usedRecipes[recipe.ID] {
				continue
			}

			coverage := calculateCoverage(
				recipe,
				request.Servings,
				stock,
			)

			overlap := calculateOverlap(
				recipe,
				usedIngredients,
			)

			// Приоритеты MVP:
			// - использование холодильника;
			// - разнообразие;
			// - меньшее время приготовления.
			score := -float64(recipe.CookingTime)*0.15 -
				overlap*20

			if request.PreferInventory {
				score += coverage * 100
			}

			// Soft preferences only rank dishes that passed every mandatory check.
			for _, ingredient := range recipe.Ingredients {
				if favorites[ingredient.IngredientID] {
					score += 5
					break
				}
			}
			if request.DishCount > 1 && nextMeal(candidate.MealTypes, allowedTypes, usedMeals) != "" {
				score += 12
			}

			if bestIndex == -1 ||
				score > bestScore+1e-9 ||
				(math.Abs(score-bestScore) <= 1e-9 &&
					recipe.ID < filtered[bestIndex].Recipe.ID) {

				bestIndex = i
				bestScore = score
				bestCoverage = coverage
			}
		}

		if bestIndex == -1 {
			return nil, ErrInsufficientMenuRecipes
		}

		chosen := filtered[bestIndex].Recipe

		selected = append(selected, SelectedRecipe{
			RecipeID:           chosen.ID,
			Revision:           chosen.Revision,
			Title:              chosen.Title,
			Servings:           request.Servings,
			CookingTimeMinutes: chosen.CookingTime,
			InventoryCoverage:  bestCoverage,
		})

		usedRecipes[chosen.ID] = true
		if meal := nextMeal(filtered[bestIndex].MealTypes, allowedTypes, usedMeals); meal != "" {
			usedMeals[meal] = true
		}

		// Учитываем, что продукты, выделенные для
		// одного блюда, уже нельзя использовать повторно
		// при оценке другого.
		for _, ingredient := range chosen.Ingredients {
			usedIngredients[ingredient.IngredientID] = true

			required := ingredient.Quantity *
				float64(request.Servings) /
				float64(chosen.BasePortions)

			key := ingredientKey{
				ID:   ingredient.IngredientID,
				Unit: ingredient.Unit,
			}

			available := stock[key]
			used := math.Min(available, required)

			stock[key] = math.Max(0, available-used)
		}
	}

	return selected, nil
}

func validRecipe(recipe domain.Recipe) bool {
	if recipe.ID <= 0 ||
		strings.TrimSpace(recipe.Title) == "" ||
		recipe.ReviewStatus != "approved" ||
		recipe.BasePortions <= 0 ||
		recipe.CookingTime <= 0 ||
		len(recipe.Ingredients) == 0 ||
		len(recipe.Instructions) == 0 {
		return false
	}

	for _, ingredient := range recipe.Ingredients {
		if ingredient.IngredientID <= 0 ||
			!validQuantity(ingredient.Quantity) ||
			strings.TrimSpace(ingredient.Unit) == "" {
			return false
		}
	}

	for _, step := range recipe.Instructions {
		if step.Number <= 0 ||
			strings.TrimSpace(step.Text) == "" {
			return false
		}
	}

	return true
}

func validQuantity(quantity float64) bool {
	return quantity > 0 &&
		!math.IsNaN(quantity) &&
		!math.IsInf(quantity, 0)
}

func matchesMealType(
	recipeTypes []string,
	allowed map[string]bool,
) bool {
	if len(allowed) == 0 {
		return true
	}

	for _, mealType := range recipeTypes {
		if allowed[mealType] {
			return true
		}
	}

	return false
}

func calculateCoverage(
	recipe domain.Recipe,
	servings int,
	stock map[ingredientKey]float64,
) float64 {
	totalCoverage := 0.0

	for _, ingredient := range recipe.Ingredients {
		required := ingredient.Quantity *
			float64(servings) /
			float64(recipe.BasePortions)

		key := ingredientKey{
			ID:   ingredient.IngredientID,
			Unit: ingredient.Unit,
		}

		available := stock[key]

		if required > 0 {
			totalCoverage += math.Min(1, available/required)
		}
	}

	return totalCoverage / float64(len(recipe.Ingredients))
}

func calculateOverlap(
	recipe domain.Recipe,
	usedIngredients map[int64]bool,
) float64 {
	repeated := 0

	for _, ingredient := range recipe.Ingredients {
		if usedIngredients[ingredient.IngredientID] {
			repeated++
		}
	}

	return float64(repeated) /
		float64(len(recipe.Ingredients))
}

// Prefer covering different main meals before repeating one. Snacks remain
// eligible and get the same bonus when the user explicitly selects them.
func nextMeal(types []string, allowed, used map[string]bool) string {
	for _, meal := range types {
		if used[meal] || (len(allowed) > 0 && !allowed[meal]) || (len(allowed) == 0 && meal == "snack") {
			continue
		}
		return meal
	}
	return ""
}
