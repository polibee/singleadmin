package resources

import (
	"time"

	"goravel/app/models"
)

type ScheduledTaskResource struct {
	ID             uint       `json:"id"`
	Name           string     `json:"name"`
	Command        string     `json:"command"`
	CronExpr       string     `json:"cron_expr"`
	Description    string     `json:"description"`
	IsActive       bool       `json:"is_active"`
	LastRunAt      *time.Time `json:"last_run_at"`
	LastStatus     string     `json:"last_status"`
	LastOutput     string     `json:"last_output"`
	LastDurationMs int64      `json:"last_duration_ms"`
}

func NewScheduledTaskResource(t models.ScheduledTask) ScheduledTaskResource {
	return ScheduledTaskResource{
		ID:             t.ID,
		Name:           t.Name,
		Command:        t.Command,
		CronExpr:       t.CronExpr,
		Description:    t.Description,
		IsActive:       t.IsActive,
		LastRunAt:      t.LastRunAt,
		LastStatus:     t.LastStatus,
		LastOutput:     t.LastOutput,
		LastDurationMs: t.LastDurationMs,
	}
}
