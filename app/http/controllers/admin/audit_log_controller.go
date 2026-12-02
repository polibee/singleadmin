package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/inertia"
	"goravel/app/query"
)

type AuditLogController struct{}

func NewAuditLogController() *AuditLogController {
	return &AuditLogController{}
}

func (c *AuditLogController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	search := strings.TrimSpace(ctx.Request().Query("search"))
	method := strings.TrimSpace(strings.ToUpper(ctx.Request().Query("method")))

	scoped := db.Preload("User")
	if method != "" {
		scoped = scoped.Where("method = ?", method)
	}

	pageRes, err := query.Paginate(
		scoped,
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 20),
			SortBy:  "id",
			SortDir: "desc",
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{"id": "id"},
			DefaultSort:  "id desc",
			SearchCols:   []string{"path", "ip", "payload"},
		},
		resources.NewAuditLogResource,
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "加载操作日志失败")
	}

	return inertia.Render(ctx, "AuditLogs/Index", map[string]any{
		"logs": pageRes,
		"filters": map[string]any{
			"search": search,
			"method": method,
		},
	})
}
