package service

import "smartchef/internal/domain"

// attachMenuSteps присоединяет загруженные
// инструкции к рецептам.
func attachMenuSteps(
	recipes []domain.Recipe,
	stepsByRecipe map[int64][]domain.Step,
) {
	for i := range recipes {
		recipeID := recipes[i].ID

		recipes[i].Instructions = stepsByRecipe[recipeID]
	}
}
