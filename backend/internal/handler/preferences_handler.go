package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"smartchef/internal/middleware"
	"smartchef/internal/repository"

	"github.com/gin-gonic/gin"
)

type PreferencesHandler struct {
	repo *repository.PreferencesRepository
}

func NewPreferencesHandler(repo *repository.PreferencesRepository) *PreferencesHandler {
	return &PreferencesHandler{repo}
}

func preferenceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrPreferenceExists):
		c.JSON(http.StatusConflict, gin.H{"error": "Запись уже существует"})
	case errors.Is(err, repository.ErrUnknownAppliance):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неизвестный код техники"})
	case errors.Is(err, repository.ErrIngredientNotFound), errors.Is(err, sql.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{"error": "Запись не найдена"})
	default:
		log.Printf("user preferences: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка базы данных"})
	}
}

func (h *PreferencesHandler) Favorites(c *gin.Context) {
	p, _ := middleware.CurrentPrincipal(c) // protected by requireAuth + RequireSameUserID
	ids, err := h.repo.Favorites(c.Request.Context(), p.UserID)
	if err != nil {
		preferenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ingredient_ids": ids})
}

func (h *PreferencesHandler) AddFavorite(c *gin.Context) {
	p, _ := middleware.CurrentPrincipal(c)
	var req struct {
		ID int64 `json:"ingredient_id" binding:"required,gt=0"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ingredient_id"})
		return
	}
	if err := h.repo.AddFavorite(c.Request.Context(), p.UserID, req.ID); err != nil {
		preferenceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, req)
}

func (h *PreferencesHandler) DeleteFavorite(c *gin.Context) {
	p, _ := middleware.CurrentPrincipal(c)
	id, err := strconv.ParseInt(c.Param("ingredientId"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ingredient id"})
		return
	}
	if err = h.repo.DeleteFavorite(c.Request.Context(), p.UserID, id); err != nil {
		preferenceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *PreferencesHandler) Appliances(c *gin.Context) {
	data, err := h.repo.Appliances(c.Request.Context())
	if err != nil {
		preferenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, data)
}

type KitchenSettings struct {
	IDs []string `json:"appliance_ids" binding:"required,dive,required"`
}

func (h *PreferencesHandler) Kitchen(c *gin.Context) {
	p, _ := middleware.CurrentPrincipal(c)
	ids, err := h.repo.Kitchen(c.Request.Context(), p.UserID)
	if err != nil {
		preferenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, KitchenSettings{IDs: ids})
}

func (h *PreferencesHandler) ReplaceKitchen(c *gin.Context) {
	p, _ := middleware.CurrentPrincipal(c)
	var req KitchenSettings
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid appliance_ids"})
		return
	}
	ids, err := h.repo.ReplaceKitchen(c.Request.Context(), p.UserID, req.IDs)
	if err != nil {
		preferenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, KitchenSettings{IDs: ids})
}
