package middleware

import (
	stdhttp "net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/services"
)

// PermissionMiddleware enforces RBAC permission code checks on admin routes.
type PermissionMiddleware struct {
	code string
}

func RequirePermission(code string) contractshttp.Middleware {
	return &PermissionMiddleware{code: code}
}

func (m *PermissionMiddleware) Signature() string {
	return "permission:" + m.code
}

func (m *PermissionMiddleware) Handle(ctx contractshttp.Context) {
	user := CurrentUser(ctx)
	if user == nil {
		redirectToLogin(ctx)
		return
	}

	if !services.NewRBACService(database.DB()).HasPermission(user, m.code) {
		_ = inertia.RenderWithStatus(ctx, stdhttp.StatusForbidden, "Errors/ErrorPage", map[string]any{
			"status":  stdhttp.StatusForbidden,
			"message": i18n.TCtx(ctx, "errors.forbidden", map[string]any{"code": m.code}),
		}).Render()
		ctx.Request().Abort(stdhttp.StatusForbidden)
		return
	}

	ctx.Request().Next()
}
