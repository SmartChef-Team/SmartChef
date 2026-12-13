package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"smartchef/internal/database"
	"smartchef/internal/handler"
	"smartchef/internal/mailer"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"
	"smartchef/internal/service"
	"smartchef/internal/vkusvill"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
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

	log.Println("Успешное подключение к PostgreSQL")

	codeHasher, err := service.NewEmailCodeHasher(
		os.Getenv("EMAIL_CODE_HMAC_KEY"),
	)
	if err != nil {
		return fmt.Errorf(
			"configure email verification: %w",
			err,
		)
	}

	emailSender, err := mailer.NewResendSender(
		os.Getenv("RESEND_API_KEY"),
		os.Getenv("EMAIL_FROM"),
	)
	if err != nil {
		return fmt.Errorf(
			"configure email sender: %w",
			err,
		)
	}

	jwtManager, err := service.NewJWTManager(
		os.Getenv("JWT_SECRET"),
	)
	if err != nil {
		return fmt.Errorf("configure JWT: %w", err)
	}

	userRepo := repository.NewUserRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	categoryRepo := repository.NewCategoryRepository(db)
	ingredientRepo := repository.NewIngredientRepository(db)

	inventoryRepo := repository.NewInventoryRepository(db)

	mealPlanRepo := repository.NewMealPlanRepository(db)

	recipeRepo := repository.NewRecipeRepository(db)

	menuRepo := repository.NewMenuRepository(db)

	authService := service.NewAuthService(
		registrationRepo,
		service.Argon2idHasher{},
		codeHasher,
		emailSender,
	)

	loginService, err := service.NewLoginService(
		userRepo,
		service.Argon2idHasher{},
	)
	if err != nil {
		return fmt.Errorf("configure login: %w", err)
	}

	sessionService := service.NewSessionService(
		loginService,
		sessionRepo,
		jwtManager,
	)

	authGuard := middleware.RequireAuth(
		jwtManager,
		sessionRepo,
	)

	cookieSecure := os.Getenv("AUTH_COOKIE_SECURE") != "false"

	if os.Getenv("APP_ENV") == "production" && !cookieSecure {
		return errors.New(
			"Secure cookies are required in production",
		)
	}

	userHandler := handler.NewUserHandler(userRepo)
	meHandler := handler.NewMeHandler(userRepo)

	authHandler := handler.NewAuthHandler(authService)

	verificationHandler := handler.NewEmailVerificationHandler(
		authService,
	)

	resendHandler := handler.NewResendVerificationHandler(
		authService,
	)

	loginHandler := handler.NewLoginHandler(
		sessionService,
		cookieSecure,
	)

	categoryHandler := handler.NewCategoryHandler(
		categoryRepo,
	)

	ingredientHandler := handler.NewIngredientHandler(
		ingredientRepo,
	)

	inventoryHandler := handler.NewInventoryHandler(
		inventoryRepo,
	)

	mealPlanHandler := handler.NewMealPlanHandler(
		mealPlanRepo,
	)

	// Обработчик каталога рецептов.
	recipeHandler := handler.NewRecipeHandler(recipeRepo)

	// Алгоритм выбора блюд.
	recipeSelector := service.NewRecipeSelectionService()

	// Сервис генерации меню.
	menuGenerationService := service.NewMenuGenerationService(
		recipeRepo,
		menuRepo,
		recipeSelector,
	)

	// Обработчик HTTP-запросов меню.
	menuHandler := handler.NewMenuHandler(
		menuGenerationService,
	)

	// Репозиторий списков покупок.
	shoppingListRepo := repository.NewShoppingListRepository(db)

	// Сервис генерации списков покупок.
	var provider service.PriceProvider
	if os.Getenv("VKUSVILL_ENABLED") != "false" {
		provider = vkusvill.New(os.Getenv("VKUSVILL_TOKEN"))
	}
	shoppingListService := service.NewShoppingListGenerationService(
		shoppingListRepo, provider,
	)

	// HTTP-обработчик списков покупок.
	shoppingListHandler := handler.NewShoppingListHandler(
		shoppingListService,
	)

	router := handler.SetupRouter(
		userHandler,
		handler.NewPreferencesHandler(repository.NewPreferencesRepository(db)),
		authHandler,
		verificationHandler,
		resendHandler,
		loginHandler,
		meHandler,
		authGuard,
		categoryHandler,
		ingredientHandler,
		inventoryHandler,
		mealPlanHandler,
		recipeHandler,
		menuHandler,
		shoppingListHandler,
	)

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("SmartChef API запускается на %s", addr)
	if err := router.Run(addr); err != nil {
		return fmt.Errorf("run API server: %w", err)
	}
	return nil
}
