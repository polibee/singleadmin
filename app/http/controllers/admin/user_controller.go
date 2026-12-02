package admin

import (
	"bytes"
	"encoding/csv"
	"net/mail"
	stdhttp "net/http"
	"strconv"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"golang.org/x/crypto/bcrypt"

	"goravel/app/database"
	"goravel/app/http/middleware"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/query"
	"goravel/app/security"
	"goravel/app/services"
)

type UserController struct{}

func NewUserController() *UserController {
	return &UserController{}
}

func (c *UserController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	search := strings.TrimSpace(ctx.Request().Query("search"))
	status := strings.TrimSpace(ctx.Request().Query("status"))
	trashed := ctx.Request().Query("trashed") == "1"

	var trashedCount int64
	db.Unscoped().Model(&models.User{}).Where("deleted_at IS NOT NULL").Count(&trashedCount)

	scoped := db.Preload("Roles")
	if trashed {
		scoped = scoped.Unscoped().Where("deleted_at IS NOT NULL")
	}
	if status == "active" {
		scoped = scoped.Where("is_active = ?", true)
	} else if status == "inactive" {
		scoped = scoped.Where("is_active = ?", false)
	}

	pageRes, err := query.Paginate(
		scoped,
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 15),
			SortBy:  ctx.Request().Query("sort_by", "id"),
			SortDir: ctx.Request().Query("sort_dir", "desc"),
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{
				"id":         "id",
				"name":       "name",
				"email":      "email",
				"created_at": "created_at",
			},
			DefaultSort: "id desc",
			SearchCols:  []string{"name", "email"},
		},
		resources.NewUserResource,
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "Failed to load users")
	}

	var allRoles []models.Role
	db.Order("id asc").Find(&allRoles)
	roleOptions := make([]resources.RoleSummary, 0, len(allRoles))
	for _, r := range allRoles {
		roleOptions = append(roleOptions, resources.RoleSummary{ID: r.ID, Name: r.Name, Slug: r.Slug})
	}

	return inertia.Render(ctx, "Users/Index", map[string]any{
		"users":        pageRes,
		"roles":        roleOptions,
		"trashedCount": trashedCount,
		"filters": map[string]any{
			"search":  search,
			"status":  status,
			"trashed": trashed,
		},
	})
}

type userUpsertPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IsActive bool   `json:"is_active"`
	RoleIDs  []uint `json:"role_ids"`
}

func (c *UserController) Store(ctx contractshttp.Context) contractshttp.Response {
	var payload userUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	email := strings.TrimSpace(strings.ToLower(payload.Email))
	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入姓名"
	}
	if email == "" {
		errs["email"] = "请输入邮箱"
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs["email"] = "邮箱格式不正确"
	}
	if policyErr := security.ValidatePassword(payload.Password, security.PasswordPolicyFromEnv(), i18n.LocaleFromContext(ctx)); policyErr != "" {
		errs["password"] = policyErr
	}

	db := database.DB()
	if errs["email"] == "" {
		var exists int64
		db.Model(&models.User{}).Where("email = ?", email).Count(&exists)
		if exists > 0 {
			errs["email"] = "该邮箱已被使用"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"password": "密码加密失败"})
	}

	var roles []models.Role
	if len(payload.RoleIDs) > 0 {
		db.Where("id IN ?", payload.RoleIDs).Find(&roles)
	}

	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hash),
		IsActive: payload.IsActive,
		Roles:    roles,
	}
	if err := db.Create(&user).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"email": "创建用户失败"})
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.created"))
}

func (c *UserController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var user models.User
	if err := db.Preload("Roles").First(&user, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", "用户不存在")
	}

	var payload userUpsertPayload
	_ = ctx.Request().Bind(&payload)

	name := strings.TrimSpace(payload.Name)
	email := strings.TrimSpace(strings.ToLower(payload.Email))
	errs := map[string]string{}
	if name == "" {
		errs["name"] = "请输入姓名"
	}
	if email == "" {
		errs["email"] = "请输入邮箱"
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs["email"] = "邮箱格式不正确"
	}
	if payload.Password != "" {
		if policyErr := security.ValidatePassword(payload.Password, security.PasswordPolicyFromEnv(), i18n.LocaleFromContext(ctx)); policyErr != "" {
			errs["password"] = policyErr
		}
	}
	if errs["email"] == "" {
		var exists int64
		db.Model(&models.User{}).Where("email = ? AND id <> ?", email, user.ID).Count(&exists)
		if exists > 0 {
			errs["email"] = "该邮箱已被其他用户使用"
		}
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	// Prevent disabling self.
	current := middleware.CurrentUser(ctx)
	if current != nil && current.ID == user.ID && !payload.IsActive {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"is_active": "不能禁用当前登录账号"})
	}

	user.Name = name
	user.Email = email
	user.IsActive = payload.IsActive
	if payload.Password != "" {
		if hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost); err == nil {
			user.Password = string(hash)
		}
	}

	if err := db.Save(&user).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "更新用户失败"})
	}

	var roles []models.Role
	if len(payload.RoleIDs) > 0 {
		db.Where("id IN ?", payload.RoleIDs).Find(&roles)
	}
	_ = db.Model(&user).Association("Roles").Replace(roles)
	services.InvalidateRBACCache()

	return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.updated"))
}

func (c *UserController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	current := middleware.CurrentUser(ctx)
	if current != nil && int(current.ID) == id {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", i18n.TCtx(ctx, "users.cannot_delete_self"))
	}

	db := database.DB()
	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", i18n.TCtx(ctx, "users.not_found"))
	}
	if user.IsSuperAdmin {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", i18n.TCtx(ctx, "users.cannot_delete_super"))
	}

	if err := db.Delete(&user).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", i18n.TCtx(ctx, "users.not_found"))
	}
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.deleted"))
}

// Restore recovers a soft-deleted user from trash.
func (c *UserController) Restore(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	database.DB().Unscoped().Model(&models.User{}).Where("id = ?", id).Update("deleted_at", nil)
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/users?trashed=1", "success", i18n.TCtx(ctx, "users.restored"))
}

// ForceDestroy permanently deletes a soft-deleted user.
func (c *UserController) ForceDestroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	var user models.User
	if err := database.DB().Unscoped().First(&user, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/users?trashed=1", "error", i18n.TCtx(ctx, "users.not_found"))
	}
	if user.IsSuperAdmin {
		return inertia.RedirectWithFlash(ctx, "/admin/users?trashed=1", "error", i18n.TCtx(ctx, "users.cannot_delete_super"))
	}
	database.DB().Unscoped().Delete(&user)
	services.InvalidateRBACCache()
	return inertia.RedirectWithFlash(ctx, "/admin/users?trashed=1", "success", i18n.TCtx(ctx, "users.force_deleted"))
}

type userBatchPayload struct {
	Action string `json:"action"` // activate | deactivate | delete
	IDs    []uint `json:"ids"`
}

// Batch executes bulk activate, deactivate, or soft-delete on selected users while protecting self and super admins.
func (c *UserController) Batch(ctx contractshttp.Context) contractshttp.Response {
	var payload userBatchPayload
	_ = ctx.Request().Bind(&payload)

	if len(payload.IDs) == 0 {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "warning", i18n.TCtx(ctx, "users.batch_empty"))
	}

	current := middleware.CurrentUser(ctx)
	safeIDs := make([]uint, 0, len(payload.IDs))
	for _, id := range payload.IDs {
		if current != nil && current.ID == id {
			continue
		}
		safeIDs = append(safeIDs, id)
	}
	if len(safeIDs) == 0 {
		return inertia.RedirectWithFlash(ctx, "/admin/users", "warning", i18n.TCtx(ctx, "users.batch_self_protected"))
	}

	db := database.DB()
	switch payload.Action {
	case "activate":
		db.Model(&models.User{}).Where("id IN ?", safeIDs).Update("is_active", true)
		services.InvalidateRBACCache()
		return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.batch_activated", map[string]any{"count": len(safeIDs)}))
	case "deactivate":
		db.Model(&models.User{}).Where("id IN ? AND is_super_admin = ?", safeIDs, false).Update("is_active", false)
		services.InvalidateRBACCache()
		return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.batch_deactivated"))
	case "delete":
		db.Where("id IN ? AND is_super_admin = ?", safeIDs, false).Delete(&models.User{})
		services.InvalidateRBACCache()
		return inertia.RedirectWithFlash(ctx, "/admin/users", "success", i18n.TCtx(ctx, "users.batch_deleted"))
	default:
		return inertia.RedirectWithFlash(ctx, "/admin/users", "error", i18n.TCtx(ctx, "users.batch_unsupported"))
	}
}

// Export streams a UTF-8 BOM CSV file of filtered users (Excel-friendly for Chinese characters).
func (c *UserController) Export(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	search := strings.TrimSpace(ctx.Request().Query("search"))
	status := strings.TrimSpace(ctx.Request().Query("status"))

	scoped := db.Preload("Roles").Order("id desc")
	if status == "active" {
		scoped = scoped.Where("is_active = ?", true)
	} else if status == "inactive" {
		scoped = scoped.Where("is_active = ?", false)
	}
	if search != "" {
		like := "%" + search + "%"
		scoped = scoped.Where("(name LIKE ? OR email LIKE ?)", like, like)
	}

	var users []models.User
	scoped.Limit(5000).Find(&users)

	var buf bytes.Buffer
	// UTF-8 BOM for Microsoft Excel compatibility.
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "姓名", "邮箱", "角色", "状态", "创建时间"})
	for _, u := range users {
		roleNames := make([]string, 0, len(u.Roles))
		for _, r := range u.Roles {
			roleNames = append(roleNames, r.Name)
		}
		state := "禁用"
		if u.IsActive {
			state = "启用"
		}
		_ = w.Write([]string{
			strconv.FormatUint(uint64(u.ID), 10),
			u.Name,
			u.Email,
			strings.Join(roleNames, " / "),
			state,
			u.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	w.Flush()

	filename := "users-" + time.Now().Format("20060102-150405") + ".csv"
	ctx.Response().Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	return ctx.Response().Data(stdhttp.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}
