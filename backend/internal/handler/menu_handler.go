package handler

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"smartchef/internal/domain"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"
	"smartchef/internal/service"

	"github.com/gin-gonic/gin"
)

type MenuGenerator interface {
	Latest(context.Context, int64) (*domain.Menu, error)
	Generate(
		context.Context,
		int64,
		service.GenerateMenuInput,
	) (*domain.Menu, error)

	GetByID(
		context.Context,
		int64,
		int64,
	) (*domain.Menu, error)
}

type MenuHandler struct {
	service MenuGenerator
}

func NewMenuHandler(svc MenuGenerator) *MenuHandler {
	return &MenuHandler{service: svc}
}

type GenerateMenuRequest struct {
	DishCount int `json:"dish_count" binding:"required,min=1,max=10"`

	MaxCookingMinutes int `json:"max_cooking_minutes" binding:"required,gt=0"`

	PreferInventory bool     `json:"prefer_inventory"`
	MealTypes       []string `json:"meal_types" binding:"omitempty,dive,oneof=breakfast lunch dinner snack"`
}

func (h *MenuHandler) Generate(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var req GenerateMenuRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid menu request",
		})
		return
	}

	menu, err := h.service.Generate(
		c.Request.Context(),
		principal.UserID,
		service.GenerateMenuInput{
			DishCount:         req.DishCount,
			MaxCookingMinutes: req.MaxCookingMinutes,
			PreferInventory:   req.PreferInventory,
			MealTypes:         req.MealTypes,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrMenuRequiresRegeneration):
			c.JSON(http.StatusConflict, gin.H{"error": "menu requires regeneration"})
		case errors.Is(err, service.ErrInvalidMenuSelection):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid menu parameters",
			})

		case errors.Is(err, service.ErrUnverifiedMenuRestrictions):
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": "food restrictions require verification",
			})

		case errors.Is(err, service.ErrInsufficientMenuRecipes):
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": "insufficient_recipes",
			})

		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})

		default:
			log.Printf("generate menu: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not generate menu",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, menu)
}

func (h *MenuHandler) GetByID(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var menu *domain.Menu
	var err error
	if c.Param("id") == "latest" {
		menu, err = h.service.Latest(c.Request.Context(), principal.UserID)
	} else {
		id, e := strconv.ParseInt(c.Param("id"), 10, 64)
		if e != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid menu id"})
			return
		}
		menu, err = h.service.GetByID(c.Request.Context(), principal.UserID, id)
	}
	if errors.Is(err, repository.ErrMenuRequiresRegeneration) {
		c.JSON(http.StatusConflict, gin.H{"error": "menu requires regeneration"})
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "menu not found",
		})
		return
	}

	if err != nil {
		log.Printf("get menu: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not load menu",
		})
		return
	}

	c.JSON(http.StatusOK, menu)
}
