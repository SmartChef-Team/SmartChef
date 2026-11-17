package dto

import (
	"bytes"
	"encoding/json"
	"time"
)

// AddInventoryRequest DTO для добавления/обновления продукта в холодильнике
type AddInventoryRequest struct {
	IngredientID   int64      `json:"ingredient_id" binding:"required"`
	Quantity       float64    `json:"quantity" binding:"required,gt=0"` // Должно быть строго больше 0
	Unit           string     `json:"unit" binding:"required"`
	ExpirationDate *time.Time `json:"expiration_date"` // Необязательное поле
}

// InventoryResponse DTO для ответа клиенту
type InventoryResponse struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	IngredientID   int64      `json:"ingredient_id"`
	Quantity       float64    `json:"quantity"`
	Unit           string     `json:"unit"`
	ExpirationDate *time.Time `json:"expiration_date,omitempty"`
}

// UpdateInventoryRequest DTO для изменения запаса (например, списали часть продукта)
type UpdateInventoryRequest struct {
	Quantity       *float64     `json:"quantity" binding:"omitempty,gt=0"`
	Unit           *string      `json:"unit" binding:"omitempty"`
	ExpirationDate OptionalTime `json:"expiration_date"`
}

type OptionalTime struct {
	Present bool
	Value   *time.Time
}

func (t *OptionalTime) UnmarshalJSON(data []byte) error {
	t.Present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		t.Value = nil
		return nil
	}

	var value time.Time
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	t.Value = &value
	return nil
}
