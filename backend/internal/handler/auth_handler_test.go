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

type fakeRegistrationService struct {
	called bool
	err    error
}

func (f *fakeRegistrationService) Register(
	_ context.Context,
	_, _ string,
) error {
	f.called = true
	return f.err
}

func runRegisterRequest(
	t *testing.T,
	requestJSON string,
	registration *fakeRegistrationService,
) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST(
		"/api/v1/auth/register",
		NewAuthHandler(registration).Register,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		strings.NewReader(requestJSON),
	)

	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	return res
}

func TestRegisterAcceptsValidRequest(t *testing.T) {
	registration := &fakeRegistrationService{}

	res := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"LongSecurePassword123"}`,
		registration,
	)

	if res.Code != http.StatusAccepted || !registration.called {
		t.Fatalf("expected 202 and service call, got %d", res.Code)
	}

	if strings.Contains(res.Body.String(), "test@example.com") {
		t.Fatal("response should not leak registration address")
	}
}

func TestRegisterRejectsShortPassword(t *testing.T) {
	registration := &fakeRegistrationService{}

	res := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"short"}`,
		registration,
	)

	if res.Code != http.StatusBadRequest || registration.called {
		t.Fatalf("expected 400 without service call, got %d", res.Code)
	}
}

func TestRegisterDoesNotRevealExistingEmail(t *testing.T) {
	regular := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"LongSecurePassword123"}`,
		&fakeRegistrationService{},
	)

	duplicate := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"LongSecurePassword123"}`,
		&fakeRegistrationService{
			err: domain.ErrEmailAlreadyExist,
		},
	)

	if regular.Code != duplicate.Code ||
		regular.Body.String() != duplicate.Body.String() {
		t.Fatalf(
			"different responses could reveal an existing account: %d vs %d",
			regular.Code,
			duplicate.Code,
		)
	}
}

func TestRegisterInternalFailure(t *testing.T) {
	res := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"LongSecurePassword123"}`,
		&fakeRegistrationService{
			err: errors.New("database unavailable"),
		},
	)

	if res.Code != http.StatusInternalServerError ||
		strings.Contains(res.Body.String(), "database unavailable") {
		t.Fatalf(
			"unsafe error response: %d %s",
			res.Code,
			res.Body.String(),
		)
	}
}

func TestRegisterEmailDeliveryFailure(t *testing.T) {
	res := runRegisterRequest(
		t,
		`{"email":"test@example.com","password":"LongSecurePassword123"}`,
		&fakeRegistrationService{
			err: domain.ErrVerificationEmailNotSent,
		},
	)

	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected 503, got %d",
			res.Code,
		)
	}
}
