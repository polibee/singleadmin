package models

import "time"

// AuditLog records state-changing admin HTTP actions with sanitized payloads.
type AuditLog struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"index"`
	User       *User     `gorm:"foreignKey:UserID"`
	Method     string    `gorm:"size:12;not null;index"`
	Path       string    `gorm:"size:255;not null;index"`
	IP         string    `gorm:"size:64"`
	StatusCode int       `gorm:"index"`
	DurationMs int64
	Payload    string    `gorm:"type:text"`
	CreatedAt  time.Time `gorm:"index"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
