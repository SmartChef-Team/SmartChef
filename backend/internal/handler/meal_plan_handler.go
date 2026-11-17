package handler

import (
	"log"
	"net/http"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"

	"github.com/gin-gonic/gin"
)

const mealPlanDateLayout = "2006-01-02"

type MealPlanHandler struct {
	repo *repository.MealPlanRepository
}

func NewMealPlanHandler(repo *repository.MealPlanRepository) *MealPlanHandler {
	return &MealPlanHandler{repo: repo}
}

func (h *MealPlanHandler) GetMealPlans(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	plans, err := h.repo.GetByUserID(c.Request.Context(), principal.UserID)
	if err != nil {
		log.Printf("meal plans: get by user %d: %v", principal.UserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	response := make([]dto.MealPlanResponse, 0, len(plans))
	for _, plan := range plans {
		response = append(response, toMealPlanResponse(plan))
	}

	c.JSON(http.StatusOK, response)
}

func (h *MealPlanHandler) CreateMealPlan(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	var req dto.CreateMealPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	date, err := time.Parse(mealPlanDateLayout, req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	plan := &domain.MealPlan{
		UserID:   principal.UserID,
		Date:     date,
		MealType: req.MealType,
		RecipeID: req.RecipeID,
	}

	created, err := h.repo.Create(c.Request.Context(), plan)
	if err != nil {
		log.Printf("meal plans: create: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create meal plan"})
		return
	}

	c.JSON(http.StatusCreated, toMealPlanResponse(*created))
}

// toMealPlanResponse переводит domain-структуру в DTO.
func toMealPlanResponse(plan domain.MealPlan) dto.MealPlanResponse {
	return dto.MealPlanResponse{
		ID:       plan.ID,
		UserID:   plan.UserID,
		Date:     plan.Date.Format(mealPlanDateLayout),
		MealType: plan.MealType,
		RecipeID: plan.RecipeID,
	}
}
