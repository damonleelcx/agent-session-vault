//go:build !windows

package platform

import (
	"os"

	"github.com/damonleelcx/agent-session-vault/internal/deny"
)

// OpenRead opens path for reading and refuses credential paths first.
func OpenRead(path string) (*os.File, error) {
	if rule, blocked := deny.Check(path); blocked {
		return nil, deny.Refuse(path, rule)
	}
	return os.Open(path)
}
