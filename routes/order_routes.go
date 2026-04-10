package routes

import (
	"gin-gorm-api/controllers"
	"gin-gorm-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupOrderRoutes(router *gin.Engine) {
	orders := router.Group("/orders")
	{
		orders.GET("", controllers.GetOrders)
		orders.GET("/:id", controllers.GetOrderByID)
	}

	protectedOrders := router.Group("/orders")
	protectedOrders.Use(middleware.AuthMiddleware())
	{
		protectedOrders.POST("", controllers.CreateOrder)
		protectedOrders.DELETE("/:id", controllers.DeleteOrder)
	}
}
