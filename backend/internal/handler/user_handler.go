package handler

import (
	"log"
	"net/http"
	"strconv"

	_ "smartchef/internal/database"
	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/repository"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	repo *repository.UserRepository
}

func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id format"})
		return
	}
	user, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	response := dto.UserResponse{
		ID:         user.ID,
		Email:      user.Email,
		FamilySize: user.FamilySize,
		Address:    user.Address,
	}
	c.JSON(http.StatusOK, response)
}

func (h *UserHandler) GetRestrictions(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id format"})
		return
	}
	restrictions, err := h.repo.GetRestrictions(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, restrictions)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword := "hash_" + req.Password

	newUser := &domain.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FamilySize:   req.FamilySize,
		Address:      req.Address,
	}

	createdUser, err := h.repo.Create(c.Request.Context(), newUser)
	if err != nil {
		log.Printf("DB error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}
	response := dto.UserResponse{
		ID:         createdUser.ID,
		Email:      createdUser.Email,
		FamilySize: createdUser.FamilySize,
		Address:    createdUser.Address,
	}
	c.JSON(http.StatusCreated, response)
}

func (h *UserHandler) AddRestriction(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id format"})
		return
	}

	var req dto.AddRestrictionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	restriction := &domain.UserRestriction{
		UserID: id,
		Type:   req.Type,
		Value:  req.Value,
	}

	createdRestriction, err := h.repo.AddRestriction(c.Request.Context(), restriction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not add restriction"})
		return
	}

	c.JSON(http.StatusCreated, createdRestriction)
}
