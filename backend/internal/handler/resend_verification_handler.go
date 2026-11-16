package handler

import (
	"context"
	"log"
	"net/http"

	"smartchef/internal/handler/dto"

	"github.com/gin-gonic/gin"
)

type VerificationResendService interface {
	ResendVerificationCode(
		ctx context.Context,
		email string,
	) error
}

type ResendVerificationHandler struct {
	service VerificationResendService
}

func NewResendVerificationHandler(
	service VerificationResendService,
) *ResendVerificationHandler {
	return &ResendVerificationHandler{
		service: service,
	}
}

func (h *ResendVerificationHandler) Resend(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		16*1024,
	)

	var req dto.ResendVerificationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email",
		})
		return
	}

	err := h.service.ResendVerificationCode(
		c.Request.Context(),
		req.Email,
	)

	if err != nil {
		log.Printf("verification resend failed: %v", err)
	}

	c.JSON(
		http.StatusAccepted,
		dto.ResendVerificationResponse{
			Message: "If verification is needed, a new code will be sent when allowed",
		},
	)
}
