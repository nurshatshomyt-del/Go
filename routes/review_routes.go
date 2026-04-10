package routes

import (
	"gin-gorm-api/controllers"
	"gin-gorm-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupReviewRoutes(router *gin.Engine) {
	reviews := router.Group("/reviews")
	{
		reviews.GET("", controllers.GetReviews)
		reviews.GET("/:id", controllers.GetReviewByID)
	}

	protectedReviews := router.Group("/reviews")
	protectedReviews.Use(middleware.AuthMiddleware())
	{
		protectedReviews.POST("", controllers.CreateReview)
		protectedReviews.DELETE("/:id", controllers.DeleteReview)
	}
}
