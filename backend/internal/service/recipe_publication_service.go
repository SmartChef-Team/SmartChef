package service

import (
	"context"
	"errors"
	"strings"

	"smartchef/internal/repository"
)

type RecipePublicationService struct {
	repo *repository.RecipePublicationRepository
}

func NewRecipePublicationService(
	repo *repository.RecipePublicationRepository,
) *RecipePublicationService {
	return &RecipePublicationService{repo: repo}
}

var validRecipeMealTypes = map[string]bool{
	"breakfast": true,
	"lunch":     true,
	"dinner":    true,
	"snack":     true,
}

func ValidateRecipeStageInput(
	input repository.StageRecipeInput,
) error {
	if input.ImportID <= 0 ||
		input.BasePortions < 1 ||
		input.BasePortions > 100 ||
		input.CookingMinutes < 1 ||
		input.CookingMinutes > 1440 ||
		len(input.Steps) < 1 ||
		len(input.Steps) > 100 ||
		len(input.MealTypes) < 1 ||
		len(input.MealTypes) > 4 {
		return errors.New("invalid recipe review parameters")
	}

	for _, step := range input.Steps {
		if strings.TrimSpace(step) == "" {
			return errors.New("recipe step cannot be empty")
		}
	}

	seen := make(map[string]bool)

	for _, mealType := range input.MealTypes {
		if !validRecipeMealTypes[mealType] ||
			seen[mealType] {
			return errors.New("invalid or duplicate meal type")
		}

		seen[mealType] = true
	}

	return nil
}

func (s *RecipePublicationService) Stage(
	ctx context.Context,
	input repository.StageRecipeInput,
) (int64, error) {
	if err := ValidateRecipeStageInput(input); err != nil {
		return 0, err
	}

	return s.repo.Stage(ctx, input)
}
