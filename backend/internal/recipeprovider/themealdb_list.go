package recipeprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// ListIDsByFirstLetter возвращает ID рецептов,
// названия которых начинаются с указанной буквы.
//
// Используем официальный search.php?f=a.
// Полные рецепты затем загружаем через GetByID.
func (c *Client) ListIDsByFirstLetter(
	ctx context.Context,
	letter rune,
) ([]string, error) {
	if letter < 'a' || letter > 'z' {
		return nil, fmt.Errorf(
			"invalid recipe search letter: %q",
			letter,
		)
	}

	endpoint := fmt.Sprintf(
		"%s/search.php?f=%c",
		c.baseURL,
		letter,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create recipe search request: %w",
			err,
		)
	}

	req.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"request recipe list: %w",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"recipe search returned HTTP %d",
			response.StatusCode,
		)
	}

	var result struct {
		Meals []struct {
			ID string `json:"idMeal"`
		} `json:"meals"`
	}

	err = json.NewDecoder(
		io.LimitReader(response.Body, 4<<20),
	).Decode(&result)

	if err != nil {
		return nil, fmt.Errorf(
			"decode recipe list: %w",
			err,
		)
	}

	ids := make([]string, 0, len(result.Meals))
	seen := make(map[string]bool)

	for _, item := range result.Meals {
		id := strings.TrimSpace(item.ID)

		number, err := strconv.ParseInt(
			id,
			10,
			64,
		)

		if err != nil || number <= 0 {
			continue
		}

		id = strconv.FormatInt(number, 10)

		if seen[id] {
			continue
		}

		seen[id] = true
		ids = append(ids, id)
	}

	return ids, nil
}
