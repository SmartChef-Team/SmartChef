package handler

import (
	"smartchef/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	userHandler *UserHandler,
	preferences *PreferencesHandler,
	authHandler *AuthHandler,
	verificationHandler *EmailVerificationHandler,
	resendHandler *ResendVerificationHandler,
	loginHandler *LoginHandler,
	meHandler *MeHandler,
	requireAuth gin.HandlerFunc,
	categoryHandler *CategoryHandler,
	ingredientHandler *IngredientHandler,
	inventoryHandler *InventoryHandler,
	mealPlanHandler *MealPlanHandler,
	recipeHandler *RecipeHandler,
	menuHandler *MenuHandler,
	shoppingListHandler *ShoppingListHandler,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)

		auth.POST(
			"/verify-email",
			verificationHandler.VerifyEmail,
		)

		auth.POST(
			"/resend-verification",
			resendHandler.Resend,
		)

		auth.POST("/login", loginHandler.Login)
		auth.POST("/refresh", loginHandler.Refresh)
		auth.POST("/logout", loginHandler.Logout)

		auth.GET("/me", requireAuth, meHandler.Me)
	}

	api.GET("/kitchen-appliances", preferences.Appliances)
	users := api.Group("/users")
	users.Use(requireAuth)
	{
		ownerOnly := middleware.RequireSameUserID("id")
		users.DELETE("/:id/restrictions/:restrictionId", ownerOnly, userHandler.DeleteRestriction)
		users.GET("/:id/favorites", ownerOnly, preferences.Favorites)
		users.POST("/:id/favorites", ownerOnly, preferences.AddFavorite)
		users.DELETE("/:id/favorites/:ingredientId", ownerOnly, preferences.DeleteFavorite)
		users.GET("/:id/kitchen-settings", ownerOnly, preferences.Kitchen)
		users.PUT("/:id/kitchen-settings", ownerOnly, preferences.ReplaceKitchen)

		users.GET(
			"/:id",
			ownerOnly,
			userHandler.GetProfile,
		)
		users.PATCH(
			"/:id",
			ownerOnly,
			userHandler.UpdateProfile,
		)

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

	categories := api.Group("/categories")
	{
		categories.GET(
			"",
			categoryHandler.ListCategory,
		)
	}

	ingredients := api.Group("/ingredients")
	{
		ingredients.GET(
			"",
			ingredientHandler.ListIngredients,
		)
	}

	mealPlans := api.Group("/meal-plans")
	mealPlans.Use(requireAuth)
	{
		mealPlans.GET(
			"",
			mealPlanHandler.GetMealPlans,
		)

		mealPlans.POST(
			"",
			mealPlanHandler.CreateMealPlan,
		)
	}

	inventory := api.Group("/inventory")
	inventory.Use(requireAuth)
	{
		inventory.GET(
			"",
			inventoryHandler.GetUserInventory,
		)

		inventory.POST(
			"",
			inventoryHandler.AddItem,
		)

		inventory.PATCH(
			"/:id",
			inventoryHandler.UpdateItem,
		)

		inventory.DELETE(
			"/:id",
			inventoryHandler.DeleteItem,
		)
	}

	// Каталог опубликованных рецептов.
	recipes := api.Group("/recipes")
	{
		recipes.GET("", recipeHandler.GetAll)
		recipes.GET("/:id", recipeHandler.GetByID)
	}

	// Генерация меню пользователя.
	menus := api.Group("/menus")
	menus.Use(requireAuth)
	{
		menus.POST("/generate", menuHandler.Generate)
		menus.GET("/:id", menuHandler.GetByID)
	}

	// ==========================================
	// Списки покупок пользователя
	// ==========================================

	shoppingLists := api.Group("/shopping-lists")

	// Все операции требуют авторизации.
	shoppingLists.Use(requireAuth)

	{
		// Сформировать список покупок
		// на основе сохранённого меню.
		shoppingLists.POST(
			"/generate",
			shoppingListHandler.Generate,
		)

		shoppingLists.POST("/:id/refresh-prices", shoppingListHandler.RefreshPrices)

		// Получить существующий список покупок.
		shoppingLists.GET(
			"/:id",
			shoppingListHandler.GetByID,
		)
	}

	return r
}
