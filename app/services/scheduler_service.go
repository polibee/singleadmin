package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"goravel/app/database"
	"goravel/app/models"
)

// TaskHandler executes a registered scheduled task and returns a summary output or error.
type TaskHandler func(db *gorm.DB) (string, error)

type CommandOption struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

var (
	schedMu    sync.Mutex
	cronEngine *cron.Cron
	handlers   = map[string]TaskHandler{
		"cleanup_audit_logs": func(db *gorm.DB) (string, error) {
			cutoff := time.Now().AddDate(0, 0, -30)
			res := db.Where("created_at < ?", cutoff).Delete(&models.AuditLog{})
			return fmt.Sprintf("Cleaned %d audit logs older than 30 days", res.RowsAffected), res.Error
		},
		"cleanup_login_logs": func(db *gorm.DB) (string, error) {
			cutoff := time.Now().AddDate(0, 0, -30)
			res := db.Where("created_at < ?", cutoff).Delete(&models.LoginLog{})
			return fmt.Sprintf("Cleaned %d login logs older than 30 days", res.RowsAffected), res.Error
		},
		"cache_clear": func(_ *gorm.DB) (string, error) {
			InvalidateRBACCache()
			return "RBAC cache cleared successfully", nil
		},
		"health_ping": func(_ *gorm.DB) (string, error) {
			if err := database.HealthCheck(context.Background()); err != nil {
				return "DB ping failed", err
			}
			return "Database health check OK", nil
		},
	}
)

// RegisterTaskHandler registers a custom business cron handler by key.
func RegisterTaskHandler(key string, fn TaskHandler) {
	schedMu.Lock()
	defer schedMu.Unlock()
	handlers[key] = fn
}

// AvailableTaskCommands returns built-in task handlers selectable in the Cron Jobs UI.
func AvailableTaskCommands() []CommandOption {
	return []CommandOption{
		{Key: "cleanup_audit_logs", Label: "cleanup_audit_logs", Description: "Clean audit logs older than 30 days"},
		{Key: "cleanup_login_logs", Label: "cleanup_login_logs", Description: "Clean login logs older than 30 days"},
		{Key: "cache_clear", Label: "cache_clear", Description: "Clear RBAC permission & menu cache"},
		{Key: "health_ping", Label: "health_ping", Description: "Verify database connectivity"},
	}
}

// ValidateCronExpr validates a standard 5-field cron expression.
func ValidateCronExpr(expr string) error {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	_, err := parser.Parse(expr)
	return err
}

// StartScheduler starts (or reloads) the background robfig/cron engine from active DB tasks.
func StartScheduler(db *gorm.DB) {
	if db == nil {
		return
	}
	schedMu.Lock()
	defer schedMu.Unlock()

	if cronEngine != nil {
		cronEngine.Stop()
	}

	c := cron.New()
	var tasks []models.ScheduledTask
	db.Where("is_active = ?", true).Find(&tasks)

	for _, t := range tasks {
		taskID := t.ID
		_, _ = c.AddFunc(t.CronExpr, func() {
			_, _ = RunScheduledTaskNow(db, taskID)
		})
	}
	c.Start()
	cronEngine = c
}

// RunScheduledTaskNow executes a ScheduledTask immediately and records its status, output, and duration.
func RunScheduledTaskNow(db *gorm.DB, taskID uint) (*models.ScheduledTask, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	var task models.ScheduledTask
	if err := db.First(&task, taskID).Error; err != nil {
		return nil, err
	}

	schedMu.Lock()
	fn, ok := handlers[task.Command]
	schedMu.Unlock()

	start := time.Now()
	now := start
	task.LastRunAt = &now

	if !ok {
		task.LastStatus = "failed"
		task.LastOutput = "unregistered command: " + task.Command
		task.LastDurationMs = time.Since(start).Milliseconds()
		_ = db.Save(&task).Error
		return &task, fmt.Errorf("%s", task.LastOutput)
	}

	out, runErr := fn(db)
	task.LastDurationMs = time.Since(start).Milliseconds()
	if runErr != nil {
		task.LastStatus = "failed"
		task.LastOutput = runErr.Error()
	} else {
		task.LastStatus = "success"
		task.LastOutput = out
	}
	_ = db.Save(&task).Error
	return &task, runErr
}
