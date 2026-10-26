package handler

import (
	"net/http"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct{}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{}
}
func (h *CategoryHandler) ListCategory(c *gin.Context) {
	moсkCategories := []dto.CategoryResponse{
		{Id: 1, Name: "Vegetables"},
		{Id: 2, Name: "Fruits"},
		{Id: 3, Name: "Milk products"},
	}
	c.JSON(http.StatusOK, moсkCategories)
}

type IngredientHandler struct{}

func NewIngredientHandler() *IngredientHandler {
	return &IngredientHandler{}
}
func (h *IngredientHandler) ListIngredients(c *gin.Context) {
	moсkIngredients := []dto.IngredientResponse{
		{Id: 1, Name: "Tomato", CategoryId: 1, BaseUnit: "kg", CaloriesPer100g: 60, ProteinPer100g: 1, FatPer100g: 1, CarbsPer100g: 1},
		{Id: 1, Name: "Cucumber", CategoryId: 1, BaseUnit: "kg", CaloriesPer100g: 30, ProteinPer100g: 1, FatPer100g: 1, CarbsPer100g: 1},
		{Id: 1, Name: "Apple", CategoryId: 2, BaseUnit: "kg", CaloriesPer100g: 50, ProteinPer100g: 1, FatPer100g: 1, CarbsPer100g: 1},
	}
	c.JSON(http.StatusOK, moсkIngredients)
}
