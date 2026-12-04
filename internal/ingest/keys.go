package ingest

import (
	"crypto/sha256"
	"encoding/hex"
)

// ChangedKeys returns keys whose value hash differs from the previous round.
func ChangedKeys(prev map[string]string, next map[string]string) []string {
	var out []string
	for k, v := range next {
		if prev[k] != HashValue(v) {
			out = append(out, k)
		}
	}
	return out
}

func HashValue(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}
