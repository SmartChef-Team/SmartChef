package repository

import (
	"context"
	"fmt"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
)

type MealPlanRepository struct {
	db *sqlx.DB
}

func NewMealPlanRepository(db *sqlx.DB) *MealPlanRepository {
	return &MealPlanRepository{db: db}
}

// GetByUserID возвращает планы питания одного пользователя по дате.
func (r *MealPlanRepository) GetByUserID(
	ctx context.Context,
	userID int64,
) ([]domain.MealPlan, error) {
	const query = `
        SELECT id, user_id, date, meal_type, recipe_id
        FROM meal_plans
        WHERE user_id = $1
        ORDER BY date, id
    `

	var plans []domain.MealPlan
	if err := r.db.SelectContext(ctx, &plans, query, userID); err != nil {
		return nil, fmt.Errorf("get meal plans: %w", err)
	}

	return plans, nil
}

func (r *MealPlanRepository) Create(
	ctx context.Context,
	plan *domain.MealPlan,
) (*domain.MealPlan, error) {
	const query = `
        INSERT INTO meal_plans (user_id, date, meal_type, recipe_id)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `

	if err := r.db.QueryRowxContext(
		ctx,
		query,
		plan.UserID,
		plan.Date,
		plan.MealType,
		plan.RecipeID,
	).Scan(&plan.ID); err != nil {
		return nil, fmt.Errorf("create meal plan: %w", err)
	}

	return plan, nil
}
