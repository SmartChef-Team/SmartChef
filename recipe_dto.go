package dto

import "smartchef/internal/domain"

type RecipeResponse struct {
	ID           int64         `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	CookingTime  int           `json:"cooking_time"`
	BasePortions int           `json:"base_portions"`
	Instructions []domain.Step `json:"instructions"`
	ImageURL     string        `json:"image_url"`
	IsGenerated  bool          `json:"is_generated"`
}

type CreateRecipeRequest struct {
	Title        string        `json:"title" binding:"required"`
	Description  string        `json:"description"`
	CookingTime  int           `json:"cooking_time" binding:"required,gt=0"`
	BasePortions int           `json:"base_portions" binding:"required,gt=0"`
	Instructions []domain.Step `json:"instructions" binding:"required"`
	ImageURL     string        `json:"image_url"`
	IsGenerated  bool          `json:"is_generated"`
}