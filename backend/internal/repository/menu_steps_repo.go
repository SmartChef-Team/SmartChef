package repository

import (
	"context"
	"fmt"

	"smartchef/internal/domain"

	"github.com/lib/pq"
)

// GetRecipeSteps загружает инструкции для нескольких
// рецептов одним запросом к PostgreSQL.
func (r *MenuRepository) GetRecipeSteps(
	ctx context.Context,
	recipeIDs []int64,
) (map[int64][]domain.Step, error) {

	result := make(
		map[int64][]domain.Step,
		len(recipeIDs),
	)

	if len(recipeIDs) == 0 {
		return result, nil
	}

	var rows []struct {
		RecipeID   int64  `db:"recipe_id"`
		StepNumber int    `db:"step_number"`
		Text       string `db:"text"`
	}

	const query = `
		SELECT
			recipe_id,
			step_number,
			text
		FROM recipe_steps
		WHERE recipe_id = ANY($1::bigint[])
		ORDER BY
			recipe_id,
			step_number
	`

	err := r.db.SelectContext(
		ctx,
		&rows,
		query,
		pq.Array(recipeIDs),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"load recipe steps: %w",
			err,
		)
	}

	for _, row := range rows {
		result[row.RecipeID] = append(
			result[row.RecipeID],
			domain.Step{
				Number: row.StepNumber,
				Text:   row.Text,
			},
		)
	}

	return result, nil
}
