package handler

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"smartchef/internal/domain"

	"github.com/gin-gonic/gin"
)

type RecipeReader interface {
	GetAll(
		context.Context,
		int,
		int,
	) ([]domain.Recipe, error)

	GetByID(
		context.Context,
		int64,
	) (*domain.Recipe, error)
}

type RecipeHandler struct {
	repo RecipeReader
}

func NewRecipeHandler(repo RecipeReader) *RecipeHandler {
	return &RecipeHandler{
		repo: repo,
	}
}

// GetAll возвращает каталог опубликованных рецептов.
func (h *RecipeHandler) GetAll(c *gin.Context) {
	limit, err := strconv.Atoi(
		c.DefaultQuery("limit", "20"),
	)

	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid limit",
		})
		return
	}

	offset, err := strconv.Atoi(
		c.DefaultQuery("offset", "0"),
	)

	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid offset",
		})
		return
	}

	recipes, err := h.repo.GetAll(
		c.Request.Context(),
		limit,
		offset,
	)

	if err != nil {
		log.Printf("get recipes: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "database error",
		})
		return
	}

	c.JSON(http.StatusOK, recipes)
}

// GetByID возвращает один опубликованный рецепт.
func (h *RecipeHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid recipe id",
		})
		return
	}

	recipe, err := h.repo.GetByID(
		c.Request.Context(),
		id,
	)

	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "recipe not found",
		})
		return
	}

	if err != nil {
		log.Printf("get recipe %d: %v", id, err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "database error",
		})
		return
	}

	c.JSON(http.StatusOK, recipe)
}
