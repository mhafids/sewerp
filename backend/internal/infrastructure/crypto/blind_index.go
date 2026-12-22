package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// NormalizePhone normalizes Indonesian phone numbers to E.164 (+62...) for consistent blind indexing.
func NormalizePhone(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(s)
	if strings.HasPrefix(s, "0") {
		return "+62" + s[1:]
	}
	if strings.HasPrefix(s, "62") {
		return "+" + s
	}
	return s
}

// ComputeBlindIndex generates a deterministic base64-encoded HMAC-SHA256 hash over normalized values.
func ComputeBlindIndex(secret []byte, normalizedValue string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(normalizedValue))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
