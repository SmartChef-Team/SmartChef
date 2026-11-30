package recipeprovider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListIDsByFirstLetter(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if r.URL.Path != "/search.php" {
				t.Errorf(
					"unexpected path: %s",
					r.URL.Path,
				)
			}

			if r.URL.Query().Get("f") != "a" {
				t.Error("unexpected search letter")
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			_, _ = w.Write([]byte(`{
				"meals": [
					{"idMeal": "52768"},
					{"idMeal": "52802"},
					{"idMeal": "52768"},
					{"idMeal": "invalid"}
				]
			}`))
		}),
	)
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL
	client.httpClient = server.Client()

	ids, err := client.ListIDsByFirstLetter(
		context.Background(),
		'a',
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(ids) != 2 {
		t.Fatalf(
			"expected 2 unique IDs, got %d",
			len(ids),
		)
	}

	if ids[0] != "52768" || ids[1] != "52802" {
		t.Fatalf("unexpected IDs: %v", ids)
	}
}

func TestListIDsByFirstLetterEmpty(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			_, _ = w.Write([]byte(
				`{"meals":null}`,
			))
		}),
	)
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL
	client.httpClient = server.Client()

	ids, err := client.ListIDsByFirstLetter(
		context.Background(),
		'z',
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(ids) != 0 {
		t.Fatalf("expected empty list, got %v", ids)
	}
}

func TestListIDsByFirstLetterInvalid(t *testing.T) {
	client := NewClient()

	_, err := client.ListIDsByFirstLetter(
		context.Background(),
		'1',
	)

	if err == nil {
		t.Fatal("expected invalid letter error")
	}
}
