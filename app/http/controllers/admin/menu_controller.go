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

type MenuController struct{}

func NewMenuController() *MenuController {
	return &MenuController{}
}

func (c *MenuController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	var perms []models.Permission
	db.Order("sort asc, id asc").Find(&perms)

	flat := make([]resources.PermissionResource, 0, len(perms))
	for _, p := range perms {
		flat = append(flat, resources.NewPermissionResource(p))
	}

	return inertia.Render(ctx, "Menus/Index", map[string]any{
		"tree": services.BuildPermissionTree(perms, 0),
		"flat": flat,
	})
}

type menuUpsertPayload struct {
	ParentID  uint   `json:"parent_id"`
	Type      string `json:"type"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Path      string `json:"path"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	IsVisible bool   `json:"is_visible"`
}

func (c *MenuController) Store(ctx contractshttp.Context) contractshttp.Response {
	var payload menuUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	code := strings.TrimSpace(payload.Code)
	nodeType := strings.TrimSpace(payload.Type)
	if nodeType == "" {
		nodeType = "menu"
	}

	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入名称"
	}
	if code == "" {
		errs["code"] = "请输入权限标识（如 products.view）"
	}

	db := database.DB()
	if errs["code"] == "" {
		var count int64
		db.Model(&models.Permission{}).Where("code = ?", code).Count(&count)
		if count > 0 {
			errs["code"] = "权限标识已存在"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	item := models.Permission{
		ParentID:  payload.ParentID,
		Type:      nodeType,
		Name:      name,
		Code:      code,
		Path:      strings.TrimSpace(payload.Path),
		Icon:      strings.TrimSpace(payload.Icon),
		Sort:      payload.Sort,
		IsVisible: payload.IsVisible,
	}
	if err := db.Create(&item).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "创建菜单/权限失败"})
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/menus", "success", i18n.TCtx(ctx, "menus.created"))
}

func (c *MenuController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var item models.Permission
	if err := db.First(&item, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/menus", "error", "节点不存在")
	}

	var payload menuUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	code := strings.TrimSpace(payload.Code)
	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入名称"
	}
	if code == "" {
		errs["code"] = "请输入权限标识"
	}
	if payload.ParentID == item.ID {
		errs["parent_id"] = "上级节点不能选择自身"
	}
	if errs["code"] == "" {
		var count int64
		db.Model(&models.Permission{}).Where("code = ? AND id <> ?", code, item.ID).Count(&count)
		if count > 0 {
			errs["code"] = "权限标识已存在"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	item.ParentID = payload.ParentID
	if payload.Type != "" {
		item.Type = payload.Type
	}
	item.Name = name
	item.Code = code
	item.Path = strings.TrimSpace(payload.Path)
	item.Icon = strings.TrimSpace(payload.Icon)
	item.Sort = payload.Sort
	item.IsVisible = payload.IsVisible

	if err := db.Save(&item).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "更新失败"})
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/menus", "success", i18n.TCtx(ctx, "menus.updated"))
}

func (c *MenuController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var childCount int64
	db.Model(&models.Permission{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		return inertia.RedirectWithFlash(ctx, "/admin/menus", "error", i18n.TCtx(ctx, "menus.has_children"))
	}

	if err := db.Delete(&models.Permission{}, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/menus", "error", i18n.TCtx(ctx, "menus.not_found"))
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/menus", "success", i18n.TCtx(ctx, "menus.deleted"))
}
