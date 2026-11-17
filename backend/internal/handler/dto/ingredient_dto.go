package dto

type ListCategoryRequest struct {
	Search string `form:"search"`
}

type CategoryResponse struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}

type ListIngredientRequest struct {
	Search     string `form:"search"`
	CategoryId int64  `form:"category_id" binding:"gte=0"`
	Limit      int    `form:"limit,default=20" binding:"gte=1,lte=100"`
	Offset     int    `form:"offset" binding:"gte=0"`
}

type IngredientResponse struct {
	Id              int64   `json:"id"`
	Name            string  `json:"name"`
	CategoryId      int64   `json:"category_id"`
	BaseUnit        string  `json:"base_unit"`
	CaloriesPer100g float64 `json:"calories_per_100g"`
	ProteinPer100g  float64 `json:"protein_per_100g"`
	FatPer100g      float64 `json:"fat_per_100g"`
	CarbsPer100g    float64 `json:"carbs_per_100g"`
}
