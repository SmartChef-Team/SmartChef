package main

import (
	"log"
	"os"

	"smartchef/internal/database"
	"smartchef/internal/handler"
	"smartchef/internal/mailer"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"
	"smartchef/internal/service"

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

	codeHasher, err := service.NewEmailCodeHasher(
		os.Getenv("EMAIL_CODE_HMAC_KEY"),
	)
	if err != nil {
		log.Fatalf(
			"Неверная конфигурация подтверждения email: %v",
			err,
		)
	}

	emailSender, err := mailer.NewResendSender(
		os.Getenv("RESEND_API_KEY"),
		os.Getenv("EMAIL_FROM"),
	)
	if err != nil {
		log.Fatalf(
			"Неверная конфигурация отправки email: %v",
			err,
		)
	}

	jwtManager, err := service.NewJWTManager(
		os.Getenv("JWT_SECRET"),
	)
	if err != nil {
		log.Fatalf("Ошибка конфигурации JWT: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	userHandler := handler.NewUserHandler(userRepo)
	meHandler := handler.NewMeHandler(userRepo)

	registrationRepo := repository.NewRegistrationRepository(db)

	authService := service.NewAuthService(
		registrationRepo,
		service.Argon2idHasher{},
		codeHasher,
		emailSender,
	)

	authHandler := handler.NewAuthHandler(authService)

	loginService, err := service.NewLoginService(
		userRepo,
		service.Argon2idHasher{},
	)
	if err != nil {
		log.Fatalf("Ошибка инициализации входа: %v", err)
	}

	sessionRepo := repository.NewSessionRepository(db)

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
		log.Fatal("Secure cookies are required in production")
	}

	loginHandler := handler.NewLoginHandler(
		sessionService,
		cookieSecure,
	)

	verificationHandler := handler.NewEmailVerificationHandler(
		authService,
	)

	resendHandler := handler.NewResendVerificationHandler(authService)

	r := handler.SetupRouter(
		userHandler,
		authHandler,
		verificationHandler,
		resendHandler,
		loginHandler,
		meHandler,
		authGuard,
	)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Ошибка запуска HTTP-сервера: %v", err)
	}
}
