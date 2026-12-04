package restore

// ToolNames is the M0 set. Each one can be handed off even when it has no writer.
var ToolNames = []string{
	"claude-code", "cursor", "codex", "gemini-cli", "windsurf", "cline", "copilot",
	"openhands", "devin", "replit", "qoder", "trae", "codebuddy", "kimi-code",
	"comate", "zcode", "codegeex", "minimax-code", "codearts-snap", "raccoon",
	"deepseek-harness",
}

// RestorePath is the recovery route for a tool. Unverified writers stay on the handoff.
func RestorePath(tool string) string {
	switch tool {
	case "claude-code", "codex":
		return "R1 when that version has a passing round trip; otherwise R3 handoff"
	case "gemini-cli":
		return "R2 checkpoint when a round trip has passed; otherwise R3 handoff"
	default:
		return "R3 handoff"
	}
}
