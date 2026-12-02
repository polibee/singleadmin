package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
	"gorm.io/gorm"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/inertia"
	"goravel/app/query"
)

type LoginLogController struct{}

func NewLoginLogController() *LoginLogController {
	return &LoginLogController{}
}

func (c *LoginLogController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	search := strings.TrimSpace(ctx.Request().Query("search"))
	result := strings.TrimSpace(ctx.Request().Query("result"))

	scoped := db.Session(&gorm.Session{})
	if result == "success" {
		scoped = scoped.Where("success = ?", true)
	} else if result == "failed" {
		scoped = scoped.Where("success = ?", false)
	}

	pageRes, err := query.Paginate(
		scoped,
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 20),
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{"id": "id"},
			DefaultSort:  "id desc",
			SearchCols:   []string{"email", "ip", "reason", "user_agent"},
		},
		resources.NewLoginLogResource,
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "Failed to load login logs")
	}

	return inertia.Render(ctx, "LoginLogs/Index", map[string]any{
		"logs": pageRes,
		"filters": map[string]any{
			"search": search,
			"result": result,
		},
	})
}
