package domain

import "time"

type MealPlan struct {
	ID       int64     `db:"id" json:"id"`
	UserID   int64     `db:"user_id" json:"user_id"`
	Date     time.Time `db:"date" json:"date"`
	MealType string    `db:"meal_type" json:"meal_type"`
	RecipeID int64     `db:"recipe_id" json:"recipe_id"`
}