package domain

type Step struct {
	Number int    `db:"number" json:"number"`
	Text   string `db:"text" json:"text"`
}

type Recipe struct {
	ID           int64  `db:"id" json:"id"`
	Title        string `db:"title" json:"title"`
	Description  string `db:"description" json:"description"`
	CookingTime  int    `db:"cooking_time" json:"cooking_time"`
	BasePortions int    `db:"base_portions" json:"base_portions"`
	Instructions []Step `db:"instructions" json:"instructions"`
	ImageURL     string `db:"image_url" json:"image_url"`
	IsGenerated  bool   `db:"is_generated" json:"is_generated"`
}