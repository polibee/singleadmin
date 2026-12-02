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

type RoleController struct{}

func NewRoleController() *RoleController {
	return &RoleController{}
}

func (c *RoleController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()

	var roles []models.Role
	db.Preload("Permissions").Order("id asc").Find(&roles)
	roleList := make([]resources.RoleResource, 0, len(roles))
	for _, r := range roles {
		roleList = append(roleList, resources.NewRoleResource(r))
	}

	var perms []models.Permission
	db.Order("sort asc, id asc").Find(&perms)
	permTree := services.BuildPermissionTree(perms, 0)

	return inertia.Render(ctx, "Roles/Index", map[string]any{
		"roles":          roleList,
		"permissionTree": permTree,
	})
}

type roleUpsertPayload struct {
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Description   string `json:"description"`
	PermissionIDs []uint `json:"permission_ids"`
}

func (c *RoleController) Store(ctx contractshttp.Context) contractshttp.Response {
	var payload roleUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	slug := strings.TrimSpace(strings.ToLower(payload.Slug))
	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入角色名称"
	}
	if slug == "" {
		errs["slug"] = "请输入角色标识（如 editor）"
	}

	db := database.DB()
	if errs["slug"] == "" {
		var count int64
		db.Model(&models.Role{}).Where("slug = ?", slug).Count(&count)
		if count > 0 {
			errs["slug"] = "角色标识已存在"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	var perms []models.Permission
	if len(payload.PermissionIDs) > 0 {
		db.Where("id IN ?", payload.PermissionIDs).Find(&perms)
	}

	role := models.Role{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(payload.Description),
		Permissions: perms,
	}
	if err := db.Create(&role).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "创建角色失败"})
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/roles", "success", i18n.TCtx(ctx, "roles.created"))
}

func (c *RoleController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var role models.Role
	if err := db.Preload("Permissions").First(&role, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/roles", "error", "角色不存在")
	}

	var payload roleUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	slug := strings.TrimSpace(strings.ToLower(payload.Slug))
	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入角色名称"
	}
	if !role.IsSystem && slug == "" {
		errs["slug"] = "请输入角色标识"
	}
	if !role.IsSystem && errs["slug"] == "" {
		var count int64
		db.Model(&models.Role{}).Where("slug = ? AND id <> ?", slug, role.ID).Count(&count)
		if count > 0 {
			errs["slug"] = "角色标识已存在"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	role.Name = name
	if !role.IsSystem {
		role.Slug = slug
	}
	role.Description = strings.TrimSpace(payload.Description)

	if err := db.Save(&role).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "更新角色失败"})
	}

	if !role.IsSystem {
		var perms []models.Permission
		if len(payload.PermissionIDs) > 0 {
			db.Where("id IN ?", payload.PermissionIDs).Find(&perms)
		}
		_ = db.Model(&role).Association("Permissions").Replace(perms)
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/roles", "success", i18n.TCtx(ctx, "roles.updated"))
}

func (c *RoleController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var role models.Role
	if err := db.First(&role, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/roles", "error", i18n.TCtx(ctx, "roles.not_found"))
	}
	if role.IsSystem {
		return inertia.RedirectWithFlash(ctx, "/admin/roles", "error", i18n.TCtx(ctx, "roles.system_protected"))
	}

	_ = db.Model(&role).Association("Permissions").Clear()
	if err := db.Delete(&role).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/roles", "error", i18n.TCtx(ctx, "roles.not_found"))
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/roles", "success", i18n.TCtx(ctx, "roles.deleted"))
}
