package admin

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/http/middleware"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/security"
	"goravel/app/services"
)

const sessionPending2FAUserIDKey = "_pending_2fa_user_id"

type AuthController struct{}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (c *AuthController) ShowLogin(ctx contractshttp.Context) contractshttp.Response {
	cfg := facades.Config()
	isLocal := strings.ToLower(cfg.GetString("app.env", "local")) == "local"

	props := map[string]any{
		"canShowDemoHint": isLocal,
	}
	if isLocal {
		props["demoEmail"] = cfg.Env("ADMIN_INIT_EMAIL", "admin@example.com")
	}
	return inertia.Render(ctx, "Auth/Login", props)
}

func (c *AuthController) Login(ctx contractshttp.Context) contractshttp.Response {
	email := strings.TrimSpace(ctx.Request().Input("email"))
	password := ctx.Request().Input("password")

	errs := map[string]string{}
	if email == "" {
		errs["email"] = i18n.TCtx(ctx, "auth.email_required")
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs["email"] = i18n.TCtx(ctx, "auth.email_invalid")
	}
	if password == "" {
		errs["password"] = i18n.TCtx(ctx, "auth.password_required")
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs)
	}

	user, err := services.NewAuthService(database.DB()).Attempt(email, password)
	if err != nil {
		reason := i18n.TCtx(ctx, "auth.invalid_credentials")
		if errors.Is(err, services.ErrAccountDisabled) {
			reason = i18n.TCtx(ctx, "auth.account_disabled")
		}
		recordLoginLog(ctx, 0, email, false, reason)
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"email": reason})
	}

	if user.TwoFactorEnabled && user.TwoFactorSecret != "" {
		if ctx.Request().HasSession() {
			ctx.Request().Session().Put(sessionPending2FAUserIDKey, user.ID)
		}
		return ctx.Response().Redirect(303, "/admin/login/2fa")
	}

	recordLoginLog(ctx, user.ID, user.Email, true, "OK")

	if ctx.Request().HasSession() {
		sess := ctx.Request().Session()
		sess.Put(middleware.SessionAuthUserIDKey, user.ID)
	}

	return inertia.RedirectWithFlash(ctx, "/admin", "success", i18n.TCtx(ctx, "auth.welcome_back", map[string]any{"name": user.Name}))
}

func (c *AuthController) ShowTwoFactor(ctx contractshttp.Context) contractshttp.Response {
	if pending2FAUserID(ctx) == 0 {
		return ctx.Response().Redirect(302, "/admin/login")
	}
	return inertia.Render(ctx, "Auth/TwoFactorChallenge", map[string]any{})
}

func (c *AuthController) VerifyTwoFactor(ctx contractshttp.Context) contractshttp.Response {
	uid := pending2FAUserID(ctx)
	if uid == 0 {
		return ctx.Response().Redirect(303, "/admin/login")
	}

	code := strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(ctx.Request().Input("code")))
	user, err := services.NewAuthService(database.DB()).FindByID(uid)
	if err != nil || !user.IsActive {
		return ctx.Response().Redirect(303, "/admin/login")
	}

	if !security.VerifyCode(user.TwoFactorSecret, code, time.Now()) {
		recordLoginLog(ctx, user.ID, user.Email, false, "2FA code invalid")
		return inertia.RedirectBackWithErrors(ctx, map[string]string{
			"code": i18n.TCtx(ctx, "twofa.invalid_code"),
		})
	}

	recordLoginLog(ctx, user.ID, user.Email, true, "OK (2FA)")
	if ctx.Request().HasSession() {
		sess := ctx.Request().Session()
		sess.Forget(sessionPending2FAUserIDKey)
		sess.Put(middleware.SessionAuthUserIDKey, user.ID)
	}
	return inertia.RedirectWithFlash(ctx, "/admin", "success", i18n.TCtx(ctx, "auth.welcome_back", map[string]any{"name": user.Name}))
}

func pending2FAUserID(ctx contractshttp.Context) uint {
	if !ctx.Request().HasSession() {
		return 0
	}
	raw := ctx.Request().Session().Get(sessionPending2FAUserIDKey)
	switch v := raw.(type) {
	case uint:
		return v
	case int:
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

func recordLoginLog(ctx contractshttp.Context, userID uint, email string, success bool, reason string) {
	if db := database.DB(); db != nil {
		_ = db.Create(&models.LoginLog{
			UserID:    userID,
			Email:     email,
			IP:        ctx.Request().Ip(),
			UserAgent: ctx.Request().Header("User-Agent"),
			Success:   success,
			Reason:    reason,
		}).Error
	}
}

func (c *AuthController) Logout(ctx contractshttp.Context) contractshttp.Response {
	if ctx.Request().HasSession() {
		sess := ctx.Request().Session()
		sess.Forget(middleware.SessionAuthUserIDKey)
	}
	return inertia.RedirectWithFlash(ctx, "/admin/login", "success", i18n.TCtx(ctx, "auth.logged_out"))
}
