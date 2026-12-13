package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"smartchef/internal/middleware"
	"smartchef/internal/repository"
	"smartchef/internal/service"

	"github.com/gin-gonic/gin"
)

// ShoppingListHandler обрабатывает
// HTTP-запросы к спискам покупок.
type ShoppingListHandler struct {
	service *service.ShoppingListGenerationService
}

func NewShoppingListHandler(
	shoppingService *service.ShoppingListGenerationService,
) *ShoppingListHandler {
	return &ShoppingListHandler{
		service: shoppingService,
	}
}

// GenerateShoppingListRequest — входные данные
// для создания списка покупок.
//
// user_id не передаётся клиентом.
// Пользователь определяется по JWT.
type GenerateShoppingListRequest struct {
	MenuID int64 `json:"menu_id" binding:"required,gt=0"`
}

// Generate создаёт список покупок
// для сохранённого меню пользователя.
//
// POST /api/v1/shopping-lists/generate
func (h *ShoppingListHandler) Generate(
	c *gin.Context,
) {
	principal, ok := middleware.CurrentPrincipal(c)

	if !ok {
		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"error": "authentication required",
			},
		)
		return
	}

	var req GenerateShoppingListRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "invalid menu_id",
			},
		)
		return
	}

	// Сервис сам проверяет принадлежность
	// меню текущему пользователю.
	list, err := h.service.Generate(
		c.Request.Context(),
		principal.UserID,
		req.MenuID,
	)

	if err != nil {
		writeShoppingListError(c, err)
		return
	}

	c.JSON(http.StatusCreated, list)
}

// GetByID возвращает сохранённый список
// покупок текущего пользователя.
//
// GET /api/v1/shopping-lists/:id
func (h *ShoppingListHandler) GetByID(
	c *gin.Context,
) {
	principal, ok := middleware.CurrentPrincipal(c)

	if !ok {
		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"error": "authentication required",
			},
		)
		return
	}

	listID, err := parseShoppingListID(
		c.Param("id"),
	)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "invalid shopping list id",
			},
		)
		return
	}

	list, err := h.service.GetByID(
		c.Request.Context(),
		principal.UserID,
		listID,
	)

	if err != nil {
		writeShoppingListError(c, err)
		return
	}

	c.JSON(http.StatusOK, list)
}

// parseShoppingListID проверяет ID из URL.
func parseShoppingListID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)

	if err != nil || id <= 0 {
		return 0, errors.New(
			"invalid shopping list id",
		)
	}

	return id, nil
}

// writeShoppingListError преобразует
// ошибки сервиса в HTTP-ответы.
func writeShoppingListError(
	c *gin.Context,
	err error,
) {
	switch {
	case errors.Is(
		err,
		repository.ErrShoppingMenuNotFound,
	):
		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "menu not found",
			},
		)

	case errors.Is(
		err,
		repository.ErrShoppingListNotFound,
	):
		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "shopping list not found",
			},
		)

	case errors.Is(
		err,
		repository.ErrShoppingListAlreadyExists,
	):
		c.JSON(
			http.StatusConflict,
			gin.H{
				"error": "shopping list already exists for this menu",
			},
		)

	case errors.Is(
		err,
		repository.ErrMenuRequiresRegeneration,
	):
		c.JSON(
			http.StatusConflict,
			gin.H{
				"error": "menu requires regeneration",
			},
		)

	case errors.Is(
		err,
		service.ErrInvalidShoppingCalculation,
	):
		c.JSON(
			http.StatusUnprocessableEntity,
			gin.H{
				"error": "invalid shopping calculation data",
			},
		)

	default:
		// Подробности ошибки сохраняем
		// только в логах сервера.
		log.Printf(
			"shopping list operation failed: %v",
			err,
		)

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": "internal server error",
			},
		)
	}
}

func (h *ShoppingListHandler) RefreshPrices(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}
	id, err := parseShoppingListID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid shopping list id"})
		return
	}
	list, err := h.service.RefreshPrices(c.Request.Context(), principal.UserID, id)
	if err != nil {
		writeShoppingListError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
