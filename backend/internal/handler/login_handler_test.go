package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeAuthSessions struct {
	tokens       service.SessionTokens
	err          error
	logoutCalled bool
}

func (f *fakeAuthSessions) Login(
	_ context.Context,
	_, _ string,
) (service.SessionTokens, error) {
	return f.tokens, f.err
}

func (f *fakeAuthSessions) Refresh(
	_ context.Context,
	_ string,
) (service.SessionTokens, error) {
	return f.tokens, f.err
}

func (f *fakeAuthSessions) Logout(
	_ context.Context,
	_ string,
) error {
	f.logoutCalled = true
	return f.err
}

func testSessionTokens() service.SessionTokens {
	return service.SessionTokens{
		AccessToken:      "test-access",
		RefreshToken:     "test-refresh",
		RefreshExpiresAt: time.Now().Add(time.Hour),
	}
}

func TestLoginIssuesAccessAndRefreshCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sessions := &fakeAuthSessions{
		tokens: testSessionTokens(),
	}

	router := gin.New()
	router.POST(
		"/api/v1/auth/login",
		NewLoginHandler(sessions, false).Login,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(
			`{"email":"test@example.com","password":"ValidPassword12345"}`,
		),
	)
	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", res.Code)
	}

	if !strings.Contains(
		res.Body.String(),
		`"access_token":"test-access"`,
	) {
		t.Fatal("access token missing from response")
	}

	cookies := res.Result().Cookies()

	if len(cookies) != 1 ||
		cookies[0].Name != refreshCookieName ||
		!cookies[0].HttpOnly {
		t.Fatal("refresh cookie was not set securely")
	}

	if strings.Contains(
		res.Body.String(),
		"test-refresh",
	) {
		t.Fatal("refresh token leaked into JSON response")
	}
}

func TestRefreshWithoutCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST(
		"/api/v1/auth/refresh",
		NewLoginHandler(&fakeAuthSessions{}, false).Refresh,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/refresh",
		nil,
	)

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.Code)
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sessions := &fakeAuthSessions{}

	router := gin.New()
	router.POST(
		"/api/v1/auth/logout",
		NewLoginHandler(sessions, false).Logout,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/logout",
		nil,
	)

	req.AddCookie(&http.Cookie{
		Name:  refreshCookieName,
		Value: "test-refresh",
	})

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", res.Code)
	}

	if !sessions.logoutCalled {
		t.Fatal("logout service was not called")
	}

	cookies := res.Result().Cookies()
	if len(cookies) == 0 || cookies[0].MaxAge != -1 {
		t.Fatal("refresh cookie was not cleared")
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST(
		"/api/v1/auth/login",
		NewLoginHandler(
			&fakeAuthSessions{
				err: domain.ErrInvalidCredentials,
			},
			false,
		).Login,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(
			`{"email":"test@example.com","password":"wrong-password"}`,
		),
	)
	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.Code)
	}
}
