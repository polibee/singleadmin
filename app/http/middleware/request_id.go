package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
)

const (
	RequestIDHeader     = "X-Request-ID"
	RequestIDContextKey = "_request_id"
)

// RequestIDMiddleware attaches a traceable request ID to every HTTP request and response.
type RequestIDMiddleware struct{}

func RequestID() contractshttp.Middleware {
	return &RequestIDMiddleware{}
}

func (m *RequestIDMiddleware) Signature() string {
	return "request_id"
}

func (m *RequestIDMiddleware) Handle(ctx contractshttp.Context) {
	reqID := strings.TrimSpace(ctx.Request().Header(RequestIDHeader))
	if reqID == "" {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		reqID = hex.EncodeToString(b)
	}
	ctx.WithValue(RequestIDContextKey, reqID)
	ctx.Response().Header(RequestIDHeader, reqID)
	ctx.Request().Next()
}
