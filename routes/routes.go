package routes

import "github.com/gin-gonic/gin"

func SetupRoutes(router *gin.Engine) {
	SetupAuthRoutes(router)
	SetupProductRoutes(router)
	SetupOrderRoutes(router)
	SetupCategoryRoutes(router)
	SetupReviewRoutes(router)
}
