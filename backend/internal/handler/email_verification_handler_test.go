package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smartchef/internal/domain"

	"github.com/gin-gonic/gin"
)

type fakeEmailVerificationService struct {
	called bool
	err    error
}

func (f *fakeEmailVerificationService) VerifyEmail(
	_ context.Context,
	_, _ string,
) error {
	f.called = true
	return f.err
}

func performVerifyRequest(
	body string,
	service *fakeEmailVerificationService,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.POST(
		"/api/v1/auth/verify-email",
		NewEmailVerificationHandler(service).VerifyEmail,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/verify-email",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	return res
}

func TestVerifyEmailSuccess(t *testing.T) {
	service := &fakeEmailVerificationService{}

	res := performVerifyRequest(
		`{"email":"test@example.com","code":"001234"}`,
		service,
	)

	if res.Code != http.StatusOK || !service.called {
		t.Fatalf("expected 200, got %d", res.Code)
	}
}

func TestVerifyEmailInvalidCode(t *testing.T) {
	service := &fakeEmailVerificationService{
		err: domain.ErrInvalidVerificationCode,
	}

	res := performVerifyRequest(
		`{"email":"test@example.com","code":"123456"}`,
		service,
	)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}
}

func TestVerifyEmailInvalidRequest(t *testing.T) {
	service := &fakeEmailVerificationService{}

	res := performVerifyRequest(
		`{"email":"test@example.com","code":"123"}`,
		service,
	)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}

	if service.called {
		t.Fatal("service must not be called")
	}
}

func TestVerifyEmailInternalError(t *testing.T) {
	service := &fakeEmailVerificationService{
		err: errors.New("database unavailable"),
	}

	res := performVerifyRequest(
		`{"email":"test@example.com","code":"123456"}`,
		service,
	)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", res.Code)
	}

	if strings.Contains(res.Body.String(), "database unavailable") {
		t.Fatal("internal error leaked to client")
	}
}
