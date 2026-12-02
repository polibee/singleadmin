package models

import "time"

// LoginLog records every administrator authentication attempt (success or failure).
type LoginLog struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"index"`
	Email     string    `gorm:"size:190;index;not null"`
	IP        string    `gorm:"size:64;index"`
	UserAgent string    `gorm:"size:500"`
	Success   bool      `gorm:"index"`
	Reason    string    `gorm:"size:255;default:''"`
	CreatedAt time.Time `gorm:"index"`
}

func (LoginLog) TableName() string {
	return "login_logs"
}
