package encode

import "strings"

// ClaudeProjectDir is the Claude Code project directory name.
// On this Windows machine, D:\repos became D--repos: every rune that is not
// [A-Za-z0-9] is replaced with '-'. The same character rule is applied for
// other platforms; macOS file names were not measured.
func ClaudeProjectDir(path string) string {
	var b strings.Builder
	for _, r := range path {
		if isASCIIAlnum(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('-')
	}
	return b.String()
}

func isASCIIAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
