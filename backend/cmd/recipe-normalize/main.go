package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"smartchef/internal/database"
	"smartchef/internal/repository"
	"smartchef/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	limit := flag.Int(
		"limit",
		50,
		"maximum number of pending imports",
	)

	importID := flag.Int64(
		"id",
		0,
		"normalize only a specific import ID",
	)

	flag.Parse()

	if flag.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *limit < 1 || *limit > 200 || *importID < 0 {
		return errors.New("invalid normalization parameters")
	}

	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load .env: %w", err)
		}

		if err := godotenv.Load("../.env"); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load ../.env: %w", err)
		}
	}

	db, err := database.NewPostgresDB()
	if err != nil {
		return fmt.Errorf("connect PostgreSQL: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	repo := repository.NewRecipeImportRepository(db)

	normalizer := service.NewRecipeImportNormalizationService(
		repo,
	)

	summary, err := normalizer.Prepare(
		ctx,
		*limit,
		*importID,
	)
	if err != nil {
		return err
	}

	fmt.Println("SmartChef: recipe normalization")
	fmt.Printf("Recipes processed: %d\n", summary.Recipes)
	fmt.Printf("Ingredients processed: %d\n", summary.Ingredients)
	fmt.Printf("Matched ingredients: %d\n", summary.Matched)
	fmt.Printf("Unknown ingredients: %d\n", summary.UnknownIngredient)
	fmt.Printf("Unknown measures: %d\n", summary.UnknownMeasure)
	fmt.Printf("Unit mismatches: %d\n", summary.UnitMismatch)
	fmt.Printf("Ready for manual review: %d\n", summary.ReadyForReview)

	return nil
}
