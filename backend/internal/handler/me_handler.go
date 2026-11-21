package handler

import (
	"context"
	"log"
	"net/http"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

type MeUserReader interface {
	GetMe(
		ctx context.Context,
		userID int64,
	) (*domain.User, error)
}

type MeHandler struct {
	users MeUserReader
}

func NewMeHandler(users MeUserReader) *MeHandler {
	return &MeHandler{users: users}
}

func (h *MeHandler) Me(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	user, err := h.users.GetMe(
		c.Request.Context(),
		principal.UserID,
	)

	if err != nil {
		log.Printf("load current user: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not load profile",
		})
		return
	}

	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	c.Header("Cache-Control", "no-store")

	c.JSON(http.StatusOK, dto.MeResponse{
		ID:            user.ID,
		Email:         user.Email,
		Name:          user.Name,
		EmailVerified: user.EmailVerifiedAt != nil,
	})
}
