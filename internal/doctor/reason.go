package doctor

import (
	"fmt"
	"strings"
)

// R3Table lists tools whose restore stays a handoff until a round trip passes.
func R3Table() string {
	tools := []string{"cursor", "cline", "copilot", "windsurf", "openhands", "devin", "replit"}
	var b strings.Builder
	for _, tool := range tools {
		fmt.Fprintf(&b, "R3\t%s\t没有在目标工具里做完往返，恢复只写交接文件\n", tool)
	}
	return b.String()
}
