package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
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
	limit := flag.Int(
		"limit",
		100,
		"maximum reviewed mappings to process",
	)

	apply := flag.Bool(
		"apply",
		false,
		"save reviewed ingredient mappings",
	)

	flag.Parse()

	if flag.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *limit < 1 || *limit > 500 {
		return errors.New("limit must be between 1 and 500")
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

	repo := repository.NewIngredientMappingRepository(db)

	mapper := service.NewIngredientMappingService(repo)

	summary, err := mapper.Process(
		ctx,
		*limit,
		*apply,
	)

	if err != nil {
		return err
	}

	if !*apply {
		fmt.Println("MODE: PREVIEW (no database changes)")
	} else {
		fmt.Println("MODE: APPLY")
	}

	for _, item := range summary.Items {
		fmt.Printf(
			"%s -> %s | %s",
			item.SourceName,
			item.RussianName,
			item.Status,
		)

		if item.IngredientID > 0 {
			fmt.Printf(
				" | ingredient_id=%d",
				item.IngredientID,
			)
		}

		if item.Error != "" {
			fmt.Printf(" | ERROR: %s", item.Error)
		}

		fmt.Println()
	}

	fmt.Println()
	fmt.Printf("Reviewed mappings: %d\n", summary.Total)
	fmt.Printf("Applied: %d\n", summary.Applied)
	fmt.Printf("New ingredients: %d\n", summary.Created)
	fmt.Printf("Failed: %d\n", summary.Failed)

	if summary.Failed > 0 {
		return fmt.Errorf(
			"%d ingredient mappings failed",
			summary.Failed,
		)
	}

	return nil
}
