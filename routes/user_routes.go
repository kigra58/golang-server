package routes

import (
	"basicapp/controllers"
	"basicapp/middleware"

	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(router *gin.Engine) {
	userController := controllers.NewUserController()

	// Public routes (no authentication required)
	auth := router.Group("/api/auth")
	{
		auth.POST("/register", userController.RegisterUser)
		auth.POST("/login", userController.LoginUser)
	}

	// Protected routes (authentication required)
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// User profile routes
		api.GET("/profile", userController.GetProfile)
		
		// User management routes
		users := api.Group("/users")
		{
			users.GET("", userController.GetAllUsers)
			users.GET("/:id", userController.GetUserByID)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
		}
	}
}
