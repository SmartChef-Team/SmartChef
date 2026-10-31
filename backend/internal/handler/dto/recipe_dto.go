package dto

type StepResponse struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type RecipeResponse struct {
	ID           int64          `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	CookingTime  int            `json:"cooking_time"`
	BasePortions int            `json:"base_portions"`
	Instructions []StepResponse `json:"instructions"` // Используем DTO-структуру
	ImageURL     string         `json:"image_url"`
	IsGenerated  bool           `json:"is_generated"`
}

type CreateRecipeRequest struct {
	Title        string         `json:"title" binding:"required"`
	Description  string         `json:"description"`
	CookingTime  int            `json:"cooking_time" binding:"required,gt=0"`
	BasePortions int            `json:"base_portions" binding:"required,gt=0"`
	Instructions []StepResponse `json:"instructions" binding:"required,min=1"` // min=1 - хотя бы 1 шаг
	ImageURL     string         `json:"image_url"`
	IsGenerated  bool           `json:"is_generated"`
}
