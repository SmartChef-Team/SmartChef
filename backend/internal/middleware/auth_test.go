package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeTokenValidator struct {
	userID    int64
	sessionID string
	err       error
}

func (f *fakeTokenValidator) Validate(
	_ string,
) (int64, string, error) {
	return f.userID, f.sessionID, f.err
}

type fakeSessionChecker struct {
	active    bool
	err       error
	called    bool
	userID    int64
	sessionID string
}

func (f *fakeSessionChecker) IsActive(
	_ context.Context,
	userID int64,
	sessionID string,
) (bool, error) {
	f.called = true
	f.userID = userID
	f.sessionID = sessionID

	return f.active, f.err
}

func TestRequireAuth(t *testing.T) {
	tests := []struct {
		name        string
		header      string
		tokenErr    error
		active      bool
		sessionErr  error
		wantStatus  int
		wantDBCheck bool
	}{
		{
			name:       "missing token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid bearer format",
			header:     "Basic abc",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid JWT",
			header:     "Bearer token",
			tokenErr:   errors.New("invalid JWT"),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:        "revoked session",
			header:      "Bearer token",
			active:      false,
			wantStatus:  http.StatusUnauthorized,
			wantDBCheck: true,
		},
		{
			name:        "database unavailable",
			header:      "Bearer token",
			sessionErr:  errors.New("database unavailable"),
			wantStatus:  http.StatusServiceUnavailable,
			wantDBCheck: true,
		},
		{
			name:        "valid authentication",
			header:      "Bearer token",
			active:      true,
			wantStatus:  http.StatusOK,
			wantDBCheck: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			validator := &fakeTokenValidator{
				userID:    42,
				sessionID: "session-123",
				err:       tt.tokenErr,
			}

			checker := &fakeSessionChecker{
				active: tt.active,
				err:    tt.sessionErr,
			}

			handlerCalled := false

			router := gin.New()
			router.GET(
				"/protected",
				RequireAuth(validator, checker),
				func(c *gin.Context) {
					handlerCalled = true

					principal, ok := CurrentPrincipal(c)

					if !ok || principal.UserID != 42 ||
						principal.SessionID != "session-123" {
						t.Fatal("incorrect principal")
					}

					c.Status(http.StatusOK)
				},
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"expected %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}

			if checker.called != tt.wantDBCheck {
				t.Fatal("unexpected session repository call")
			}

			if handlerCalled != (tt.wantStatus == http.StatusOK) {
				t.Fatal("unexpected protected handler execution")
			}
		})
	}
}
