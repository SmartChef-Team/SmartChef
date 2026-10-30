package dto

// CreateMealPlanRequest DTO для добавления блюда в план питания
type CreateMealPlanRequest struct {
	Date     string `json:"date" binding:"required,datetime=2006-01-02"`
	MealType string `json:"meal_type" binding:"required,oneof=breakfast lunch dinner"`
	RecipeID int64  `json:"recipe_id" binding:"required,gt=0"`
}

// MealPlanResponse DTO для ответа клиенту
type MealPlanResponse struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	Date     string `json:"date"`
	MealType string `json:"meal_type"`
	RecipeID int64  `json:"recipe_id"`
}