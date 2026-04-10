package routes

import (
	"gin-gorm-api/controllers"
	"gin-gorm-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupProductRoutes(router *gin.Engine) {
	products := router.Group("/products")
	{
		products.GET("", controllers.GetProducts)
		products.GET("/in-stock", controllers.GetInStockProducts)
		products.GET("/search", controllers.SearchProducts)
		products.GET("/:id", controllers.GetProductByID)
	}

	protectedProducts := router.Group("/products")
	protectedProducts.Use(middleware.AuthMiddleware())
	{
		protectedProducts.POST("", controllers.CreateProduct)
		protectedProducts.PUT("/:id", controllers.UpdateProduct)
		protectedProducts.PATCH("/:id/stock", controllers.UpdateStock)
		protectedProducts.DELETE("/:id", controllers.DeleteProduct)
		protectedProducts.DELETE("", controllers.DeleteAllProducts)
	}
}
