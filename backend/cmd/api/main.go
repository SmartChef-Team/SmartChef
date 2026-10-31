package main

import (
	"log"
	"smartchef/internal/database"
	"smartchef/internal/handler"
	"smartchef/internal/repository"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден")
	}

	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Критическая ошибка: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)

	userHandler := handler.NewUserHandler(userRepo)

	r := handler.SetupRouter(userHandler)
	r.Run(":8080")
}
