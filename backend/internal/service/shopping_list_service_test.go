package service

import (
	"errors"
	"testing"
	"time"

	"smartchef/internal/domain"
)

// Проверяем объединение ингредиентов
// разных рецептов и масштабирование порций.
func TestShoppingListTotalsAndFamilyServings(t *testing.T) {
	now := time.Date(
		2026, 11, 30, 12, 0, 0, 0, time.UTC,
	)

	menu := []domain.MenuItem{
		{RecipeID: 1, Servings: 4},
		{RecipeID: 2, Servings: 1},
	}

	recipes := map[int64]domain.Recipe{
		1: {
			ID:           1,
			BasePortions: 2,
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: 1,
					Name:         "Помидор",
					Quantity:     200,
					Unit:         "g",
				},
				{
					IngredientID: 2,
					Name:         "Огурец",
					Quantity:     200,
					Unit:         "g",
				},
			},
		},
		2: {
			ID:           2,
			BasePortions: 1,
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: 2,
					Name:         "Огурец",
					Quantity:     180,
					Unit:         "g",
				},
			},
		},
	}

	inventory := []IngredientStock{
		{IngredientID: 1, Quantity: 150, Unit: "g"},
		{IngredientID: 2, Quantity: 250, Unit: "g"},
		{IngredientID: 2, Quantity: 250, Unit: "g"},
	}

	result, err := NewShoppingListService().Calculate(
		menu,
		recipes,
		inventory,
		now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}

	// Помидоры:
	// 200 * 4 / 2 = 400
	// 400 - 150 = 250
	if result[0].RequiredQuantity != 400 ||
		result[0].AvailableQuantity != 150 ||
		result[0].ToBuyQuantity != 250 {

		t.Errorf("incorrect tomato calculation: %+v", result[0])
	}

	// Огурцы:
	// 200 * 4 / 2 + 180 = 580
	// 250 + 250 = 500
	// 580 - 500 = 80
	if result[1].RequiredQuantity != 580 ||
		result[1].AvailableQuantity != 500 ||
		result[1].ToBuyQuantity != 80 {

		t.Errorf("incorrect cucumber calculation: %+v", result[1])
	}
}

// Проверяем, что просроченная партия
// не учитывается в доступном количестве.
func TestShoppingListExcludesExpiredStock(t *testing.T) {
	now := time.Date(
		2026, 11, 30, 12, 0, 0, 0, time.UTC,
	)

	expired := now.Add(-time.Hour)

	menu := []domain.MenuItem{
		{RecipeID: 3, Servings: 1},
	}

	recipes := map[int64]domain.Recipe{
		3: {
			ID:           3,
			BasePortions: 1,
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: 3,
					Name:         "Яблоко",
					Quantity:     180,
					Unit:         "g",
				},
			},
		},
	}

	inventory := []IngredientStock{
		{
			IngredientID:   3,
			Quantity:       100,
			Unit:           "g",
			ExpirationDate: &expired,
		},
		{
			IngredientID: 3,
			Quantity:     80,
			Unit:         "g",
		},
	}

	result, err := NewShoppingListService().Calculate(
		menu,
		recipes,
		inventory,
		now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 ||
		result[0].AvailableQuantity != 80 ||
		result[0].ToBuyQuantity != 100 {

		t.Fatalf("incorrect expired stock calculation: %+v", result)
	}
}

// Проверяем защиту от несовместимых единиц.
func TestShoppingListRejectsUnitMismatch(t *testing.T) {
	menu := []domain.MenuItem{
		{RecipeID: 4, Servings: 1},
	}

	recipes := map[int64]domain.Recipe{
		4: {
			ID:           4,
			BasePortions: 1,
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: 4,
					Name:         "Молоко",
					Quantity:     500,
					Unit:         "ml",
				},
			},
		},
	}

	inventory := []IngredientStock{
		{
			IngredientID: 4,
			Quantity:     1,
			Unit:         "l",
		},
	}

	_, err := NewShoppingListService().Calculate(
		menu,
		recipes,
		inventory,
		time.Now(),
	)

	if !errors.Is(err, ErrInvalidShoppingCalculation) {
		t.Fatalf("expected unit mismatch error, got %v", err)
	}
}

// Проверяем отсутствие данных рецепта.
func TestShoppingListRejectsIncompleteRecipe(t *testing.T) {
	menu := []domain.MenuItem{
		{RecipeID: 9, Servings: 1},
	}

	_, err := NewShoppingListService().Calculate(
		menu,
		map[int64]domain.Recipe{},
		nil,
		time.Now(),
	)

	if !errors.Is(err, ErrInvalidShoppingCalculation) {
		t.Fatalf("expected invalid recipe error, got %v", err)
	}
}

// Если продуктов достаточно, покупать ничего не нужно.
func TestShoppingListEnoughStockMeansZeroToBuy(t *testing.T) {
	now := time.Date(
		2026, 11, 30, 12, 0, 0, 0, time.UTC,
	)

	menu := []domain.MenuItem{
		{RecipeID: 5, Servings: 1},
	}

	recipes := map[int64]domain.Recipe{
		5: {
			ID:           5,
			BasePortions: 1,
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: 3,
					Name:         "Яблоко",
					Quantity:     180,
					Unit:         "g",
				},
			},
		},
	}

	inventory := []IngredientStock{
		{
			IngredientID: 3,
			Quantity:     500,
			Unit:         "g",
		},
	}

	result, err := NewShoppingListService().Calculate(
		menu,
		recipes,
		inventory,
		now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 ||
		result[0].ToBuyQuantity != 0 {

		t.Fatalf("expected zero purchases, got %+v", result)
	}
}
