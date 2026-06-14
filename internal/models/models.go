package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username     string `gorm:"uniqueIndex;not null"`
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"default:user"`
}

type APIKey struct {
	gorm.Model
	UserID      uint       `gorm:"index"`
	Name        string     `gorm:"not null"`
	KeyHash     string     `gorm:"uniqueIndex"`
	Prefix      string     `gorm:"size:8"`
	Scopes      string
	Description string     `gorm:"type:text"`
	Tags        string     `gorm:"type:text"`
	IsActive    bool       `gorm:"default:true"`
	LastUsedAt  *time.Time
	ExpiresAt   *time.Time
	RevokedAt   *time.Time
}

type UsageLog struct {
	gorm.Model
	KeyID      uint
	Endpoint   string
	IPAddress  string
	StatusCode int
}

type AuditLog struct {
	gorm.Model
	UserID     uint
	Action     string
	TargetType string
	TargetID   uint
	Details    string
	IPAddress  string
}
