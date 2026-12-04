package secret

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
)

// Hit is a location, a rule name, and an HMAC of the matched text.
// The matched text itself is not stored.
type Hit struct {
	Locator string
	Rule    string
	HMAC    string
}

var rules = []struct {
	name string
	re   *regexp.Regexp
}{
	{"aws-access-key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"private-key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"jwt", regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
	{"env-assignment", regexp.MustCompile(`(?i)(?:api[_-]?key|secret|password)\s*=\s*\S{8,}`)},
	{"connection-string", regexp.MustCompile(`(?i)(?:postgres|mysql|mongodb)://[^:\s]+:[^@\s]+@`)},
}

// Scan returns hits. key is the vault HMAC key.
func Scan(locator, text string, key []byte) []Hit {
	var out []Hit
	for _, rule := range rules {
		for _, m := range rule.re.FindAllString(text, -1) {
			mac := hmac.New(sha256.New, key)
			_, _ = mac.Write([]byte(m))
			out = append(out, Hit{
				Locator: locator,
				Rule:    rule.name,
				HMAC:    hex.EncodeToString(mac.Sum(nil)),
			})
		}
	}
	return out
}

// Redact replaces matches with a fixed token. The token is not the secret.
func Redact(text string) string {
	for _, rule := range rules {
		text = rule.re.ReplaceAllString(text, "[redacted]")
	}
	return text
}
