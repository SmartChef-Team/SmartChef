package service

import (
	"testing"
	"time"

	"smartchef/internal/domain"
)

func TestAttachMenuIngredients(t *testing.T) {
	recipes := []domain.Recipe{
		{ID: 101, Title: "Яблочные дольки"},
		{ID: 102, Title: "Огуречная нарезка"},
	}

	byRecipe := map[int64][]domain.RecipeIngredientDetail{
		101: {{RecipeID: 101, IngredientID: 3, Name: "Яблоко", Quantity: 180, Unit: "g"}},
		102: {{RecipeID: 102, IngredientID: 2, Name: "Огурец", Quantity: 180, Unit: "g"}},
	}

	if err := attachMenuIngredients(recipes, byRecipe); err != nil {
		t.Fatalf("attach ingredients: %v", err)
	}
	if len(recipes[0].Ingredients) != 1 || recipes[0].Ingredients[0].IngredientID != 3 {
		t.Errorf("apple recipe ingredients = %#v", recipes[0].Ingredients)
	}
	if len(recipes[1].Ingredients) != 1 || recipes[1].Ingredients[0].IngredientID != 2 {
		t.Errorf("cucumber recipe ingredients = %#v", recipes[1].Ingredients)
	}
}

func TestAttachMenuIngredientsRejectsMissingComposition(t *testing.T) {
	recipes := []domain.Recipe{{ID: 101, Title: "Без состава"}}
	if err := attachMenuIngredients(recipes, nil); err == nil {
		t.Fatal("expected an error when a recipe has no ingredient composition")
	}
}

func TestMenuSelectionChangesWithInventory(t *testing.T) {
	candidates := []RecipeCandidate{
		{
			Recipe: domain.Recipe{
				ID: 101, Title: "Яблочные дольки", CookingTime: 5, BasePortions: 1, ReviewStatus: "approved",
				Instructions: []domain.Step{{Number: 1, Text: "Нарезать яблоко дольками."}},
				Ingredients: []domain.RecipeIngredientDetail{
					{RecipeID: 101, IngredientID: 3, Name: "Яблоко", Quantity: 180, Unit: "g"},
				},
			},
			MealTypes: []string{"snack"},
		},
		{
			Recipe: domain.Recipe{
				ID: 102, Title: "Огуречная нарезка", CookingTime: 5, BasePortions: 1, ReviewStatus: "approved",
				Instructions: []domain.Step{{Number: 1, Text: "Нарезать огурец ломтиками."}},
				Ingredients: []domain.RecipeIngredientDetail{
					{RecipeID: 102, IngredientID: 2, Name: "Огурец", Quantity: 180, Unit: "g"},
				},
			},
			MealTypes: []string{"snack"},
		},
	}

	request := MenuSelectionRequest{
		DishCount: 1, Servings: 1, MaxCookingMinutes: 15,
		PreferInventory: true, MealTypes: []string{"snack"},
	}
	now := time.Date(2026, time.November, 29, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		inventory []IngredientStock
		wantID    int64
	}{
		{
			name:      "only apples in inventory",
			inventory: []IngredientStock{{IngredientID: 3, Quantity: 500, Unit: "g"}},
			wantID:    101,
		},
		{
			name:      "only cucumbers in inventory",
			inventory: []IngredientStock{{IngredientID: 2, Quantity: 500, Unit: "g"}},
			wantID:    102,
		},
		{
			name: "expired apples are not available",
			inventory: []IngredientStock{
				{IngredientID: 3, Quantity: 500, Unit: "g", ExpirationDate: ptrTime(now.Add(-time.Hour))},
				{IngredientID: 2, Quantity: 500, Unit: "g"},
			},
			wantID: 102,
		},
		{
			name: "two apple batches cover one recipe",
			inventory: []IngredientStock{
				{IngredientID: 3, Quantity: 100, Unit: "g"},
				{IngredientID: 3, Quantity: 100, Unit: "g"},
				{IngredientID: 2, Quantity: 10, Unit: "g"},
			},
			wantID: 101,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			selector := &RecipeSelectionService{}
			selected, err := selector.Select(request, candidates, tc.inventory, now)
			if err != nil {
				t.Fatalf("select menu: %v", err)
			}
			if len(selected) != 1 {
				t.Fatalf("selected %d recipes; want 1", len(selected))
			}
			if selected[0].RecipeID != tc.wantID {
				t.Fatalf("selected recipe_id=%d, want %d", selected[0].RecipeID, tc.wantID)
			}
			if selected[0].InventoryCoverage < 0.99 {
				t.Fatalf("coverage=%v; expected close to 1", selected[0].InventoryCoverage)
			}
		})
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
