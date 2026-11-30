package repository

import (
	"database/sql"
	"errors"
	"testing"
)

func requiredString(value string) sql.NullString {
	return sql.NullString{
		String: value,
		Valid:  true,
	}
}

func TestValidateNewIngredient(t *testing.T) {
	// Тестовые данные, не реальные показатели продукта.
	candidate := IngredientMappingCandidate{
		Provider:      "themealdb",
		SourceName:    "test ingredient",
		SuggestedName: requiredString("Тестовый продукт"),
		Category:      requiredString("Тестовая категория"),
		Unit:          requiredString("g"),
		Calories:      requiredString("100"),
		Protein:       requiredString("5"),
		Fat:           requiredString("2"),
		Carbs:         requiredString("10"),
		Reviewed:      true,
	}

	if err := validateNewIngredient(candidate); err != nil {
		t.Fatalf("valid candidate rejected: %v", err)
	}
}

func TestValidateNewIngredientMissingNutrition(t *testing.T) {
	candidate := IngredientMappingCandidate{
		Provider:      "themealdb",
		SourceName:    "test ingredient",
		SuggestedName: requiredString("Тестовый продукт"),
		Category:      requiredString("Тестовая категория"),
		Unit:          requiredString("g"),
		Reviewed:      true,
	}

	err := validateNewIngredient(candidate)

	if !errors.Is(err, ErrMappingIncomplete) {
		t.Fatalf("expected incomplete mapping, got %v", err)
	}
}

func TestValidateNewIngredientNotReviewed(t *testing.T) {
	candidate := IngredientMappingCandidate{
		Provider:      "themealdb",
		SourceName:    "test ingredient",
		SuggestedName: requiredString("Тестовый продукт"),
		Category:      requiredString("Тестовая категория"),
		Unit:          requiredString("g"),
		Calories:      requiredString("100"),
		Protein:       requiredString("5"),
		Fat:           requiredString("2"),
		Carbs:         requiredString("10"),
		Reviewed:      false,
	}

	err := validateNewIngredient(candidate)

	if !errors.Is(err, ErrMappingIncomplete) {
		t.Fatalf("expected incomplete mapping, got %v", err)
	}
}
