package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"smartchef/internal/database"
	"smartchef/internal/repository"
	"smartchef/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	importID := flag.Int64(
		"id", 0, "recipe_imports.id",
	)

	portions := flag.Int(
		"portions", 0, "verified servings",
	)

	minutes := flag.Int(
		"minutes", 0, "verified cooking time",
	)

	mealTypes := flag.String(
		"meal-types", "", "comma-separated meal types",
	)

	stepsFile := flag.String(
		"steps-file", "", "file with reviewed cooking steps",
	)

	description := flag.String(
		"description", "", "reviewed recipe description",
	)

	confirm := flag.Bool(
		"confirm", false, "confirm manual review",
	)

	flag.Parse()

	if flag.NArg() != 0 || !*confirm {
		return errors.New(
			"provide valid flags and -confirm after review",
		)
	}

	if strings.TrimSpace(*stepsFile) == "" {
		return errors.New("steps-file is required")
	}

	data, err := os.ReadFile(*stepsFile)
	if err != nil {
		return fmt.Errorf("read steps file: %w", err)
	}

	if len(data) > 64*1024 {
		return errors.New("steps file is too large")
	}

	lines := strings.Split(
		strings.ReplaceAll(string(data), "\r\n", "\n"),
		"\n",
	)

	steps := make([]string, 0)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			steps = append(steps, line)
		}
	}

	types := make([]string, 0)

	for _, value := range strings.Split(*mealTypes, ",") {
		types = append(
			types,
			strings.ToLower(strings.TrimSpace(value)),
		)
	}

	input := repository.StageRecipeInput{
		ImportID:       *importID,
		BasePortions:   *portions,
		CookingMinutes: *minutes,
		Description:    *description,
		Steps:          steps,
		MealTypes:      types,
	}

	if err := service.ValidateRecipeStageInput(input); err != nil {
		return err
	}

	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}

		if err := godotenv.Load("../.env"); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	db, err := database.NewPostgresDB()
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	repo := repository.NewRecipePublicationRepository(db)

	publisher := service.NewRecipePublicationService(repo)

	recipeID, err := publisher.Stage(ctx, input)
	if err != nil {
		return err
	}

	fmt.Println("Recipe transferred to SmartChef")
	fmt.Printf("Import ID: %d\n", input.ImportID)
	fmt.Printf("Recipe ID: %d\n", recipeID)
	fmt.Println("Status: pending_review")

	return nil
}
