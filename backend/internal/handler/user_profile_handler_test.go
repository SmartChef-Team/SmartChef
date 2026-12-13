package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smartchef/internal/domain"
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

type fakeProfileStore struct {
	user    domain.User
	updates int
}

func (f *fakeProfileStore) GetByID(_ context.Context, _ int64) (*domain.User, error) {
	return &f.user, nil
}
func (f *fakeProfileStore) GetRestrictions(_ context.Context, _ int64) ([]domain.UserRestriction, error) {
	return nil, nil
}
func (f *fakeProfileStore) AddRestriction(_ context.Context, item *domain.UserRestriction) (*domain.UserRestriction, error) {
	return item, nil
}
func (f *fakeProfileStore) UpdateProfile(_ context.Context, id int64, name *string, size *int, address *string) (*domain.User, error) {
	f.updates++
	if name != nil {
		f.user.Name = *name
	}
	if size != nil {
		f.user.FamilySize = size
	}
	if address != nil {
		f.user.Address = *address
	}
	return &f.user, nil
}

func profileTestRouter(store *fakeProfileStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	users := router.Group("/api/v1/users")
	users.Use(middleware.RequireAuth(fakeMeJWTValidator{}, fakeMeSessionChecker{}))
	users.PATCH("/:id", middleware.RequireSameUserID("id"), NewUserHandler(store).UpdateProfile)
	return router
}

func TestUpdateProfileName(t *testing.T) {
	store := &fakeProfileStore{user: domain.User{ID: 42, Email: "test@example.com"}}
	router := profileTestRouter(store)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/42", strings.NewReader(`{"name":"  Александр  "}`))
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if store.user.Name != "Александр" || store.updates != 1 {
		t.Fatalf("update failed: %+v", store)
	}
	if !strings.Contains(rec.Body.String(), `"name":"Александр"`) {
		t.Fatalf("missing name in response: %s", rec.Body.String())
	}
}

func TestUpdateProfileRejectsOtherUser(t *testing.T) {
	store := &fakeProfileStore{user: domain.User{ID: 42}}
	router := profileTestRouter(store)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/43", strings.NewReader(`{"name":"Wrong"}`))
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || store.updates != 0 {
		t.Fatalf("unexpected response: %d", rec.Code)
	}
}

func TestUpdateProfileRejectsInvalidFamilySize(t *testing.T) {
	store := &fakeProfileStore{user: domain.User{ID: 42}}
	router := profileTestRouter(store)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/42", strings.NewReader(`{"family_size":0}`))
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || store.updates != 0 {
		t.Fatalf("unexpected response: %d", rec.Code)
	}
}

func TestUpdateProfileRequiresJWT(t *testing.T) {
	store := &fakeProfileStore{user: domain.User{ID: 42}}
	router := profileTestRouter(store)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/42", strings.NewReader(`{"name":"No JWT"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || store.updates != 0 {
		t.Fatalf("unexpected response: %d", rec.Code)
	}
}

func (f *fakeProfileStore) DeleteRestriction(context.Context, int64, int64) error { return nil }
