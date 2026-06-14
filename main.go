package main

import (
	"html/template"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/db"
	"github.com/dyngnosis/keyforge/internal/handlers"
	"github.com/dyngnosis/keyforge/internal/middleware"
)

func main() {
	if err := db.Init(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	r := gin.Default()

	r.SetFuncMap(template.FuncMap{
		"splitComma": func(s string) []string {
			parts := strings.Split(s, ",")
			result := make([]string, 0, len(parts))
			for _, p := range parts {
				if t := strings.TrimSpace(p); t != "" {
					result = append(result, t)
				}
			}
			return result
		},
	})

	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")

	r.GET("/login", handlers.ShowLogin)
	r.POST("/login", handlers.HandleLogin)
	r.GET("/logout", handlers.HandleLogout)

	auth := r.Group("/", middleware.RequireSession())
	{
		auth.GET("/", handlers.ShowDashboard)
		auth.GET("/dashboard", handlers.ShowDashboard)
		auth.GET("/keys", handlers.ListKeys)
		auth.GET("/keys/new", handlers.ShowNewKey)
		auth.POST("/keys/create", handlers.CreateKey)
		auth.POST("/keys/:id/revoke", handlers.RevokeKey)
		auth.GET("/keys/:id", handlers.ShowKey)
		auth.GET("/audit", handlers.ShowAudit)
	}

	api := r.Group("/api/v1", middleware.RequireAPIKey())
	{
		api.POST("/keys/validate", handlers.ValidateKey)
		api.GET("/keys", handlers.APIListKeys)
		api.POST("/keys", handlers.APICreateKey)
		api.DELETE("/keys/:id", handlers.APIRevokeKey)
	}

	log.Println("Keyforge starting on :8080")
	r.Run(":8080")
}
