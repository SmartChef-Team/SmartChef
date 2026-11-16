package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireSameUserID(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "own profile",
			path:       "/users/42",
			wantStatus: http.StatusOK,
		},
		{
			name:       "another profile",
			path:       "/users/43",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "invalid user ID",
			path:       "/users/abc",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			router := gin.New()

			router.GET(
				"/users/:id",
				func(c *gin.Context) {
					c.Set(principalContextKey, Principal{
						UserID:    42,
						SessionID: "session-123",
					})
					c.Next()
				},
				RequireSameUserID("id"),
				func(c *gin.Context) {
					c.Status(http.StatusOK)
				},
			)

			req := httptest.NewRequest(
				http.MethodGet,
				tt.path,
				nil,
			)

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"expected %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}
		})
	}
}
