package handler

import (
	"net/http"

	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type MealPlanHandler struct{}

func NewMealPlanHandler() *MealPlanHandler {
	return &MealPlanHandler{}
}

func (h *MealPlanHandler) GetMealPlans(c *gin.Context) {
	mockPlans := []dto.MealPlanResponse{
		{ID: 1, UserID: 1, Date: "2026-11-01", MealType: "breakfast", RecipeID: 1},
		{ID: 2, UserID: 1, Date: "2026-11-01", MealType: "dinner", RecipeID: 2},
	}

	c.JSON(http.StatusOK, mockPlans)
}

func (h *MealPlanHandler) CreateMealPlan(c *gin.Context) {
	var req dto.CreateMealPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mockResponse := dto.MealPlanResponse{
		ID:       3,
		UserID:   1,
		Date:     req.Date,
		MealType: req.MealType,
		RecipeID: req.RecipeID,
	}

	c.JSON(http.StatusCreated, mockResponse)
}