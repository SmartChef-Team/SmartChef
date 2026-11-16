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

type EmailVerificationService interface {
	VerifyEmail(
		ctx context.Context,
		email, code string,
	) error
}

type EmailVerificationHandler struct {
	service EmailVerificationService
}

func NewEmailVerificationHandler(
	service EmailVerificationService,
) *EmailVerificationHandler {
	return &EmailVerificationHandler{
		service: service,
	}
}

func (h *EmailVerificationHandler) VerifyEmail(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		16*1024,
	)

	var req dto.VerifyEmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid or expired verification code",
		})
		return
	}

	err := h.service.VerifyEmail(
		c.Request.Context(),
		req.Email,
		req.Code,
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidVerificationCode) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid or expired verification code",
			})
			return
		}

		log.Printf("email verification failed: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Email verification unavailable",
		})
		return
	}

	c.JSON(http.StatusOK, dto.VerifyEmailResponse{
		Message: "Email verified successfully",
	})
}
