package handler

import (
	"net/http"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type InventoryHandler struct{}

func NewInventoryHandler() *InventoryHandler {
	return &InventoryHandler{}
}

func (h *InventoryHandler) GetUserInventory(c *gin.Context) {
	now := time.Now()
	expDate := now.AddDate(0, 0, 7)

	mockInventory := []domain.UserInventory{
		{
			ID:             1,
			UserID:         1,
			IngredientID:   10,
			Quantity:       1.5,
			Unit:           "л",
			ExpirationDate: &expDate,
		},
		{
			ID:             2,
			UserID:         1,
			IngredientID:   15,
			Quantity:       10,
			Unit:           "шт",
			ExpirationDate: nil,
		},
	}

	c.JSON(http.StatusOK, mockInventory)
}

func (h *InventoryHandler) AddItem(c *gin.Context) {
	var req dto.AddInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mockResponse := dto.InventoryResponse{
		ID:             100,
		UserID:         1,
		IngredientID:   req.IngredientID,
		Quantity:       req.Quantity,
		Unit:           req.Unit,
		ExpirationDate: req.ExpirationDate,
	}

	c.JSON(http.StatusCreated, mockResponse)
}

func (h *InventoryHandler) UpdateItem(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "item updated successfully",
		"id":      id,
	})
}


func (h *InventoryHandler) DeleteItem(c *gin.Context) {
	id := c.Param("id")

	c.JSON(http.StatusOK, gin.H{
		"message": "item deleted successfully",
		"id":      id,
	})
}
