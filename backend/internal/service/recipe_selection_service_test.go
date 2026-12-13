package service

import (
	"errors"
	"math"
	"testing"
	"time"

	"smartchef/internal/domain"
)

func makeRecipeCandidate(
	id int64,
	ingredientID int64,
	minutes int,
) RecipeCandidate {
	return RecipeCandidate{
		Recipe: domain.Recipe{
			ID:           id,
			Title:        "Test recipe",
			CookingTime:  minutes,
			BasePortions: 2,
			ReviewStatus: "approved",
			Ingredients: []domain.RecipeIngredientDetail{
				{
					IngredientID: ingredientID,
					Name:         "Test ingredient",
					Quantity:     100,
					Unit:         "g",
				},
			},
			Instructions: []domain.Step{
				{
					Number: 1,
					Text:   "Prepare ingredients",
				},
			},
		},
		MealTypes: []string{"lunch"},
	}
}

func TestRecipeSelectionExactCount(t *testing.T) {
	selector := NewRecipeSelectionService()

	candidates := []RecipeCandidate{
		makeRecipeCandidate(1, 10, 10),
		makeRecipeCandidate(2, 20, 15),
		makeRecipeCandidate(3, 30, 20),
	}

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         2,
			Servings:          2,
			MaxCookingMinutes: 30,
		},
		candidates,
		nil,
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 recipes, got %d", len(result))
	}

	if result[0].RecipeID == result[1].RecipeID {
		t.Fatal("duplicate recipe selected")
	}
}

func TestRecipeSelectionPrefersInventory(t *testing.T) {
	selector := NewRecipeSelectionService()

	candidates := []RecipeCandidate{
		makeRecipeCandidate(1, 10, 25),
		makeRecipeCandidate(2, 20, 10),
	}

	inventory := []IngredientStock{
		{
			IngredientID: 10,
			Quantity:     100,
			Unit:         "g",
		},
	}

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         1,
			Servings:          2,
			MaxCookingMinutes: 30,
			PreferInventory:   true,
		},
		candidates,
		inventory,
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result[0].RecipeID != 1 {
		t.Fatalf(
			"expected recipe 1, got %d",
			result[0].RecipeID,
		)
	}

	if result[0].InventoryCoverage != 1 {
		t.Fatalf(
			"expected full coverage, got %f",
			result[0].InventoryCoverage,
		)
	}
}

func TestRecipeSelectionMissingRecipes(t *testing.T) {
	selector := NewRecipeSelectionService()

	candidates := []RecipeCandidate{
		makeRecipeCandidate(1, 10, 10),
	}

	_, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         3,
			Servings:          2,
			MaxCookingMinutes: 30,
		},
		candidates,
		nil,
		time.Now(),
	)

	if !errors.Is(err, ErrInsufficientMenuRecipes) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecipeSelectionRejectsUnverifiedRestrictions(t *testing.T) {
	selector := NewRecipeSelectionService()

	_, err := selector.Select(
		MenuSelectionRequest{
			DishCount:                 1,
			Servings:                  2,
			MaxCookingMinutes:         30,
			HasUnverifiedRestrictions: true,
		},
		[]RecipeCandidate{
			makeRecipeCandidate(1, 10, 10),
		},
		nil,
		time.Now(),
	)

	if !errors.Is(err, ErrUnverifiedMenuRestrictions) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecipeSelectionScalesPortions(t *testing.T) {
	selector := NewRecipeSelectionService()

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         1,
			Servings:          4,
			MaxCookingMinutes: 30,
			PreferInventory:   true,
		},
		[]RecipeCandidate{
			makeRecipeCandidate(1, 10, 10),
		},
		[]IngredientStock{
			{
				IngredientID: 10,
				Quantity:     100,
				Unit:         "g",
			},
		},
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	// Рецепт: 100 г на 2 порции.
	// На 4 порции нужно 200 г.
	// В холодильнике 100 г, значит покрытие 50%.
	if math.Abs(result[0].InventoryCoverage-0.5) > 1e-9 {
		t.Fatalf(
			"expected 0.5 coverage, got %f",
			result[0].InventoryCoverage,
		)
	}
}

func TestRecipeSelectionFiltersMealType(t *testing.T) {
	selector := NewRecipeSelectionService()

	breakfast := makeRecipeCandidate(1, 10, 10)
	breakfast.MealTypes = []string{"breakfast"}

	lunch := makeRecipeCandidate(2, 20, 10)

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         1,
			Servings:          2,
			MaxCookingMinutes: 30,
			MealTypes:         []string{"breakfast"},
		},
		[]RecipeCandidate{lunch, breakfast},
		nil,
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result[0].RecipeID != 1 {
		t.Fatalf(
			"expected breakfast recipe 1, got %d",
			result[0].RecipeID,
		)
	}
}

func TestRecipeSelectionDoesNotReuseStock(t *testing.T) {
	selector := NewRecipeSelectionService()

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         2,
			Servings:          2,
			MaxCookingMinutes: 30,
			PreferInventory:   true,
		},
		[]RecipeCandidate{
			makeRecipeCandidate(1, 10, 10),
			makeRecipeCandidate(2, 10, 20),
		},
		[]IngredientStock{
			{
				IngredientID: 10,
				Quantity:     100,
				Unit:         "g",
			},
		},
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result[0].InventoryCoverage != 1 {
		t.Fatal("first recipe should use available stock")
	}

	if result[1].InventoryCoverage != 0 {
		t.Fatal("second recipe must not reuse allocated stock")
	}
}

func TestRecipeSelectionIgnoresExpiredStock(t *testing.T) {
	selector := NewRecipeSelectionService()

	now := time.Now()
	expired := now.Add(-24 * time.Hour)

	result, err := selector.Select(
		MenuSelectionRequest{
			DishCount:         1,
			Servings:          2,
			MaxCookingMinutes: 30,
			PreferInventory:   true,
		},
		[]RecipeCandidate{
			makeRecipeCandidate(1, 10, 10),
		},
		[]IngredientStock{
			{
				IngredientID:   10,
				Quantity:       100,
				Unit:           "g",
				ExpirationDate: &expired,
			},
		},
		now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result[0].InventoryCoverage != 0 {
		t.Fatal("expired products must not be counted")
	}
}

func TestMenuDiversityAndFavorites(t *testing.T) {
	a := makeRecipeCandidate(1, 11, 4)
	b := makeRecipeCandidate(2, 12, 8)
	c := makeRecipeCandidate(3, 13, 9)
	c.MealTypes = []string{"dinner"}
	selected, err := NewRecipeSelectionService().Select(MenuSelectionRequest{
		DishCount: 2, Servings: 1, MaxCookingMinutes: 30, Favorites: []int64{12},
	}, []RecipeCandidate{a, b, c}, nil, time.Now())
	if err != nil || len(selected) != 2 || selected[0].RecipeID != 2 || selected[1].RecipeID != 3 {
		t.Fatalf("want favorite followed by different meal, got %+v (%v)", selected, err)
	}
}
