package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"smartchef/internal/database"
	"smartchef/internal/recipeprovider"
	"smartchef/internal/repository"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	count := flag.Int(
		"count",
		40,
		"number of recipes to import (1-50)",
	)

	letters := flag.String(
		"letters",
		"abcdefghijklmnopqrstuvwxyz",
		"letters used to discover recipes",
	)

	perLetter := flag.Int(
		"per-letter",
		3,
		"maximum recipe candidates per letter (1-10)",
	)

	delay := flag.Duration(
		"delay",
		time.Second,
		"minimum interval between API request starts",
	)

	flag.Parse()

	if flag.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *count < 1 || *count > 50 {
		return errors.New("count must be between 1 and 50")
	}

	if *perLetter < 1 || *perLetter > 10 {
		return errors.New(
			"per-letter must be between 1 and 10",
		)
	}

	if *delay < 500*time.Millisecond {
		return errors.New(
			"delay must be at least 500ms",
		)
	}

	searchLetters, err := normalizeLetters(*letters)
	if err != nil {
		return err
	}

	// Загружаем переменные окружения.
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load .env: %w", err)
		}

		if err := godotenv.Load("../.env"); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load ../.env: %w", err)
		}
	}

	// Подключаемся к PostgreSQL до запросов к API.
	db, err := database.NewPostgresDB()
	if err != nil {
		return fmt.Errorf("connect PostgreSQL: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Minute,
	)
	defer cancel()

	client := recipeprovider.NewClient()

	repo := repository.NewRecipeImportRepository(db)

	// ID, которые уже обработали в текущем запуске.
	seen := make(map[string]bool)

	saved := 0
	failed := 0
	incomplete := 0
	locked := 0

	var lastAPICall time.Time

	log.Printf(
		"Starting TheMealDB batch import: target=%d",
		*count,
	)

	for _, letter := range searchLetters {
		if saved >= *count {
			break
		}

		// Не отправляем запросы слишком часто.
		if err := paceAPI(
			ctx,
			&lastAPICall,
			*delay,
		); err != nil {
			return err
		}

		ids, err := client.ListIDsByFirstLetter(
			ctx,
			letter,
		)

		if err != nil {
			failed++

			log.Printf(
				"Search letter %c failed: %v",
				letter,
				err,
			)

			continue
		}

		log.Printf(
			"Letter %c: found %d recipe IDs",
			letter,
			len(ids),
		)

		takenFromLetter := 0

		for _, id := range ids {
			if saved >= *count {
				break
			}

			if takenFromLetter >= *perLetter {
				break
			}

			if seen[id] {
				continue
			}

			seen[id] = true
			takenFromLetter++

			if err := paceAPI(
				ctx,
				&lastAPICall,
				*delay,
			); err != nil {
				return err
			}

			// Загружаем полную информацию о рецепте.
			meal, err := client.GetByID(ctx, id)

			if err != nil {
				failed++

				log.Printf(
					"Recipe %s: request failed: %v",
					id,
					err,
				)

				continue
			}

			// Для последующей проверки нам нужны
			// хотя бы ингредиенты и инструкция.
			if len(meal.Ingredients) == 0 ||
				strings.TrimSpace(meal.Instructions) == "" {

				incomplete++

				log.Printf(
					"Recipe %s skipped: incomplete data",
					id,
				)

				continue
			}

			// Сериализуем внешний рецепт.
			payload, err := json.Marshal(meal)
			if err != nil {
				failed++

				log.Printf(
					"Recipe %s: JSON error: %v",
					id,
					err,
				)

				continue
			}

			// Сохраняем импорт в PostgreSQL.
			result, err := repo.SavePending(
				ctx,
				repository.RecipeImportInput{
					Provider:   "themealdb",
					ExternalID: meal.ExternalID,
					Title:      meal.Title,
					Payload:    payload,
				},
			)

			if errors.Is(
				err,
				repository.ErrRecipeImportLocked,
			) {
				locked++

				log.Printf(
					"Recipe %s skipped: already reviewed",
					id,
				)

				continue
			}

			if err != nil {
				// При ошибке базы прекращаем импорт,
				// не расходуя дополнительные API-запросы.
				return fmt.Errorf(
					"save recipe %s: %w",
					id,
					err,
				)
			}

			saved++

			log.Printf(
				"Saved %d/%d: import_id=%d, external_id=%s, %q",
				saved,
				*count,
				result.ID,
				result.ExternalID,
				result.Title,
			)
		}
	}

	log.Printf(
		"Finished: saved_or_updated=%d, request_errors=%d, incomplete=%d, reviewed_skipped=%d",
		saved,
		failed,
		incomplete,
		locked,
	)

	if saved < *count {
		return fmt.Errorf(
			"imported %d of %d requested recipes; remaining candidates were insufficient or unavailable",
			saved,
			*count,
		)
	}

	return nil
}

// normalizeLetters проверяет список букв
// и удаляет повторения, сохраняя порядок.
func normalizeLetters(
	input string,
) ([]rune, error) {
	input = strings.ToLower(strings.TrimSpace(input))

	if input == "" {
		return nil, errors.New("letters cannot be empty")
	}

	seen := make(map[rune]bool)
	result := make([]rune, 0)

	for _, letter := range input {
		if letter < 'a' || letter > 'z' {
			return nil, fmt.Errorf(
				"unsupported search letter: %q",
				letter,
			)
		}

		if seen[letter] {
			continue
		}

		seen[letter] = true
		result = append(result, letter)
	}

	return result, nil
}

// paceAPI ограничивает частоту HTTP-запросов.
// Ограничивается интервал между началами запросов.
func paceAPI(
	ctx context.Context,
	lastCall *time.Time,
	delay time.Duration,
) error {
	if !lastCall.IsZero() {
		remaining := delay - time.Since(*lastCall)

		if remaining > 0 {
			timer := time.NewTimer(remaining)
			defer timer.Stop()

			select {
			case <-ctx.Done():
				return ctx.Err()

			case <-timer.C:
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	*lastCall = time.Now()
	return nil
}
