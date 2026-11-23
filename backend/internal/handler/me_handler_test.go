package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

type fakeMeUserReader struct {
	user      *domain.User
	requested int64
}

func (f *fakeMeUserReader) GetMe(
	_ context.Context,
	userID int64,
) (*domain.User, error) {
	f.requested = userID
	return f.user, nil
}

type fakeMeJWTValidator struct{}

func (fakeMeJWTValidator) Validate(
	_ string,
) (int64, string, error) {
	return 42, "session-123", nil
}

type fakeMeSessionChecker struct{}

func (fakeMeSessionChecker) IsActive(
	_ context.Context,
	userID int64,
	sessionID string,
) (bool, error) {
	return userID == 42 && sessionID == "session-123", nil
}

func TestMeReturnsCurrentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Now().UTC()

	users := &fakeMeUserReader{
		user: &domain.User{
			ID:              42,
			Email:           "test@example.com",
			Name:            "Александр",
			PasswordHash:    "secret-hash",
			EmailVerifiedAt: &now,
		},
	}

	router := gin.New()

	router.GET(
		"/api/v1/auth/me",
		middleware.RequireAuth(
			fakeMeJWTValidator{},
			fakeMeSessionChecker{},
		),
		NewMeHandler(users).Me,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/auth/me",
		nil,
	)
	req.Header.Set("Authorization", "Bearer test-token")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if users.requested != 42 {
		t.Fatal("wrong user ID requested")
	}

	body := rec.Body.String()

	if !strings.Contains(body, `"email":"test@example.com"`) {
		t.Fatal("email missing from response")
	}

	if !strings.Contains(body, `"name":"Александр"`) {
		t.Fatal("name missing from response")
	}
	if !strings.Contains(body, `"email_verified":true`) {
		t.Fatal("verification status missing")
	}

	if strings.Contains(body, "secret-hash") {
		t.Fatal("password hash leaked")
	}
}

func TestMeRejectsRequestWithoutJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)

	users := &fakeMeUserReader{}

	router := gin.New()

	router.GET(
		"/api/v1/auth/me",
		middleware.RequireAuth(
			fakeMeJWTValidator{},
			fakeMeSessionChecker{},
		),
		NewMeHandler(users).Me,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/auth/me",
		nil,
	)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	if users.requested != 0 {
		t.Fatal("database was queried without authentication")
	}
}
