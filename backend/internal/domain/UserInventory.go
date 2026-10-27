package domain

import "time"

type UserInventory struct {
	ID             int64      `db:"id" json:"id"`
	UserID         int64      `db:"user_id" json:"user_id"`
	IngredientID   int64      `db:"ingredient_id" json:"ingredient_id"`
	Quantity       float64    `db:"quantity" json:"quantity"`
	Unit           string     `db:"unit" json:"unit"`
	ExpirationDate *time.Time `db:"expiration_date" json:"expiration_date"`
}
