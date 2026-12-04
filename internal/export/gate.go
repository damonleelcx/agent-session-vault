package export

import (
	"errors"

	"github.com/damonleelcx/agent-session-vault/internal/secret"
)

var ErrSecret = errors.New("secret hit blocks export")

// GateExport scans the text again at export time.
func GateExport(text string, key []byte) error {
	if len(secret.Scan("export", text, key)) > 0 {
		return ErrSecret
	}
	return nil
}
