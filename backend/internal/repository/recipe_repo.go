package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type RecipeRepository struct {
	db *sqlx.DB
}

func NewRecipeRepository(db *sqlx.DB) *RecipeRepository {
	return &RecipeRepository{
		db: db,
	}
}

const selectRecipeColumns = `
	SELECT
		id,
		title,
		description,
		cooking_time_minutes AS cooking_time,
		base_portions,
		COALESCE(image_url, '') AS image_url,
		is_generated,
		review_status
	FROM recipes
`

// GetAll возвращает опубликованные рецепты.
func (r *RecipeRepository) GetAll(
	ctx context.Context,
	limit int,
	offset int,
) ([]domain.Recipe, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	recipes := make([]domain.Recipe, 0)

	query := selectRecipeColumns + `
		WHERE review_status = 'approved'
		ORDER BY id
		LIMIT $1 OFFSET $2
	`

	err := r.db.SelectContext(
		ctx,
		&recipes,
		query,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get recipes: %w", err)
	}

	if err := r.loadDetails(ctx, recipes); err != nil {
		return nil, err
	}

	return recipes, nil
}

// GetByID возвращает один опубликованный рецепт.
func (r *RecipeRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Recipe, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var recipe domain.Recipe

	query := selectRecipeColumns + `
		WHERE id = $1
		  AND review_status = 'approved'
	`

	err := r.db.GetContext(
		ctx,
		&recipe,
		query,
		id,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}

	if err != nil {
		return nil, fmt.Errorf(
			"get recipe %d: %w",
			id,
			err,
		)
	}

	recipes := []domain.Recipe{recipe}

	if err := r.loadDetails(ctx, recipes); err != nil {
		return nil, err
	}

	return &recipes[0], nil
}

// loadDetails загружает ингредиенты и шаги рецептов.
func (r *RecipeRepository) loadDetails(
	ctx context.Context,
	recipes []domain.Recipe,
) error {
	if len(recipes) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(recipes))
	positions := make(map[int64]int, len(recipes))

	for i := range recipes {
		ids = append(ids, recipes[i].ID)

		positions[recipes[i].ID] = i

		recipes[i].Instructions = make(
			[]domain.Step,
			0,
		)

		recipes[i].Ingredients = make(
			[]domain.RecipeIngredientDetail,
			0,
		)
	}

	// Загружаем все шаги выбранных рецептов.
	var steps []struct {
		RecipeID   int64  `db:"recipe_id"`
		StepNumber int    `db:"step_number"`
		Text       string `db:"text"`
	}

	const stepsQuery = `
		SELECT
			recipe_id,
			step_number,
			text
		FROM recipe_steps
		WHERE recipe_id = ANY($1::bigint[])
		ORDER BY recipe_id, step_number
	`

	err := r.db.SelectContext(
		ctx,
		&steps,
		stepsQuery,
		pq.Array(ids),
	)
	if err != nil {
		return fmt.Errorf("load recipe steps: %w", err)
	}

	for _, step := range steps {
		position, ok := positions[step.RecipeID]
		if !ok {
			continue
		}

		recipes[position].Instructions = append(
			recipes[position].Instructions,
			domain.Step{
				Number: step.StepNumber,
				Text:   step.Text,
			},
		)
	}

	// Загружаем ингредиенты и их реальные названия.
	var ingredients []domain.RecipeIngredientDetail

	const ingredientsQuery = `
		SELECT
			ri.recipe_id,
			ri.ingredient_id,
			i.name,
			ri.quantity,
			ri.unit
		FROM recipe_ingredients ri
		JOIN ingredients i
			ON i.id = ri.ingredient_id
		WHERE ri.recipe_id = ANY($1::bigint[])
		ORDER BY ri.recipe_id, ri.id
	`

	err = r.db.SelectContext(
		ctx,
		&ingredients,
		ingredientsQuery,
		pq.Array(ids),
	)
	if err != nil {
		return fmt.Errorf(
			"load recipe ingredients: %w",
			err,
		)
	}

	for _, ingredient := range ingredients {
		position, ok := positions[ingredient.RecipeID]
		if !ok {
			continue
		}

		recipes[position].Ingredients = append(
			recipes[position].Ingredients,
			ingredient,
		)
	}

	return nil
}
