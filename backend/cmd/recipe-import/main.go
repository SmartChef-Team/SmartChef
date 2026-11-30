package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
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
	if len(os.Args) != 2 {
		return errors.New(
			"usage: go run ./cmd/recipe-import <meal_id>",
		)
	}

	// Загружаем конфигурацию локальной PostgreSQL.
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load .env: %w", err)
		}

		if err := godotenv.Load("../.env"); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load ../.env: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	// Получаем рецепт из TheMealDB.
	client := recipeprovider.NewClient()

	meal, err := client.GetByID(
		ctx,
		os.Args[1],
	)
	if err != nil {
		return err
	}

	// Преобразуем полученные данные в JSON.
	payload, err := json.Marshal(meal)
	if err != nil {
		return fmt.Errorf("serialize recipe: %w", err)
	}

	// Подключаемся к локальной PostgreSQL.
	db, err := database.NewPostgresDB()
	if err != nil {
		return fmt.Errorf(
			"connect PostgreSQL: %w", err,
		)
	}
	defer db.Close()

	// Сохраняем импорт со статусом pending_review.
	repo := repository.NewRecipeImportRepository(db)

	result, err := repo.SavePending(
		ctx,
		repository.RecipeImportInput{
			Provider:   "themealdb",
			ExternalID: meal.ExternalID,
			Title:      meal.Title,
			Payload:    payload,
		},
	)
	if err != nil {
		return err
	}

	// Выводим результат импорта.
	output := struct {
		*repository.RecipeImportResult
		IngredientCount int `json:"ingredient_count"`
	}{
		RecipeImportResult: result,
		IngredientCount:    len(meal.Ingredients),
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(output)
}
