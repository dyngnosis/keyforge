package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/db"
	"github.com/dyngnosis/keyforge/internal/models"
)

func ShowAudit(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	var logs []models.AuditLog
	db.DB.Order("created_at desc").Limit(100).Find(&logs)
	c.HTML(http.StatusOK, "audit.html", gin.H{"title": "Audit Log", "currentUser": user, "logs": logs})
}
