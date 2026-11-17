package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
)

type CategoryReader interface {
	GetAll(context.Context, string) ([]domain.Category, error)
}

type CategoryHandler struct{ repo CategoryReader }

func NewCategoryHandler(repo CategoryReader) *CategoryHandler { return &CategoryHandler{repo: repo} }

func (h *CategoryHandler) ListCategory(c *gin.Context) {
	var req dto.ListCategoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query parameters"})
		return
	}
	categories, err := h.repo.GetAll(c.Request.Context(), req.Search)
	if err != nil {
		log.Printf("ListCategory: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	response := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		response = append(response, dto.CategoryResponse{Id: category.ID, Name: category.Name})
	}
	c.JSON(http.StatusOK, response)
}

type IngredientReader interface {
	GetAll(context.Context, string, int64, int, int) ([]domain.Ingredient, error)
}

type IngredientHandler struct{ repo IngredientReader }

func NewIngredientHandler(repo IngredientReader) *IngredientHandler {
	return &IngredientHandler{repo: repo}
}

func (h *IngredientHandler) ListIngredients(c *gin.Context) {
	var req dto.ListIngredientRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query parameters"})
		return
	}
	ingredients, err := h.repo.GetAll(c.Request.Context(), req.Search, req.CategoryId, req.Limit, req.Offset)
	if err != nil {
		log.Printf("ListIngredients: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	response := make([]dto.IngredientResponse, 0, len(ingredients))
	for _, ingredient := range ingredients {
		response = append(response, dto.IngredientResponse{
			Id: ingredient.ID, Name: ingredient.Name, CategoryId: ingredient.CategoryID,
			BaseUnit: ingredient.BaseUnit, CaloriesPer100g: ingredient.CaloriesPer100g,
			ProteinPer100g: ingredient.ProteinPer100g, FatPer100g: ingredient.FatPer100g,
			CarbsPer100g: ingredient.CarbsPer100g,
		})
	}
	c.JSON(http.StatusOK, response)
}
