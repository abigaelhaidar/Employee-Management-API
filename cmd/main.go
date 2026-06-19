package main

import (
	"employee-management-api/config"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Employee Management API is Running",
		})
	})

	router.Run(":8080")
}