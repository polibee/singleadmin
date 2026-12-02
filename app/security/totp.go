package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriod = 30
	totpDigits = 6
)

// GenerateSecret generates a random 160-bit Base32-encoded TOTP secret (compatible with Google Authenticator / Authy / 1Password).
func GenerateSecret() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw), nil
}

// OtpAuthURI builds the standard otpauth:// URI scanned by authenticator apps.
func OtpAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// GenerateCode computes the 6-digit RFC 6238 TOTP code for the given secret and timestamp.
func GenerateCode(secret string, at time.Time) (string, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(normalized)
	if err != nil {
		return "", err
	}

	counter := uint64(at.Unix() / totpPeriod)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	codeInt := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	otp := codeInt % 1000000
	return fmt.Sprintf("%0*d", totpDigits, otp), nil
}

// VerifyCode validates a 6-digit TOTP code allowing ±1 time step (±30s) clock skew.
func VerifyCode(secret, code string, now time.Time) bool {
	clean := strings.TrimSpace(code)
	if len(clean) != totpDigits {
		return false
	}
	for _, delta := range []int64{-1, 0, 1} {
		t := now.Add(time.Duration(delta*totpPeriod) * time.Second)
		expected, err := GenerateCode(secret, t)
		if err == nil && expected == clean {
			return true
		}
	}
	return false
}
