package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel defines common primary key, timestamp, and soft-delete fields for GORM models.
type BaseModel struct {
	ID        uint           `gorm:"primaryKey"`
	CreatedAt time.Time      `gorm:"index"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
