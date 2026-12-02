package models

import "time"

// ScheduledTask represents a database-backed cron job managed through the Cron Jobs UI.
type ScheduledTask struct {
	BaseModel
	Name           string     `gorm:"size:120;not null"`
	Command        string     `gorm:"size:100;not null"` // registered handler key
	CronExpr       string     `gorm:"size:64;not null"`  // standard 5-field cron expression
	Description    string     `gorm:"size:255;default:''"`
	IsActive       bool       `gorm:"default:true;index"`
	LastRunAt      *time.Time `gorm:"index"`
	LastStatus     string     `gorm:"size:20;default:idle"` // idle | success | failed
	LastOutput     string     `gorm:"type:text"`
	LastDurationMs int64
}

func (ScheduledTask) TableName() string {
	return "scheduled_tasks"
}
