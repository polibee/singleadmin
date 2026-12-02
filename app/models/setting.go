package models

import "time"

// Setting stores dynamic key-value system configuration.
type Setting struct {
	ID        uint      `gorm:"primaryKey"`
	Group     string    `gorm:"size:60;not null;index"`
	Key       string    `gorm:"size:120;uniqueIndex;not null"`
	Label     string    `gorm:"size:120;not null"`
	Value     string    `gorm:"type:text"`
	Type      string    `gorm:"size:20;default:string"` // string | text | bool | image
	UpdatedAt time.Time
}

func (Setting) TableName() string {
	return "settings"
}
