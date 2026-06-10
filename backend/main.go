package main

import (
	"log"
	"os"

	"task-manager/config"
	"task-manager/models"
	"task-manager/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	err := config.DB.AutoMigrate(&models.Task{})
	if err != nil {
		log.Fatalf("Critical Schema Error: Structural initialization execution failed: %v", err)
	}

	router := gin.Default()

	routes.RegisterTaskRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server listening cleanly on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server connection loop closed unexpected error: %v", err)
	}
}
