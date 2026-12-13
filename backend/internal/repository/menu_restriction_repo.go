package repository

import (
	"context"
	"errors"

	"smartchef/internal/domain"
)

var ErrMenuRequiresRegeneration = errors.New("menu is no longer compatible with current settings")

// MenuPage returns only metadata. Composition and instructions are fetched in
// batches for qualifying candidates, not twice for every public recipe.
func (r *RecipeRepository) MenuPage(ctx context.Context, userID, after int64, limit int) ([]domain.Recipe, error) {
	recipes := []domain.Recipe{}
	err := r.db.SelectContext(ctx, &recipes, `
 SELECT r.id,r.revision,r.title,r.cooking_time_minutes AS cooking_time,r.base_portions,r.review_status
 FROM recipes r
 WHERE r.id > $2 AND r.review_status='approved'
 AND recipe_allowed(r.id,r.revision,$1)
 AND EXISTS (SELECT FROM recipe_steps s WHERE s.recipe_id=r.id)
 AND EXISTS (SELECT FROM recipe_ingredients i WHERE i.recipe_id=r.id)
 AND NOT EXISTS (SELECT FROM recipe_ingredients ri JOIN ingredients i ON i.id=ri.ingredient_id
                WHERE ri.recipe_id=r.id AND ri.unit<>i.base_unit)
 ORDER BY r.id LIMIT $3`, userID, after, limit)
	return recipes, err
}

func (r *MenuRepository) Latest(ctx context.Context, userID int64) (*domain.Menu, error) {
	var id int64
	if err := r.db.GetContext(ctx, &id, "SELECT id FROM menus WHERE user_id=$1 ORDER BY id DESC LIMIT 1", userID); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, userID, id)
}
