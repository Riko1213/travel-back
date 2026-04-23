package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		currentRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"message": "эрх олдсонгүй"})
			c.Abort()
			return
		}

		role, ok := currentRole.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"message": "мэдээллийн формат буруу байна"})
			c.Abort()
			return
		}

		for _, allowedRole := range roles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"message": "эрхгүй хэрэглэгч"})
		c.Abort()
	}
}