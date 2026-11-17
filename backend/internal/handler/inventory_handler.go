package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"

	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	repo *repository.InventoryRepository
}

func NewInventoryHandler(repo *repository.InventoryRepository) *InventoryHandler {
	return &InventoryHandler{repo: repo}
}

func (h *InventoryHandler) GetUserInventory(c *gin.Context) {
	userID, ok := currentInventoryUserID(c)
	if !ok {
		return
	}

	items, err := h.repo.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		log.Printf("get user inventory: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	response := make([]dto.InventoryResponse, 0, len(items))
	for _, item := range items {
		response = append(response, inventoryResponse(item))
	}

	c.JSON(http.StatusOK, response)
}

func (h *InventoryHandler) AddItem(c *gin.Context) {
	userID, ok := currentInventoryUserID(c)
	if !ok {
		return
	}

	var req dto.AddInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := &domain.UserInventory{
		UserID:         userID,
		IngredientID:   req.IngredientID,
		Quantity:       req.Quantity,
		Unit:           req.Unit,
		ExpirationDate: req.ExpirationDate,
	}
	created, err := h.repo.Create(c.Request.Context(), item)
	if err != nil {
		if errors.Is(err, repository.ErrIngredientNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ingredient not found"})
			return
		}
		if errors.Is(err, repository.ErrIngredientUnitMismatch) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unit must match ingredient base unit"})
			return
		}

		log.Printf("create inventory item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusCreated, inventoryResponse(*created))
}

func (h *InventoryHandler) UpdateItem(c *gin.Context) {
	userID, ok := currentInventoryUserID(c)
	if !ok {
		return
	}

	id, err := parseInventoryID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inventory id"})
		return
	}

	var req dto.UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Quantity == nil && req.Unit == nil && !req.ExpirationDate.Present {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
		return
	}
	if req.Unit != nil && *req.Unit == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unit is required"})
		return
	}

	item, err := h.repo.Update(
		c.Request.Context(),
		userID,
		id,
		req.Quantity,
		req.Unit,
		req.ExpirationDate.Present,
		req.ExpirationDate.Value,
	)
	if err != nil {
		if errors.Is(err, repository.ErrIngredientUnitMismatch) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unit must match ingredient base unit"})
			return
		}

		log.Printf("update inventory item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "inventory item not found"})
		return
	}

	c.JSON(http.StatusOK, inventoryResponse(*item))
}

func (h *InventoryHandler) DeleteItem(c *gin.Context) {
	userID, ok := currentInventoryUserID(c)
	if !ok {
		return
	}

	id, err := parseInventoryID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inventory id"})
		return
	}

	deleted, err := h.repo.Delete(c.Request.Context(), userID, id)
	if err != nil {
		log.Printf("delete inventory item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "inventory item not found"})
		return
	}

	c.Status(http.StatusNoContent)
}

func currentInventoryUserID(c *gin.Context) (int64, bool) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return 0, false
	}

	return principal.UserID, true
}

func parseInventoryID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid inventory id")
	}

	return id, nil
}

func inventoryResponse(item domain.UserInventory) dto.InventoryResponse {
	return dto.InventoryResponse{
		ID:             item.ID,
		UserID:         item.UserID,
		IngredientID:   item.IngredientID,
		Quantity:       item.Quantity,
		Unit:           item.Unit,
		ExpirationDate: item.ExpirationDate,
	}
}
