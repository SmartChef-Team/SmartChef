package main

import (
	"errors"
	"github.com/joho/godotenv"
	"log"
	"os"
	"smartchef/internal/database"
	"smartchef/internal/handler"
	"smartchef/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := godotenv.Load("../.env"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	db, err := database.NewPostgresDB()
	if err != nil {
		return err
	}
	defer db.Close()
	log.Println("Успешное подключение к PostgreSQL!")

	categoryHandler := handler.NewCategoryHandler(repository.NewCategoryRepository(db))
	ingredientHandler := handler.NewIngredientHandler(repository.NewIngredientRepository(db))
	router := handler.SetupRouter(categoryHandler, ingredientHandler)
	return router.Run(":8080")
}
