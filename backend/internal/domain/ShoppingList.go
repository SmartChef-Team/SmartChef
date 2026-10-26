package domain

import "time"

type ShoppingList struct {
	Id          int64     `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	UserID      int64     `db:"user_id" json:"user_id"`
	Status      string    `db:"status" json:"status"` //Draft/Create/In_progress/Complete
	CreateAt    time.Time `db:"create_at" json:"create_at"`
	UpdateAt    time.Time `db:"update_at" json:"update_at"`
}

type ShoppingListsItem struct {
	Id             int64 `db:"id" json:"id"`
	ShoppingListId int64 `db:"shopping_list_id" json:"shopping_list_id"`
	IngredientId   int64 `db:"ingredient_id" json:"ingredient_id"`
	QuantityToBuy  int64 `db:"quantity" json:"quantity"`
	IsBought       bool  `db:"is_bought" json:"is_bought"`
	IsDeleted      bool  `db:"is_deleted" json:"is_deleted"`
}
