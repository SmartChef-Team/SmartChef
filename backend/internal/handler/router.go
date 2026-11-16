package handler

import (
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	userHandler *UserHandler,
	authHandler *AuthHandler,
	verificationHandler *EmailVerificationHandler,
	resendHandler *ResendVerificationHandler,
	loginHandler *LoginHandler,
	meHandler *MeHandler,
	requireAuth gin.HandlerFunc,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/verify-email", verificationHandler.VerifyEmail)
			auth.POST("/resend-verification", resendHandler.Resend)

			auth.POST("/login", loginHandler.Login)
			auth.POST("/refresh", loginHandler.Refresh)
			auth.POST("/logout", loginHandler.Logout)

			auth.GET("/me", requireAuth, meHandler.Me)
		}

		users := api.Group("/users")
		users.Use(requireAuth)

		{
			ownerOnly := middleware.RequireSameUserID("id")

			users.GET("/:id", ownerOnly, userHandler.GetProfile)

			users.GET(
				"/:id/restrictions",
				ownerOnly,
				userHandler.GetRestrictions,
			)

			users.POST(
				"/:id/restrictions",
				ownerOnly,
				userHandler.AddRestriction,
			)
		}

		categoryHandler := NewCategoryHandler()
		categories := api.Group("/categories")
		{
			categories.GET("", categoryHandler.ListCategory)
		}

		ingredientHandler := NewIngredientHandler()
		ingredients := api.Group("/ingredients")
		{
			ingredients.GET("", ingredientHandler.ListIngredients)
		}
		mealPlanHandler := NewMealPlanHandler()
		mealPlans := api.Group("/meal-plans")
		{
			mealPlans.GET("", mealPlanHandler.GetMealPlans)
			mealPlans.POST("", mealPlanHandler.CreateMealPlan)
		}
	}

	return r
}
