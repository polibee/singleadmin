package models

import (
	"time"
)

// User represents an administrator account stored via GORM.
type User struct {
	BaseModel
	Name         string     `gorm:"size:100;not null"`
	Email        string     `gorm:"size:190;uniqueIndex;not null"`
	Password     string     `gorm:"size:255;not null" json:"-"`
	Avatar       string     `gorm:"size:255;default:''"`
	IsActive         bool       `gorm:"default:true;index"`
	IsSuperAdmin     bool       `gorm:"default:false;index"`
	TwoFactorSecret  string     `gorm:"size:128;default:''" json:"-"`
	TwoFactorEnabled bool       `gorm:"default:false"`
	LastLoginAt      *time.Time `gorm:"index"`
	Roles        []Role     `gorm:"many2many:role_user;"`
}

func (User) TableName() string {
	return "users"
}
