package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/db"
	"github.com/dyngnosis/keyforge/internal/models"
	"github.com/dyngnosis/keyforge/internal/util"
)

func RequireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("session_user")
		if err != nil || cookie == "" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		id, err := strconv.ParseUint(cookie, 10, 64)
		if err != nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		var user models.User
		if result := db.DB.First(&user, id); result.Error != nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Set("currentUser", &user)
		c.Next()
	}
}

func RequireAPIKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawKey := c.GetHeader("X-API-Key")
		if rawKey == "" {
			auth := c.GetHeader("Authorization")
			if len(auth) > 7 && auth[:7] == "Bearer " {
				rawKey = auth[7:]
			}
		}
		if rawKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			c.Abort()
			return
		}
		keyHash := util.HashKey(rawKey)
		var apiKey models.APIKey
		if result := db.DB.Where("key_hash = ? AND is_active = ?", keyHash, true).First(&apiKey); result.Error != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or inactive API key"})
			c.Abort()
			return
		}
		c.Set("currentAPIKey", &apiKey)
		c.Next()
	}
}
