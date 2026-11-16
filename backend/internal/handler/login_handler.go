package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/handler/dto"
	"smartchef/internal/service"

	"github.com/gin-gonic/gin"
)

const refreshCookieName = "smartchef_refresh"
const refreshCookiePath = "/api/v1/auth"

type AuthSessionOperations interface {
	Login(
		ctx context.Context,
		email, password string,
	) (service.SessionTokens, error)

	Refresh(
		ctx context.Context,
		token string,
	) (service.SessionTokens, error)

	Logout(
		ctx context.Context,
		token string,
	) error
}

type LoginHandler struct {
	sessions     AuthSessionOperations
	cookieSecure bool
}

func NewLoginHandler(
	sessions AuthSessionOperations,
	cookieSecure bool,
) *LoginHandler {
	return &LoginHandler{
		sessions:     sessions,
		cookieSecure: cookieSecure,
	}
}

func (h *LoginHandler) writeRefreshCookie(
	c *gin.Context,
	tokens service.SessionTokens,
) {
	maxAge := int(time.Until(
		tokens.RefreshExpiresAt,
	).Seconds())

	if maxAge < 1 {
		maxAge = 1
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookieName,
		Value:    tokens.RefreshToken,
		Path:     refreshCookiePath,
		Expires:  tokens.RefreshExpiresAt,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *LoginHandler) clearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func writeAccessResponse(
	c *gin.Context,
	tokens service.SessionTokens,
) {
	c.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   900,
	})
}

func (h *LoginHandler) Login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		16*1024,
	)

	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid login request",
		})
		return
	}

	tokens, err := h.sessions.Login(
		c.Request.Context(),
		req.Email,
		req.Password,
	)

	switch {
	case err == nil:
		h.writeRefreshCookie(c, tokens)
		writeAccessResponse(c, tokens)

	case errors.Is(err, domain.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
		})

	case errors.Is(err, domain.ErrEmailNotVerified):
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Email is not verified",
		})

	default:
		log.Printf("login failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Login unavailable",
		})
	}
}

func (h *LoginHandler) Refresh(c *gin.Context) {
	rawRefresh, err := c.Cookie(refreshCookieName)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired session",
		})
		return
	}

	tokens, err := h.sessions.Refresh(
		c.Request.Context(),
		rawRefresh,
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			h.clearRefreshCookie(c)

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired session",
			})
			return
		}

		log.Printf("refresh failed: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Session refresh unavailable",
		})
		return
	}

	h.writeRefreshCookie(c, tokens)
	writeAccessResponse(c, tokens)
}

func (h *LoginHandler) Logout(c *gin.Context) {
	rawRefresh, err := c.Cookie(refreshCookieName)

	if err == nil {
		if err := h.sessions.Logout(
			c.Request.Context(),
			rawRefresh,
		); err != nil {
			log.Printf("logout failed: %v", err)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Logout unavailable",
			})
			return
		}
	}

	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}
