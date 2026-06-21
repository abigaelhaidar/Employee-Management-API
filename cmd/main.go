package main

import (
	"employee-management-api/config"
	"employee-management-api/migrations"
	"employee-management-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	migrations.Migrate()

	router := gin.Default()

	router.SetTrustedProxies(nil)

	routes.SetupRoutes(router)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Employee Management API is Running",
		})
	})

	router.Run(":8080")
}