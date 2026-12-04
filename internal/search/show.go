package search

import (
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

// Show prints messages in order. raw returns the stored text unchanged.
func Show(s model.Session, raw string, wantRaw bool) string {
	if wantRaw {
		return raw
	}
	var b strings.Builder
	for i, m := range s.Messages {
		b.WriteString(m.Role)
		b.WriteString(": ")
		for _, p := range m.Parts {
			b.WriteString(p.Text)
		}
		if i < len(s.Messages)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
