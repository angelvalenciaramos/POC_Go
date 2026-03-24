package main

import (
	"coffee-shop/config"
	"coffee-shop/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// Loads .env automatically
	godotenv.Load()

	// Connect to database
	config.ConnectDatabase()

	// Create Gin router
	r := gin.Default()

	// Register all routes
	routes.SetupRoutes(r)

	// Start server on port 8282
	r.Run(":8282")
}
