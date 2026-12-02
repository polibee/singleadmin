package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
)

type SettingController struct{}

func NewSettingController() *SettingController {
	return &SettingController{}
}

func (c *SettingController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	var list []models.Setting
	db.Order("id asc").Find(&list)

	items := make([]resources.SettingResource, 0, len(list))
	for _, s := range list {
		items = append(items, resources.NewSettingResource(s))
	}

	return inertia.Render(ctx, "Settings/Index", map[string]any{
		"items": items,
	})
}

type settingsUpdatePayload struct {
	Values map[string]string `json:"values"`
}

func (c *SettingController) Update(ctx contractshttp.Context) contractshttp.Response {
	var payload settingsUpdatePayload
	_ = ctx.Request().Bind(&payload)

	db := database.DB()
	for k, v := range payload.Values {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		db.Model(&models.Setting{}).Where(map[string]any{"key": key}).Update("value", v)
	}

	return inertia.RedirectWithFlash(ctx, "/admin/settings", "success", i18n.TCtx(ctx, "settings.saved"))
}
