package repository

import (
	"context"
	"fmt"

	"smartchef/internal/domain"

	"github.com/lib/pq"
)

func (r *MenuRepository) GetRecipeIngredients(
	ctx context.Context,
	recipeIDs []int64,
) (map[int64][]domain.RecipeIngredientDetail, error) {
	result := make(map[int64][]domain.RecipeIngredientDetail, len(recipeIDs))
	if len(recipeIDs) == 0 {
		return result, nil
	}

	var rows []struct {
		RecipeID     int64   `db:"recipe_id"`
		IngredientID int64   `db:"ingredient_id"`
		Name         string  `db:"name"`
		Quantity     float64 `db:"quantity"`
		Unit         string  `db:"unit"`
		BaseUnit     string  `db:"base_unit"`
	}

	const query = `
		SELECT
			ri.recipe_id,
			ri.ingredient_id,
			i.name,
			ri.quantity,
			ri.unit,
			i.base_unit
		FROM recipe_ingredients ri
		JOIN ingredients i ON i.id = ri.ingredient_id
		WHERE ri.recipe_id = ANY($1::bigint[])
		ORDER BY ri.recipe_id, ri.id
	`

	if err := r.db.SelectContext(ctx, &rows, query, pq.Array(recipeIDs)); err != nil {
		return nil, fmt.Errorf("load recipe ingredients: %w", err)
	}

	for _, row := range rows {
		if row.Quantity <= 0 {
			return nil, fmt.Errorf(
				"recipe %d has non-positive quantity for ingredient %d",
				row.RecipeID, row.IngredientID,
			)
		}
		if row.Unit != row.BaseUnit {
			return nil, fmt.Errorf(
				"recipe %d ingredient %d has unit %q; expected canonical unit %q",
				row.RecipeID, row.IngredientID, row.Unit, row.BaseUnit,
			)
		}

		result[row.RecipeID] = append(result[row.RecipeID], domain.RecipeIngredientDetail{
			RecipeID:     row.RecipeID,
			IngredientID: row.IngredientID,
			Name:         row.Name,
			Quantity:     row.Quantity,
			Unit:         row.Unit,
		})
	}

	return result, nil
}
