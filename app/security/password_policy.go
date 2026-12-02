package security

import (
	"fmt"
	"strings"
	"unicode"

	"goravel/app/facades"
)

// PasswordPolicy defines configurable password strength rules loaded from .env.
type PasswordPolicy struct {
	MinLength     int
	RequireUpper  bool
	RequireNumber bool
	RequireSymbol bool
}

// PasswordPolicyFromEnv reads password complexity settings from .env with safe defaults.
func PasswordPolicyFromEnv() PasswordPolicy {
	cfg := facades.Config()
	minLen := 6
	if cfg != nil {
		if v := cfg.GetInt("security.password_min_length", 0); v > 0 {
			minLen = v
		}
	}
	if minLen < 6 {
		minLen = 6
	}
	return PasswordPolicy{
		MinLength:     minLen,
		RequireUpper:  cfg != nil && cfg.GetBool("security.password_require_upper", false),
		RequireNumber: cfg != nil && cfg.GetBool("security.password_require_number", false),
		RequireSymbol: cfg != nil && cfg.GetBool("security.password_require_symbol", false),
	}
}

// ValidatePassword checks password against the configured complexity policy.
// Returns an empty string when valid, or a human-readable requirement message when invalid.
func ValidatePassword(password string, policy PasswordPolicy, locale string) string {
	isEn := strings.HasPrefix(strings.ToLower(locale), "en")
	if len([]rune(password)) < policy.MinLength {
		if isEn {
			return fmt.Sprintf("Password must be at least %d characters", policy.MinLength)
		}
		return fmt.Sprintf("密码长度不能少于 %d 位", policy.MinLength)
	}

	var hasUpper, hasDigit, hasSymbol bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSymbol = true
		}
	}

	if policy.RequireUpper && !hasUpper {
		if isEn {
			return "Password must include at least one uppercase letter"
		}
		return "密码必须包含至少一个大写字母"
	}
	if policy.RequireNumber && !hasDigit {
		if isEn {
			return "Password must include at least one number"
		}
		return "密码必须包含至少一个数字"
	}
	if policy.RequireSymbol && !hasSymbol {
		if isEn {
			return "Password must include at least one special character"
		}
		return "密码必须包含至少一个特殊符号"
	}
	return ""
}
