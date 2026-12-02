package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/services"
)

type CronJobController struct{}

func NewCronJobController() *CronJobController {
	return &CronJobController{}
}

func (c *CronJobController) Index(ctx contractshttp.Context) contractshttp.Response {
	var tasks []models.ScheduledTask
	database.DB().Order("id asc").Find(&tasks)

	items := make([]resources.ScheduledTaskResource, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, resources.NewScheduledTaskResource(t))
	}

	return inertia.Render(ctx, "CronJobs/Index", map[string]any{
		"tasks":    items,
		"commands": services.AvailableTaskCommands(),
	})
}

type cronJobPayload struct {
	Name        string `json:"name"`
	Command     string `json:"command"`
	CronExpr    string `json:"cron_expr"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

func (c *CronJobController) Store(ctx contractshttp.Context) contractshttp.Response {
	var p cronJobPayload
	_ = ctx.Request().Bind(&p)

	errs := map[string]string{}
	if strings.TrimSpace(p.Name) == "" {
		errs["name"] = "Required"
	}
	if strings.TrimSpace(p.Command) == "" {
		errs["command"] = "Required"
	}
	if err := services.ValidateCronExpr(strings.TrimSpace(p.CronExpr)); err != nil {
		errs["cron_expr"] = i18n.TCtx(ctx, "cron.invalid_expr")
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	task := models.ScheduledTask{
		Name:        strings.TrimSpace(p.Name),
		Command:     strings.TrimSpace(p.Command),
		CronExpr:    strings.TrimSpace(p.CronExpr),
		Description: strings.TrimSpace(p.Description),
		IsActive:    p.IsActive,
		LastStatus:  "idle",
	}
	db := database.DB()
	_ = db.Create(&task).Error
	services.StartScheduler(db)
	return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "success", i18n.TCtx(ctx, "cron.created"))
}

func (c *CronJobController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()
	var task models.ScheduledTask
	if err := db.First(&task, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "error", "Not found")
	}

	var p cronJobPayload
	_ = ctx.Request().Bind(&p)
	if err := services.ValidateCronExpr(strings.TrimSpace(p.CronExpr)); err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"cron_expr": i18n.TCtx(ctx, "cron.invalid_expr")})
	}

	task.Name = strings.TrimSpace(p.Name)
	task.Command = strings.TrimSpace(p.Command)
	task.CronExpr = strings.TrimSpace(p.CronExpr)
	task.Description = strings.TrimSpace(p.Description)
	task.IsActive = p.IsActive
	_ = db.Save(&task).Error
	services.StartScheduler(db)
	return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "success", i18n.TCtx(ctx, "cron.updated"))
}

func (c *CronJobController) Toggle(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()
	var task models.ScheduledTask
	if err := db.First(&task, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "error", "Not found")
	}
	task.IsActive = !task.IsActive
	_ = db.Save(&task).Error
	services.StartScheduler(db)
	return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "success", i18n.TCtx(ctx, "cron.toggled"))
}

func (c *CronJobController) RunNow(ctx contractshttp.Context) contractshttp.Response {
	id := uint(ctx.Request().RouteInt("id"))
	if _, err := services.RunScheduledTaskNow(database.DB(), id); err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "error", i18n.TCtx(ctx, "cron.run_failed")+": "+err.Error())
	}
	return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "success", i18n.TCtx(ctx, "cron.run_success"))
}

func (c *CronJobController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()
	db.Delete(&models.ScheduledTask{}, id)
	services.StartScheduler(db)
	return inertia.RedirectWithFlash(ctx, "/admin/cron-jobs", "success", i18n.TCtx(ctx, "cron.deleted"))
}
