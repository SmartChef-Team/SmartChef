package handler

import (
	"net/http"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type RecipeHandler struct{}

func NewRecipeHandler() *RecipeHandler {
	return &RecipeHandler{}
}

func (h *RecipeHandler) GetRecipe(c *gin.Context) {
	mockRecipe := dto.RecipeResponse{
		ID:           1,
		Title:        "Омлет",
		Description:  "Простой и быстрый завтрак",
		CookingTime:  10,
		BasePortions: 1,
		Instructions: []domain.Step{
			{Number: 1, Text: "Взбить яйца с молоком"},
			{Number: 2, Text: "Вылить на разогретую сковороду и жарить 5 минут"},
		},
		ImageURL:    "https://example.com/omlet.jpg",
		IsGenerated: false,
	}
	c.JSON(http.StatusOK, mockRecipe)
}

func (h *RecipeHandler) CreateRecipe(c *gin.Context) {
	var req dto.CreateRecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.RecipeResponse{
		ID:           2,
		Title:        req.Title,
		Description:  req.Description,
		CookingTime:  req.CookingTime,
		BasePortions: req.BasePortions,
		Instructions: req.Instructions,
		ImageURL:     req.ImageURL,
		IsGenerated:  req.IsGenerated,
	}
	c.JSON(http.StatusCreated, response)
}