package service

import (
	"testing"

	"smartchef/internal/repository"
)

func TestValidateRecipeStageInput(t *testing.T) {
	valid := repository.StageRecipeInput{
		ImportID:       1,
		BasePortions:   2,
		CookingMinutes: 30,
		Steps: []string{
			"Подготовить ингредиенты",
			"Приготовить блюдо",
		},
		MealTypes: []string{"lunch", "dinner"},
	}

	if err := ValidateRecipeStageInput(valid); err != nil {
		t.Fatalf("valid recipe rejected: %v", err)
	}
}

func TestValidateRecipeStageInputInvalidPortions(t *testing.T) {
	input := repository.StageRecipeInput{
		ImportID:       1,
		BasePortions:   0,
		CookingMinutes: 30,
		Steps:          []string{"Step"},
		MealTypes:      []string{"lunch"},
	}

	if err := ValidateRecipeStageInput(input); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRecipeStageInputInvalidMealType(t *testing.T) {
	input := repository.StageRecipeInput{
		ImportID:       1,
		BasePortions:   2,
		CookingMinutes: 30,
		Steps:          []string{"Step"},
		MealTypes:      []string{"unknown"},
	}

	if err := ValidateRecipeStageInput(input); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRecipeStageInputDuplicateMealType(t *testing.T) {
	input := repository.StageRecipeInput{
		ImportID:       1,
		BasePortions:   2,
		CookingMinutes: 30,
		Steps:          []string{"Step"},
		MealTypes:      []string{"lunch", "lunch"},
	}

	if err := ValidateRecipeStageInput(input); err == nil {
		t.Fatal("expected validation error")
	}
}
