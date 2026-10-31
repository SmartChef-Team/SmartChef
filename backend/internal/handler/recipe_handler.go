package handler

import (
	"net/http"
	"smartchef/internal/handler/dto"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RecipeHandler struct{}

func NewRecipeHandler() *RecipeHandler {
	return &RecipeHandler{}
}

func (h *RecipeHandler) GetAll(c *gin.Context) {
	mockRecipes := []dto.RecipeResponse{
		{
			ID:           1,
			Title:        "Омлет",
			Description:  "Простой и быстрый завтрак",
			CookingTime:  10,
			BasePortions: 1,
			Instructions: []dto.StepResponse{
				{Number: 1, Text: "Взбить яйца с молоком"},
				{Number: 2, Text: "Вылить на разогретую сковороду и жарить 5 минут"},
			},
			ImageURL:    "https://example.com/omlet.jpg",
			IsGenerated: false,
		},
		{
			ID:           2,
			Title:        "Паста карбонара",
			Description:  "Классическая итальянская паста",
			CookingTime:  25,
			BasePortions: 2,
			Instructions: []dto.StepResponse{
				{Number: 1, Text: "Отварить макароны"},
				{Number: 2, Text: "Обжарить бекон"},
				{Number: 3, Text: "Смешать с соусом и сыром"},
			},
			ImageURL:    "https://example.com/carbonara.jpg",
			IsGenerated: false,
		},
	}
	c.JSON(http.StatusOK, mockRecipes)
}

func (h *RecipeHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	mockRecipe := dto.RecipeResponse{
		ID:           1,
		Title:        "Омлет",
		Description:  "Простой и быстрый завтрак",
		CookingTime:  10,
		BasePortions: 1,
		Instructions: []dto.StepResponse{
			{Number: 1, Text: "Взбить яйца с молоком"},
			{Number: 2, Text: "Вылить на разогретую сковороду и жарить 5 минут"},
		},
		ImageURL:    "https://example.com/omlet.jpg",
		IsGenerated: false,
	}

	if parsedID, err := strconv.ParseInt(id, 10, 64); err == nil {
		mockRecipe.ID = parsedID
	}

	c.JSON(http.StatusOK, mockRecipe)
}

func (h *RecipeHandler) Create(c *gin.Context) {
	var req dto.CreateRecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.RecipeResponse{
		ID:           3,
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
