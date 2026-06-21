package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RoleMiddleware(roles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		role, exists := c.Get("role")

		if !exists {

			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Role not found",
			})

			c.Abort()

			return
		}

		authorized := false

		for _, allowedRole := range roles {

			if role == allowedRole {

				authorized = true

				break
			}
		}

		if !authorized {

			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Access denied",
			})

			c.Abort()

			return
		}

		c.Next()

	}

}
