package handler

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		userHandler := NewUserHandler()

		users := api.Group("/users")
		{
			users.GET("/:id", userHandler.GetProfile)
			users.GET("/:id/restrictions", userHandler.GetRestrictions)
			users.POST("", userHandler.CreateUser)
			users.POST("/:id/restrictions", userHandler.AddRestriction)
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
