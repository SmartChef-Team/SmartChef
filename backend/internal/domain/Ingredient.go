package domain

type Ingredient struct { //Глобальный справочник для всех продуктов
	ID              int64   `db:"id" json:"id"`
	Name            string  `db:"name" json:"name"`
	CategoryID      int64   `db:"category_id" json:"category_id"`
	BaseUnit        string  `db:"base_unit" json:"base_unit"`
	CaloriesPer100g float64 `db:"calories_per_100g" json:"calories_per_100g"`
	ProteinPer100g  float64 `db:"protein_per_100g" json:"protein_per_100g"`
	FatPer100g      float64 `db:"fat_per_100g" json:"fat_per_100g"`
	CarbsPer100g    float64 `db:"carbs_per_100g" json:"carbs_per_100g"`
}

type IngredientAlias struct { //Синонимы игридиентов
	ID           int64  `db:"id" json:"id"`
	Name         string `db:"name" json:"name"` //Альтернативное название продукта
	IngredientID int64  `db:"ingredient_id" json:"ingredient_id"`
}

type Category struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type RecipeIngredient struct {
	ID           int64  `db:"id" json:"id"`
	RecieptID    int64  `db:"name" json:"name"`
	IngredientID int64  `db:"ingredient_id" json:"ingredient_id"`
	Quantity     string `db:"quantity" json:"quantity"`
	BaseUnit     string `db:"base_unit" json:"base_unit"`
}
