package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

var ErrRecipeImportLocked = errors.New(
	"reviewed recipe import cannot be overwritten",
)

type RecipeImportInput struct {
	Provider   string
	ExternalID string
	Title      string
	Payload    json.RawMessage
}

type RecipeImportResult struct {
	ID         int64  `json:"id"`
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
}

type RecipeImportRepository struct {
	db *sqlx.DB
}

func NewRecipeImportRepository(
	db *sqlx.DB,
) *RecipeImportRepository {
	return &RecipeImportRepository{
		db: db,
	}
}

// SavePending сохраняет рецепт на проверку.
//
// Повторный импорт обновляет запись, пока она
// находится в статусе pending_review.
//
// Уже проверенные записи не перезаписываются.
func (r *RecipeImportRepository) SavePending(
	ctx context.Context,
	input RecipeImportInput,
) (*RecipeImportResult, error) {
	if strings.TrimSpace(input.Provider) == "" ||
		strings.TrimSpace(input.ExternalID) == "" ||
		strings.TrimSpace(input.Title) == "" ||
		!json.Valid(input.Payload) {
		return nil, errors.New(
			"invalid recipe import data",
		)
	}

	const query = `
		INSERT INTO recipe_imports (
			provider,
			external_id,
			title,
			payload,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4::jsonb,
			'pending_review'
		)
		ON CONFLICT (provider, external_id)
		DO UPDATE SET
			title = EXCLUDED.title,
			payload = EXCLUDED.payload,
			updated_at = NOW()
		WHERE recipe_imports.status = 'pending_review'
  			AND recipe_imports.recipe_id IS NULL
		RETURNING
			id,
			provider,
			external_id,
			title,
			status
	`

	var result RecipeImportResult

	err := r.db.QueryRowxContext(
		ctx,
		query,
		input.Provider,
		input.ExternalID,
		input.Title,
		string(input.Payload),
	).Scan(
		&result.ID,
		&result.Provider,
		&result.ExternalID,
		&result.Title,
		&result.Status,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRecipeImportLocked
	}

	if err != nil {
		return nil, fmt.Errorf(
			"save imported recipe: %w", err,
		)
	}

	return &result, nil
}
