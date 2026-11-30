package recipeprovider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const themealDBURL = "https://www.themealdb.com/api/json/v1/1"

type Ingredient struct {
	Name    string `json:"name"`
	Measure string `json:"measure"`
}

type Meal struct {
	ExternalID   string          `json:"external_id"`
	Title        string          `json:"title"`
	Category     string          `json:"category"`
	Area         string          `json:"area"`
	Instructions string          `json:"instructions"`
	ImageURL     string          `json:"image_url"`
	SourceURL    string          `json:"source_url"`
	Ingredients  []Ingredient    `json:"ingredients"`
	Raw          json.RawMessage `json:"raw"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		baseURL: themealDBURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) GetByID(
	ctx context.Context,
	id string,
) (*Meal, error) {
	number, err := strconv.ParseInt(id, 10, 64)
	if err != nil || number <= 0 {
		return nil, errors.New("invalid TheMealDB recipe ID")
	}

	canonicalID := strconv.FormatInt(number, 10)

	endpoint := c.baseURL +
		"/lookup.php?i=" + canonicalID

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create TheMealDB request: %w", err,
		)
	}

	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf(
			"request TheMealDB: %w", err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"TheMealDB returned HTTP %d",
			response.StatusCode,
		)
	}

	var data struct {
		Meals []map[string]json.RawMessage `json:"meals"`
	}

	decoder := json.NewDecoder(
		io.LimitReader(response.Body, 2<<20),
	)

	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf(
			"decode TheMealDB response: %w", err,
		)
	}

	if len(data.Meals) == 0 {
		return nil, errors.New(
			"recipe not found in TheMealDB",
		)
	}

	raw := data.Meals[0]

	get := func(key string) string {
		var value string
		_ = json.Unmarshal(raw[key], &value)

		return strings.TrimSpace(value)
	}

	meal := &Meal{
		ExternalID:   get("idMeal"),
		Title:        get("strMeal"),
		Category:     get("strCategory"),
		Area:         get("strArea"),
		Instructions: get("strInstructions"),
		ImageURL:     get("strMealThumb"),
		SourceURL:    get("strSource"),
		Ingredients:  make([]Ingredient, 0, 20),
	}

	if meal.ExternalID != canonicalID ||
		meal.Title == "" {
		return nil, errors.New(
			"incomplete or mismatched TheMealDB recipe",
		)
	}

	for i := 1; i <= 20; i++ {
		name := get(
			fmt.Sprintf("strIngredient%d", i),
		)

		measure := get(
			fmt.Sprintf("strMeasure%d", i),
		)

		if name == "" ||
			strings.EqualFold(name, "null") {
			continue
		}

		if strings.EqualFold(measure, "null") {
			measure = ""
		}

		meal.Ingredients = append(
			meal.Ingredients,
			Ingredient{
				Name:    name,
				Measure: measure,
			},
		)
	}

	// Сохраняем и исходную запись API.
	// Она пригодится для проверки и нормализации.
	meal.Raw, err = json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf(
			"marshal original recipe: %w", err,
		)
	}

	return meal, nil
}
