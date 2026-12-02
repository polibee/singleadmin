package middleware

import (
	"encoding/json"
	stdhttp "net/http"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/models"
)

var sensitiveKeys = map[string]struct{}{
	"password":              {},
	"password_confirmation": {},
	"current_password":      {},
	"_token":                {},
	"token":                 {},
	"secret":                {},
}

// AuditLogMiddleware records state-changing requests (POST/PUT/PATCH/DELETE) with sanitized payloads.
type AuditLogMiddleware struct{}

func AuditLog() contractshttp.Middleware {
	return &AuditLogMiddleware{}
}

func (m *AuditLogMiddleware) Signature() string {
	return "audit_log"
}

func (m *AuditLogMiddleware) Handle(ctx contractshttp.Context) {
	method := ctx.Request().Method()
	if method == stdhttp.MethodGet || method == stdhttp.MethodHead || method == stdhttp.MethodOptions {
		ctx.Request().Next()
		return
	}

	start := time.Now()
	sanitized := SanitizePayload(ctx.Request().All())
	payloadBytes, _ := json.Marshal(sanitized)

	ctx.Request().Next()

	db := database.DB()
	if db == nil {
		return
	}

	var userID uint
	if user := CurrentUser(ctx); user != nil {
		userID = user.ID
	} else {
		userID = SessionUserID(ctx)
	}

	statusCode := ctx.Response().Origin().Status()
	if statusCode == 0 {
		statusCode = stdhttp.StatusOK
	}

	entry := models.AuditLog{
		UserID:     userID,
		Method:     method,
		Path:       ctx.Request().Path(),
		IP:         ctx.Request().Ip(),
		StatusCode: statusCode,
		DurationMs: time.Since(start).Milliseconds(),
		Payload:    string(payloadBytes),
	}
	_ = db.Create(&entry).Error
}

// SanitizePayload recursively masks sensitive keys such as passwords and tokens.
func SanitizePayload(input map[string]any) map[string]any {
	if input == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(input))
	for k, v := range input {
		lower := strings.ToLower(k)
		if _, isSensitive := sensitiveKeys[lower]; isSensitive {
			out[k] = "***"
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			out[k] = SanitizePayload(nested)
			continue
		}
		out[k] = v
	}
	return out
}
