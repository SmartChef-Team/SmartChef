package recipeprovider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetByID(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if r.URL.Path != "/lookup.php" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.URL.Query().Get("i") != "52772" {
				t.Errorf("unexpected recipe ID")
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			_, _ = w.Write([]byte(`{
				"meals": [{
					"idMeal": "52772",
					"strMeal": "Test recipe",
					"strInstructions": "Cook ingredients",
					"strIngredient1": "Chicken",
					"strMeasure1": "200 g",
					"strIngredient2": "Salt",
					"strMeasure2": "1 tsp"
				}]
			}`))
		}),
	)
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL
	client.httpClient = server.Client()

	meal, err := client.GetByID(
		context.Background(),
		"52772",
	)
	if err != nil {
		t.Fatal(err)
	}

	if meal.Title != "Test recipe" {
		t.Fatalf("unexpected title: %s", meal.Title)
	}

	if len(meal.Ingredients) != 2 {
		t.Fatalf(
			"expected 2 ingredients, got %d",
			len(meal.Ingredients),
		)
	}

	if meal.Ingredients[0].Measure != "200 g" {
		t.Fatal("ingredient measure parsed incorrectly")
	}
}

func TestGetByIDInvalidID(t *testing.T) {
	client := NewClient()

	_, err := client.GetByID(
		context.Background(),
		"invalid",
	)

	if err == nil {
		t.Fatal("expected error for invalid ID")
	}
}
