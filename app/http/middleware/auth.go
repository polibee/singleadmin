package middleware

import (
	stdhttp "net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/services"
)

const (
	SessionAuthUserIDKey = "auth_user_id"
	AuthUserContextKey   = "_auth_user"
)

// SessionUserID safely extracts the authenticated user's ID from session storage
// regardless of numeric serialization type (uint, int, int64, float64).
func SessionUserID(ctx contractshttp.Context) uint {
	if !ctx.Request().HasSession() {
		return 0
	}
	raw := ctx.Request().Session().Get(SessionAuthUserIDKey)
	switch v := raw.(type) {
	case uint:
		return v
	case int:
		if v > 0 {
			return uint(v)
		}
	case int64:
		if v > 0 {
			return uint(v)
		}
	case float64:
		if v > 0 {
			return uint(v)
		}
	}
	return 0
}

// CurrentUser returns the authenticated *models.User attached to the request context, if any.
func CurrentUser(ctx contractshttp.Context) *models.User {
	if v := ctx.Value(AuthUserContextKey); v != nil {
		if u, ok := v.(*models.User); ok {
			return u
		}
	}
	return nil
}

// AuthMiddleware ensures the request comes from an active authenticated administrator.
type AuthMiddleware struct{}

func Authenticate() contractshttp.Middleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Signature() string {
	return "auth"
}

func (m *AuthMiddleware) Handle(ctx contractshttp.Context) {
	userID := SessionUserID(ctx)
	if userID == 0 {
		redirectToLogin(ctx)
		return
	}

	user, err := services.NewAuthService(database.DB()).FindByID(userID)
	if err != nil || !user.IsActive {
		if ctx.Request().HasSession() {
			ctx.Request().Session().Forget(SessionAuthUserIDKey)
		}
		redirectToLogin(ctx)
		return
	}

	ctx.WithValue(AuthUserContextKey, user)
	ctx.Request().Next()
}

// GuestMiddleware redirects already-authenticated administrators away from guest routes (e.g. /admin/login).
type GuestMiddleware struct{}

func RedirectIfAuthenticated() contractshttp.Middleware {
	return &GuestMiddleware{}
}

func (m *GuestMiddleware) Signature() string {
	return "guest"
}

func (m *GuestMiddleware) Handle(ctx contractshttp.Context) {
	userID := SessionUserID(ctx)
	if userID > 0 {
		if user, err := services.NewAuthService(database.DB()).FindByID(userID); err == nil && user.IsActive {
			_ = ctx.Response().Redirect(stdhttp.StatusFound, "/admin").Render()
			ctx.Request().Abort(stdhttp.StatusFound)
			return
		}
	}
	ctx.Request().Next()
}

func redirectToLogin(ctx contractshttp.Context) {
	if ctx.Request().Header("X-Inertia") == "true" {
		_ = inertia.Location(ctx, "/admin/login").Render()
		ctx.Request().Abort(stdhttp.StatusConflict)
		return
	}
	_ = ctx.Response().Redirect(stdhttp.StatusFound, "/admin/login").Render()
	ctx.Request().Abort(stdhttp.StatusFound)
}
