package main

import (
	"log"

	"go-training/api/graphql"
	"go-training/api/rest"
	"go-training/config"
	"go-training/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL not set")
	}

	// Connect to the database
	database.Connect(cfg.DatabaseURL)
	database.Migrate()

	// Set up Gin router
	router := gin.Default()

	// REST API routes
	rest.RegisterRoutes(router)

	// GraphQL endpoint
	graphql.RegisterEndpoint(router)

	// Start the server
	log.Println("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
