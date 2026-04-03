package routes

import (
	"gin-gorm-api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/ping", controllers.Ping)

	router.POST("/products", controllers.CreateProduct)
	router.GET("/products", controllers.GetProducts)
	router.GET("/products/:id", controllers.GetProductByID)
	router.PUT("/products/:id", controllers.UpdateProduct)
	router.DELETE("/products/:id", controllers.DeleteProduct)

	router.GET("/products/search", controllers.SearchProducts)
	router.PATCH("/products/:id/stock", controllers.UpdateStock)
	router.GET("/products/in-stock", controllers.GetInStockProducts)
	router.DELETE("/products", controllers.DeleteAllProducts)
}
