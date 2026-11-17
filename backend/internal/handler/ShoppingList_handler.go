package handler

import (
	"net/http"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type ShoppingListHandler struct{}

func NewShoppingListHandler() *ShoppingListHandler { return &ShoppingListHandler{} }
func (s *ShoppingListHandler) ShoppingList(c *gin.Context) {
	mockShoppingList := []dto.GetShoppingListResponse{
		{ShoppingListID: 1, Name: "Список ингредиентов на выходные"},
		{ShoppingListID: 2, Name: "Список ингредиентов для праздничного пирога"},
		{ShoppingListID: 3, Name: "Список ингредиентов для шашлыка на даче"},
		{ShoppingListID: 4, Name: "Список игредиентов для легких блюд"},
	}
	c.JSON(http.StatusOK, mockShoppingList)
}

type ShoppingListListItemHandler struct{}

func NewShoppingListItemHandler() *ShoppingListListItemHandler { return &ShoppingListListItemHandler{} }
func (s *ShoppingListListItemHandler) ShoppingListListItem(c *gin.Context) {
	mockShoppingListItem := []dto.GetShoppingListItemResponse{
		{ShoppingListID: 1, Name: "Яйца", QuantityToBuy: 10},
		{ShoppingListID: 2, Name: "Молоко", QuantityToBuy: 1000},
		{ShoppingListID: 3, Name: "Колбаса", QuantityToBuy: 500},
		{ShoppingListID: 4, Name: "Сыр", QuantityToBuy: 500},
	}
	c.JSON(http.StatusOK, mockShoppingListItem)
}
