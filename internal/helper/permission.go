package auth

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func CanUpdateUser(c *gin.Context, targetUserID int64) bool {
	userIDValue, exists := c.Get("userID")
	if !exists {
		fmt.Println("user_id context-д байхгүй байна")
		return false
	}

	roleValue, exists := c.Get("role")
	if !exists {
		fmt.Println("role context-д байхгүй байна")
		return false
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		fmt.Println("user_id буруу форматтай байна")
		return false
	}

	role, ok := roleValue.(string)
	if !ok {
		fmt.Println("role буруу форматтай байна")
		return false
	}

	return role == "admin" || currentUserID == targetUserID
}