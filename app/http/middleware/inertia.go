package middleware

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/services"
)

// InertiaMiddleware injects standard Inertia shared props (flash, errors, auth, menus, permissions, settings)
// and sets X-Inertia protocol headers.
type InertiaMiddleware struct{}

// HandleInertiaRequests returns the Goravel v1.18 Middleware instance for Inertia requests.
func HandleInertiaRequests() contractshttp.Middleware {
	return &InertiaMiddleware{}
}

func (m *InertiaMiddleware) Signature() string {
	return "inertia"
}

func (m *InertiaMiddleware) Handle(ctx contractshttp.Context) {
	ctx.Response().Header("Vary", "X-Inertia")

	inst := inertia.Instance()
	if inst == nil {
		ctx.Request().Next()
		return
	}

	rbacSvc := services.NewRBACService(database.DB())

	var authUser any
	permissions := []string{}
	menus := []resources.PermissionResource{}

	user := CurrentUser(ctx)
	if user == nil {
		if uid := SessionUserID(ctx); uid > 0 && database.DB() != nil {
			if u, err := services.NewAuthService(database.DB()).FindByID(uid); err == nil && u.IsActive {
				user = u
				ctx.WithValue(AuthUserContextKey, u)
			}
		}
	}

	if user != nil {
		res := resources.NewUserResource(*user)
		authUser = res
		permissions, menus, _ = rbacSvc.GetUserAccess(user)
	}

	locale := i18n.LocaleFromContext(ctx)
	ctx.WithValue(i18n.LocaleCtxKey, locale)

	inertia.WithProp(ctx, "locale", locale)
	inertia.WithProp(ctx, "auth", map[string]any{
		"user": authUser,
	})
	inertia.WithProp(ctx, "menus", menus)
	inertia.WithProp(ctx, "permissions", permissions)
	inertia.WithProp(ctx, "settings", rbacSvc.GetPublicSettings())
	inertia.WithProp(ctx, "notifications", loadNotifications(user))

	flash := map[string]any{}
	errs := map[string]any{}

	if ctx.Request().HasSession() {
		sess := ctx.Request().Session()
		if rawFlash := sess.Pull(inertia.SessionFlashKey); rawFlash != nil {
			if fm, ok := rawFlash.(map[string]any); ok {
				flash = fm
			}
		}
		if rawErrors := sess.Pull(inertia.SessionErrorsKey); rawErrors != nil {
			if em, ok := rawErrors.(map[string]any); ok {
				errs = em
			}
		}
	}

	inertia.WithProp(ctx, "flash", flash)
	inertia.WithProp(ctx, "errors", errs)

	ctx.Request().Next()
}

func loadNotifications(user *models.User) map[string]any {
	empty := map[string]any{"unreadCount": 0, "items": []resources.AnnouncementResource{}}
	if user == nil || database.DB() == nil {
		return empty
	}
	db := database.DB()

	var anns []models.Announcement
	if err := db.Preload("User").Where("is_published = ?", true).Order("id desc").Limit(6).Find(&anns).Error; err != nil {
		return empty
	}

	readSet := make(map[uint]bool)
	var reads []models.AnnouncementRead
	db.Where("user_id = ?", user.ID).Find(&reads)
	for _, r := range reads {
		readSet[r.AnnouncementID] = true
	}

	items := make([]resources.AnnouncementResource, 0, len(anns))
	unread := 0
	for _, a := range anns {
		isRead := readSet[a.ID]
		if !isRead {
			unread++
		}
		items = append(items, resources.NewAnnouncementResource(a, isRead))
	}
	return map[string]any{
		"unreadCount": unread,
		"items":       items,
	}
}
