package domain

type Step struct {
	Number int    `db:"number" json:"number"`
	Text   string `db:"text" json:"text"`
}

type RecipeIngredientDetail struct {
	RecipeID     int64   `db:"recipe_id" json:"-"`
	IngredientID int64   `db:"ingredient_id" json:"ingredient_id"`
	Name         string  `db:"name" json:"name"`
	Quantity     float64 `db:"quantity" json:"quantity"`
	Unit         string  `db:"unit" json:"unit"`
}

type Recipe struct {
	Revision     int64  `db:"revision" json:"-"`
	ID           int64  `db:"id" json:"id"`
	Title        string `db:"title" json:"title"`
	Description  string `db:"description" json:"description"`
	CookingTime  int    `db:"cooking_time" json:"cooking_time"`
	BasePortions int    `db:"base_portions" json:"base_portions"`

	Instructions []Step                   `db:"-" json:"instructions"`
	Ingredients  []RecipeIngredientDetail `db:"-" json:"ingredients"`

	ImageURL     string `db:"image_url" json:"image_url"`
	IsGenerated  bool   `db:"is_generated" json:"is_generated"`
	ReviewStatus string `db:"review_status" json:"review_status"`
}
