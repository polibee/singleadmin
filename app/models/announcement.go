package models

import "time"

// Announcement represents a system-wide admin announcement / notification.
type Announcement struct {
	BaseModel
	UserID      uint       `gorm:"index"`
	User        *User      `gorm:"foreignKey:UserID;constraint:-"`
	Title       string     `gorm:"size:200;not null"`
	Content     string     `gorm:"type:text;not null"`
	Level       string     `gorm:"size:20;default:info"` // info | success | warning
	IsPublished bool       `gorm:"default:true;index"`
	PublishedAt *time.Time `gorm:"index"`
}

func (Announcement) TableName() string {
	return "announcements"
}

// AnnouncementRead tracks which administrators have read a given announcement.
type AnnouncementRead struct {
	ID             uint      `gorm:"primaryKey"`
	AnnouncementID uint      `gorm:"uniqueIndex:idx_ann_user;not null"`
	UserID         uint      `gorm:"uniqueIndex:idx_ann_user;not null"`
	ReadAt         time.Time `gorm:"index"`
}

func (AnnouncementRead) TableName() string {
	return "announcement_reads"
}
