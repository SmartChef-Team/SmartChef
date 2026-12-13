package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

type UserProfileStore interface {
	DeleteRestriction(context.Context, int64, int64) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetRestrictions(ctx context.Context, userID int64) ([]domain.UserRestriction, error)
	AddRestriction(ctx context.Context, restriction *domain.UserRestriction) (*domain.UserRestriction, error)
	UpdateProfile(ctx context.Context, userID int64, name *string, familySize *int, address *string) (*domain.User, error)
}

type UserHandler struct {
	repo UserProfileStore
}

func NewUserHandler(repo UserProfileStore) *UserHandler {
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
		ID:              user.ID,
		Email:           user.Email,
		Name:            user.Name,
		FamilySize:      user.FamilySize,
		Address:         user.Address,
		EmailVerifiedAt: user.EmailVerifiedAt,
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

	if restrictions == nil {
		restrictions = []domain.UserRestriction{}
	}
	c.JSON(http.StatusOK, restrictions)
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

	req.Value = strings.TrimSpace(req.Value)
	if req.Value == "" || strings.ContainsRune(req.Value, 0) || utf8.RuneCountInString(req.Value) > 255 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Введите от 1 до 255 символов"})
		return
	}
	restriction := &domain.UserRestriction{
		UserID: id,
		Type:   req.Type,
		Value:  req.Value,
	}

	createdRestriction, err := h.repo.AddRestriction(c.Request.Context(), restriction)
	if err != nil {
		preferenceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, createdRestriction)
}

// UpdateProfile меняет только запрошенные поля пользователя.
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}
	if principal.UserID != id {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid profile data"})
		return
	}
	if req.Name == nil && req.FamilySize == nil && req.Address == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no profile fields provided"})
		return
	}

	if req.Name != nil {
		value := strings.TrimSpace(*req.Name)
		if utf8.RuneCountInString(value) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name must be at most 100 characters"})
			return
		}
		req.Name = &value
	}

	if req.FamilySize != nil && (*req.FamilySize < 1 || *req.FamilySize > 12) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "family_size must be between 1 and 12"})
		return
	}

	if req.Address != nil {
		value := strings.TrimSpace(*req.Address)
		if utf8.RuneCountInString(value) > 255 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "address must be at most 255 characters"})
			return
		}
		req.Address = &value
	}

	user, err := h.repo.UpdateProfile(
		c.Request.Context(), id, req.Name, req.FamilySize, req.Address,
	)
	if err != nil {
		log.Printf("update user profile: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update profile"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, dto.UserResponse{
		ID:              user.ID,
		Email:           user.Email,
		Name:            user.Name,
		FamilySize:      user.FamilySize,
		Address:         user.Address,
		EmailVerifiedAt: user.EmailVerifiedAt,
	})
}

func (h *UserHandler) DeleteRestriction(c *gin.Context) {
	user, err := strconv.ParseInt(c.Param("id"), 10, 64)
	id, idErr := strconv.ParseInt(c.Param("restrictionId"), 10, 64)
	if err != nil || idErr != nil || user < 1 || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user or restriction id"})
		return
	}
	if err = h.repo.DeleteRestriction(c.Request.Context(), user, id); err != nil {
		preferenceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
