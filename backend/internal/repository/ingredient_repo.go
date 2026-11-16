package repository

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"
	"smartchef/internal/domain"
	"time"
)

type IngredientRepository struct{ db *sqlx.DB }

func NewIngredientRepository(db *sqlx.DB) *IngredientRepository { return &IngredientRepository{db: db} }

func (r *IngredientRepository) GetAll(ctx context.Context, search string, categoryID int64, limit, offset int) ([]domain.Ingredient, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ingredients := make([]domain.Ingredient, 0)
	err := r.db.SelectContext(ctx, &ingredients, `
        SELECT id, name, category_id, base_unit, calories_per_100g,
               protein_per_100g, fat_per_100g, carbs_per_100g
        FROM ingredients
        WHERE strpos(lower(name), lower($1)) > 0 AND ($2::bigint = 0 OR category_id = $2)
        ORDER BY id LIMIT $3 OFFSET $4`, search, categoryID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get ingredients: %w", err)
	}
	return ingredients, nil
}
