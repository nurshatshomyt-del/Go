package routes

import (
	"gin-gorm-api/controllers"
	"gin-gorm-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupCategoryRoutes(router *gin.Engine) {
	categories := router.Group("/categories")
	{
		categories.GET("", controllers.GetCategories)
		categories.GET("/:id", controllers.GetCategoryByID)
	}

	protectedCategories := router.Group("/categories")
	protectedCategories.Use(middleware.AuthMiddleware())
	{
		protectedCategories.POST("", controllers.CreateCategory)
		protectedCategories.PUT("/:id", controllers.UpdateCategory)
		protectedCategories.DELETE("/:id", controllers.DeleteCategory)
	}
}
