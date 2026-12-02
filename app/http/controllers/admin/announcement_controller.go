package admin

import (
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/middleware"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/query"
)

type AnnouncementController struct{}

func NewAnnouncementController() *AnnouncementController {
	return &AnnouncementController{}
}

func (c *AnnouncementController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	search := strings.TrimSpace(ctx.Request().Query("search"))

	pageRes, err := query.Paginate(
		db.Preload("User"),
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 15),
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{"id": "id"},
			DefaultSort:  "id desc",
			SearchCols:   []string{"title", "content"},
		},
		func(a models.Announcement) resources.AnnouncementResource {
			return resources.NewAnnouncementResource(a, false)
		},
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "Failed to load announcements")
	}

	return inertia.Render(ctx, "Announcements/Index", map[string]any{
		"announcements": pageRes,
		"filters":       map[string]any{"search": search},
	})
}

type announcementPayload struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	Level       string `json:"level"`
	IsPublished bool   `json:"is_published"`
}

func (c *AnnouncementController) Store(ctx contractshttp.Context) contractshttp.Response {
	var p announcementPayload
	_ = ctx.Request().Bind(&p)
	title := strings.TrimSpace(p.Title)
	content := strings.TrimSpace(p.Content)
	if title == "" || content == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"title": "标题和内容不能为空"})
	}
	level := strings.TrimSpace(p.Level)
	if level == "" {
		level = "info"
	}
	var userID uint
	if u := middleware.CurrentUser(ctx); u != nil {
		userID = u.ID
	}
	var pubAt *time.Time
	if p.IsPublished {
		now := time.Now()
		pubAt = &now
	}
	item := models.Announcement{
		UserID:      userID,
		Title:       title,
		Content:     content,
		Level:       level,
		IsPublished: p.IsPublished,
		PublishedAt: pubAt,
	}
	_ = database.DB().Create(&item).Error
	return inertia.RedirectWithFlash(ctx, "/admin/announcements", "success", i18n.TCtx(ctx, "announcements.created"))
}

func (c *AnnouncementController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	var item models.Announcement
	if err := database.DB().First(&item, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/announcements", "error", "Not found")
	}
	var p announcementPayload
	_ = ctx.Request().Bind(&p)
	item.Title = strings.TrimSpace(p.Title)
	item.Content = strings.TrimSpace(p.Content)
	if p.Level != "" {
		item.Level = p.Level
	}
	item.IsPublished = p.IsPublished
	if p.IsPublished && item.PublishedAt == nil {
		now := time.Now()
		item.PublishedAt = &now
	}
	_ = database.DB().Save(&item).Error
	return inertia.RedirectWithFlash(ctx, "/admin/announcements", "success", i18n.TCtx(ctx, "announcements.updated"))
}

func (c *AnnouncementController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	database.DB().Delete(&models.Announcement{}, id)
	return inertia.RedirectWithFlash(ctx, "/admin/announcements", "success", i18n.TCtx(ctx, "announcements.deleted"))
}

func (c *AnnouncementController) MarkRead(ctx contractshttp.Context) contractshttp.Response {
	id := uint(ctx.Request().RouteInt("id"))
	user := middleware.CurrentUser(ctx)
	if user != nil && id > 0 {
		rec := models.AnnouncementRead{
			AnnouncementID: id,
			UserID:         user.ID,
			ReadAt:         time.Now(),
		}
		database.DB().FirstOrCreate(&rec, models.AnnouncementRead{AnnouncementID: id, UserID: user.ID})
	}
	target := ctx.Request().Header("Referer", "/admin")
	return ctx.Response().Redirect(303, target)
}

func (c *AnnouncementController) MarkAllRead(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user != nil {
		db := database.DB()
		var published []models.Announcement
		db.Select("id").Where("is_published = ?", true).Find(&published)
		now := time.Now()
		for _, a := range published {
			rec := models.AnnouncementRead{AnnouncementID: a.ID, UserID: user.ID, ReadAt: now}
			db.FirstOrCreate(&rec, models.AnnouncementRead{AnnouncementID: a.ID, UserID: user.ID})
		}
	}
	target := ctx.Request().Header("Referer", "/admin")
	return inertia.RedirectWithFlash(ctx, target, "success", i18n.TCtx(ctx, "announcements.marked_read"))
}
