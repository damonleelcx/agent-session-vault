package doctor

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Source struct {
	Tool    string
	Path    string
	Version string
	Tier    string
	Status  string
}

func Report(sources []Source, cleanupDays int) string {
	var b strings.Builder
	if cleanupDays > 0 {
		fmt.Fprintf(&b, "Claude Code cleanupPeriodDays=%d. 采集周期应远小于它。建议把该值调大。asv 不会改这个设置。\n", cleanupDays)
	}
	if len(sources) == 0 {
		b.WriteString("RED 没有来源\n")
		b.WriteString(R3Table())
		return b.String()
	}
	for _, s := range sources {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", s.Status, s.Tool, s.Version, s.Tier, s.Path)
	}
	b.WriteString(R3Table())
	return b.String()
}

// CleanupDays reads cleanupPeriodDays and does not indicate a write.
func CleanupDays(settings []byte) int {
	var body map[string]any
	if err := json.Unmarshal(settings, &body); err != nil {
		return 0
	}
	switch v := body["cleanupPeriodDays"].(type) {
	case float64:
		return int(v)
	default:
		return 0
	}
}
