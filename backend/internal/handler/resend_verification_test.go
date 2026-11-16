package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeResendService struct {
	called bool
	err    error
}

func (f *fakeResendService) ResendVerificationCode(
	_ context.Context,
	_ string,
) error {
	f.called = true
	return f.err
}

func performResendRequest(
	body string,
	service *fakeResendService,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST(
		"/api/v1/auth/resend-verification",
		NewResendVerificationHandler(service).Resend,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/resend-verification",
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	return response
}

func TestResendHandlerSuccess(t *testing.T) {
	service := &fakeResendService{}

	res := performResendRequest(
		`{"email":"test@example.com"}`,
		service,
	)

	if res.Code != http.StatusAccepted || !service.called {
		t.Fatalf("expected 202, got %d", res.Code)
	}
}

func TestResendHandlerInvalidEmail(t *testing.T) {
	service := &fakeResendService{}

	res := performResendRequest(
		`{"email":"invalid"}`,
		service,
	)

	if res.Code != http.StatusBadRequest || service.called {
		t.Fatalf("expected 400, got %d", res.Code)
	}
}

func TestResendHandlerNeutralResponse(t *testing.T) {
	success := performResendRequest(
		`{"email":"test@example.com"}`,
		&fakeResendService{},
	)

	failure := performResendRequest(
		`{"email":"test@example.com"}`,
		&fakeResendService{
			err: errors.New("email service unavailable"),
		},
	)

	if success.Code != failure.Code ||
		success.Body.String() != failure.Body.String() {
		t.Fatal("resend responses must be neutral")
	}

	if strings.Contains(
		failure.Body.String(),
		"email service unavailable",
	) {
		t.Fatal("internal error leaked into response")
	}
}
