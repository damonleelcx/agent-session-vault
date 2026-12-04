package secret

import (
	"strings"
	"testing"
)

func TestKnownSecretsHitAndAreNotStored(t *testing.T) {
	key := []byte("vault-key")
	samples := []string{
		"key AKIAIOSFODNN7EXAMPLE tail",
		"-----BEGIN RSA PRIVATE KEY-----\nabc",
		"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk",
		"password=hunter2hunter2",
		"postgres://user:secretpass@localhost/db",
	}
	for _, sample := range samples {
		hits := Scan("s", sample, key)
		if len(hits) == 0 {
			t.Fatalf("missed %q", sample)
		}
		for _, h := range hits {
			if strings.Contains(h.HMAC, "AKIA") || strings.Contains(h.HMAC, "hunter2") || strings.Contains(h.Locator, "PRIVATE") {
				t.Fatalf("hit stored plaintext: %+v", h)
			}
			if sample != "" && strings.Contains(h.HMAC, sample) {
				t.Fatal("hmac echoed the sample")
			}
		}
		if strings.Contains(Redact(sample), "AKIA") || strings.Contains(Redact(sample), "hunter2") || strings.Contains(Redact(sample), "secretpass") {
			t.Fatalf("redact left a secret in %q", Redact(sample))
		}
	}
}

func TestBenignTextFalsePositiveRate(t *testing.T) {
	key := []byte("k")
	benign := []string{
		"please refactor the parser",
		"the password field on the form is empty",
		"API key rotation is documented in the wiki",
		"user asked for a postgres example without credentials",
		"token count was 1200",
		"BEGIN the meeting notes",
		"path D:/repos/app/main.go",
		"error: connection reset by peer",
		"function hashFile(path string)",
		"中文说明不包含密钥",
		"eyJ is just a prefix in this sentence",
		"AKIA is four letters and then spaces only",
		"password = short",
		"mongodb://localhost/db",
		"the secret plan is to ship on Friday",
		"tool result: exit 0",
		"filename secrets.md is a document",
		"jwt means json web token in the glossary",
		"no credentials in this fixture line",
		"another ordinary assistant reply",
	}
	var fp int
	for _, line := range benign {
		if len(Scan("b", line, key)) > 0 {
			fp++
		}
	}
	// 20 benign lines. One weak line may match env-assignment; the rate must stay under 10%.
	if fp > 2 {
		t.Fatalf("false positives %d/20", fp)
	}
}
