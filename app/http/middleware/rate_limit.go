package middleware

import (
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	appcache "goravel/app/cache"
	"goravel/app/i18n"
	"goravel/app/inertia"
)

// LoginRateLimitMiddleware throttles login attempts per client IP using pluggable memory or Redis store.
type LoginRateLimitMiddleware struct {
	limit  int
	window time.Duration
}

func LoginRateLimit(limit int, window time.Duration) contractshttp.Middleware {
	return &LoginRateLimitMiddleware{
		limit:  limit,
		window: window,
	}
}

func (m *LoginRateLimitMiddleware) Signature() string {
	return "login_rate_limit"
}

func (m *LoginRateLimitMiddleware) Handle(ctx contractshttp.Context) {
	ip := ctx.Request().Ip()
	key := "login:" + ip

	count, err := appcache.RateLimitStore().Increment(ctx.Context(), key, m.window)
	if err == nil && int(count) > m.limit {
		_ = inertia.RedirectBackWithErrors(ctx, map[string]string{
			"email": i18n.TCtx(ctx, "auth.rate_limited"),
		}).Render()
		ctx.Request().Abort(303)
		return
	}

	ctx.Request().Next()
}
