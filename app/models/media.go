package models

import "time"

// Media stores uploaded file metadata managed by the Media Library.
type Media struct {
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      `gorm:"index"`
	User         *User     `gorm:"foreignKey:UserID"`
	Disk         string    `gorm:"size:32;default:local"`
	Path         string    `gorm:"size:255;not null"`
	URL          string    `gorm:"size:255;not null"`
	OriginalName string    `gorm:"size:255;not null"`
	MimeType     string    `gorm:"size:120;default:''"`
	Size         int64     `gorm:"default:0"`
	CreatedAt    time.Time `gorm:"index"`
}

func (Media) TableName() string {
	return "media"
}
