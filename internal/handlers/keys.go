package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/dyngnosis/keyforge/internal/db"
	"github.com/dyngnosis/keyforge/internal/models"
	"github.com/dyngnosis/keyforge/internal/util"
)

func ListKeys(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	var keys []models.APIKey
	db.DB.Where("user_id = ?", user.ID).Find(&keys)
	c.HTML(http.StatusOK, "keys/list.html", gin.H{"title": "API Keys", "currentUser": user, "keys": keys})
}

func ShowNewKey(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	c.HTML(http.StatusOK, "keys/new.html", gin.H{"title": "Create API Key", "currentUser": user})
}

func CreateKey(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	name := c.PostForm("name")
	scopes := c.PostForm("scopes")
	description := c.PostForm("description")
	tags := c.PostForm("tags")
	raw, prefix, hash, err := util.GenerateKey()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "keys/new.html", gin.H{"error": "failed to generate key"})
		return
	}
	key := models.APIKey{
		UserID:      user.ID,
		Name:        name,
		KeyHash:     hash,
		Prefix:      prefix,
		Scopes:      scopes,
		Description: description,
		Tags:        tags,
		IsActive:    true,
	}
	db.DB.Create(&key)
	c.HTML(http.StatusOK, "keys/created.html", gin.H{"title": "Key Created", "currentUser": user, "rawKey": raw, "key": key})
}

func RevokeKey(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	now := time.Now()
	db.DB.Model(&models.APIKey{}).Where("id = ? AND user_id = ?", id, user.ID).Updates(map[string]interface{}{"is_active": false, "revoked_at": &now})
	c.Redirect(http.StatusFound, "/keys")
}

func ShowKey(c *gin.Context) {
	user := c.MustGet("currentUser").(*models.User)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var key models.APIKey
	if result := db.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&key); result.Error != nil {
		c.Redirect(http.StatusFound, "/keys")
		return
	}
	var logs []models.UsageLog
	db.DB.Where("key_id = ?", key.ID).Order("created_at desc").Limit(20).Find(&logs)
	c.HTML(http.StatusOK, "keys/detail.html", gin.H{"title": key.Name, "currentUser": user, "key": key, "logs": logs})
}

func ValidateKey(c *gin.Context) {
	key := c.MustGet("currentAPIKey").(*models.APIKey)
	requiredScope := c.Query("scope")
	granted := false
	if requiredScope != "" {
		for _, s := range strings.Split(key.Scopes, ",") {
			if strings.TrimSpace(s) == requiredScope {
				granted = true
				break
			}
		}
	} else {
		granted = true
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":         true,
		"key_id":        key.ID,
		"prefix":        key.Prefix,
		"scopes":        key.Scopes,
		"scope_granted": granted,
	})
}

func APIListKeys(c *gin.Context) {
	apiKey := c.MustGet("currentAPIKey").(*models.APIKey)
	tag := c.Query("tag")

	var keys []models.APIKey
	if tag != "" {
		db.DB.Where("tags LIKE ? AND is_active = ?", "%"+tag+"%", true).Find(&keys)
	} else {
		db.DB.Where("user_id = ? AND is_active = ?", apiKey.UserID, true).Find(&keys)
	}
	c.JSON(http.StatusOK, keys)
}

func APICreateKey(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "use web interface to create keys"})
}

func APIRevokeKey(c *gin.Context) {
	apiKey := c.MustGet("currentAPIKey").(*models.APIKey)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key id"})
		return
	}
	now := time.Now()
	result := db.DB.Model(&models.APIKey{}).
		Where("id = ? AND user_id = ?", id, apiKey.UserID).
		Updates(map[string]interface{}{"is_active": false, "revoked_at": &now})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}
