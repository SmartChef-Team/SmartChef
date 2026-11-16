package handler

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(categoryHandler *CategoryHandler, ingredientHandler *IngredientHandler) *gin.Engine {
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

		categories := api.Group("/categories")
		{
			categories.GET("", categoryHandler.ListCategory)
		}

		ingredients := api.Group("/ingredients")
		{
			ingredients.GET("", ingredientHandler.ListIngredients)
		}
	}

	return r
}
