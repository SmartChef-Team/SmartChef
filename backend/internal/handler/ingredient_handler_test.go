package handler

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"smartchef/internal/domain"
	"testing"
)

type ingredientReaderFunc func(context.Context, string, int64, int, int) ([]domain.Ingredient, error)

func (f ingredientReaderFunc) GetAll(ctx context.Context, search string, category int64, limit, offset int) ([]domain.Ingredient, error) {
	return f(ctx, search, category, limit, offset)
}

func TestListIngredients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name, query string
		status      int
		body        string
		dbError     bool
	}{
		{name: "empty list", status: 200, body: "[]"},
		{name: "filters", query: "?search=apple&category_id=2&limit=1&offset=3", status: 200, body: "[]"},
		{name: "negative category", query: "?category_id=-1", status: 400, body: `{"error":"invalid query parameters"}`},
		{name: "invalid category", query: "?category_id=abc", status: 400, body: `{"error":"invalid query parameters"}`},
		{name: "zero limit", query: "?limit=0", status: 400, body: `{"error":"invalid query parameters"}`},
		{name: "large limit", query: "?limit=101", status: 400, body: `{"error":"invalid query parameters"}`},
		{name: "negative offset", query: "?offset=-1", status: 400, body: `{"error":"invalid query parameters"}`},
		{name: "database error", status: 500, body: `{"error":"database error"}`, dbError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			called := false
			type contextKey struct{}
			ctx := context.WithValue(context.Background(), contextKey{}, "request")
			repo := ingredientReaderFunc(func(got context.Context, search string, category int64, limit, offset int) ([]domain.Ingredient, error) {
				called = true
				if got.Value(contextKey{}) != "request" {
					t.Fatal("request context lost")
				}
				if test.name == "filters" {
					if search != "apple" || category != 2 || limit != 1 || offset != 3 {
						t.Fatal("query parameters lost")
					}
				} else if limit != 20 || offset != 0 || category != 0 {
					t.Fatal("incorrect defaults")
				}
				if test.dbError {
					return nil, errors.New("private database details")
				}
				return nil, nil
			})
			router := gin.New()
			router.GET("/ingredients", NewIngredientHandler(repo).ListIngredients)
			response := httptest.NewRecorder()
			request := httptest.NewRequest("GET", "/ingredients"+test.query, nil).WithContext(ctx)
			router.ServeHTTP(response, request)
			if response.Code != test.status || response.Body.String() != test.body {
				t.Fatalf("got %d %s; want %d %s", response.Code, response.Body.String(), test.status, test.body)
			}
			if called != (test.status != 400) {
				t.Fatal("unexpected repository call")
			}
		})
	}
}
