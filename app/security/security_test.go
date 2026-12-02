package security_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/security"
)

func TestTOTPGenerateAndVerify(t *testing.T) {
	secret, err := security.GenerateSecret()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(secret), 32)

	now := time.Unix(1700000000, 0)
	code, err := security.GenerateCode(secret, now)
	require.NoError(t, err)
	assert.Len(t, code, 6)

	assert.True(t, security.VerifyCode(secret, code, now))
	assert.True(t, security.VerifyCode(secret, code, now.Add(25*time.Second)))
	assert.False(t, security.VerifyCode(secret, "000000", now))

	uri := security.OtpAuthURI("Go SingleAdmin", "admin@example.com", secret)
	assert.Contains(t, uri, "otpauth://totp/")
	assert.Contains(t, uri, "secret="+secret)
}

func TestPasswordPolicy(t *testing.T) {
	policy := security.PasswordPolicy{
		MinLength:     8,
		RequireUpper:  true,
		RequireNumber: true,
		RequireSymbol: true,
	}

	assert.NotEmpty(t, security.ValidatePassword("short", policy, "zh-CN"))
	assert.NotEmpty(t, security.ValidatePassword("lowercase1!", policy, "en-US"))
	assert.NotEmpty(t, security.ValidatePassword("NoNumber!", policy, "en-US"))
	assert.NotEmpty(t, security.ValidatePassword("NoSymbol1", policy, "en-US"))
	assert.Empty(t, security.ValidatePassword("StrongPass1!", policy, "zh-CN"))
}
