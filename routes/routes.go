package routes

import (
	"employee-management-api/controllers"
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

}