package repository

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

var (
	ErrPreferenceExists = errors.New("preference already saved")
	ErrUnknownAppliance = errors.New("unknown appliance")
)

type PreferencesRepository struct{ db *sqlx.DB }

func NewPreferencesRepository(db *sqlx.DB) *PreferencesRepository { return &PreferencesRepository{db} }

func (r *PreferencesRepository) Favorites(ctx context.Context, user int64) ([]int64, error) {
	ids := []int64{}
	err := r.db.SelectContext(ctx, &ids, "SELECT ingredient_id FROM user_favorites WHERE user_id=$1 ORDER BY ingredient_id", user)
	return ids, err
}

func (r *PreferencesRepository) AddFavorite(ctx context.Context, user, ingredient int64) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO user_favorites(user_id, ingredient_id) VALUES ($1,$2)", user, ingredient)
	var pg *pq.Error
	if errors.As(err, &pg) {
		switch string(pg.Code) {
		case "23505":
			return ErrPreferenceExists
		case "23503":
			return ErrIngredientNotFound
		}
	}
	return err
}

func (r *PreferencesRepository) DeleteFavorite(ctx context.Context, user, ingredient int64) error {
	var deleted int64
	return r.db.QueryRowContext(ctx, "DELETE FROM user_favorites WHERE user_id=$1 AND ingredient_id=$2 RETURNING ingredient_id", user, ingredient).Scan(&deleted)
}

type Appliance struct {
	ID          string `db:"id" json:"id"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
}

func (r *PreferencesRepository) Appliances(ctx context.Context) ([]Appliance, error) {
	list := []Appliance{}
	err := r.db.SelectContext(ctx, &list, "SELECT id,name,description FROM kitchen_appliances ORDER BY display_order")
	return list, err
}

const readKitchen = `SELECT k.appliance_id FROM user_kitchen_appliances k
 JOIN kitchen_appliances a ON a.id=k.appliance_id WHERE k.user_id=$1 ORDER BY a.display_order`

func (r *PreferencesRepository) Kitchen(ctx context.Context, user int64) ([]string, error) {
	ids := []string{}
	err := r.db.SelectContext(ctx, &ids, readKitchen, user)
	return ids, err
}

func (r *PreferencesRepository) ReplaceKitchen(ctx context.Context, user int64, ids []string) ([]string, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Serialize replacements even when the previous selection was empty.
	var owner int64
	if err = tx.GetContext(ctx, &owner, "SELECT id FROM users WHERE id=$1 FOR UPDATE", user); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM user_kitchen_appliances WHERE user_id=$1", user); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO user_kitchen_appliances(user_id, appliance_id)
 SELECT DISTINCT $1::bigint, id FROM unnest($2::text[]) AS selection(id)`, user, pq.Array(ids))
	if err != nil {
		var pg *pq.Error
		if errors.As(err, &pg) && string(pg.Code) == "23503" {
			return nil, ErrUnknownAppliance
		}
		return nil, err
	}
	result := []string{}
	if err = tx.SelectContext(ctx, &result, readKitchen, user); err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
