package routes

import (
	"employee-management-api/controllers"
	"employee-management-api/middleware"
	"employee-management-api/repositories"
	"employee-management-api/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	userRepo := repositories.NewUserRepository()

	userService := services.NewUserService(userRepo)

	authController := controllers.NewAuthController(userService)

	router.POST("/register", authController.Register)
	router.POST("/login", authController.Login)

	router.GET(
		"/profile",
		middleware.AuthMiddleware(),
		func(c *gin.Context) {

			userID, _ := c.Get("user_id")

			email, _ := c.Get("email")

			role, _ := c.Get("role")

			c.JSON(200, gin.H{
				"success": true,
				"user_id": userID,
				"email":   email,
				"role":    role,
			})

		},
	)

	router.GET(
		"/admin",
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("admin"),
		func(c *gin.Context) {
			c.JSON(200, gin.H{
				"success": true,
				"message": "Welcome Admin",
			})
		},
	)

}
