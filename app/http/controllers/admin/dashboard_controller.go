package admin

import (
	"fmt"
	"runtime"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"gorm.io/gorm"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/http/resources"
	"goravel/app/inertia"
	"goravel/app/models"
)

var bootTime = time.Now()

type DailyActivity struct {
	Date  string `json:"date"`
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type DashboardController struct{}

func NewDashboardController() *DashboardController {
	return &DashboardController{}
}

func (c *DashboardController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()

	var totalUsers, activeUsers, totalRoles, totalMedia, totalAuditLogs int64
	recentLogs := make([]resources.AuditLogResource, 0)
	activityTrend := build7DayTrend(db)

	if db != nil {
		db.Model(&models.User{}).Count(&totalUsers)
		db.Model(&models.User{}).Where("is_active = ?", true).Count(&activeUsers)
		db.Model(&models.Role{}).Count(&totalRoles)
		db.Model(&models.Media{}).Count(&totalMedia)
		db.Model(&models.AuditLog{}).Count(&totalAuditLogs)

		var rawLogs []models.AuditLog
		db.Preload("User").Order("id desc").Limit(6).Find(&rawLogs)
		for _, item := range rawLogs {
			recentLogs = append(recentLogs, resources.NewAuditLogResource(item))
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	memAllocMB := float64(mem.Alloc) / 1024 / 1024

	uptime := time.Since(bootTime).Truncate(time.Second)

	return inertia.Render(ctx, "Dashboard/Index", map[string]any{
		"stats": map[string]any{
			"totalUsers":     totalUsers,
			"activeUsers":    activeUsers,
			"totalRoles":     totalRoles,
			"totalMedia":     totalMedia,
			"totalAuditLogs": totalAuditLogs,
		},
		"recentLogs":    recentLogs,
		"activityTrend": activityTrend,
		"system": map[string]any{
			"goVersion":  runtime.Version(),
			"goroutines": runtime.NumGoroutine(),
			"memAllocMB": fmt.Sprintf("%.2f MB", memAllocMB),
			"uptime":     uptime.String(),
			"dbDriver":   facades.Config().GetString("gorm.connection", "sqlite"),
		},
	})
}

func build7DayTrend(db *gorm.DB) []DailyActivity {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	start := today.AddDate(0, 0, -6)

	counts := make(map[string]int64, 7)
	if db != nil {
		var logs []models.AuditLog
		db.Select("created_at").Where("created_at >= ?", start).Find(&logs)
		for _, l := range logs {
			key := l.CreatedAt.In(now.Location()).Format("2006-01-02")
			counts[key]++
		}
	}

	result := make([]DailyActivity, 0, 7)
	for i := 0; i < 7; i++ {
		day := start.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		result = append(result, DailyActivity{
			Date:  key,
			Label: day.Format("01-02"),
			Count: counts[key],
		})
	}
	return result
}
