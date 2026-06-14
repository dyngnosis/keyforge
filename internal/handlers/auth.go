package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/db"
	"github.com/dyngnosis/keyforge/internal/models"
	"github.com/dyngnosis/keyforge/internal/util"
)

func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{"title": "Sign In"})
}

func HandleLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	var user models.User
	if result := db.DB.Where("username = ?", username).First(&user); result.Error != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Invalid credentials"})
		return
	}
	if !util.CheckPassword(user.PasswordHash, password) {
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Invalid credentials"})
		return
	}
	c.SetCookie("session_user", fmt.Sprintf("%d", user.ID), 86400, "/", "", false, true)
	c.Redirect(http.StatusFound, "/dashboard")
}

func HandleLogout(c *gin.Context) {
	c.SetCookie("session_user", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}

func ShowDashboard(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	var totalKeys, activeKeys int64
	db.DB.Model(&models.APIKey{}).Where("user_id = ?", user.ID).Count(&totalKeys)
	db.DB.Model(&models.APIKey{}).Where("user_id = ? AND is_active = ?", user.ID, true).Count(&activeKeys)
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":       "Dashboard",
		"currentUser": user,
		"totalKeys":   totalKeys,
		"activeKeys":  activeKeys,
	})
}
