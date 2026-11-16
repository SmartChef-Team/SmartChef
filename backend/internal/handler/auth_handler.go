package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type RegistrationService interface {
	Register(
		ctx context.Context,
		email, password string,
	) error
}

type AuthHandler struct {
	registration RegistrationService
}

func NewAuthHandler(registration RegistrationService) *AuthHandler {
	return &AuthHandler{
		registration: registration,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		16*1024,
	)

	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid email or password (password must be 15-128 characters)",
		})
		return
	}

	err := h.registration.Register(
		c.Request.Context(),
		req.Email,
		req.Password,
	)

	switch {
	case err == nil || errors.Is(err, domain.ErrEmailAlreadyExist):
		c.JSON(http.StatusAccepted, dto.RegisterResponse{
			Message: "Registration request processed",
		})

	case errors.Is(err, domain.ErrVerificationEmailNotSent):
		log.Printf("verification email delivery failed: %v", err)

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "registration processed, but verification email is temporarily unavailable",
		})

	default:
		log.Printf("registration failed: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "registration unavailable",
		})
	}
}
