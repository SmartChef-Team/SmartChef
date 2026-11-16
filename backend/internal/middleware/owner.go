package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RequireSameUserID(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := CurrentPrincipal(c)

		if !ok {
			unauthorized(c)
			return
		}

		requestedID, err := strconv.ParseInt(
			c.Param(paramName),
			10,
			64,
		)

		if err != nil || requestedID <= 0 {
			c.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{
					"error": "Invalid user ID",
				},
			)
			return
		}

		if requestedID != principal.UserID {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{
					"error": "Access denied",
				},
			)
			return
		}

		c.Next()
	}
}
