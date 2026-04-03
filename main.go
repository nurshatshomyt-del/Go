package main

import (
	"gin-gorm-api/config"
	"gin-gorm-api/models"
	"gin-gorm-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(&models.Product{})

	router := gin.Default()
	routes.SetupRoutes(router)

	router.Run(":8080")
}
