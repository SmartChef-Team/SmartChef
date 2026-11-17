package dto

type CreateShoppingListRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description" binding:"required"`
	UserId        int    `json:"user_id" binding:"required"`
	IngredientID  int    `json:"ingredient_id" binding:"required"`
	QuantityToBuy int    `json:"quantity_to_buy" binding:"required"`
}
type CreateShoppingListResponse struct {
	ID int `json:"id"`
}

type UpdateShoppingListRequest struct {
	ShoppingListID int    `json:"shopping_list_id" binding:"required"`
	Name           string `json:"name" binding:"required"`
	Description    string `json:"description" binding:"required"`
	UserId         int    `json:"user_id" binding:"required"`
	IngredientID   int    `json:"ingredient_id" binding:"required"`
	QuantityToBuy  int    `json:"quantity_to_buy" binding:"required"`
}

type UpdateShoppingListResponse struct {
	ShoppingListID int `json:"shopping_list_id"`
}

type DeleteShoppingListRequest struct {
	ShoppingListID int `json:"shopping_list_id" binding:"required"`
}

type DeleteShoppingListResponse struct {
	ShoppingListID int `json:"shopping_list_id"`
}
type GetShoppingListRequest struct {
	Search string `json:"search" binding:"required"`
	Filter string `json:"filter" binding:"required"`
	Limit  int    `json:"limit" binding:"required"`
	Offset int    `json:"offset" binding:"required"`
}
type GetShoppingListResponse struct {
	ShoppingListID int    `json:"shopping_list_id"`
	Name           string `json:"name"`
}
type GetShoppingListItemRequest struct {
	ShoppingListID int `json:"shopping_list_id" binding:"required"`
}

type GetShoppingListItemResponse struct {
	ShoppingListID int    `json:"shopping_list_id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	IngredientID   int    `json:"ingredient_id"`
	QuantityToBuy  int    `json:"quantity_to_buy"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	UserID         int    `json:"user_id"`
}
