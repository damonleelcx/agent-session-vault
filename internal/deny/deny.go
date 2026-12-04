// Package deny is the credential boundary. Callers must run Check before open.
package deny

import (
	"fmt"
	"strings"
)

func baseName(path string) string {
	path = strings.ReplaceAll(path, `\`, `/`)
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// Check reports why path must not be opened. ok is false when the path is allowed.
func Check(path string) (rule string, blocked bool) {
	base := strings.ToLower(baseName(path))
	lower := strings.ToLower(strings.ReplaceAll(path, `\`, `/`))
	switch {
	case strings.Contains(base, "credentials"):
		return "credentials", true
	case base == "auth.json" || strings.HasPrefix(base, "auth.json."):
		return "auth.json", true
	case strings.HasSuffix(base, ".key"):
		return "*.key", true
	case base == "local state":
		return "Local State", true
	case base == "cookies" || base == "cookies-journal":
		return "Cookies", true
	case base == "network persistent state":
		return "Network Persistent State", true
	case strings.Contains(lower, "keychain") || strings.Contains(lower, "钥匙串"):
		return "keychain", true
	case strings.HasPrefix(base, "secrets.") || strings.Contains(base, "secret."):
		return "secrets.*", true
	case strings.Contains(base, "token") && !strings.HasSuffix(base, ".md") && !strings.HasSuffix(base, ".ts") && !strings.HasSuffix(base, ".py"):
		return "*token*", true
	default:
		return "", false
	}
}

// KeyBlocked reports sqlite keys the collector must not read.
func KeyBlocked(key string) (rule string, blocked bool) {
	if strings.HasPrefix(key, "secret://") {
		return "secret://", true
	}
	return "", false
}

// Refuse is the error Check produces. Open sites return this and do not open.
func Refuse(path, rule string) error {
	return fmt.Errorf("refuse to open %s: credential path (%s)", path, rule)
}
