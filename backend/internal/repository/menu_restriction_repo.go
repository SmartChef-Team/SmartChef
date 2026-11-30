package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

var ErrMenuRequiresRegeneration = errors.New(
	"menu is no longer compatible with current restrictions",
)

// GetCompatibleRecipeIDs возвращает ID рецептов,
// совместимость которых со всеми ограничениями
// пользователя подтверждена.
//
// Если хотя бы для одного ограничения нет
// положительной проверки, рецепт исключается.
func (r *MenuRepository) GetCompatibleRecipeIDs(
	ctx context.Context,
	userID int64,
	recipeIDs []int64,
) (map[int64]bool, error) {
	allowed := make(map[int64]bool)

	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id")
	}

	if len(recipeIDs) == 0 {
		return allowed, nil
	}

	const query = `
		SELECT r.id
		FROM recipes r
		WHERE r.id = ANY($1::bigint[])
		  AND r.review_status = 'approved'
		  AND NOT EXISTS (
		      SELECT 1
		      FROM user_restrictions ur
		      WHERE ur.user_id = $2
		        AND (
		            lower(btrim(ur.type)) NOT IN (
		                'allergy',
		                'diet',
		                'dislike'
		            )
		            OR btrim(ur."value") = ''
		            OR NOT EXISTS (
		                SELECT 1
		                FROM recipe_restriction_checks rc
		                WHERE rc.recipe_id = r.id
		                  AND rc.restriction_type =
		                      lower(btrim(ur.type))
		                  AND rc.restriction_value =
		                      lower(btrim(ur."value"))
		                  AND rc.is_compatible = TRUE
		            )
		        )
		  )
	`

	var ids []int64

	err := r.db.SelectContext(
		ctx,
		&ids,
		query,
		pq.Array(recipeIDs),
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"filter recipes by restrictions: %w",
			err,
		)
	}

	for _, id := range ids {
		allowed[id] = true
	}

	return allowed, nil
}
