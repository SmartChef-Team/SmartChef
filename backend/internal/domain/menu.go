package domain

import "time"

type Menu struct {
	ID             int64      `db:"id" json:"id"`
	UserID         int64      `db:"user_id" json:"user_id"`
	RequestedCount int        `db:"requested_count" json:"requested_count"`
	Status         string     `db:"status" json:"status"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	Items          []MenuItem `db:"-" json:"items"`
}

type MenuItem struct {
	ID                int64   `db:"id" json:"id"`
	RecipeID          int64   `db:"recipe_id" json:"recipe_id"`
	Title             string  `db:"title" json:"title"`
	Position          int     `db:"position" json:"position"`
	Servings          int     `db:"servings" json:"servings"`
	InventoryCoverage float64 `db:"inventory_coverage" json:"inventory_coverage"`
}
