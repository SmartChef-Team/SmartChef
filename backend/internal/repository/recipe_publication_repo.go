package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/jmoiron/sqlx"
)

var (
	ErrImportNotFound      = errors.New("recipe import not found")
	ErrImportAlreadyStaged = errors.New("recipe import already staged")
	ErrImportNotReady      = errors.New("recipe import is not ready")
)

type StageRecipeInput struct {
	ImportID       int64
	BasePortions   int
	CookingMinutes int
	Description    string
	Steps          []string
	MealTypes      []string
}

type RecipePublicationRepository struct {
	db *sqlx.DB
}

func NewRecipePublicationRepository(
	db *sqlx.DB,
) *RecipePublicationRepository {
	return &RecipePublicationRepository{db: db}
}

type publicationDraft struct {
	Position      int            `db:"position"`
	SourceName    string         `db:"source_name"`
	SourceMeasure string         `db:"source_measure"`
	IngredientID  sql.NullInt64  `db:"ingredient_id"`
	Quantity      sql.NullString `db:"quantity"`
	Unit          sql.NullString `db:"unit"`
	BaseUnit      sql.NullString `db:"base_unit"`
	Verified      bool           `db:"verified"`
}

// Stage переносит один проверенный импорт в основной
// каталог. Рецепт остаётся pending_review.
func (r *RecipePublicationRepository) Stage(
	ctx context.Context,
	input StageRecipeInput,
) (int64, error) {
	if input.ImportID <= 0 ||
		input.BasePortions <= 0 ||
		input.CookingMinutes <= 0 ||
		len(input.Steps) == 0 ||
		len(input.MealTypes) == 0 {
		return 0, ErrImportNotReady
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var provider, externalID, title, status string
	var payload []byte
	var existingRecipeID sql.NullInt64

	// Блокируем запись импорта на время переноса.
	err = tx.QueryRowxContext(ctx, `
		SELECT
			provider,
			external_id,
			title,
			status,
			payload,
			recipe_id
		FROM recipe_imports
		WHERE id = $1
		FOR UPDATE
	`, input.ImportID).Scan(
		&provider,
		&externalID,
		&title,
		&status,
		&payload,
		&existingRecipeID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrImportNotFound
	}

	if err != nil {
		return 0, fmt.Errorf("load recipe import: %w", err)
	}

	if status != "pending_review" || existingRecipeID.Valid {
		return 0, ErrImportAlreadyStaged
	}

	if provider != "themealdb" {
		return 0, fmt.Errorf(
			"%w: unsupported provider",
			ErrImportNotReady,
		)
	}

	// Проверяем исходный состав рецепта.
	var original struct {
		Instructions string `json:"instructions"`
		Ingredients  []struct {
			Name    string `json:"name"`
			Measure string `json:"measure"`
		} `json:"ingredients"`
	}

	if err := json.Unmarshal(payload, &original); err != nil {
		return 0, fmt.Errorf("decode import: %w", err)
	}

	if strings.TrimSpace(title) == "" ||
		strings.TrimSpace(original.Instructions) == "" ||
		len(original.Ingredients) == 0 ||
		len(original.Ingredients) > 20 {
		return 0, fmt.Errorf(
			"%w: incomplete source recipe",
			ErrImportNotReady,
		)
	}

	// Получаем результаты ручной проверки ингредиентов.
	var drafts []publicationDraft

	err = tx.SelectContext(ctx, &drafts, `
		SELECT
			d.position,
			d.source_name,
			d.source_measure,
			d.ingredient_id,
			d.quantity::text AS quantity,
			d.unit,
			d.verified,
			i.base_unit
		FROM recipe_import_ingredient_drafts d
		LEFT JOIN ingredients i
			ON i.id = d.ingredient_id
		WHERE d.import_id = $1
		ORDER BY d.position
		FOR SHARE OF d
	`, input.ImportID)

	if err != nil {
		return 0, fmt.Errorf("load verified ingredients: %w", err)
	}

	if len(drafts) != len(original.Ingredients) {
		return 0, fmt.Errorf(
			"%w: ingredient count mismatch",
			ErrImportNotReady,
		)
	}

	usedIngredients := make(map[int64]bool)

	for index, draft := range drafts {
		source := original.Ingredients[index]

		if draft.Position != index+1 ||
			draft.SourceName != strings.TrimSpace(source.Name) ||
			draft.SourceMeasure != strings.TrimSpace(source.Measure) ||
			!draft.Verified ||
			!draft.IngredientID.Valid ||
			draft.IngredientID.Int64 <= 0 ||
			!draft.Quantity.Valid ||
			!draft.Unit.Valid ||
			!draft.BaseUnit.Valid ||
			draft.Unit.String != draft.BaseUnit.String {
			return 0, fmt.Errorf(
				"%w: ingredient at position %d",
				ErrImportNotReady,
				index+1,
			)
		}

		if usedIngredients[draft.IngredientID.Int64] {
			return 0, fmt.Errorf(
				"%w: duplicate canonical ingredient %d",
				ErrImportNotReady,
				draft.IngredientID.Int64,
			)
		}

		usedIngredients[draft.IngredientID.Int64] = true
	}

	// Создаём рецепт, пока НЕ опубликованный для пользователей.
	var recipeID int64

	err = tx.QueryRowxContext(ctx, `
		INSERT INTO recipes (
			title,
			description,
			cooking_time_minutes,
			base_portions,
			image_url,
			is_generated,
			review_status
		)
		VALUES ($1, $2, $3, $4, NULL, FALSE, 'pending_review')
		RETURNING id
	`,
		title,
		input.Description,
		input.CookingMinutes,
		input.BasePortions,
	).Scan(&recipeID)

	if err != nil {
		return 0, fmt.Errorf("create recipe: %w", err)
	}

	// Сохраняем проверенные инструкции.
	for index, step := range input.Steps {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO recipe_steps (
				recipe_id,
				step_number,
				text
			)
			VALUES ($1, $2, $3)
		`, recipeID, index+1, step)

		if err != nil {
			return 0, fmt.Errorf(
				"create recipe step %d: %w",
				index+1,
				err,
			)
		}
	}

	// Сохраняем проверенные ингредиенты.
	for _, draft := range drafts {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO recipe_ingredients (
				recipe_id,
				ingredient_id,
				quantity,
				unit
			)
			VALUES ($1, $2, $3::numeric, $4)
		`,
			recipeID,
			draft.IngredientID.Int64,
			draft.Quantity.String,
			draft.Unit.String,
		)

		if err != nil {
			return 0, fmt.Errorf(
				"create recipe ingredient: %w",
				err,
			)
		}
	}

	// Запоминаем происхождение рецепта.
	// Пока права на внешний контент не подтверждены.
	sourceURL := "https://www.themealdb.com/api/json/v1/1/lookup.php?i=" +
		url.QueryEscape(externalID)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO recipe_sources (
			recipe_id,
			provider,
			external_id,
			source_url,
			license
		)
		VALUES ($1, $2, $3, $4, 'unverified')
	`, recipeID, provider, externalID, sourceURL)

	if err != nil {
		return 0, fmt.Errorf("create recipe source: %w", err)
	}

	// Сохраняем подтверждённые типы приёмов пищи.
	for _, mealType := range input.MealTypes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO recipe_meal_types (
				recipe_id,
				meal_type
			)
			VALUES ($1, $2)
		`, recipeID, mealType)

		if err != nil {
			return 0, fmt.Errorf(
				"create recipe meal type: %w",
				err,
			)
		}
	}

	// Связываем исходный импорт с нашим рецептом.
	// Сам импорт остаётся pending_review до одобрения.
	result, err := tx.ExecContext(ctx, `
		UPDATE recipe_imports
		SET recipe_id = $1,
		    updated_at = NOW()
		WHERE id = $2
		  AND recipe_id IS NULL
	`, recipeID, input.ImportID)

	if err != nil {
		return 0, fmt.Errorf("link imported recipe: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if affected != 1 {
		return 0, ErrImportAlreadyStaged
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit recipe: %w", err)
	}

	return recipeID, nil
}
