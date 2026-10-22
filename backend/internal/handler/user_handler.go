package handler

import (
	"net/http"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	mockUserResponse := dto.UserResponse{
		ID:         1,
		Email:      "test@example.com",
		FamilySize: 3,
	}
	c.JSON(http.StatusOK, mockUserResponse)
}

func (h *UserHandler) GetRestrictions(c *gin.Context) {
	mockRestrictions := []domain.UserRestriction{
		{ID: 1, UserID: 1, Type: "allergy", Value: "орехи"},
		{ID: 2, UserID: 1, Type: "diet", Value: "вегетарианство"},
	}
	c.JSON(http.StatusOK, mockRestrictions)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.UserResponse{
		ID:         2,
		Email:      req.Email,
		FamilySize: req.FamilySize,
	}
	c.JSON(http.StatusCreated, response)
}

func (h *UserHandler) AddRestriction(c *gin.Context) {
	var req dto.AddRestrictionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mockRestriction := domain.UserRestriction{
		ID:     3,
		UserID: 1,
		Type:   req.Type,
		Value:  req.Value,
	}
	c.JSON(http.StatusCreated, mockRestriction)
}
