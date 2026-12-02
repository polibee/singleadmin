package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	stdhttp "net/http"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/inertia"
)

const (
	SessionCSRFKey = "_csrf_token"
	CSRFCookieName = "XSRF-TOKEN"
	CSRFHeaderName = "X-XSRF-TOKEN"
)

// CSRFMiddleware protects state-changing requests using double-submit session + XSRF-TOKEN cookie.
type CSRFMiddleware struct{}

func VerifyCsrfToken() contractshttp.Middleware {
	return &CSRFMiddleware{}
}

func (m *CSRFMiddleware) Signature() string {
	return "csrf"
}

func (m *CSRFMiddleware) Handle(ctx contractshttp.Context) {
	if !ctx.Request().HasSession() {
		ctx.Request().Next()
		return
	}

	sess := ctx.Request().Session()
	token, _ := sess.Get(SessionCSRFKey).(string)
	if token == "" {
		token = generateCSRFToken()
		sess.Put(SessionCSRFKey, token)
	}

	// Always expose XSRF-TOKEN cookie so Axios / @inertiajs/vue3 sends X-XSRF-TOKEN automatically.
	ctx.Response().Cookie(contractshttp.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false,
		SameSite: "lax",
	})

	method := ctx.Request().Method()
	if method == stdhttp.MethodGet || method == stdhttp.MethodHead || method == stdhttp.MethodOptions {
		ctx.Request().Next()
		return
	}

	provided := ctx.Request().Header(CSRFHeaderName)
	if provided == "" {
		provided = ctx.Request().Input("_token")
	}

	if !VerifyTokenMatch(token, provided) {
		if ctx.Request().Header("X-Inertia") == "true" {
			_ = inertia.Location(ctx, ctx.Request().FullUrl()).Render()
			ctx.Request().Abort(stdhttp.StatusConflict)
			return
		}
		_ = ctx.Response().String(419, "CSRF token mismatch / session expired").Render()
		ctx.Request().Abort(419)
		return
	}

	ctx.Request().Next()
}

// VerifyTokenMatch performs constant-time CSRF token comparison.
func VerifyTokenMatch(expected, actual string) bool {
	if expected == "" || actual == "" || len(expected) != len(actual) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

func generateCSRFToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "fallback-csrf-token-replace-me"
	}
	return hex.EncodeToString(b)
}
