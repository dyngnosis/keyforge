package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/models"
)

// RequireScope checks that the authenticated API key has the specified scope.
// Scopes are stored as a comma-separated string, e.g. "read,write".
func RequireScope(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, exists := c.Get("currentAPIKey")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			c.Abort()
			return
		}
		apiKey := key.(*models.APIKey)
		scopes := strings.Split(apiKey.Scopes, ",")
		for _, s := range scopes {
			if strings.TrimSpace(s) == scope {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient scope", "required": scope})
		c.Abort()
	}
}
