package admin

import (
	"errors"
	"net/mail"
	stdhttp "net/http"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"golang.org/x/crypto/bcrypt"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/http/middleware"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/security"
	"goravel/app/services"
)

type ProfileController struct{}

func NewProfileController() *ProfileController {
	return &ProfileController{}
}

func (c *ProfileController) Edit(ctx contractshttp.Context) contractshttp.Response {
	policy := security.PasswordPolicyFromEnv()
	return inertia.Render(ctx, "Profile/Edit", map[string]any{
		"passwordPolicy": map[string]any{
			"minLength":     policy.MinLength,
			"requireUpper":  policy.RequireUpper,
			"requireNumber": policy.RequireNumber,
			"requireSymbol": policy.RequireSymbol,
		},
	})
}

func (c *ProfileController) UpdateProfile(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user == nil {
		return inertia.Location(ctx, "/admin/login")
	}

	name := strings.TrimSpace(ctx.Request().Input("name"))
	email := strings.TrimSpace(ctx.Request().Input("email"))
	avatar := strings.TrimSpace(ctx.Request().Input("avatar"))

	errs := map[string]string{}
	if name == "" {
		errs["name"] = i18n.TCtx(ctx, "profile.name_required")
	} else if len([]rune(name)) > 50 {
		errs["name"] = i18n.TCtx(ctx, "profile.name_too_long")
	}
	if email == "" {
		errs["email"] = i18n.TCtx(ctx, "auth.email_required")
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs["email"] = i18n.TCtx(ctx, "auth.email_invalid")
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs, "updateProfile")
	}

	if _, err := services.NewAuthService(database.DB()).UpdateProfile(user.ID, name, email, avatar); err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			return inertia.RedirectBackWithErrors(ctx, map[string]string{"email": i18n.TCtx(ctx, "auth.email_taken")}, "updateProfile")
		}
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": i18n.TCtx(ctx, "profile.save_failed")}, "updateProfile")
	}

	return inertia.RedirectWithFlash(ctx, "/admin/profile", "success", i18n.TCtx(ctx, "profile.updated"))
}

func (c *ProfileController) UpdatePassword(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user == nil {
		return inertia.Location(ctx, "/admin/login")
	}

	currentPassword := ctx.Request().Input("current_password")
	newPassword := ctx.Request().Input("password")
	confirmPassword := ctx.Request().Input("password_confirmation")

	errs := map[string]string{}
	if currentPassword == "" {
		errs["current_password"] = i18n.TCtx(ctx, "profile.current_password_required")
	}
	if policyErr := security.ValidatePassword(newPassword, security.PasswordPolicyFromEnv(), i18n.LocaleFromContext(ctx)); policyErr != "" {
		errs["password"] = policyErr
	}
	if newPassword != confirmPassword {
		errs["password_confirmation"] = i18n.TCtx(ctx, "profile.password_mismatch")
	}
	if len(errs) > 0 {
		return inertia.RedirectBackWithErrors(ctx, errs, "updatePassword")
	}

	if err := services.NewAuthService(database.DB()).UpdatePassword(user.ID, currentPassword, newPassword); err != nil {
		if errors.Is(err, services.ErrCurrentPassword) {
			return inertia.RedirectBackWithErrors(ctx, map[string]string{"current_password": i18n.TCtx(ctx, "auth.current_password_invalid")}, "updatePassword")
		}
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"password": i18n.TCtx(ctx, "profile.password_failed")}, "updatePassword")
	}

	return inertia.RedirectWithFlash(ctx, "/admin/profile", "success", i18n.TCtx(ctx, "profile.password_updated"))
}

// SetupTwoFactor generates a new TOTP secret and otpauth:// URI for authenticator app binding.
func (c *ProfileController) SetupTwoFactor(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user == nil {
		return ctx.Response().Json(stdhttp.StatusUnauthorized, map[string]any{"message": "Unauthorized"})
	}
	secret, err := security.GenerateSecret()
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"message": "Failed to generate secret"})
	}
	if err := database.DB().Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
		"two_factor_secret":  secret,
		"two_factor_enabled": false,
	}).Error; err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"message": "Failed to save secret"})
	}
	issuer := facades.Config().GetString("app.name", "Go SingleAdmin")
	return ctx.Response().Json(stdhttp.StatusOK, map[string]any{
		"secret":      secret,
		"otpauth_uri": security.OtpAuthURI(issuer, user.Email, secret),
	})
}

// EnableTwoFactor verifies the 6-digit TOTP code and activates 2FA on the current account.
func (c *ProfileController) EnableTwoFactor(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user == nil {
		return inertia.Location(ctx, "/admin/login")
	}
	code := strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(ctx.Request().Input("code")))
	var fresh models.User
	if err := database.DB().First(&fresh, user.ID).Error; err != nil || fresh.TwoFactorSecret == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"code": i18n.TCtx(ctx, "twofa.invalid_code")}, "twoFactor")
	}
	if !security.VerifyCode(fresh.TwoFactorSecret, code, time.Now()) {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"code": i18n.TCtx(ctx, "twofa.invalid_code")}, "twoFactor")
	}
	if err := database.DB().Model(&fresh).Update("two_factor_enabled", true).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"code": i18n.TCtx(ctx, "profile.save_failed")}, "twoFactor")
	}
	return inertia.RedirectWithFlash(ctx, "/admin/profile", "success", i18n.TCtx(ctx, "twofa.enabled"))
}

// DisableTwoFactor verifies current password and turns off 2FA.
func (c *ProfileController) DisableTwoFactor(ctx contractshttp.Context) contractshttp.Response {
	user := middleware.CurrentUser(ctx)
	if user == nil {
		return inertia.Location(ctx, "/admin/login")
	}
	pass := ctx.Request().Input("password")
	var fresh models.User
	if err := database.DB().First(&fresh, user.ID).Error; err != nil {
		return inertia.Location(ctx, "/admin/login")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(fresh.Password), []byte(pass)); err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"password": i18n.TCtx(ctx, "auth.current_password_invalid")}, "disableTwoFactor")
	}
	database.DB().Model(&fresh).Updates(map[string]any{
		"two_factor_enabled": false,
		"two_factor_secret":  "",
	})
	return inertia.RedirectWithFlash(ctx, "/admin/profile", "success", i18n.TCtx(ctx, "twofa.disabled"))
}
