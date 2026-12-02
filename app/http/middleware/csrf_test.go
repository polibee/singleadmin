package middleware_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"goravel/app/http/middleware"
)

func TestVerifyTokenMatch(t *testing.T) {
	assert.True(t, middleware.VerifyTokenMatch("abc123", "abc123"))
	assert.False(t, middleware.VerifyTokenMatch("abc123", "abc124"))
	assert.False(t, middleware.VerifyTokenMatch("abc123", ""))
	assert.False(t, middleware.VerifyTokenMatch("", ""))
}
