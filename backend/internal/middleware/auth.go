package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const principalContextKey = "smartchef.auth.principal"

type Principal struct {
	UserID    int64
	SessionID string
}

type AccessTokenValidator interface {
	Validate(raw string) (int64, string, error)
}

type ActiveSessionChecker interface {
	IsActive(
		ctx context.Context,
		userID int64,
		sessionID string,
	) (bool, error)
}

func CurrentPrincipal(c *gin.Context) (Principal, bool) {
	value, exists := c.Get(principalContextKey)
	if !exists {
		return Principal{}, false
	}

	principal, ok := value.(Principal)
	if !ok || principal.UserID <= 0 ||
		principal.SessionID == "" {
		return Principal{}, false
	}

	return principal, true
}

func RequireAuth(
	tokens AccessTokenValidator,
	sessions ActiveSessionChecker,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Request.Header.Values("Authorization")

		if len(headers) != 1 {
			unauthorized(c)
			return
		}

		parts := strings.Fields(headers[0])

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			len(parts[1]) > 8192 {
			unauthorized(c)
			return
		}

		userID, sessionID, err := tokens.Validate(parts[1])

		if err != nil || userID <= 0 || sessionID == "" {
			unauthorized(c)
			return
		}

		active, err := sessions.IsActive(
			c.Request.Context(),
			userID,
			sessionID,
		)

		if err != nil {
			log.Printf("check active session: %v", err)

			c.AbortWithStatusJSON(
				http.StatusServiceUnavailable,
				gin.H{
					"error": "Authentication temporarily unavailable",
				},
			)
			return
		}

		if !active {
			unauthorized(c)
			return
		}

		c.Set(principalContextKey, Principal{
			UserID:    userID,
			SessionID: sessionID,
		})

		c.Next()
	}
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(
		http.StatusUnauthorized,
		gin.H{
			"error": "Authentication required",
		},
	)
}
