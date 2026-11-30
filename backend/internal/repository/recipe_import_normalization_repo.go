package repository

import (
	"context"
	"fmt"
)

type PendingRecipeImport struct {
	ID      int64  `db:"id"`
	Payload []byte `db:"payload"`
}

type IngredientLookup struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	BaseUnit string `db:"base_unit"`
}

type IngredientImportAlias struct {
	SourceName   string `db:"source_name"`
	IngredientID int64  `db:"ingredient_id"`
	BaseUnit     string `db:"base_unit"`
}

type RecipeIngredientDraft struct {
	ImportID      int64
	Position      int
	SourceName    string
	SourceMeasure string
	IngredientID  *int64
	Quantity      *string
	Unit          *string
}

// GetPendingImports возвращает импортированные рецепты,
// которые ещё не опубликованы.
func (r *RecipeImportRepository) GetPendingImports(
	ctx context.Context,
	provider string,
	limit int,
	importID int64,
) ([]PendingRecipeImport, error) {
	const query = `
		SELECT id, payload
		FROM recipe_imports
		WHERE provider = $1
		  AND status = 'pending_review'
		  AND recipe_id IS NULL
		  AND ($3::bigint = 0 OR id = $3)
		ORDER BY id
		LIMIT $2
	`

	result := make([]PendingRecipeImport, 0)

	err := r.db.SelectContext(
		ctx,
		&result,
		query,
		provider,
		limit,
		importID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load pending imports: %w", err,
		)
	}

	return result, nil
}

// GetIngredientCatalog возвращает канонические
// ингредиенты SmartChef.
func (r *RecipeImportRepository) GetIngredientCatalog(
	ctx context.Context,
) ([]IngredientLookup, error) {
	const query = `
		SELECT id, name, base_unit
		FROM ingredients
		ORDER BY id
	`

	var result []IngredientLookup

	if err := r.db.SelectContext(
		ctx,
		&result,
		query,
	); err != nil {
		return nil, fmt.Errorf(
			"load ingredient catalog: %w", err,
		)
	}

	return result, nil
}

// GetImportAliases возвращает вручную подтверждённые
// соответствия названий внешнего источника.
func (r *RecipeImportRepository) GetImportAliases(
	ctx context.Context,
	provider string,
) ([]IngredientImportAlias, error) {
	const query = `
		SELECT
			a.source_name,
			a.ingredient_id,
			i.base_unit
		FROM recipe_import_ingredient_aliases a
		JOIN ingredients i
			ON i.id = a.ingredient_id
		WHERE a.provider = $1
	`

	var result []IngredientImportAlias

	if err := r.db.SelectContext(
		ctx,
		&result,
		query,
		provider,
	); err != nil {
		return nil, fmt.Errorf(
			"load ingredient aliases: %w", err,
		)
	}

	return result, nil
}

// SaveIngredientDraft сохраняет промежуточный ингредиент.
// Уже подтверждённые строки не перезаписываются.
//
// При повторном запуске можно заполнить ранее
// неизвестные поля, например после добавления алиаса.
func (r *RecipeImportRepository) SaveIngredientDraft(
	ctx context.Context,
	draft RecipeIngredientDraft,
) error {
	const query = `
		INSERT INTO recipe_import_ingredient_drafts (
			import_id,
			position,
			source_name,
			source_measure,
			ingredient_id,
			quantity,
			unit,
			verified
		)
		VALUES (
			$1, $2, $3, $4, $5, $6::numeric, $7, FALSE
		)
		ON CONFLICT (import_id, position)
		DO UPDATE SET
			ingredient_id = COALESCE(
				recipe_import_ingredient_drafts.ingredient_id,
				EXCLUDED.ingredient_id
			),
			quantity = COALESCE(
				recipe_import_ingredient_drafts.quantity,
				EXCLUDED.quantity
			),
			unit = COALESCE(
				recipe_import_ingredient_drafts.unit,
				EXCLUDED.unit
			)
		WHERE recipe_import_ingredient_drafts.verified = FALSE
		  AND recipe_import_ingredient_drafts.source_name =
		      EXCLUDED.source_name
		  AND recipe_import_ingredient_drafts.source_measure =
		      EXCLUDED.source_measure
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		draft.ImportID,
		draft.Position,
		draft.SourceName,
		draft.SourceMeasure,
		draft.IngredientID,
		draft.Quantity,
		draft.Unit,
	)

	if err != nil {
		return fmt.Errorf(
			"save ingredient draft: %w", err,
		)
	}

	return nil
}
