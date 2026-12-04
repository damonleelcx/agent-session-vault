package reconcile

// Counts is one source for one ingest run.
type Counts struct {
	Src         int
	Vault       int
	ParseFailed int
	PrevSrc     int
	HasPrev     bool
}

// Status returns RED, AMBER, or GREEN.
// A run with zero sources is not represented here; callers must not report
// GREEN when the whole run saw zero sources or zero sessions.
func Status(c Counts) string {
	if c.Vault < c.Src {
		return "RED"
	}
	if c.HasPrev && c.PrevSrc > 0 && c.Src*2 < c.PrevSrc {
		return "RED"
	}
	if c.HasPrev && c.Src == 0 && c.PrevSrc > 0 {
		return "RED"
	}
	if c.ParseFailed > 0 {
		return "AMBER"
	}
	return "GREEN"
}

// RunStatus turns an all-clear per-source result into RED when nothing was checked.
func RunStatus(sources, sessions int, worst string) string {
	if sources == 0 || sessions == 0 {
		if worst == "" || worst == "GREEN" {
			return "RED"
		}
	}
	if worst == "" {
		return "RED"
	}
	return worst
}
