package pathmap

import "strings"

// Apply rewrites structured path fields. Dialogue text is left unchanged.
func Apply(cwd, text string, table map[string]string) (string, string) {
	return replace(cwd, table), text
}

func replace(path string, table map[string]string) string {
	for from, to := range table {
		if strings.HasPrefix(path, from) {
			return to + path[len(from):]
		}
	}
	return strings.ReplaceAll(path, `\`, `/`)
}
