package dto

type ListCategoryRequest struct {
	Search string `query:"search"`
}
type CategoryResponse struct {
	Id   int    `json:"id" binding:"required"`
	Name string `json:"name" binding:"required"`
}
type ListIngredientRequest struct {
	Search     string `query:"search"`
	CategoryId int    `query:"category_id"`
	Limit      int    `query:"limit"`
	Offset     int    `query:"offset"`
}

type IngredientResponse struct {
	Id              int     `json:"id" binding:"required"`
	Name            string  `json:"name" binding:"required"`
	CategoryId      int     `json:"category_id" binding:"required"`
	BaseUnit        string  `json:"base_unit" binding:"required"`
	CaloriesPer100g float64 `json:"calories_per_100g" binding:"required"`
	ProteinPer100g  float64 `json:"protein_per_100g" binding:"required"`
	FatPer100g      float64 `json:"fat_per_100g" binding:"required"`
	CarbsPer100g    float64 `json:"carbs_per_100g" binding:"required"`
}

//возможно стоит уменьшить блок с IngredientResponse и добавить получение одного ингридиента
