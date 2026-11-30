package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

var (
	ErrMappingNotReviewed = errors.New(
		"ingredient mapping is not reviewed",
	)

	ErrMappingConflict = errors.New(
		"ingredient mapping conflict",
	)

	ErrMappingIncomplete = errors.New(
		"ingredient mapping is incomplete",
	)
)

type IngredientMappingCandidate struct {
	Provider      string         `db:"provider"`
	SourceName    string         `db:"source_name"`
	SuggestedName sql.NullString `db:"suggested_name"`
	Category      sql.NullString `db:"suggested_category"`
	Unit          sql.NullString `db:"suggested_unit"`
	TargetID      sql.NullInt64  `db:"target_ingredient_id"`
	Calories      sql.NullString `db:"calories_per_100g"`
	Protein       sql.NullString `db:"protein_per_100g"`
	Fat           sql.NullString `db:"fat_per_100g"`
	Carbs         sql.NullString `db:"carbs_per_100g"`
	Reviewed      bool           `db:"reviewed"`
}

type IngredientMappingResult struct {
	SourceName   string
	IngredientID int64
	Status       string
}

type IngredientMappingRepository struct {
	db *sqlx.DB
}

func NewIngredientMappingRepository(
	db *sqlx.DB,
) *IngredientMappingRepository {
	return &IngredientMappingRepository{db: db}
}

// ListReviewed возвращает только подтверждённые
// соответствия из очереди.
func (r *IngredientMappingRepository) ListReviewed(
	ctx context.Context,
	limit int,
) ([]IngredientMappingCandidate, error) {
	const query = `
		SELECT
			provider,
			source_name,
			suggested_name,
			suggested_category,
			suggested_unit,
			target_ingredient_id,
			calories_per_100g::text AS calories_per_100g,
			protein_per_100g::text AS protein_per_100g,
			fat_per_100g::text AS fat_per_100g,
			carbs_per_100g::text AS carbs_per_100g,
			reviewed
		FROM ingredient_translation_queue
		WHERE provider = 'themealdb'
		  AND reviewed = TRUE
		ORDER BY source_name
		LIMIT $1
	`

	result := make([]IngredientMappingCandidate, 0)

	err := r.db.SelectContext(
		ctx,
		&result,
		query,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load reviewed mappings: %w",
			err,
		)
	}

	return result, nil
}

// ApplyOne применяет одно подтверждённое соответствие.
//
// Если target_ingredient_id существует, используем его.
// Если target_ingredient_id отсутствует, новый продукт
// можно создать только при наличии всех обязательных данных.
func (r *IngredientMappingRepository) ApplyOne(
	ctx context.Context,
	provider string,
	sourceName string,
) (*IngredientMappingResult, error) {
	if provider != "themealdb" ||
		strings.TrimSpace(sourceName) == "" {
		return nil, ErrMappingIncomplete
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf(
			"begin mapping transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	// Сериализуем операции этого импортёра, чтобы
	// два его экземпляра не создали один продукт
	// одновременно. Другие процессы, пишущие в
	// ingredients, должны соблюдать ту же дисциплину.
	var lock interface{}

	err = tx.QueryRowxContext(
		ctx,
		`SELECT pg_advisory_xact_lock(91277001)`,
	).Scan(&lock)

	if err != nil {
		return nil, fmt.Errorf(
			"lock ingredient mapping: %w",
			err,
		)
	}

	var candidate IngredientMappingCandidate

	const loadCandidate = `
		SELECT
			provider,
			source_name,
			suggested_name,
			suggested_category,
			suggested_unit,
			target_ingredient_id,
			calories_per_100g::text AS calories_per_100g,
			protein_per_100g::text AS protein_per_100g,
			fat_per_100g::text AS fat_per_100g,
			carbs_per_100g::text AS carbs_per_100g,
			reviewed
		FROM ingredient_translation_queue
		WHERE provider = $1
		  AND source_name = $2
		FOR UPDATE
	`

	err = tx.GetContext(
		ctx,
		&candidate,
		loadCandidate,
		provider,
		sourceName,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMappingIncomplete
	}

	if err != nil {
		return nil, fmt.Errorf(
			"load mapping: %w",
			err,
		)
	}

	if !candidate.Reviewed {
		return nil, ErrMappingNotReviewed
	}

	var ingredientID int64
	status := "linked"

	if candidate.TargetID.Valid {
		// Проверяем, что выбранный продукт существует
		// и имеет подходящую базовую единицу.
		var ingredient struct {
			ID       int64  `db:"id"`
			Name     string `db:"name"`
			BaseUnit string `db:"base_unit"`
		}

		err = tx.GetContext(
			ctx,
			&ingredient,
			`
				SELECT id, name, base_unit
				FROM ingredients
				WHERE id = $1
			`,
			candidate.TargetID.Int64,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"load target ingredient: %w",
				err,
			)
		}

		if candidate.Unit.Valid &&
			candidate.Unit.String != ingredient.BaseUnit {
			return nil, fmt.Errorf(
				"%w: unit mismatch for %s",
				ErrMappingConflict,
				sourceName,
			)
		}

		ingredientID = ingredient.ID

	} else {
		// Если продукта ещё нет, требуем
		// полностью проверенную карточку.
		if err := validateNewIngredient(candidate); err != nil {
			return nil, err
		}

		// Категория должна уже существовать.
		var categoryIDs []int64

		err = tx.SelectContext(
			ctx,
			&categoryIDs,
			`
				SELECT id
				FROM categories
				WHERE lower(btrim(name)) =
				      lower(btrim($1))
				LIMIT 2
			`,
			candidate.Category.String,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"find ingredient category: %w",
				err,
			)
		}

		if len(categoryIDs) != 1 {
			return nil, fmt.Errorf(
				"%w: category %q must exist uniquely",
				ErrMappingIncomplete,
				candidate.Category.String,
			)
		}

		// Не создаём продукт, если похожее
		// каноническое имя уже существует.
		var existingIDs []int64

		err = tx.SelectContext(
			ctx,
			&existingIDs,
			`
				SELECT id
				FROM ingredients
				WHERE lower(btrim(name)) =
				      lower(btrim($1))
				LIMIT 2
			`,
			candidate.SuggestedName.String,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"check ingredient name: %w",
				err,
			)
		}

		if len(existingIDs) != 0 {
			return nil, fmt.Errorf(
				"%w: ingredient %q already exists; set target_ingredient_id",
				ErrMappingConflict,
				candidate.SuggestedName.String,
			)
		}

		// Создаём новый продукт со всеми
		// обязательными полями.
		const createIngredient = `
			INSERT INTO ingredients (
				name,
				category_id,
				base_unit,
				calories_per_100g,
				protein_per_100g,
				fat_per_100g,
				carbs_per_100g
			)
			VALUES (
				$1, $2, $3,
				$4::double precision,
				$5::double precision,
				$6::double precision,
				$7::double precision
			)
			RETURNING id
		`

		err = tx.QueryRowxContext(
			ctx,
			createIngredient,
			strings.TrimSpace(candidate.SuggestedName.String),
			categoryIDs[0],
			candidate.Unit.String,
			candidate.Calories.String,
			candidate.Protein.String,
			candidate.Fat.String,
			candidate.Carbs.String,
		).Scan(&ingredientID)

		if err != nil {
			return nil, fmt.Errorf(
				"create canonical ingredient: %w",
				err,
			)
		}

		status = "created"
	}

	// Создаём подтверждённое соответствие.
	// При конфликте не переписываем прежний ID.
	_, err = tx.ExecContext(
		ctx,
		`
			INSERT INTO recipe_import_ingredient_aliases (
				provider,
				source_name,
				ingredient_id
			)
			VALUES ($1, $2, $3)
			ON CONFLICT (provider, source_name)
			DO NOTHING
		`,
		candidate.Provider,
		candidate.SourceName,
		ingredientID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"save ingredient alias: %w",
			err,
		)
	}

	// Проверяем, не было ли раньше создано
	// другое соответствие для этого названия.
	var actualID int64

	err = tx.GetContext(
		ctx,
		&actualID,
		`
			SELECT ingredient_id
			FROM recipe_import_ingredient_aliases
			WHERE provider = $1
			  AND source_name = $2
		`,
		candidate.Provider,
		candidate.SourceName,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"verify ingredient alias: %w",
			err,
		)
	}

	if actualID != ingredientID {
		return nil, fmt.Errorf(
			"%w: %s already points to ingredient %d",
			ErrMappingConflict,
			sourceName,
			actualID,
		)
	}

	// Закрепляем ID за проверенной записью
	// очереди переводов.
	_, err = tx.ExecContext(
		ctx,
		`
			UPDATE ingredient_translation_queue
			SET target_ingredient_id = $1,
			    updated_at = NOW()
			WHERE provider = $2
			  AND source_name = $3
			  AND reviewed = TRUE
		`,
		ingredientID,
		candidate.Provider,
		candidate.SourceName,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"update mapping queue: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"commit mapping: %w",
			err,
		)
	}

	return &IngredientMappingResult{
		SourceName:   candidate.SourceName,
		IngredientID: ingredientID,
		Status:       status,
	}, nil
}

// validateNewIngredient не разрешает создавать
// продукт с неполной или неподтверждённой карточкой.
func validateNewIngredient(
	c IngredientMappingCandidate,
) error {
	if !c.Reviewed ||
		!c.SuggestedName.Valid ||
		strings.TrimSpace(c.SuggestedName.String) == "" ||
		!c.Category.Valid ||
		strings.TrimSpace(c.Category.String) == "" ||
		!c.Unit.Valid ||
		!c.Calories.Valid ||
		!c.Protein.Valid ||
		!c.Fat.Valid ||
		!c.Carbs.Valid {
		return ErrMappingIncomplete
	}

	switch c.Unit.String {
	case "g", "ml", "pcs":
		return nil
	default:
		return ErrMappingIncomplete
	}
}
