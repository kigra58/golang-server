package main

import (
	"basicapp/config"
	"basicapp/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Connect to database
	config.ConnectDatabase()
	defer config.DB.Close()

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode) // Change to gin.DebugMode for development

	// Initialize Gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "User Management API is running",
			"version": "1.0.0",
		})
	})

	// Setup routes
	routes.SetupUserRoutes(router)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Health check: http://localhost:%s/health", port)
	log.Printf("API Documentation:")
	log.Printf("  POST /api/auth/register - Register new user")
	log.Printf("  POST /api/auth/login - Login user")
	log.Printf("  GET  /api/profile - Get current user profile (protected)")
	log.Printf("  GET  /api/users - Get all users (protected)")
	log.Printf("  GET  /api/users/:id - Get user by ID (protected)")
	log.Printf("  PUT  /api/users/:id - Update user (protected)")
	log.Printf("  DELETE /api/users/:id - Delete user (protected)")

	// Start server
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
