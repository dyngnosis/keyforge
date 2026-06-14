package db

import (
	"os"

	"github.com/dyngnosis/keyforge/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() error {
	os.MkdirAll("./data", 0755)
	var err error
	DB, err = gorm.Open(sqlite.Open("./data/keyforge.db"), &gorm.Config{})
	if err != nil {
		return err
	}
	return DB.AutoMigrate(&models.User{}, &models.APIKey{}, &models.UsageLog{}, &models.AuditLog{})
}
