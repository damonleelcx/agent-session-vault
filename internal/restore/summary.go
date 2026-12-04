package restore

import (
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

// Sample is one labeled session. Facts are substrings that must survive summary.
type Sample struct {
	Session model.Session
	Facts   []string
}

// Extractive quotes stored text and drops thinking. It does not call a model.
func Extractive(s model.Session) string {
	var b strings.Builder
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			if p.Kind == "thinking" {
				continue
			}
			if p.Text == "" {
				continue
			}
			b.WriteString(m.Role)
			b.WriteString(": ")
			b.WriteString(p.Text)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// FactRate is the share of facts present in the extractive summary.
func FactRate(samples []Sample) float64 {
	var hit, total int
	for _, sample := range samples {
		text := Extractive(sample.Session)
		for _, fact := range sample.Facts {
			total++
			if strings.Contains(text, fact) {
				hit++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(hit) / float64(total)
}

// SummaryEnabled is true only at or above the 90% fact bar.
func SummaryEnabled(rate float64) bool { return rate >= 0.9 }
