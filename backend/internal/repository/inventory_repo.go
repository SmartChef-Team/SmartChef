package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
)

var (
	ErrIngredientNotFound     = errors.New("ingredient not found")
	ErrIngredientUnitMismatch = errors.New("unit does not match ingredient base unit")
)

type InventoryRepository struct {
	db *sqlx.DB
}

func NewInventoryRepository(db *sqlx.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetByUserID(
	ctx context.Context,
	userID int64,
) ([]domain.UserInventory, error) {
	items := make([]domain.UserInventory, 0)

	const query = `
		SELECT id, user_id, ingredient_id, quantity, unit, expiration_date
		FROM user_inventory
		WHERE user_id = $1
		ORDER BY expiration_date ASC NULLS LAST, id ASC
	`

	if err := r.db.SelectContext(ctx, &items, query, userID); err != nil {
		return nil, fmt.Errorf("get user inventory: %w", err)
	}

	return items, nil
}

func (r *InventoryRepository) Create(
	ctx context.Context,
	item *domain.UserInventory,
) (*domain.UserInventory, error) {
	var baseUnit string
	if err := r.db.GetContext(
		ctx,
		&baseUnit,
		"SELECT base_unit FROM ingredients WHERE id = $1",
		item.IngredientID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrIngredientNotFound
		}

		return nil, fmt.Errorf("get ingredient unit: %w", err)
	}

	if item.Unit != baseUnit {
		return nil, fmt.Errorf("%w: expected %q", ErrIngredientUnitMismatch, baseUnit)
	}

	const query = `
		INSERT INTO user_inventory (
			user_id, ingredient_id, quantity, unit, expiration_date
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	if err := r.db.QueryRowxContext(
		ctx,
		query,
		item.UserID,
		item.IngredientID,
		item.Quantity,
		item.Unit,
		item.ExpirationDate,
	).Scan(&item.ID); err != nil {
		return nil, fmt.Errorf("create inventory item: %w", err)
	}

	return item, nil
}

func (r *InventoryRepository) Update(
	ctx context.Context,
	userID int64,
	id int64,
	quantity *float64,
	unit *string,
	expirationDateSet bool,
	expirationDate *time.Time,
) (*domain.UserInventory, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin inventory update: %w", err)
	}
	defer tx.Rollback()

	var baseUnit string
	const checkQuery = `
		SELECT i.base_unit
		FROM user_inventory ui
		JOIN ingredients i ON i.id = ui.ingredient_id
		WHERE ui.id = $1 AND ui.user_id = $2
		FOR UPDATE OF ui
	`
	if err := tx.GetContext(ctx, &baseUnit, checkQuery, id, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find inventory item: %w", err)
	}

	if unit != nil && *unit != baseUnit {
		return nil, fmt.Errorf("%w: expected %q", ErrIngredientUnitMismatch, baseUnit)
	}

	const updateQuery = `
		UPDATE user_inventory
		SET quantity = COALESCE($1, quantity),
		    unit = COALESCE($2, unit),
		    expiration_date = CASE
		        WHEN $3 THEN $4
		        ELSE expiration_date
		    END
		WHERE id = $5 AND user_id = $6
		RETURNING id, user_id, ingredient_id, quantity, unit, expiration_date
	`

	var item domain.UserInventory
	if err := tx.GetContext(
		ctx,
		&item,
		updateQuery,
		quantity,
		unit,
		expirationDateSet,
		expirationDate,
		id,
		userID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("update inventory item: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit inventory update: %w", err)
	}

	return &item, nil
}

func (r *InventoryRepository) Delete(
	ctx context.Context,
	userID int64,
	id int64,
) (bool, error) {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM user_inventory WHERE id = $1 AND user_id = $2",
		id,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("delete inventory item: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get deleted inventory row count: %w", err)
	}

	return rowsAffected > 0, nil
}
